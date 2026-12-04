package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestC692AE_OperationAndSessionBinding(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, userID := createTestOrgAndUsers(t, db)
	pass := "OpBindPass!123"
	hash, _ := hashPassword(pass)
	sec1, _ := generateTOTPSecret()
	_, _ = db.Exec(`UPDATE users SET password_hash=$1, totp_secret=$2, two_factor_enabled=true WHERE id=$3`, hash, sec1, userID)

	pk1ID := uuid.New().String()
	_, _ = db.Exec(`INSERT INTO user_passkeys (id, user_id, credential_id, public_key, device_name) VALUES ($1, $2, $3, 'pk1', 'Bound Key')`, pk1ID, userID, "cred-bind-"+pk1ID)

	sessA := createTestSession(t, db, userID)
	sessB := createTestSession(t, db, userID)

	reqA := httptest.NewRequest(http.MethodPost, "/", nil)
	reqA.AddCookie(&http.Cookie{Name: "byos_session", Value: sessA})
	bindA := stepUpSessionBinding(reqA)

	// Issue a passkey_delete token bound to sessA
	delTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`
		INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at)
		VALUES ($1, 'step_up_mfa', $2, $3, NOW() + INTERVAL '5 minutes')
	`, userID, delTok, "passkey_delete:"+bindA)

	// 1. Cross-operation: passkey_delete token MUST be rejected by changePasswordHandler (401)
	chgBody, _ := json.Marshal(map[string]string{
		"current_password": pass,
		"new_password":     "NewPass!999",
		"mfa_code":         delTok,
	})
	reqChg := httptest.NewRequest(http.MethodPost, "/v1/auth/password/change", bytes.NewReader(chgBody))
	reqChg.AddCookie(&http.Cookie{Name: "byos_session", Value: sessA})
	recChg := httptest.NewRecorder()
	changePasswordHandler(recChg, reqChg)
	if recChg.Code != http.StatusUnauthorized {
		t.Fatalf("cross-operation changePassword expected 401, got %d", recChg.Code)
	}

	// 2. Cross-operation: passkey_delete token MUST be rejected by totpVerifyHandler replacement (401)
	sec2, _ := generateTOTPSecret()
	code2, _ := computeTOTP(sec2, time.Now())
	repBody, _ := json.Marshal(map[string]string{
		"secret":           sec2,
		"code":             code2,
		"current_password": pass,
		"old_mfa_code":     delTok,
	})
	reqRep := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(repBody))
	reqRep.AddCookie(&http.Cookie{Name: "byos_session", Value: sessA})
	recRep := httptest.NewRecorder()
	totpVerifyHandler(recRep, reqRep)
	if recRep.Code != http.StatusUnauthorized {
		t.Fatalf("cross-operation totpVerify expected 401, got %d", recRep.Code)
	}

	// 3. Cross-session: passkey_delete token bound to sessA MUST be rejected when presented on sessB (401)
	delBody, _ := json.Marshal(map[string]string{"password": pass, "mfa_code": delTok})
	reqDelB := httptest.NewRequest(http.MethodDelete, "/v1/auth/passkeys/"+pk1ID, bytes.NewReader(delBody))
	reqDelB.SetPathValue("id", pk1ID)
	reqDelB.AddCookie(&http.Cookie{Name: "byos_session", Value: sessB})
	recDelB := httptest.NewRecorder()
	passkeyItemHandler(recDelB, reqDelB)
	if recDelB.Code != http.StatusUnauthorized {
		t.Fatalf("cross-session passkey delete expected 401, got %d", recDelB.Code)
	}

	// Verify passkey still exists after failed attempts
	var pkCnt int
	_ = db.QueryRow(`SELECT COUNT(*) FROM user_passkeys WHERE id=$1`, pk1ID).Scan(&pkCnt)
	if pkCnt != 1 {
		t.Fatalf("expected passkey preserved after rejected deletes, got %d", pkCnt)
	}

	// 4. Matching session + matching operation -> 204, single-use (replay -> 401)
	reqDelA := httptest.NewRequest(http.MethodDelete, "/v1/auth/passkeys/"+pk1ID, bytes.NewReader(delBody))
	reqDelA.SetPathValue("id", pk1ID)
	reqDelA.AddCookie(&http.Cookie{Name: "byos_session", Value: sessA})
	recDelA := httptest.NewRecorder()
	passkeyItemHandler(recDelA, reqDelA)
	if recDelA.Code != http.StatusNoContent {
		t.Fatalf("matching session+op passkey delete expected 204, got %d: %s", recDelA.Code, recDelA.Body.String())
	}

	// Replay fails
	reqReplay := httptest.NewRequest(http.MethodDelete, "/v1/auth/passkeys/"+pk1ID, bytes.NewReader(delBody))
	reqReplay.SetPathValue("id", pk1ID)
	reqReplay.AddCookie(&http.Cookie{Name: "byos_session", Value: sessA})
	recReplay := httptest.NewRecorder()
	passkeyItemHandler(recReplay, reqReplay)
	if recReplay.Code != http.StatusUnauthorized {
		t.Fatalf("replayed step-up token expected 401, got %d", recReplay.Code)
	}
}

func TestC692AE_SecurityAuditLoggingAttributionAndPrivacy(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	orgID, _, _, userID := createTestOrgAndUsers(t, db)
	pass := "AuditTest!123"
	hash, _ := hashPassword(pass)
	_, _ = db.Exec(`UPDATE users SET password_hash=$1, totp_secret=NULL, two_factor_enabled=false WHERE id=$2`, hash, userID)
	sess := createTestSession(t, db, userID)

	pgConn, err := pgx.Connect(t.Context(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer pgConn.Close(t.Context())

	// 1. auditLog with orgID="" and valid userID resolves user's real orgID and accepts non-UUID resourceID safely
	auditLog(t.Context(), pgConn, "", userID, "passkey_step_up_verified", "user_passkey", "non-uuid-cred-id", nil)
	var cnt int
	_ = db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE user_id=$1 AND org_id=$2 AND action='passkey_step_up_verified' AND resource_id IS NULL`, userID, orgID).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("expected 1 org-resolved audit_log row with NULL resource_id, got %d", cnt)
	}

	// 2. auditLog with orgID="" and userID="" does NOT fabricate an orgID
	var totalBefore int
	_ = db.QueryRow(`SELECT COUNT(*) FROM audit_log`).Scan(&totalBefore)
	auditLog(t.Context(), pgConn, "", "", "orphan_event", "system", "", nil)
	var totalAfter int
	_ = db.QueryRow(`SELECT COUNT(*) FROM audit_log`).Scan(&totalAfter)
	if totalAfter != totalBefore {
		t.Fatalf("expected no fabricated org_id insert when both orgID and userID are empty")
	}

	// 3. Initial TOTP enrollment -> enable_totp_2fa
	sec1, _ := generateTOTPSecret()
	code1, _ := computeTOTP(sec1, time.Now())
	b1, _ := json.Marshal(map[string]string{"secret": sec1, "code": code1})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(b1))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	rec := httptest.NewRecorder()
	totpVerifyHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("totp enroll expected 200, got %d", rec.Code)
	}

	// 4. Failed TOTP replacement -> totp_replace_failed
	sec2, _ := generateTOTPSecret()
	code2, _ := computeTOTP(sec2, time.Now())
	bFail, _ := json.Marshal(map[string]string{"secret": sec2, "code": code2, "current_password": "WrongPassword!", "old_mfa_code": "000000"})
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(bFail))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	rec = httptest.NewRecorder()
	totpVerifyHandler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("failed totp replace expected 401, got %d", rec.Code)
	}

	// 5. Successful TOTP replacement -> replace_totp_2fa
	stepTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userID, stepTok)
	bOk, _ := json.Marshal(map[string]string{"secret": sec2, "code": code2, "current_password": pass, "old_mfa_code": stepTok})
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(bOk))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	rec = httptest.NewRecorder()
	totpVerifyHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("totp replace expected 200, got %d", rec.Code)
	}

	// 6. TOTP disable -> disable_totp_2fa
	bDis, _ := json.Marshal(map[string]string{"password": pass})
	req = httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/disable", bytes.NewReader(bDis))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
	rec = httptest.NewRecorder()
	totpDisableHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("totp disable expected 200, got %d", rec.Code)
	}

	// Verify all expected actions recorded with orgID & userID, and zero secret leaks
	for _, action := range []string{"enable_totp_2fa", "totp_replace_failed", "replace_totp_2fa", "disable_totp_2fa"} {
		var c int
		_ = db.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE user_id=$1 AND org_id=$2 AND action=$3`, userID, orgID, action).Scan(&c)
		if c != 1 {
			t.Fatalf("expected 1 audit_log row for action %s, got %d", action, c)
		}
	}

	var leakCnt int
	_ = db.QueryRow(`
		SELECT COUNT(*) FROM audit_log
		WHERE user_id=$1
		  AND (COALESCE(details::text,'') LIKE '%' || $2 || '%'
		    OR COALESCE(details::text,'') LIKE '%' || $3 || '%'
		    OR COALESCE(details::text,'') LIKE '%' || $4 || '%'
		    OR COALESCE(details::text,'') LIKE '%' || $5 || '%')
	`, userID, pass, sec1, sec2, stepTok).Scan(&leakCnt)
	if leakCnt != 0 {
		t.Fatalf("expected 0 sensitive material leaks in audit_log, got %d", leakCnt)
	}
}
