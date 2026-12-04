# BYOS C6.9.2AB: Password Change, Passkey MFA & Account Recovery Security Review Report

## 1. Executive Summary & Final Verdict

**Final Verdict:** **CONDITIONAL PASS**

A comprehensive defensive security audit of BYOS password changes, passkey/WebAuthn MFA, TOTP verification, step-up authentication, and account recovery identified **three critical/high backend vulnerabilities** (all remediated in code) and **two medium/high MFA-management gaps** (documented below for coordinated UI+API remediation). `go vet ./...` and all non-DB unit tests pass; however, `byos-postgres` is currently `Exited (0) 13 hours ago` (respecting C6.9.2AB's rule not to start/restart containers), so DB-backed integration tests (`TestC692AB_*`, `go test ./...`) require PostgreSQL to be started before execution.

---

## 2. Vulnerabilities Found & Remediation

### Finding 1 (CRITICAL — Fixed): Unverified `webauthn_step_up` & `recovery_reset_totp` Accepted in `changePasswordHandler`
- **Affected:** `services/api/recovery.go:418, 440`
- **Root Cause:** `GET /v1/auth/passkeys/step-up-options` (`passkeys.go:724`) inserts `challenge_type = 'webauthn_step_up'` and returns `challenge` in JSON *before* any passkey assertion is verified. `changePasswordHandler` accepted `challenge_type IN ('step_up_mfa', 'webauthn_step_up', 'recovery_reset_totp')` as `mfa_code`, allowing an attacker with a stolen session to bypass both TOTP and passkey MFA.
- **Remediation:** Restricted `changePasswordHandler` (`recovery.go:418, 437`) strictly to `challenge_type = 'step_up_mfa'` (issued solely by `passkeyStepUpVerifyHandler` after `wa.ValidateLogin`, `HasUserPresent`, `HasUserVerified`, and `!CloneWarning`).
- **Regression Test:** `TestC692AB_StepUpChallengeBypassRejected` (`services/api/security_c692ab_test.go`).

### Finding 2 (CRITICAL — Fixed): Passkey Recovery Reset Accepted Raw `credential_id` Without Assertion
- **Affected:** `services/api/recovery_flow.go:130-156, 308-316`
- **Root Cause:** `recoveryFlowRequestHandler` (`method == "passkey"`) inserted a dummy `'passkey'` destination, and `recoveryFlowResetPasswordHandler` verified `recovery_reset_passkey` via `SELECT EXISTS(SELECT 1 FROM user_passkeys WHERE user_id=$1 AND (credential_id=$2 OR id::text=$2))` without verifying a WebAuthn signature.
- **Remediation:** Updated `recoveryFlowRequestHandler` (`method == "passkey"`) to execute `wa.BeginLogin(waUser)` and store `webauthn.SessionData` in `destination`; updated `recoveryFlowResetPasswordHandler` to parse `protocol.ParseCredentialRequestResponseBytes([]byte(code))` and validate via `wa.ValidateLogin` + `HasUserPresent()` + `HasUserVerified()` + `!CloneWarning`.
- **Regression Test:** `TestC692AB_PasskeyRecoveryRejectsRawCredentialID` (`services/api/security_c692ab_test.go`).

### Finding 3 (HIGH — Fixed): Non-Atomic TOCTOU Race in `recoveryFlowResetPasswordHandler`
- **Affected:** `services/api/recovery_flow.go:272-330`
- **Root Cause:** `auth_challenges` was queried outside a transaction and deleted only after verification, permitting concurrent requests with the same valid OTP/TOTP token to race.
- **Remediation:** Wrapped challenge lookup (`SELECT ... FOR UPDATE`), verification, and `DELETE` inside a single `pgx.Tx`, plus invalidated pending `step_up_mfa`/`webauthn_step_up` challenges.
- **Regression Test:** `TestC692AB_ConcurrentRecoveryResetAtomic` (`services/api/security_c692ab_test.go`).

### Finding 4 (MEDIUM — Fixed): Step-Up Challenges Survived Logout & Password Change
- **Affected:** `services/api/auth.go:915`, `services/api/recovery.go:579`
- **Root Cause:** Revoking a session via `logoutHandler` or rotating sessions in `changePasswordHandler` did not purge `step_up_mfa`/`webauthn_step_up` rows in `auth_challenges`.
- **Remediation:** `logoutHandler`, `changePasswordHandler`, and `recoveryFlowResetPasswordHandler` now delete `step_up_mfa` and `webauthn_step_up` challenges for the user.
- **Regression Test:** `TestC692AB_LogoutInvalidatesStepUpChallenges` (`services/api/security_c692ab_test.go`).

### Finding 5 (HIGH — Documented for Coordinated UI+API Milestone): Unauthenticated Passkey Deletion & TOTP Overwrite
- **Affected:** `DELETE /v1/auth/passkeys/{id}` (`services/api/passkeys.go:938-991`) and `POST /v1/auth/2fa/totp/verify` (`services/api/two_factor.go:339-408`)
- **Root Cause:** `passkeyItemHandler` deletes a passkey (and flips `two_factor_enabled = false` if final factor) using only an active session without password or step-up MFA; `totpVerifyHandler` overwrites an existing `totp_secret` without password/MFA reauthentication. Because `apps/webmail/src/routes/settings/SecurityTab.tsx:276` calls `deletePasskey(id)` without a step-up modal, this requires a coordinated UI+API change in the next milestone.

---

## 3. Architecture & Verification Summary

- **WebAuthn Boundary (`services/api/passkeys.go`, `webauthn_config.go`):** Uses `github.com/go-webauthn/webauthn v0.18.2`, enforces `HasUserPresent()`, `HasUserVerified()`, `!CloneWarning`, single-use `auth_challenges` deletion, and strict HTTPS origin/RP ID allowlists in `BYOS_ENV=production`.
- **TOTP Replay (`services/api/two_factor.go:128-209`):** Atomic Redis `SetNX` + PostgreSQL replay tracking keyed by `(userID, sha256(secret)[:8], step)` fails closed on storage errors.
- **Private-Mailbox Boundaries:** Unchanged — password reset (`recovery_flow.go`) and `changePasswordHandler` (`recovery.go`) never grant org owners access to private mailbox keys or contents.
- **Files Changed:** `services/api/recovery.go`, `services/api/auth.go`, `services/api/recovery_flow.go`, `services/api/security_c692ab_test.go`.
- **Verification Output (`task-32013`):**
  - `go vet ./...` passed (exit `0`).
  - Non-DB unit tests (`TestPasskeyLoginUnauthenticatedFailures`, `TestPasskeyEndpointsRequireAuth`, `TestPasskeyCloneWarningDetection`, `TestRecoveryChallengeMessageCanonical`) passed.
  - DB-backed tests could not run because `byos-postgres` is `Exited (0) 13 hours ago` (`127.0.0.1:5432` connection refused) and containers were not started per C6.9.2AB safety boundaries.
  - Active `byos` database and mail ports (`25, 2525, 1025, 8025`) remain untouched/closed; `BYOS_BACKUP_REMOTE_ENABLED=false` unchanged.
