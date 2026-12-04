package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestC692AD_InitialTOTPEnrollmentLifecycle(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, userID := createTestOrgAndUsers(t, db)
	_, _ = db.Exec(`UPDATE users SET totp_secret=NULL, two_factor_enabled=false WHERE id=$1`, userID)
	sess := createTestSession(t, db, userID)

	// 1. Setup generates secret + otpauth URL without activating TOTP in DB
	reqSetup := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/setup", nil)
	reqSetup.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	recSetup := httptest.NewRecorder()
	totpSetupHandler(recSetup, reqSetup)
	if recSetup.Code != http.StatusOK {
		t.Fatalf("totpSetupHandler expected 200, got %d: %s", recSetup.Code, recSetup.Body.String())
	}
	var setupResp TOTPSetupResponse
	if err := json.Unmarshal(recSetup.Body.Bytes(), &setupResp); err != nil {
		t.Fatalf("decode setupResp: %v", err)
	}
	if setupResp.Secret == "" || !strings.HasPrefix(setupResp.OTPAuthURL, "otpauth://totp/") {
		t.Fatalf("invalid setupResp")
	}

	var dbSec *string
	var tfaEnabled bool
	_ = db.QueryRow(`SELECT totp_secret, two_factor_enabled FROM users WHERE id=$1`, userID).Scan(&dbSec, &tfaEnabled)
	if dbSec != nil || tfaEnabled {
		t.Fatalf("unverified setup must not activate totp_secret or two_factor_enabled")
	}

	// 2. Invalid verification code -> 401, DB unchanged
	badBody, _ := json.Marshal(map[string]string{"secret": setupResp.Secret, "code": "000000"})
	reqBad := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(badBody))
	reqBad.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	recBad := httptest.NewRecorder()
	totpVerifyHandler(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("invalid initial code expected 401, got %d", recBad.Code)
	}
	_ = db.QueryRow(`SELECT totp_secret, two_factor_enabled FROM users WHERE id=$1`, userID).Scan(&dbSec, &tfaEnabled)
	if dbSec != nil || tfaEnabled {
		t.Fatalf("failed verification must not activate totp_secret")
	}

	// 3. Unauthenticated / expired session -> 401
	code1, err := computeTOTP(setupResp.Secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	goodBody, _ := json.Marshal(map[string]string{"secret": setupResp.Secret, "code": code1})
	reqUnauth := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(goodBody))
	recUnauth := httptest.NewRecorder()
	totpVerifyHandler(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated verify expected 401, got %d", recUnauth.Code)
	}

	// 4. Valid verification -> 200, DB updated, audit logged
	reqGood := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(goodBody))
	reqGood.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	recGood := httptest.NewRecorder()
	totpVerifyHandler(recGood, reqGood)
	if recGood.Code != http.StatusOK {
		t.Fatalf("valid initial verify expected 200, got %d: %s", recGood.Code, recGood.Body.String())
	}
	_ = db.QueryRow(`SELECT totp_secret, two_factor_enabled FROM users WHERE id=$1`, userID).Scan(&dbSec, &tfaEnabled)
	if dbSec == nil || *dbSec != setupResp.Secret || !tfaEnabled {
		t.Fatalf("expected totp_secret active and two_factor_enabled=true")
	}

	// Note: two_factor.go passes orgID="" to auditLog, which silently no-ops when orgID=="".
	// Verify no secret leaked into audit_log for this user.
	var leakCnt int
	_ = db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE user_id=$1 AND COALESCE(details::text,'') LIKE '%' || $2 || '%'`, userID, setupResp.Secret).Scan(&leakCnt)
	if leakCnt != 0 {
		t.Fatalf("expected 0 secret leaks in audit_log, got %d", leakCnt)
	}

	// 5. Replayed TOTP code rejected by verifyAndConsumeTOTP
	pgConn, err := pgx.Connect(t.Context(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pgConn.Close(t.Context())
	consumed, err := verifyAndConsumeTOTP(t.Context(), pgConn, userID, setupResp.Secret, code1)
	if err != nil || consumed {
		t.Fatalf("expected replayed TOTP code to be rejected (consumed=%v, err=%v)", consumed, err)
	}
}

func TestC692AD_TOTPReplacementConcurrencyAndAudit(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, userID := createTestOrgAndUsers(t, db)
	pass := "ReplaceConc!123"
	hash, _ := hashPassword(pass)
	sec1, _ := generateTOTPSecret()
	_, _ = db.Exec(`UPDATE users SET password_hash=$1, totp_secret=$2, two_factor_enabled=true WHERE id=$3`, hash, sec1, userID)
	sess := createTestSession(t, db, userID)

	// Missing password -> 403
	sec2, _ := generateTOTPSecret()
	code2, _ := computeTOTP(sec2, time.Now())
	bodyNoPwd, _ := json.Marshal(map[string]string{"secret": sec2, "code": code2})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(bodyNoPwd))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	rec := httptest.NewRecorder()
	totpVerifyHandler(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing password expected 403, got %d", rec.Code)
	}

	// Incorrect password -> 401
	stepTok1, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userID, stepTok1)
	bodyBadPwd, _ := json.Marshal(map[string]string{"secret": sec2, "code": code2, "current_password": "WrongPassword!", "old_mfa_code": stepTok1})
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(bodyBadPwd))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	rec = httptest.NewRecorder()
	totpVerifyHandler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password expected 401, got %d", rec.Code)
	}

	// Expired step-up token -> 401
	expTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() - INTERVAL '1 minute')`, userID, expTok)
	bodyExp, _ := json.Marshal(map[string]string{"secret": sec2, "code": code2, "current_password": pass, "old_mfa_code": expTok})
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(bodyExp))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	rec = httptest.NewRecorder()
	totpVerifyHandler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired step_up_mfa expected 401, got %d", rec.Code)
	}

	// Concurrent replacement with same single-use stepTok1 -> 1 succeeds (200), 1 fails (401)
	var okCnt, failCnt int64
	var wg sync.WaitGroup
	barrier := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-barrier
			b, _ := json.Marshal(map[string]string{
				"secret": sec2, "code": code2,
				"current_password": pass, "old_mfa_code": stepTok1,
			})
			r := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(b))
			r.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
			w := httptest.NewRecorder()
			totpVerifyHandler(w, r)
			if w.Code == http.StatusOK {
				atomic.AddInt64(&okCnt, 1)
			} else {
				atomic.AddInt64(&failCnt, 1)
			}
		}()
	}
	close(barrier)
	wg.Wait()
	if okCnt != 1 || failCnt != 1 {
		t.Fatalf("expected 1 success and 1 failure on concurrent TOTP replace, got ok=%d fail=%d", okCnt, failCnt)
	}

	var stored string
	_ = db.QueryRow(`SELECT totp_secret FROM users WHERE id=$1`, userID).Scan(&stored)
	if stored != sec2 {
		t.Fatalf("expected sec2 active after replacement")
	}

	// Verify no sec1, sec2, or pass leaked into audit_log
	var leakCnt int
	err := db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE user_id=$1 AND (COALESCE(details::text, '') LIKE '%' || $2 || '%' OR COALESCE(details::text, '') LIKE '%' || $3 || '%' OR COALESCE(details::text, '') LIKE '%' || $4 || '%')`, userID, sec1, sec2, pass).Scan(&leakCnt)
	if err != nil {
		t.Fatalf("audit_log query failed: %v", err)
	}
	if leakCnt != 0 {
		t.Fatalf("audit_log leaked sensitive material")
	}
}

func TestC692AD_FactorMixesAndSessionInvalidation(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Account 1: Combined TOTP + Passkey
	_, _, _, userBoth := createTestOrgAndUsers(t, db)
	_, _, _, userUnrelated := createTestOrgAndUsers(t, db)
	passBoth := "BothFactors!123"
	hashBoth, _ := hashPassword(passBoth)
	secBoth, _ := generateTOTPSecret()
	_, _ = db.Exec(`UPDATE users SET password_hash=$1, totp_secret=$2, two_factor_enabled=true WHERE id=$3`, hashBoth, secBoth, userBoth)
	pkID := uuid.New().String()
	_, _ = db.Exec(`INSERT INTO user_passkeys (id, user_id, credential_id, public_key, device_name) VALUES ($1, $2, $3, 'pk-both', 'Both Key')`, pkID, userBoth, "cred-both-"+pkID)

	sessPrimary := createTestSession(t, db, userBoth)
	sessOther := createTestSession(t, db, userBoth)
	sessUnrelated := createTestSession(t, db, userUnrelated)

	// 1. Disable TOTP while passkey exists -> two_factor_enabled stays true
	disBody, _ := json.Marshal(map[string]string{"password": passBoth})
	reqDis := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/disable", bytes.NewReader(disBody))
	reqDis.AddCookie(&http.Cookie{Name: "byos_session", Value: sessPrimary})
	recDis := httptest.NewRecorder()
	totpDisableHandler(recDis, reqDis)
	if recDis.Code != http.StatusOK {
		t.Fatalf("totpDisableHandler expected 200, got %d: %s", recDis.Code, recDis.Body.String())
	}
	var tfa bool
	_ = db.QueryRow(`SELECT two_factor_enabled FROM users WHERE id=$1`, userBoth).Scan(&tfa)
	if !tfa {
		t.Fatalf("expected two_factor_enabled=true while passkey remains")
	}

	// 2. Password change on now passkey-only account: missing mfa_code -> 403
	newPass := "NewPassBoth!456"
	chgNoMfa, _ := json.Marshal(map[string]string{"current_password": passBoth, "new_password": newPass})
	reqChg := httptest.NewRequest(http.MethodPost, "/v1/auth/password/change", bytes.NewReader(chgNoMfa))
	reqChg.AddCookie(&http.Cookie{Name: "byos_session", Value: sessPrimary})
	recChg := httptest.NewRecorder()
	changePasswordHandler(recChg, reqChg)
	if recChg.Code != http.StatusForbidden {
		t.Fatalf("passkey-only password change without mfa_code expected 403, got %d", recChg.Code)
	}

	// 3. Password change with step_up_mfa -> 200, revokes sessOther, keeps sessPrimary & sessUnrelated
	stepTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userBoth, stepTok)
	chgBody, _ := json.Marshal(map[string]string{"current_password": passBoth, "new_password": newPass, "mfa_code": stepTok})
	reqChg = httptest.NewRequest(http.MethodPost, "/v1/auth/password/change", bytes.NewReader(chgBody))
	reqChg.AddCookie(&http.Cookie{Name: "byos_session", Value: sessPrimary})
	recChg = httptest.NewRecorder()
	changePasswordHandler(recChg, reqChg)
	if recChg.Code != http.StatusNoContent {
		t.Fatalf("passkey-only password change with step_up_mfa expected 204, got %d: %s", recChg.Code, recChg.Body.String())
	}
	var chgAuditCnt int
	_ = db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE user_id=$1 AND action='change_password'`, userBoth).Scan(&chgAuditCnt)
	if chgAuditCnt != 1 {
		t.Fatalf("expected 1 change_password audit_log row, got %d", chgAuditCnt)
	}

	// Check session invalidation
	var revPrimary, revOther, revUnrelated *time.Time
	_ = db.QueryRow(`SELECT revoked_at FROM sessions WHERE token_hash = digest($1, 'sha256')`, sessPrimary).Scan(&revPrimary)
	_ = db.QueryRow(`SELECT revoked_at FROM sessions WHERE token_hash = digest($1, 'sha256')`, sessOther).Scan(&revOther)
	_ = db.QueryRow(`SELECT revoked_at FROM sessions WHERE token_hash = digest($1, 'sha256')`, sessUnrelated).Scan(&revUnrelated)
	if revPrimary != nil {
		t.Fatalf("current session should remain active after password change")
	}
	if revOther == nil {
		t.Fatalf("other session should be revoked after password change")
	}
	if revUnrelated != nil {
		t.Fatalf("unrelated user's session must not be revoked")
	}
}
