# BYOS C6.9.6: Residual Critical & High Security Findings Audit

**Audit Date:** `2026-12-04`  
**Mode:** Strictly Read-Only Security Audit (zero source edits, migrations, role changes, or container deployments).  
**Previous Milestones:** C6.9.3 (FAIL) → C6.9.4 (PASS) → C6.9.5 (PASS).

---

## 1. Executive Verdict

- **Overall Security Posture:** **CONDITIONALLY HARDENED FOR LOCAL DEV / NOT PRODUCTION-READY**
- **Summary of Counts (Original C6.9.3 = 4 Critical, 11 High):**
  - **Original Critical (4):** `2` **FIXED** (`C693-CRIT-01`, `C693-CRIT-02`), `2` **OPEN** (`C693-CRIT-03`, `C693-CRIT-04`).
  - **Original High (11):** `4` **FIXED** (`C693-HIGH-02`, `03`, `05`, `09`), `2` **PARTIALLY FIXED** (`C693-HIGH-04`, `C693-HIGH-11`), `5` **OPEN** (`C693-HIGH-01`, `06`, `07`, `08`, `10`).
  - **Newly Discovered Critical/High:** `0` new findings; `0` regressions.
- **Deployment Readiness Assessment:**
  - **Internal Development:** **PASS** (with `byos-api` on `127.0.0.1:18080` using `role_api_runtime` via `DATABASE_URL_FILE`, SMTP ports closed, `byos` data preserved).
  - **Limited Staging:** **BLOCKED** by `C693-CRIT-03` (`storage-worker` isolation + TLS), `C693-HIGH-01` (`native-crypto-worker` unauthenticated `/v1/encrypt`), `C693-HIGH-04` (`onboarding.go`), `C693-HIGH-06`, `C693-HIGH-07`, and `C693-HIGH-11` (worker DB roles & Redis auth).
  - **External Customer Data / Real Customer Email / Production Deployment:** **BLOCKED** by all unresolved Critical (`C693-CRIT-03`, `C693-CRIT-04`) and High (`C693-HIGH-01`, `04`, `06`, `07`, `08`, `10`, `11`) findings.

---

## 2. Verified Environment Baseline (Read-Only)
- **Git Branch:** `main` (with C6.9.2AB–C6.9.5 working-tree remediations intact).
- **Running Containers:** `byos-api` (`Up`, `127.0.0.1:18080->8080/tcp`, `DATABASE_URL_FILE=/run/secrets/api_database_url` mounted `RW: false`), `byos-postgres` (`Up (healthy)`, `127.0.0.1:5432`), `byos-redis` (`Up (healthy)`, `127.0.0.1:6379`).
- **Stopped Containers (Intentional / Host Restart):** `byos-admin-api` (`Exited (255)`), `byos-minio` (`Exited (255)`), `byos-postfix` (`Exited (143)`), `byos-inbound-bridge` (`Exited (0)`), `byos-mailpit` (`Exited (0)`), `byos-rspamd`, workers, frontends.
- **Host SMTP Ports:** `25`, `587`, `1025`, `2525`, `8025` all closed.
- **Active `byos` DB:** Migration `076` applied (`users_cnt = 2`, `mb_cnt = 2`), `role_api_runtime` (`rolsuper=f, rolcanlogin=t`), `role_support_agent` denied `credentials_enc` (`f`) and `config` (`f`) on `storage_connections`.
- **Health Endpoint (`GET http://127.0.0.1:18080/health`):** `200 OK` `{"status":"degraded","services":{"minio":"down","postfix":"down","postgres":"up","redis":"up","rspamd":"down"}}` — confirms API DB/Redis connectivity only, NOT full service readiness.

---

## 3. Re-Verification of C6.9.4 & C6.9.5 Remediations

### `C693-CRIT-01` — Recovery Contact Verification: **FIXED**
- **Verified in `services/api/two_factor.go:549-1010`:** Both `recoveryMethodsHandler` (`POST`) and `recoveryContactConfirmHandler` (`POST`) execute inside `pgx.Tx FOR UPDATE`, requiring `current_password` (`verifyPassword`), active MFA (`verifyAndConsumeTOTP` or single-use `DELETE ... RETURNING` on `step_up_mfa`), and mandatory `VerifyChallengeOTP` bound to `chUserID == userID` and `verifiedDest == targetDest`. Failed changes roll back cleanly and emit `update_recovery_methods_failed` audit logs.
- **Note:** Legacy `destination IN ('passkey', 'totp')` acceptance in `two_factor.go:684, 954` remains tracked under `C693-HIGH-06`.

### `C693-CRIT-02` — Admin API RBAC & Actor Attribution: **FIXED**
- **Verified in `services/admin-api/`:** `RequireAdminCapability` (`read`, `support_ticket_write`, `platform_admin_write`) wraps all 31 `/admin/v1/*` routes; `checkQueuePermission` fails closed; `ResolveActorUUID` (`uuid.NewSHA1`) + `EnrichAuditMetadata` derive actor attribution deterministically from `AgentIdentity` with zero `"Sarah Chen"` or `uuid.New()` human actor IDs. `TestC694_AdminAPIRBACMatrix` & `TestC694_TruthfulActorAttribution` pass (`1.338s` / `4.669s`).
- **Limitation:** `byos-admin-api` is currently `Exited (255)`, so live `8087` re-probing awaits container startup.

### C6.9.5 Private-Mailbox BOLA/BFLA & DB Grants (`C693-HIGH-02`, `03`, `04`, `05`, `09`, `11`)
- **`C693-HIGH-02` (`import.go`):** **FIXED** (`verifyUserMailboxSession` enforced across `importBeginHandler`, `importJobCreateHandler`, `importJobCompleteHandler`; `TestC695_ImportPrivateMailboxAuthorization` passes).
- **`C693-HIGH-03` (`tracking.go`):** **FIXED** (`isOrgAdmin` bypass removed; `verifyUserMailboxSession` + `ON CONFLICT ... WHERE mailbox_id = EXCLUDED.mailbox_id` -> `409`; `TestC695_TrackingPrivateMailboxAuthorization` passes).
- **`C693-HIGH-05` (`caldav.go`):** **FIXED** (`mailboxID == user.MailboxID` + `X-BYOS-Active-Mailbox`, `cal.ID` scoping, `PROPPATCH` owner-only, `MKCALENDAR`/`PUT` `ON CONFLICT (id)` guards -> `409`; `TestC695_CalDavPrivateMailboxAuthorization` & `TestCalDavSharedCalendarPermissions` pass).
- **`C693-HIGH-09` (`030_support_crm.sql` / `076`):** **FIXED** (`sa_cred=f, sa_cfg=f` verified on active `byos`).
- **`C693-HIGH-04` (`storage.go` & `onboarding.go`):** **PARTIALLY FIXED** (`storage.go` fixed; `onboarding.go:425, 573` still lacks `role IN ('admin','owner')`).
- **`C693-HIGH-11` (`role_api_runtime` & Redis):** **PARTIALLY FIXED** (`byos-api` uses `role_api_runtime` via `DATABASE_URL_FILE`; `mail-router`, `storage-worker`, and unauthenticated Redis remain **OPEN**).

---

## 4. Residual Open Critical & High Findings (Direct Code Evidence)

1. **`C693-CRIT-03` (OPEN) — `services/storage-worker/main.go`:**
   - `NewS3Storage` (`line 266`) hardcodes `Secure: false` (disabling TLS for S3 connections).
   - `storeHandler` (`lines 939-951`) skips `expectedPrefix` when `mailboxID == ""` (for non-octet-stream requests).
   - `retrieveHandler` (`line 1008`) honors caller-supplied `retrieveReq.Bucket` override and does not enforce `mailboxes/<mailbox_id>/` prefix.
2. **`C693-CRIT-04` (OPEN) — `tools/byos-backup/basebackup.go`:**
   - `ExecuteLiveBaseBackup` (`lines 255-307`) packages only `[]byte(labelfile)` without archiving PGDATA (`pg_basebackup`), producing an unrestorable base backup.
   - `CreateBaseBackupPackage` (`lines 74-128`) marshals `manifest.json` before populating `PlaintextSHA256` and `CiphertextSHA256`.
   - `AWSKMSKeyProvider.ListKeyVersions` / PITR key resolution passes `Key: nil` without resolving historical rotated keys via `GetKeyVersion`.
3. **`C693-HIGH-01` (OPEN) — `packages/crypto-core/src/bin/native-crypto-worker.rs`:**
   - `/v1/encrypt` (`lines 135-153`) and `/v1/encrypt-outbound` (`lines 156-174`) have **no** `x-internal-key` authentication.
   - Startup (`lines 85-105`) defaults `INTERNAL_KEY` to `""` and `OUTBOUND_SK` to `[0u8; 32]` when secret files are missing.
4. **`C693-HIGH-06` (OPEN) — `services/api/passkeys.go`, `two_factor.go`, `recovery.go`:**
   - `passkeys.go:863` defaults `purpose := "passkey"` when omitted, allowing generic step-up replay across operations.
   - `recovery.go:88-152` (`recoveryEnrollHandler`) allows overwriting `recovery_auth_pk` with only a session cookie.
   - `two_factor.go:482-535` (`totpDisableHandler`) lacks MFA step-up enforcement.
5. **`C693-HIGH-07` (OPEN) — `services/api/recovery_flow.go`, `otp_delivery.go`:**
   - `/v1/auth/recovery/options` & `/request` lack rate limits, leak role/factor presence, and return `wrapped_sk_user` before recovery proof.
6. **`C693-HIGH-08` (OPEN) — `apps/webmail/src/session_isolation.ts:131-174`:**
   - `setAccountKeys` still serializes plaintext `mailboxSkHex`, `signingSeedHex`, `xwingSeedHex`, and `searchKeyHex` to `sessionStorage["byos_session_vault"]`.
7. **`C693-HIGH-10` (OPEN) — `services/mail-router/main.go`:**
   - Masked-alias table mismatch (`masked_email_aliases` vs `masked_aliases`), missing `mailbox_xwing_pk` lookup, and unauthenticated wildcard support routing.

---

## 5. Unverified Areas Due to Stopped Dependencies
- Live `storage-worker` + `byos-minio` object isolation and S3 TLS behavior (`byos-minio` `Exited (255)`).
- Live `byos-admin-api` (`8087`) HTTP smoke checks (`byos-admin-api` `Exited (255)`).
- Live `mail-router` / `postfix` / `inbound-bridge` / `rspamd` mail pipeline checks (intentionally stopped).
- Authenticated Alice/Bob live HTTP login against active `byos` (plaintext passwords for `alice@byos.local` / `bob@byos.local` not available; read-only boundary forbids modifying credentials).
