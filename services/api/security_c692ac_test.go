package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestC692AC_PasskeyDeletionSecurity(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, userA := createTestOrgAndUsers(t, db)
	_, _, _, userB := createTestOrgAndUsers(t, db)

	passA := "PasskeyDelA!123"
	hashA, _ := hashPassword(passA)
	_, _ = db.Exec(`UPDATE users SET password_hash=$1, two_factor_enabled=true WHERE id=$2`, hashA, userA)

	pk1ID, pk2ID, pkBID := uuid.New().String(), uuid.New().String(), uuid.New().String()
	_, _ = db.Exec(`INSERT INTO user_passkeys (id, user_id, credential_id, public_key, device_name) VALUES ($1, $2, $3, 'pk1', 'Key 1')`, pk1ID, userA, "cred-1-"+pk1ID)
	_, _ = db.Exec(`INSERT INTO user_passkeys (id, user_id, credential_id, public_key, device_name) VALUES ($1, $2, $3, 'pk2', 'Key 2')`, pk2ID, userA, "cred-2-"+pk2ID)
	_, _ = db.Exec(`INSERT INTO user_passkeys (id, user_id, credential_id, public_key, device_name) VALUES ($1, $2, $3, 'pkb', 'Key B')`, pkBID, userB, "cred-b-"+pkBID)

	sessA := createTestSession(t, db, userA)

	callDel := func(pkID string, payload map[string]string) int {
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodDelete, "/v1/auth/passkeys/"+pkID, bytes.NewReader(b))
		req.SetPathValue("id", pkID)
		req.AddCookie(&http.Cookie{Name: "byos_session", Value: sessA})
		rec := httptest.NewRecorder()
		passkeyItemHandler(rec, req)
		return rec.Code
	}

	// 1. Missing step-up proof -> 403
	if code := callDel(pk1ID, map[string]string{}); code != http.StatusForbidden {
		t.Fatalf("missing proof expected 403, got %d", code)
	}

	// 2. Invalid step-up proof -> 401
	if code := callDel(pk1ID, map[string]string{"password": passA, "mfa_code": "bad-token"}); code != http.StatusUnauthorized {
		t.Fatalf("invalid step-up expected 401, got %d", code)
	}

	// 3. Expired step-up proof -> 401
	expTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() - INTERVAL '1 minute')`, userA, expTok)
	if code := callDel(pk1ID, map[string]string{"password": passA, "mfa_code": expTok}); code != http.StatusUnauthorized {
		t.Fatalf("expired step-up expected 401, got %d", code)
	}

	// 4. Deleting another user's passkey with valid step-up -> 404
	stepTok1, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userA, stepTok1)
	if code := callDel(pkBID, map[string]string{"password": passA, "mfa_code": stepTok1}); code != http.StatusNotFound {
		t.Fatalf("cross-user passkey deletion expected 404, got %d", code)
	}

	// 5. Replayed step-up token -> 401
	if code := callDel(pk1ID, map[string]string{"password": passA, "mfa_code": stepTok1}); code != http.StatusUnauthorized {
		t.Fatalf("replayed step-up expected 401, got %d", code)
	}

	// 6. Remove 1 of 2 passkeys with fresh step-up -> 204, two_factor_enabled remains true
	stepTok2, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userA, stepTok2)
	if code := callDel(pk1ID, map[string]string{"password": passA, "mfa_code": stepTok2}); code != http.StatusNoContent {
		t.Fatalf("delete 1 of 2 passkeys expected 204, got %d", code)
	}
	var tfaEnabled bool
	_ = db.QueryRow(`SELECT two_factor_enabled FROM users WHERE id=$1`, userA).Scan(&tfaEnabled)
	if !tfaEnabled {
		t.Fatalf("expected two_factor_enabled=true while 1 passkey remains")
	}

	// 7. Concurrent deletion of final passkey with single-use step-up -> 1 succeeds (204), 1 fails
	stepTok3, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userA, stepTok3)
	var okCnt, failCnt int64
	var wg sync.WaitGroup
	barrier := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-barrier
			if c := callDel(pk2ID, map[string]string{"password": passA, "mfa_code": stepTok3}); c == http.StatusNoContent {
				atomic.AddInt64(&okCnt, 1)
			} else {
				atomic.AddInt64(&failCnt, 1)
			}
		}()
	}
	close(barrier)
	wg.Wait()
	if okCnt != 1 || failCnt != 1 {
		t.Fatalf("expected 1 success and 1 failure on concurrent final passkey delete, got ok=%d fail=%d", okCnt, failCnt)
	}
	_ = db.QueryRow(`SELECT two_factor_enabled FROM users WHERE id=$1`, userA).Scan(&tfaEnabled)
	if tfaEnabled {
		t.Fatalf("expected two_factor_enabled=false after final passkey removed")
	}
}

func TestC692AC_TOTPReplacementSecurity(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, userID := createTestOrgAndUsers(t, db)
	pass := "TotpReplace!123"
	hash, _ := hashPassword(pass)
	_, _ = db.Exec(`UPDATE users SET password_hash=$1 WHERE id=$2`, hash, userID)
	sess := createTestSession(t, db, userID)

	callVerify := func(payload map[string]string) int {
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/totp/verify", bytes.NewReader(b))
		req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
		rec := httptest.NewRecorder()
		totpVerifyHandler(rec, req)
		return rec.Code
	}

	sec1, _ := generateTOTPSecret()
	// 1. Invalid initial enrollment -> 401, totp_secret stays NULL
	if code := callVerify(map[string]string{"secret": sec1, "code": "000000"}); code != http.StatusUnauthorized {
		t.Fatalf("invalid initial enrollment expected 401, got %d", code)
	}

	// 2. Valid initial enrollment -> 200
	code1, _ := computeTOTP(sec1, time.Now())
	if code := callVerify(map[string]string{"secret": sec1, "code": code1}); code != http.StatusOK {
		t.Fatalf("valid initial enrollment expected 200, got %d", code)
	}

	sec2, _ := generateTOTPSecret()
	code2, _ := computeTOTP(sec2, time.Now())

	// 3. Replacement without old-factor reauth -> 403, sec1 preserved
	if code := callVerify(map[string]string{"secret": sec2, "code": code2}); code != http.StatusForbidden {
		t.Fatalf("replacement without reauth expected 403, got %d", code)
	}

	// 4. Replacement with invalid old-factor proof -> 401, sec1 preserved
	if code := callVerify(map[string]string{
		"secret": sec2, "code": code2,
		"current_password": pass, "old_mfa_code": "000000",
	}); code != http.StatusUnauthorized {
		t.Fatalf("replacement with invalid old proof expected 401, got %d", code)
	}

	// 5. Replacement with valid passkey step-up + invalid new code -> 401, sec1 preserved
	stepTok1, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userID, stepTok1)
	if code := callVerify(map[string]string{
		"secret": sec2, "code": "000000",
		"current_password": pass, "old_mfa_code": stepTok1,
	}); code != http.StatusUnauthorized {
		t.Fatalf("replacement with invalid new code expected 401, got %d", code)
	}
	var storedSecret string
	_ = db.QueryRow(`SELECT totp_secret FROM users WHERE id=$1`, userID).Scan(&storedSecret)
	if storedSecret != sec1 {
		t.Fatalf("expected old secret %s preserved after failed replacement, got %s", sec1, storedSecret)
	}

	// 6. Replacement with valid passkey step-up + valid new code -> 200, sec2 active
	stepTok2, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, userID, stepTok2)
	if code := callVerify(map[string]string{
		"secret": sec2, "code": code2,
		"current_password": pass, "old_mfa_code": stepTok2,
	}); code != http.StatusOK {
		t.Fatalf("valid replacement expected 200, got %d", code)
	}
	_ = db.QueryRow(`SELECT totp_secret FROM users WHERE id=$1`, userID).Scan(&storedSecret)
	if storedSecret != sec2 {
		t.Fatalf("expected new secret %s after replacement, got %s", sec2, storedSecret)
	}
}
