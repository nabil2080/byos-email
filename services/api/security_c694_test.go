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
)

func TestC694_RecoveryMethodsReauthAndDestinationVerification(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, ownerID, _, otherUserID := createTestOrgAndUsers(t, db)
	pass := "OwnerRecPass!123"
	hash, _ := hashPassword(pass)
	sec, _ := generateTOTPSecret()
	_, _ = db.Exec(`UPDATE users SET password_hash=$1, totp_secret=$2, two_factor_enabled=true, recovery_email=NULL, recovery_phone=NULL WHERE id=$3`, hash, sec, ownerID)

	sessA := createTestSession(t, db, ownerID)
	sessB := createTestSession(t, db, ownerID)

	reqBindA := httptest.NewRequest(http.MethodPost, "/", nil)
	reqBindA.AddCookie(&http.Cookie{Name: "byos_session", Value: sessA})
	bindA := stepUpSessionBinding(reqBindA)

	callPost := func(sess string, payload map[string]string) *httptest.ResponseRecorder {
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/v1/auth/2fa/recovery-methods", bytes.NewReader(b))
		if sess != "" {
			req.AddCookie(&http.Cookie{Name: "byos_session", Value: sess})
		}
		rec := httptest.NewRecorder()
		recoveryMethodsHandler(rec, req)
		return rec
	}

	issueStepUp := func(purpose string) string {
		tok, _ := generateRandomBase64URL(32)
		dest := purpose
		if purpose != "passkey" {
			dest = purpose + ":" + bindA
		}
		_, _ = db.Exec(`
			INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at)
			VALUES ($1, 'step_up_mfa', $2, $3, NOW() + INTERVAL '5 minutes')
		`, ownerID, tok, dest)
		return tok
	}

	issueDestOTP := func(uid, dest, otpType string) (string, string) {
		code := "482910"
		tok, _ := generateRandomBase64URL(32)
		hmacCode := ComputeOTPHMAC(getOTPHMACSecret(), tok, code)
		_, _ = db.Exec(`
			INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, verification_code, destination, expires_at)
			VALUES ($1, 'verify_recovery_contact', $2, $3, $4, NOW() + INTERVAL '10 minutes')
		`, uid, tok, hmacCode, dest)
		_ = otpType
		return tok, code
	}

	// 1. Unauthenticated -> 401
	if rec := callPost("", map[string]string{"recovery_email": "attacker@evil.test"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated expected 401, got %d", rec.Code)
	}

	// 2. Ordinary session without password -> 403
	if rec := callPost(sessA, map[string]string{"recovery_email": "attacker@evil.test"}); rec.Code != http.StatusForbidden {
		t.Fatalf("missing password expected 403, got %d", rec.Code)
	}

	// 3. Wrong password -> 401, audit logged
	if rec := callPost(sessA, map[string]string{"recovery_email": "new1@rec.test", "current_password": "WrongPassword!"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password expected 401, got %d", rec.Code)
	}

	// 4. Missing MFA step-up -> 403
	if rec := callPost(sessA, map[string]string{"recovery_email": "new1@rec.test", "current_password": pass}); rec.Code != http.StatusForbidden {
		t.Fatalf("missing mfa_code expected 403, got %d", rec.Code)
	}

	// 5. Cross-operation step-up token (passkey_delete) -> 401
	wrongOpTok := issueStepUp("passkey_delete")
	if rec := callPost(sessA, map[string]string{"recovery_email": "new1@rec.test", "current_password": pass, "mfa_code": wrongOpTok}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("cross-operation step-up expected 401, got %d", rec.Code)
	}

	// 6. Cross-session step-up token -> 401
	crossSessTok := issueStepUp("recovery_methods_update")
	if rec := callPost(sessB, map[string]string{"recovery_email": "new1@rec.test", "current_password": pass, "mfa_code": crossSessTok}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("cross-session step-up expected 401, got %d", rec.Code)
	}

	// 7. Valid step-up without destination OTP -> 403
	if rec := callPost(sessA, map[string]string{"recovery_email": "new1@rec.test", "current_password": pass, "mfa_code": crossSessTok}); rec.Code != http.StatusForbidden {
		t.Fatalf("missing destination OTP expected 403, got %d", rec.Code)
	}

	// 8. Cross-user destination OTP -> 401
	otherTok, otherCode := issueDestOTP(otherUserID, "new1@rec.test", "email")
	if rec := callPost(sessA, map[string]string{
		"recovery_email": "new1@rec.test", "current_password": pass, "mfa_code": crossSessTok,
		"challenge_token": otherTok, "verification_code": otherCode,
	}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("cross-user destination OTP expected 401, got %d", rec.Code)
	}

	// 9. Valid initial setup -> 200
	step1 := issueStepUp("recovery_methods_update")
	otpTok1, otpCode1 := issueDestOTP(ownerID, "rec1@byos.test", "email")
	if rec := callPost(sessA, map[string]string{
		"recovery_email": "rec1@byos.test", "current_password": pass, "mfa_code": step1,
		"challenge_token": otpTok1, "verification_code": otpCode1,
	}); rec.Code != http.StatusOK {
		t.Fatalf("valid initial recovery email expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 10. Failed replacement preserves rec1@byos.test
	step2 := issueStepUp("recovery_methods_update")
	otpTok2, _ := issueDestOTP(ownerID, "rec2@byos.test", "email")
	if rec := callPost(sessA, map[string]string{
		"recovery_email": "rec2@byos.test", "current_password": pass, "mfa_code": step2,
		"challenge_token": otpTok2, "verification_code": "000000",
	}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad destination OTP expected 401, got %d", rec.Code)
	}
	var storedEmail string
	_ = db.QueryRow(`SELECT COALESCE(recovery_email,'') FROM users WHERE id=$1`, ownerID).Scan(&storedEmail)
	if storedEmail != "rec1@byos.test" {
		t.Fatalf("failed replacement must preserve rec1@byos.test, got %q", storedEmail)
	}

	// 11. Concurrent replacement with same step-up -> 1 succeeds, 1 fails
	step3 := issueStepUp("recovery_methods_update")
	otpTok3, otpCode3 := issueDestOTP(ownerID, "rec3@byos.test", "email")
	var okCnt, failCnt int64
	var wg sync.WaitGroup
	barrier := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-barrier
			rec := callPost(sessA, map[string]string{
				"recovery_email": "rec3@byos.test", "current_password": pass, "mfa_code": step3,
				"challenge_token": otpTok3, "verification_code": otpCode3,
			})
			if rec.Code == http.StatusOK {
				atomic.AddInt64(&okCnt, 1)
			} else {
				atomic.AddInt64(&failCnt, 1)
			}
		}()
	}
	close(barrier)
	wg.Wait()
	if okCnt != 1 || failCnt != 1 {
		t.Fatalf("expected 1 success and 1 failure on concurrent replacement, got ok=%d fail=%d", okCnt, failCnt)
	}
	_ = db.QueryRow(`SELECT COALESCE(recovery_email,'') FROM users WHERE id=$1`, ownerID).Scan(&storedEmail)
	if storedEmail != "rec3@byos.test" {
		t.Fatalf("expected rec3@byos.test after replacement, got %q", storedEmail)
	}

	// 12. Removal with valid TOTP + password -> 200
	totpCode, _ := computeTOTP(sec, time.Now())
	if rec := callPost(sessA, map[string]string{
		"recovery_email": "", "recovery_phone": "", "current_password": pass, "mfa_code": totpCode,
	}); rec.Code != http.StatusOK {
		t.Fatalf("valid removal expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
}
