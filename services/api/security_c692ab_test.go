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

func TestC692AB_StepUpChallengeBypassRejected(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, memberID := createTestOrgAndUsers(t, db)
	knownPass := "ValidPassC692AB!1"
	pwdHash, _ := hashPassword(knownPass)
	_, err := db.Exec(`UPDATE users SET password_hash=$1, two_factor_enabled=true WHERE id=$2`, pwdHash, memberID)
	if err != nil {
		t.Fatalf("update user: %v", err)
	}
	credID := "cred-c692ab-" + uuid.New().String()[:8]
	_, err = db.Exec(`INSERT INTO user_passkeys (user_id, credential_id, public_key, device_name) VALUES ($1, $2, 'pk', 'Key')`, memberID, credID)
	if err != nil {
		t.Fatalf("insert passkey: %v", err)
	}

	sessTok := createTestSession(t, db, memberID)

	// 1. Unverified webauthn_step_up challenge must NEVER be accepted as mfa_code
	rawBeginTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'webauthn_step_up', $2, '{}', NOW() + INTERVAL '5 minutes')`, memberID, rawBeginTok)

	body, _ := json.Marshal(map[string]string{
		"current_password": knownPass,
		"new_password":     "NewPassC692AB!2",
		"mfa_code":         rawBeginTok,
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/change-password", bytes.NewReader(body))
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sessTok})
	rec := httptest.NewRecorder()
	changePasswordHandler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unverified webauthn_step_up token in change-password, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. recovery_reset_totp challenge must NEVER be accepted as mfa_code in change-password
	recTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'recovery_reset_totp', $2, 'authenticator_app', NOW() + INTERVAL '5 minutes')`, memberID, recTok)

	body2, _ := json.Marshal(map[string]string{
		"current_password": knownPass,
		"new_password":     "NewPassC692AB!2",
		"mfa_code":         recTok,
	})
	req2 := httptest.NewRequest(http.MethodPost, "/v1/auth/change-password", bytes.NewReader(body2))
	req2.AddCookie(&http.Cookie{Name: "byos_session", Value: sessTok})
	rec2 := httptest.NewRecorder()
	changePasswordHandler(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for recovery_reset_totp token in change-password, got %d: %s", rec2.Code, rec2.Body.String())
	}
}

func TestC692AB_PasskeyRecoveryRejectsRawCredentialID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, memberID := createTestOrgAndUsers(t, db)
	credID := "cred-rec-raw-" + uuid.New().String()[:8]
	_, err := db.Exec(`INSERT INTO user_passkeys (user_id, credential_id, public_key, device_name) VALUES ($1, $2, 'pk', 'Key')`, memberID, credID)
	if err != nil {
		t.Fatalf("insert passkey: %v", err)
	}

	chalTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'recovery_reset_passkey', $2, '{}', NOW() + INTERVAL '10 minutes')`, memberID, chalTok)

	payload, _ := json.Marshal(map[string]string{
		"challenge_token": chalTok,
		"code":            credID,
		"new_password":    "HijackedPass123!",
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/recovery/reset-password", bytes.NewReader(payload))
	rec := httptest.NewRecorder()
	recoveryFlowResetPasswordHandler(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when supplying raw credential_id to recovery_reset_passkey, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestC692AB_LogoutInvalidatesStepUpChallenges(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, memberID := createTestOrgAndUsers(t, db)
	sessTok := createTestSession(t, db, memberID)
	stepTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'step_up_mfa', $2, 'passkey', NOW() + INTERVAL '5 minutes')`, memberID, stepTok)

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: "byos_session", Value: sessTok})
	rec := httptest.NewRecorder()
	logoutHandler(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 from logout, got %d", rec.Code)
	}

	var cnt int
	_ = db.QueryRow(`SELECT COUNT(*) FROM auth_challenges WHERE user_id=$1 AND challenge_type='step_up_mfa'`, memberID).Scan(&cnt)
	if cnt != 0 {
		t.Fatalf("expected 0 step_up_mfa challenges after logout, got %d", cnt)
	}
}

func TestC692AB_ConcurrentRecoveryResetAtomic(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	_, _, _, memberID := createTestOrgAndUsers(t, db)
	totpSecret, _ := generateTOTPSecret()
	_, _ = db.Exec(`UPDATE users SET totp_secret=$1, two_factor_enabled=true WHERE id=$2`, totpSecret, memberID)

	chalTok, _ := generateRandomBase64URL(32)
	_, _ = db.Exec(`INSERT INTO auth_challenges (user_id, challenge_type, challenge_token, destination, expires_at) VALUES ($1, 'recovery_reset_totp', $2, 'authenticator_app', NOW() + INTERVAL '10 minutes')`, memberID, chalTok)

	totpCode, _ := computeTOTP(totpSecret, time.Now())
	var okCount, failCount int64
	var wg sync.WaitGroup
	barrier := make(chan struct{})

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-barrier
			payload, _ := json.Marshal(map[string]string{
				"challenge_token": chalTok,
				"code":            totpCode,
				"new_password":    "ConcurrentResetPass123!",
			})
			req := httptest.NewRequest(http.MethodPost, "/v1/auth/recovery/reset-password", bytes.NewReader(payload))
			rec := httptest.NewRecorder()
			recoveryFlowResetPasswordHandler(rec, req)
			if rec.Code == http.StatusOK {
				atomic.AddInt64(&okCount, 1)
			} else {
				atomic.AddInt64(&failCount, 1)
			}
		}()
	}
	close(barrier)
	wg.Wait()

	if okCount != 1 || failCount != 1 {
		t.Fatalf("expected exactly 1 success and 1 failure on concurrent reset-password, got ok=%d fail=%d", okCount, failCount)
	}
}
