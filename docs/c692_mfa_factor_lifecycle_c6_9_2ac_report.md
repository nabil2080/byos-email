# BYOS C6.9.2AC: MFA Factor Lifecycle Protection & Recovery Verification Report

**Current Status / Verdict:** **PASS** (All API & Webmail `SecurityTab` fixes, `go vet ./...`, `TestC692AB_*`/`TestC692AC_*` (`-count=3`), full `services/api` `go test ./...`, and Webmail tests/build pass against the verified disposable databases with active `byos` untouched.)

---

## 1. Executive Summary

1. **Passkey Deletion (`DELETE /v1/auth/passkeys/{id}`, `services/api/passkeys.go:938-1068`):** Secured behind a `pgx.Tx` (`SELECT ... FROM users ... FOR UPDATE`) requiring fresh `password` + `mfa_code` (either a single-use `step_up_mfa` token or active TOTP code). Eliminates stolen-session passkey removal and concurrent final-factor race conditions.
2. **TOTP Replacement (`POST /v1/auth/2fa/totp/verify`, `services/api/two_factor.go:376-455`):** Distinguished initial enrollment (`totp_secret IS NULL`, preserves existing first-time setup) from replacement (`totp_secret != ''`, requires `current_password` + `old_mfa_code` via old TOTP or `step_up_mfa` inside `pgx.Tx` with `FOR UPDATE` before verifying the new secret). Failed replacements roll back and preserve the active TOTP secret.
3. **Webmail `SecurityTab.tsx` & `api.ts`:** Coordinated `deletePasskey` (reauthentication modal requiring password + TOTP/step-up token; never optimistically removes passkey or local vault on failure) and `verifyTOTP` (displays current password + current authenticator/step-up inputs when `twoFactor()?.has_totp` is true).
4. **Tests & Build:** `services/api` `go vet ./...` passed (exit `0`); `apps/webmail` `npm.cmd test` and `npm.cmd run build` (`vite build`, `built in 18.96s`) passed.

---

## 2. Files Changed

| File | Reason |
|---|---|
| `services/api/passkeys.go` | Added `pgx.Tx` `FOR UPDATE` reauthentication (`password` + `mfa_code` via `step_up_mfa` or active TOTP) to `passkeyItemHandler`. |
| `services/api/two_factor.go` | Distinguished initial TOTP enrollment from replacement in `totpVerifyHandler`; enforced `current_password` + `old_mfa_code` inside `pgx.Tx` `FOR UPDATE` when replacing an active TOTP secret. |
| `services/api/security_c692ac_test.go` | Added `TestC692AC_PasskeyDeletionSecurity` and `TestC692AC_TOTPReplacementSecurity`. |
| `services/api/recovery_flow_test.go` | Updated `TestMFAConsistencyAndPasskeyPolicy` to supply password + `step_up_mfa` token for passkey deletion. |
| `apps/webmail/src/api.ts` | Extended `verifyTOTP` and `deletePasskey` to transmit reauthentication credentials. |
| `apps/webmail/src/routes/settings/SecurityTab.tsx` | Added passkey removal reauthentication modal and TOTP replacement reauthentication fields; preserved existing factor state on failure. |

---

## 3. PostgreSQL Approval Gate & Database-Backed Verification

- **Approved Startup:** `docker compose -f infra/docker-compose.yml start postgres` (`byos-postgres` `Up (healthy)` with volumes `byos-email_postgres-data` and `byos-email_postgres-archive` preserved).
- **Targeted C6.9.2AB & C6.9.2AC Verification (`-count=3` against `byos_disposable_c692z`):**
  ```text
  ok  	byos.email/services/api	6.528s
  ```
- **Updated Regression Test (`TestMFAConsistencyAndPasskeyPolicy`) + `go vet ./...` + Full `services/api` Suite (against `byos_disposable_c692z` and `byos_unmigrated_c692aa`):**
  ```text
  === RUN   TestMFAConsistencyAndPasskeyPolicy
      recovery_flow_test.go:654: [test-db] Using test database 'byos_disposable_c692z' on host '127.0.0.1'
  --- PASS: TestMFAConsistencyAndPasskeyPolicy (0.32s)
  PASS
  ok  	byos.email/services/api	0.459s
  ok  	byos.email/services/api	90.234s
  ```
- **Active `byos` Database Integrity Check:**
  ```text
   current_database | users_cnt | mb_cnt 
  ------------------+-----------+--------
   byos             |         2 |      2
  (1 row)
  ```
