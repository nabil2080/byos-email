# BYOS C6.9.2AD: Live MFA Lifecycle & Account Recovery Verification Report

**Verdict:** **CONDITIONAL PASS** (All isolated API, concurrency, and Webmail browser MFA lifecycle verifications pass against `byos_disposable_c692z` and `byos_unmigrated_c692aa` with active `byos` untouched; runtime deployment of C6.9.2AC changes to `byos-api` and `byos-webmail` awaits explicit operator approval.)

---

## 1. Executive Summary

Isolated end-to-end verification of the C6.9.2AC/C6.9.2AB authenticator lifecycle was completed using synthetic accounts on `byos_disposable_c692z`, an isolated loopback Go API (`127.0.0.1:18080`), an isolated loopback Webmail Vite server (`localhost:13001`), and Puppeteer Chrome with a CDP virtual WebAuthn authenticator (`ctap2`). Both backend authorization/replay protections and Webmail `SecurityTab` UI state transitions passed without touching active `byos` data or real user accounts.

---

## 2. Test Environment & Synthetic Accounts

- **Disposable Databases:** `byos_disposable_c692z` (migrated) and `byos_unmigrated_c692aa` (unmigrated baseline for `TestRegistrationCompatibilityPreAndPostMigration`).
- **Active DB Isolation Check:**
  ```text
   current_database | users_cnt | mb_cnt 
  ------------------+-----------+--------
   byos             |         2 |      2
  (1 row)
  ```
- **Synthetic Accounts:** Per-test UUID-scoped `c692ad-<uuid>@byos.local` accounts created inside `byos_disposable_c692z` and cleaned up on test completion. No Alice/Bob records or credentials were modified or printed.

---

## 3. Initial TOTP Enrollment Results (Task B)

- **API (`TestC692AD_InitialTOTPEnrollmentLifecycle`):** Verified `POST /v1/auth/2fa/totp/setup` returns an `otpauth://totp/` URI without activating `totp_secret` in PostgreSQL; invalid code (`000000`) and unauthenticated verification return `401` leaving `totp_secret IS NULL`; valid code returns `200` and activates `two_factor_enabled = true`; replaying the same TOTP code in `verifyAndConsumeTOTP` is rejected (`consumed=false`).
- **Browser (`tests/browser/test_c692ad_mfa_lifecycle.mjs`):** Confirmed `SecurityTab` opens enrollment modal, shows error on `000000` without closing or activating 2FA, and activates `two_factor_enabled = true` on valid 6-digit code. Pending setup secret stays in component memory (`totpSetupData` signal), never in `localStorage`/`sessionStorage`.

---

## 4. TOTP Replacement Results (Task C)

- **API (`TestC692AD_TOTPReplacementConcurrencyAndAudit`, `TestC692AC_TOTPReplacementSecurity`):** Verified missing `current_password`/`old_mfa_code` returns `403`, wrong password returns `401`, expired `step_up_mfa` returns `401`, invalid new code after valid `step_up_mfa` returns `401` while consuming the token and preserving `sec1`. Under concurrent replacement with the same `step_up_mfa` token, `1` request succeeded (`200`) and `1` failed (`401`).
- **UI Note:** In `SecurityTab.tsx:1191-1214`, when `has_totp` is `true`, the UI renders **Disable 2FA** rather than an in-place **Replace Authenticator** button; users replace TOTP via Disable -> Set Up Authenticator, while direct API calls to `/v1/auth/2fa/totp/verify` enforce full reauthentication.

---

## 5. Passkey Registration & Deletion Results (Task D)

- **Browser (`tests/browser/test_c692ad_mfa_lifecycle.mjs`):** Registered a FIDO2 credential via CDP `WebAuthn.addVirtualAuthenticator` (`localhost:13001`, `WEBAUTHN_RP_ID=localhost`). Confirmed `user_passkeys` count increased to `1`, same-step TOTP replay during deletion was rejected (`401 invalid or expired step-up verification`), and fresh TOTP step (+30s skew) + password deleted the passkey (`count=0`).
- **API (`TestC692AC_PasskeyDeletionSecurity`):** Confirmed missing proof (`403`), invalid/expired/replayed `step_up_mfa` (`401`), cross-user passkey ID (`404` while still consuming single-use `step_up_mfa`), and concurrent final-passkey deletion (`1` x `204`, `1` x `401`).

---

## 6. Final-Factor Removal Policy & Findings (Task E)

1. **Current Behavior:**
   - **TOTP-only:** `POST /v1/auth/2fa/totp/disable` (`two_factor.go:474-538`) permits disabling the final TOTP factor with account `password`, setting `two_factor_enabled = false`.
   - **Passkey-only:** `DELETE /v1/auth/passkeys/{id}` (`passkeys.go:938-1071`) permits removing the final passkey with `password` + `step_up_mfa` token, setting `two_factor_enabled = false`.
2. **UI Gap Identified (No Unapproved Policy Change Made):**
   - `Confirm Passkey Removal` modal (`SecurityTab.tsx:1901-1950`) provides a text field (`6-digit TOTP code or passkey step-up token`) but lacks an inline **"Verify with Passkey"** button (unlike Change Password at `SecurityTab.tsx:643`), so passkey-only users cannot trigger WebAuthn step-up directly from that modal in the UI.
   - `totpDisableHandler` requires password only (no TOTP code), whereas `passkeyItemHandler` requires password + MFA/step-up proof.

---

## 7. Passkey-Only Account Results (Task F)

- Verified via `TestC692AD_FactorMixesAndSessionInvalidation` and `TestC692AC_PasskeyDeletionSecurity`: passkey-only accounts require `step_up_mfa` on `POST /v1/auth/password/change` (`403` without `mfa_code`, `204` with valid `step_up_mfa`) and on final passkey deletion (`204`, `two_factor_enabled` becomes `false`).

---

## 8. TOTP-Only Account Results (Task F)

- Verified via `TestC692AD_InitialTOTPEnrollmentLifecycle`, `TestC692AC_TOTPReplacementSecurity`, and `test_c692ad_mfa_lifecycle.mjs`: TOTP-only accounts enforce TOTP replay protection, require reauthentication on replacement, and cleanly disable TOTP via `Disable 2FA` (`two_factor_enabled=f`).

---

## 9. Combined-Factor Account Results (Task F)

- Verified via `TestC692AD_FactorMixesAndSessionInvalidation`: disabling TOTP while a passkey remains preserves `two_factor_enabled = true`; deleting one passkey while another or TOTP remains preserves `two_factor_enabled = true`; TOTP replacement does not corrupt `user_passkeys`.

---

## 10. Password-Change Results (Task G)

- Verified `POST /v1/auth/password/change` (`recovery.go:393-596`): rejects missing `mfa_code` (`403`) on passkey-only/TOTP accounts, rejects `webauthn_step_up` / `recovery_reset_totp` bypass tokens (`TestC692AB_StepUpChallengeBypassRejected`), accepts valid `step_up_mfa` (`204`), and purges step-up challenges.

---

## 11. Recovery Results (Task G)

- Verified via `TestC692AB_PasskeyRecoveryRejectsRawCredentialID` and `TestC692AB_ConcurrentRecoveryResetAtomic`: raw credential IDs are rejected without WebAuthn assertion verification, recovery tokens are single-use and atomic under concurrency (`1` success, `1` failure), and mailbox private keys are never exposed.

---

## 12. Session Invalidation Results (Task H)

- **Password Change (`TestC692AD_FactorMixesAndSessionInvalidation`):** Revokes all other sessions for the user (`revoked_at IS NOT NULL`), preserves the current session (`revoked_at IS NULL`), and leaves unrelated users' sessions untouched.
- **Logout (`TestC692AB_LogoutInvalidatesStepUpChallenges`):** Purges `step_up_mfa` and `webauthn_step_up` challenges on logout.
- **Recovery Reset (`recovery_flow.go:518, 2080`):** Revokes all user sessions.
- **Factor Add/Replace/Delete:** Consumes the single-use `step_up_mfa` / TOTP code without revoking the active browser session.

---

## 13. Notification & Audit-Log Results (Task I)

- **Verified:** `change_password` writes to `audit_log` (`TestC692AD_FactorMixesAndSessionInvalidation`) and `audit_log.details` contains zero secrets, passwords, TOTP codes, or tokens.
- **Audit Gap Identified:** `rbac.go:141` (`auditLog`) returns early when `orgID == ""`. Because `passkeys.go:339, 1069` (`register_passkey`, `delete_passkey`) and `two_factor.go:463, 531` (`enable_totp_2fa`, `replace_totp_2fa`, `disable_totp_2fa`) pass `orgID = ""`, those events are currently skipped by `auditLog`.

---

## 14. Browser Screenshots & Console Findings (Task J)

Screenshots saved in `tests/browser/artifacts/`:
- `tests/browser/artifacts/c692ad_totp_enroll_modal.png`
- `tests/browser/artifacts/c692ad_totp_failed_verify.png`
- `tests/browser/artifacts/c692ad_totp_enabled.png`
- `tests/browser/artifacts/c692ad_passkey_registered.png`
- `tests/browser/artifacts/c692ad_passkey_delete_reauth.png`
- `tests/browser/artifacts/c692ad_final_factor_removed.png`

Browser verification output (`node tests/browser/test_c692ad_mfa_lifecycle.mjs`, exit `0`):
```text
  PASS: Verified disposable DB identity: byos_disposable_c692z
  PASS: Isolated API binary exists: F:\Codex\byos-email\scratch\byos-api-c692ad.exe
  PASS: Clicked initial TOTP setup button in SecurityTab
  PASS: TOTP enrollment modal displays secret
  PASS: Failed TOTP verification displays error and keeps modal open
  PASS: TOTP enabled in disposable DB after UI verification
  PASS: Clicked Add Passkey button
  PASS: Passkey registered in disposable DB (count=1)
  PASS: Clicked Remove Passkey button
  PASS: Passkey deletion opens reauthentication modal
  PASS: Passkey removed after valid reauth (count=0)
  PASS: Clicked Disable 2FA button for final factor
  PASS: Final factor removed; two_factor_enabled=f
  PASS: No TOTP secrets or passwords in browser storage
  PASS: No unexpected browser console errors (count=0)
=== C6.9.2AD Browser Verification PASSED ===
```

---

## 15. Database-Backed Regression Results (Task K)

Command: `go test -v -count=3 -run "TestC692AB_|TestC692AC_|TestC692AD_" ./...`
```text
ok  	byos.email/services/api	20.415s
```

---

## 16. Full API Suite, Go Vet & Webmail Results (Task K)

- `go vet ./...` (`services/api`): exit `0`
- `go test ./...` (`services/api` against `byos_disposable_c692z` + `byos_unmigrated_c692aa`):
  ```text
  ok  	byos.email/services/api	170.006s
  ```
- `apps/webmail` `npm.cmd test`: exit `0`
- `apps/webmail` `npm.cmd run build`:
  ```text
  ✓ built in 16.61s
  ```

---

## 17. Files Changed

| File | Reason |
|---|---|
| `services/api/security_c692ad_test.go` | Added `TestC692AD_InitialTOTPEnrollmentLifecycle`, `TestC692AD_TOTPReplacementConcurrencyAndAudit`, and `TestC692AD_FactorMixesAndSessionInvalidation`. |
| `tests/browser/test_c692ad_mfa_lifecycle.mjs` | Added isolated Puppeteer + virtual WebAuthn SecurityTab lifecycle verification script targeting `byos_disposable_c692z`. |
| `tests/browser/artifacts/c692ad_*.png` | Saved 6 browser verification screenshots in `tests/browser/artifacts/`. |
| `docs/c692_live_mfa_lifecycle_verification_c6_9_2ad_report.md` | Created C6.9.2AD verification report and deployment plan. |
| `docs/c692_account_owner_provisioning_handoff.md` | Recorded C6.9.2AD verification results and pending deployment approval gate. |

---

## 18. Runtime Deployment Plan & Approval Status (Task L)

- **Approval Status:** **AWAITING EXPLICIT USER APPROVAL** (not deployed).
- **Current Running Images (pre-C6.9.2AC):**
  ```text
  /byos-api image=byos-email-api id=sha256:c980fc80bc3d0961a5572168d08a9b1fac0ebedbfb316b6cd52b919f12439df4 created=2026-11-26T15:51:17.577462949Z
  /byos-webmail image=byos-email-webmail id=sha256:f3689e923c5d22e7317ac8d4d1d24210a9c63278186c0283cb3fdf04aadae015 created=2026-11-26T15:51:20.536581223Z
  ```
- **Target Compose Services & Containers:** `api` (`byos-api`, `services/api/Dockerfile`, `127.0.0.1:8080:8080`) and `webmail` (`byos-webmail`, `apps/webmail/Dockerfile`, `127.0.0.1:3001:3001`) from `infra/docker-compose.yml`.
- **Proposed Build & Recreate Command:**
  ```powershell
  docker compose -f infra/docker-compose.yml up -d --build --no-deps api webmail
  ```
- **Restart Scope & Isolation:** Only `byos-api` and `byos-webmail` will rebuild and restart. `byos-postgres`, `byos-redis`, `byos-minio`, `byos-admin-api`, `byos-support-crm`, `byos-control-plane`, `byos-crypto-worker`, `byos-storage-worker`, and all mail containers remain untouched; all persistent volumes (`postgres-data`, `postgres-archive`, `redis-data`, `minio-data`) are preserved.
- **Health Checks & Rollback:** Verify `http://127.0.0.1:8080/health` (`200`) and `http://localhost:3001/` (`200`). Previous image IDs (`sha256:c980fc80...` and `sha256:f3689e92...`) remain available locally for immediate rollback (`docker tag` + `up -d --no-deps --no-build`) if needed.

---

## 19. Outstanding Blockers & Limitations

1. **Runtime Deployment Gate:** C6.9.2AC changes are verified in isolated loopback testing and unit/integration suites but are not yet deployed to `byos-api` / `byos-webmail`.
2. **Passkey-Only UI Step-Up Gap:** `Confirm Passkey Removal` modal lacks an inline WebAuthn assertion button (`SecurityTab.tsx:1901-1950`), requiring a manual step-up token if no TOTP is configured.
3. **Audit-Log `orgID` Gap:** `passkeys.go` and `two_factor.go` pass `orgID=""` to `auditLog`, which silently returns early (`rbac.go:141`).
