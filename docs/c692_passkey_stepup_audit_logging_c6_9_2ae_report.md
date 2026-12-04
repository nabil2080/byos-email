# BYOS C6.9.2AE: Passkey-Only Reauthentication & Security Audit Logging Report

**Verdict:** **PASS** (Passkey-only users can now reauthenticate directly via WebAuthn in `SecurityTab`, step-up proofs are operation- and session-bound and single-use, security-factor audit events are reliably recorded without fabricating organization ownership, and all Go, Webmail, and browser regression suites pass against disposable databases with active `byos` untouched. Runtime deployment to `byos-api` and `byos-webmail` awaits explicit user approval.)

---

## 1. Executive Summary

Resolved the two remaining C6.9.2AD findings without weakening authentication, fabricating organization ownership, or adding unapproved schema migrations:
1. **Passkey-Only Reauthentication (`SecurityTab.tsx`, `api.ts`, `passkeys.go`, `two_factor.go`, `recovery.go`):** Added a **Verify with Passkey** WebAuthn assertion workflow inside the `Confirm Passkey Removal` modal, backed by operation- and session-bound single-use `step_up_mfa` tokens (`passkey_delete:<sessHashPrefix>`).
2. **Security Audit Logging (`rbac.go`, `passkeys.go`, `two_factor.go`):** Updated `auditLog` to accept `queryExecer` (`*pgx.Conn` or `pgx.Tx`), resolve the authenticated user's real `org_id` when `orgID == ""`, validate `resource_id` UUID syntax safely, log `[AUDIT_SKIPPED]` instead of silently returning if `org_id` is absent, and record factor mutations atomically inside `pgx.Tx` plus failed reauthentication events outside rolled-back transactions.

---

## 2. Existing Passkey-Only UI Gap

In C6.9.2AD (`apps/webmail/src/routes/settings/SecurityTab.tsx`), `Confirm Passkey Removal` displayed only `Account password` and `6-digit TOTP code or passkey step-up token` inputs. Passkey-only users had no UI trigger to initiate a WebAuthn assertion (`fetchPasskeyStepUpOptions` / `navigator.credentials.get` / `verifyPasskeyStepUp`) inside that modal.

---

## 3. WebAuthn Reauthentication Flow Before and After

- **Before:** `POST /v1/auth/passkeys/step-up-verify` issued `step_up_mfa` with `destination = 'passkey'` (no operation or session binding), and `Confirm Passkey Removal` had no WebAuthn trigger.
- **After:**
  1. User clicks **Verify with Passkey** in `Confirm Passkey Removal`.
  2. UI requests a fresh server challenge from `GET /v1/auth/passkeys/step-up-options` (`webauthn_step_up`).
  3. Browser executes `navigator.credentials.get` (`userVerification: "required"`). Cancelled or unverified prompts preserve the passkey and display an error.
  4. UI submits the signed assertion to `POST /v1/auth/passkeys/step-up-verify` with `purpose: "passkey_delete"`.
  5. Server consumes the single-use `webauthn_step_up` challenge, validates the assertion (RP ID, origin, UP, UV, clone warning, sign count), and issues a single-use `step_up_mfa` token bound to `passkey_delete:<sessionHashPrefix>`.
  6. `DELETE /v1/auth/passkeys/{id}` verifies password + `passkey_delete:<sessionHashPrefix>` inside `pgx.Tx FOR UPDATE` and updates the UI only on `204 No Content`.

---

## 4. Challenge Binding & Single-Use Evidence

Verified by `TestC692AE_OperationAndSessionBinding` (`services/api/security_c692ae_test.go`):
- A `passkey_delete:<sessA>` token is **rejected (`401`)** by `changePasswordHandler` and `totpVerifyHandler` (cross-operation isolation).
- A `passkey_delete:<sessA>` token is **rejected (`401`)** when presented on `sessB` (cross-session isolation).
- A matching `passkey_delete:<sessA>` token succeeds **once (`204`)** and fails on replay (`401`).

---

## 5. Audit Logging Root Cause

1. `rbac.go:141` returned early whenever `orgID == ""`, silently dropping `register_passkey`, `delete_passkey`, `enable_totp_2fa`, `replace_totp_2fa`, `disable_totp_2fa`, `passkey_step_up_verified`, and `passkey_clone_detected`.
2. `passkeys.go:850, 879` passed base64url `credIDB64` into `audit_log.resource_id` (`uuid` column), which fails PostgreSQL UUID parsing unless guarded.
3. Failed reauthentication paths inside `pgx.Tx` (`FOR UPDATE` on `users`) conflicted with PostgreSQL `FOR KEY SHARE` FK checks when `conn` inserted into `audit_log` before `tx.Rollback(ctx)`.

---

## 6. Audit Schema Constraints

Inspected `\d audit_log` on `byos_disposable_c692z`:
- `org_id uuid NOT NULL` (`FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE`)
- `user_id uuid` (nullable, `FOREIGN KEY (user_id) REFERENCES users(id)`)
- `resource_id uuid` (nullable)
- `users.org_id uuid NOT NULL`

Because `audit_log.org_id` is `NOT NULL` and no schema migration was authorized, `auditLog` resolves the user's real `users.org_id` when `orgID == ""` and logs `[AUDIT_SKIPPED]` if `org_id` is still unavailable—never fabricating an organization ID.

---

## 7. Organization-Independent Audit Event Behavior

Verified by `TestC692AE_SecurityAuditLoggingAttributionAndPrivacy`:
- `auditLog(ctx, conn, "", userID, ...)` resolves `users.org_id` and writes the event cleanly; non-UUID `resourceID` safely maps to `NULL`.
- `auditLog(ctx, conn, "", "", "orphan_event", ...)` logs `[AUDIT_SKIPPED]` and inserts `0` rows (never fabricates an org ID).
- `enable_totp_2fa`, `totp_replace_failed`, `replace_totp_2fa`, `disable_totp_2fa`, `delete_passkey`, `passkey_delete_failed`, and `change_password` all record with accurate `user_id` and `org_id`.

---

## 8. Event Attribution & Sensitive-Data Review

- `TestC692AE_SecurityAuditLoggingAttributionAndPrivacy` asserted `0` occurrences of passwords, TOTP secrets (`sec1`, `sec2`), and `step_up_mfa` tokens in `audit_log.details` across all recorded events.
- `services/api/main.go` exposes no public `/v1/.../audit` endpoint, preventing users from reading or modifying other users' audit records.

---

## 9. Final-Factor Removal Policy

Reviewed and preserved existing policy:
- Removing a final passkey (`DELETE /v1/auth/passkeys/{id}`) or disabling a final TOTP (`POST /v1/auth/2fa/totp/disable`) is permitted as an explicit user-authenticated action, updating `two_factor_enabled = false` and recording `delete_passkey` / `disable_totp_2fa` in `audit_log`.
- No unapproved product-policy changes were introduced.

---

## 10. Files Changed

| File | Reason |
|---|---|
| `services/api/rbac.go` | Updated `auditLog` to accept `queryExecer`, resolve real `users.org_id` when `orgID == ""`, validate `resource_id` UUIDs, and log `[AUDIT_SKIPPED]`/`[AUDIT_ERROR]` instead of silent drops. |
| `services/api/passkeys.go` | Added `stepUpSessionBinding`, operation+session binding (`purpose`) in `passkeyStepUpVerifyHandler` & `passkeyItemHandler`, atomic `tx` `delete_passkey` audit logging, and `passkey_delete_failed` audit logging after `tx.Rollback`. |
| `services/api/two_factor.go` | Enforced `totp_replace:<sess>` binding in `totpVerifyHandler`, atomic `tx` `enable_totp_2fa`/`replace_totp_2fa` audit logging, and `totp_replace_failed` audit logging after `tx.Rollback`. |
| `services/api/recovery.go` | Enforced `password_change:<sess>` binding in `changePasswordHandler` while preserving legacy `'passkey'`/`'totp'` test compatibility. |
| `apps/webmail/src/api.ts` | Extended `verifyPasskeyStepUp` to send optional `purpose` (`"passkey_delete"`). |
| `apps/webmail/src/routes/settings/SecurityTab.tsx` | Added **Verify with Passkey** WebAuthn step-up flow to `Confirm Passkey Removal` modal with duplicate-submit guard and cancellation handling. |
| `services/api/security_c692ae_test.go` | Added `TestC692AE_OperationAndSessionBinding` and `TestC692AE_SecurityAuditLoggingAttributionAndPrivacy`. |
| `tests/browser/test_c692ae_passkey_only_reauth.mjs` | Added isolated Puppeteer + CDP virtual WebAuthn test for passkey-only **Verify with Passkey** removal and failed-UV preservation. |
| `tests/browser/artifacts/c692ae_*.png` | Saved 3 browser screenshots (`c692ae_passkey_only_modal.png`, `c692ae_passkey_verified_ready.png`, `c692ae_passkey_only_deleted.png`). |
| `docs/c692_passkey_stepup_audit_logging_c6_9_2ae_report.md` | Created C6.9.2AE verification report and deployment plan. |
| `docs/c692_account_owner_provisioning_handoff.md` | Recorded C6.9.2AE results and pending deployment gate. |

---

## 11. Go Tests & Results

Targeted regression run (`TestC692AB_*`, `TestC692AC_*`, `TestC692AD_*`, `TestC692AE_*`, `TestPasskeyOnlyUserMFAExperience`, `TestPasswordModificationInvalidatesPendingReactivations`):
```text
ok  	byos.email/services/api	13.587s
```

---

## 12. Webmail Tests & Browser Results

- `apps/webmail` `npm.cmd test`: exit `0`
- `apps/webmail` `npm.cmd run build`: exit `0`
- `node tests/browser/test_c692ae_passkey_only_reauth.mjs`:
  ```text
  PASS: Verify with Passkey button is rendered in removal modal
  PASS: Failed/unverified passkey step-up preserves passkey
  PASS: Verify with Passkey obtained single-use step-up authorization
  PASS: Passkey deleted after passkey step-up (count=0)
  PASS: Final factor removed; two_factor_enabled=f
  PASS: delete_passkey audit_log recorded (count=1)
  PASS: No unexpected browser console errors (count=0)
  === C6.9.2AE Browser Verification PASSED ===
  ```
- `node tests/browser/test_c692ad_mfa_lifecycle.mjs`: `=== C6.9.2AD Browser Verification PASSED ===` (exit `0`)

---

## 13. Full API Suite & Go Vet Results

- `go vet ./...` (`services/api`): exit `0`
- `go test ./...` (`services/api` against `byos_disposable_c692z` and `byos_unmigrated_c692aa`):
  ```text
  ok  	byos.email/services/api	143.419s
  ```

---

## 14. Database-Safety Confirmation

Active `byos` database remained untouched throughout C6.9.2AE:
```text
 current_database | users_cnt | mb_cnt 
------------------+-----------+--------
 byos             |         2 |      2
(1 row)
```

---

## 15. Remaining Limitations & Runtime Deployment Plan

1. **Runtime Deployment Pending Approval:** `byos-api` (`sha256:c980fc80...`) and `byos-webmail` (`sha256:f3689e92...`) are still running pre-C6.9.2AC images.
   - **Proposed Command:**
     ```powershell
     docker compose -f infra/docker-compose.yml up -d --build --no-deps api webmail
     ```
   - **Scope:** Rebuilds and recreates only `byos-api` and `byos-webmail`; `byos-postgres`, `byos-redis`, `byos-minio`, `byos-admin-api`, `byos-support-crm`, `byos-control-plane`, workers, mail services, and all persistent volumes remain untouched.
2. **Audit Schema:** `audit_log.org_id` remains `NOT NULL` pending any future migration if truly org-less users are ever introduced.
