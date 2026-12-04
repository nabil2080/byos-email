# BYOS C6.9.3: Security Findings Register

**Audit Date:** `2026-11-28`  
**Standards Referenced:** OWASP ASVS `v5.0.0`, OWASP Top 10 `2025`, OWASP API Security Top 10 `2023`.

---

## Summary Counts

| Severity | Count | Release Blockers |
|---|---:|---:|
| **Critical** | 4 | 4 |
| **High** | 11 | 10 |
| **Medium** | 8 | 3 |
| **Low / Informational** | 4 | 0 |

---

## Critical Findings

### C693-CRIT-01 — Unverified Overwrite of `recovery_email` and `recovery_phone`
- **Status (C6.9.4):** **Remediated in Source (Pending Disposable DB Verification)** — `two_factor.go` & `passkeys.go` (`docs/c692_auth_recovery_admin_rbac_hardening_c6_9_4_report.md`).
- **ID:** `C693-CRIT-01` (`Confirmed vulnerability`)
- **Severity:** Critical | **Confidence:** High | **Release blocker:** Yes
- **Category:** Authentication & Account Recovery (`ASVS v5.0.0-2.5.1`, `OWASP Top 10 A07:2025`)
- **Component:** `services/api/two_factor.go:598-636` (`recoveryMethodsHandler`)
- **Evidence:** On `POST /v1/auth/2fa/recovery-methods`, OTP verification (`req.VerificationCode != "" && req.ChallengeToken != ""`) is optional (`line 614`). Submitting only `recovery_email` or `recovery_phone` updates `users` directly without OTP, password, or MFA step-up; `line 618` also queries plaintext `verification_code` instead of HMAC.
- **Impact:** A stolen session cookie allows immediate silent takeover of an org owner's recovery contacts, followed by `/v1/auth/recovery/request` + `reset-password` full account takeover.
- **Scope:** All accounts with session cookies, especially org `owner` accounts eligible for email/phone recovery.
- **Root cause:** Optional verification branch and missing password + MFA step-up requirement in `recoveryMethodsHandler`.
- **Existing mitigation:** Requires an authenticated session cookie.
- **Recommendation:** Require verified password + single-use `step_up_mfa` proof AND mandatory `VerifyChallengeOTP` verification of the new destination before updating `recovery_email` / `recovery_phone`.
- **Verification needed:** Go integration test asserting `403`/`401` when password, step-up MFA, or destination OTP is missing/invalid.

### C693-CRIT-02 — Missing RBAC Role Enforcement Across `admin-api` Endpoints
- **Status (C6.9.4):** **Remediated in Source (`TestC694_AdminAPIRBACMatrix` & `TestC694_TruthfulActorAttribution` PASS; DB-backed `handlers` tests pending Postgres approval)** — `services/admin-api/` (`docs/c692_auth_recovery_admin_rbac_hardening_c6_9_4_report.md`).
- **ID:** `C693-CRIT-02` (`Confirmed vulnerability`)
- **Severity:** Critical | **Confidence:** High | **Release blocker:** Yes
- **Category:** Authorization / BFLA (`ASVS v5.0.0-4.1.3`, `OWASP API5:2023`)
- **Component:** `services/admin-api/main.go:373-460`, `services/admin-api/handlers/organizations.go:48-100, 815-937`, `handlers/tickets.go:95+`
- **Evidence:** `agentAuthMiddleware` populates `AgentIdentity.Role` (`platform_admin`, `support_agent`, `read_only_operator`, dev `ordinary_user`), but only `handlers/queue_operations.go:249-280` checks `AgentIdentity.Role`. All other `/admin/v1/*` routes perform zero role checks; `organizations.go:291, 895` and `main.go:435` also log hardcoded/random actor UUIDs instead of the authenticated agent.
- **Impact:** Any `read_only_operator` (or lower-privileged agent) can suspend orgs/customers, delete customer sessions, alter seat counts/plans, reset org state, and execute interventions with falsified audit attribution.
- **Scope:** All `admin-api` routes outside `queue_operations.go`.
- **Root cause:** Missing centralized RBAC middleware/per-handler role check and hardcoded audit actor IDs.
- **Existing mitigation:** `agentAuthMiddleware` authenticates agent tokens; `role_support_agent` DB grants restrict some DDL/secret tables.
- **Recommendation:** Enforce explicit per-route role allowlists (`platform_admin` vs `support_agent` vs `read_only_operator`) and record `AgentIdentity.AgentID` in `support_audit_logs`.
- **Verification needed:** `services/admin-api` handler tests verifying `403` for `read_only_operator` on all mutating endpoints and accurate `agent_id` audit rows.

### C693-CRIT-03 — `storage-worker` Missing `MailboxID` Prefix Isolation & Arbitrary `Bucket` Override
- **ID:** `C693-CRIT-03` (`Remediated in C6.9.7 source; pending Gate B deployment`)
- **Severity:** Critical | **Confidence:** High | **Release blocker:** Until Gate B deployment
- **Category:** Tenant Isolation / Storage (`ASVS v5.0.0-4.2.1`, `OWASP API1:2023`)
- **Component:** `services/storage-worker/main.go`; `services/mail-router/main.go`
- **Remediation (C6.9.7 Gate A):** Enforced `validateMailboxID`, `validateMailboxObjectKey`, and `validateMailboxListPrefix` across all mailbox-scoped handlers (`/api/store`, `/api/retrieve`, `/api/retrieve-stream`, `/api/delete`, `/api/list`, `/api/head`); rejected all caller `Bucket` overrides (`400 Bad Request`); replaced hardcoded `Secure: false` in `NewS3Storage` with `resolveS3EndpointAndTLS` (TLS required outside explicit `BYOS_ENV=development` local endpoints); updated `mail-router` `storageStoreRequest` to send `MailboxID`; fixed `services/storage-worker/main.go:494` unreachable code (`go vet` clean).
- **Verification:** `go test -v -count=1 ./...` and `go vet ./...` in `services/storage-worker` (`ok 5.433s`), `services/mail-router` (`ok 0.821s`), and `services/api` (`ok 169.552s`) passed (`C693-CRIT-03` prefix/bucket/TLS/mail-router remediation verified).
- **Separate Finding `C697-ARCH-01` (Storage-Boundary Capability Authorization):** **REMEDIATED IN C6.9.7.1–C6.9.7.3 SOURCE (Gate A COMPLETE; pending Gate B secret provisioning & single-instance deployment).** Asymmetric Ed25519 `X-Storage-Capability`, fail-closed startup validation (`ValidateStorageCapabilityStartup`), and `services/storage-worker/Dockerfile` (`COPY main.go storage_capability.go ./`) verified (`sw_explicit_build_exit=0`, `sw_test_exit=0`, `mr_test_exit=0`, `api_full_exit=0`). Process-local replay cache requires single-instance `storage-worker` for Gate B (`docs/c692_capability_replay_enforcement_assessment_c6_9_7_3.md`).

### C693-CRIT-04 — `ExecuteLiveBaseBackup` Does Not Copy PGDATA (Non-Functional Physical Base Backup)
- **ID:** `C693-CRIT-04` (`Confirmed vulnerability` / `Operational DR Gap`)
- **Severity:** Critical | **Confidence:** High | **Release blocker:** Yes (for production backup/DR)
- **Category:** Backup & Disaster Recovery (`ASVS v5.0.0-14.5`)
- **Component:** `tools/byos-backup/basebackup.go:74-129, 234-313`; `tools/byos-backup/kms_aws.go:251-265`; `tools/byos-backup/pitr.go:106-127`
- **Evidence:** `ExecuteLiveBaseBackup` (`255-307`) calls `pg_backup_start` and `pg_backup_stop` and packages only `[]byte(labelfile)` as `database.tar` without copying PGDATA. Additionally, `CreateBaseBackupPackage` (`74`) marshals `manifest.json` *before* populating `PlaintextSHA256` (`117`) and `CiphertextSHA256` (`126`), and `SelectBaseBackupForPITR` / `VerifyBaseBackupCompleteness` pass `Key: nil` from `AWSKMSKeyProvider.ListKeyVersions` into decryption without calling `GetKeyVersion`.
- **Impact:** Physical PITR restore from `byos-backup` base backups alone cannot reconstruct PostgreSQL data files, and rotated AWS KMS key versions fail decryption.
- **Scope:** All physical base backups and AWS KMS PITR restores.
- **Root cause:** Missing `pg_basebackup` / PGDATA archival in `ExecuteLiveBaseBackup`, premature JSON marshal, and missing `GetKeyVersion` lookup.
- **Existing mitigation:** WAL archiving (`ArchiveWALSegment`) encrypts individual WAL segments with `BYOSENC1` + segment/version AAD.
- **Recommendation:** Implement real `pg_basebackup` (tar/stream) inside `ExecuteLiveBaseBackup`, populate manifest hashes before marshaling, and resolve historical DEKs via `GetKeyVersion`.
- **Verification needed:** End-to-end isolated container PITR restore test from `ExecuteLiveBaseBackup` + rotated KMS key + WAL replay.

---

## High Findings

### C693-HIGH-01 — Unauthenticated `/v1/encrypt` & `/v1/encrypt-outbound` on `native-crypto-worker`
- **ID:** `C693-HIGH-01` (`Remediated in C6.9.7 source; Rust build/test pending Gate B`) | **Release blocker:** Until Gate B deployment
- **Component:** `packages/crypto-core/src/bin/native-crypto-worker.rs`, `packages/crypto-core/src/bin/crypto-worker.rs`, `services/api/storage.go`, `services/api/bridge.go`, `services/api/messages.go`, `services/mail-router/main.go`, `infra/docker-compose.yml`
- **Remediation (C6.9.7 Gate A):** Enforced `require_internal_key` Axum middleware (constant-time `subtle::ConstantTimeEq` on `x-internal-key`) across `/v1/encrypt`, `/v1/encrypt-outbound`, and `/v1/outbound/decrypt`; failed closed on startup when `CRYPTO_WORKER_INTERNAL_KEY_FILE`/`CRYPTO_WORKER_INTERNAL_KEY` or `OUTBOUND_DELIVERY_SK_FILE`/`OUTBOUND_DELIVERY_SK` is missing/empty/all-zero; updated `services/api` and `services/mail-router` to attach `X-Internal-Key` and mounted `crypto_worker_internal_key` in `infra/docker-compose.yml`.
- **Verification:** Go caller tests (`TestC697_CryptoWorkerInternalKeyLoading`, `TestC697_MailRouterSendsCryptoAndStorageInternalKeysAndMailboxID`), `docker compose config --quiet`, and Rust `cargo check --locked` + `cargo test --locked --bins` (`byos-crypto-worker`: 2/2, `byos-native-crypto-worker`: 2/2, `native-crypto-worker`: 2/2, `seed-test-mailboxes`: 1/1, `byos-crypto-client`: 0/0) passed; `cargo fmt --check` exited `1` due to pre-existing formatting drift. Live container deployment pending Gate B.

### C693-HIGH-02 — `import.go` Same-Org Any-Member BOLA
- **ID:** `C693-HIGH-02` (`Remediated in C6.9.5 source; pending Gate B deployment`) | **Release blocker:** Until Gate B
- **Component:** `services/api/import.go`
- **Remediation:** Enforced `verifyUserMailboxSession` in `importBeginHandler`, `importJobCreateHandler`, and `importJobCompleteHandler`; verified by `TestC695_ImportPrivateMailboxAuthorization`.

### C693-HIGH-03 — `tracking.go` Org Admin/Owner Bypass on Private Message Tracking
- **ID:** `C693-HIGH-03` (`Remediated in C6.9.5 source; pending Gate B deployment`) | **Release blocker:** Until Gate B
- **Component:** `services/api/tracking.go`
- **Remediation:** Removed `isOrgAdmin` bypass, enforced `verifyUserMailboxSession`, and guarded `ON CONFLICT (tracking_token)` against cross-mailbox overwrite (`409`); verified by `TestC695_TrackingPrivateMailboxAuthorization`.

### C693-HIGH-04 — `storage.go` & `onboarding.go` Missing Admin/Owner Role Check
- **ID:** `C693-HIGH-04` (`storage.go remediated in C6.9.5 source; onboarding.go remains for C6.9.6`) | **Release blocker:** Yes
- **Component:** `services/api/storage.go`; `services/api/onboarding.go:424-451, 572-583`
- **Remediation:** Enforced `role IN ('admin','owner')` across all 8 `storage.go` org/migration handlers (`TestC695_StorageAdminAuthorization`). `onboarding.go` remains tracked for C6.9.6.

### C693-HIGH-05 — CalDAV `PUT` / `MKCALENDAR` `ON CONFLICT (id)` Cross-Tenant Overwrite
- **ID:** `C693-HIGH-05` (`Remediated in C6.9.5 source; pending Gate B deployment`) | **Release blocker:** Until Gate B
- **Component:** `services/api/caldav.go`
- **Remediation:** Enforced `mailboxID == user.MailboxID` + `X-BYOS-Active-Mailbox`, used `cal.ID` consistently, restricted `PROPPATCH` to `owner`, and guarded `MKCALENDAR`/`PUT` `ON CONFLICT (id)` (`409` on cross-mailbox collision); verified by `TestC695_CalDavPrivateMailboxAuthorization` and `TestCalDavSharedCalendarPermissions`.

### C693-HIGH-06 — `step_up_mfa` Legacy `'passkey'`/`'totp'` Bypass & Missing Step-Up on `totpDisableHandler` / `recoveryEnrollHandler`
- **ID:** `C693-HIGH-06` (`Confirmed vulnerability`) | **Release blocker:** Yes
- **Component:** `services/api/passkeys.go:863-882, 1049`; `services/api/recovery.go:106-152, 421, 445`; `services/api/two_factor.go:486-531`
- **Evidence:** Omitting `purpose` in `/v1/auth/passkeys/step-up-verify` mints `destination='passkey'`, which bypasses `passkey_delete:`/`password_change:`/`totp_replace:` operation+session binding. `totpDisableHandler` does not require MFA step-up, and `recoveryEnrollHandler` overwrites `recovery_auth_pk` with only a session cookie.
- **Recommendation:** Require explicit `purpose` in `step-up-verify` (bind all tokens to operation+session), require MFA step-up on `totpDisableHandler` when 2FA is active, and require password + MFA step-up on `recoveryEnrollHandler`.

### C693-HIGH-07 — Recovery Enumeration, Missing Rate Limits & Unauthenticated `wrapped_sk_user` Leak
- **ID:** `C693-HIGH-07` (`Confirmed vulnerability`) | **Release blocker:** Yes
- **Component:** `services/api/recovery_flow.go:121-199, 1528-1600, 1951-2106`; `services/api/otp_delivery.go`
- **Evidence:** `/v1/auth/recovery/options` and `/request` (`totp`/`passkey`) lack rate limits, leak owner vs member role and enrolled factors, and `/request` returns `mailbox_id` + `wrapped_sk_user` prior to OTP/MFA proof; `CheckAndIncrementOTPAttempts` fails open when Redis is nil.
- **Recommendation:** Rate-limit all recovery endpoints (fail closed), normalize responses to avoid role/factor enumeration, and return `wrapped_sk_user` only after recovery proof succeeds.

### C693-HIGH-08 — Plaintext Private Keys Persisted in `sessionStorage["byos_session_vault"]`
- **ID:** `C693-HIGH-08` (`Confirmed vulnerability` / `Design contradiction`) | **Release blocker:** Yes
- **Component:** `apps/webmail/src/session_isolation.ts:97, 111, 125-174`; `apps/webmail/src/App.tsx:7507, 7551`
- **Evidence:** `setAccountKeys` writes plaintext hex `mailboxSkHex`, `signingSeedHex`, `xwingSeedHex`, and `searchKeyHex` to `sessionStorage["byos_session_vault"]`; `App.tsx` also stores plaintext offline drafts in IndexedDB and `byos_pending_send` in `sessionStorage`.
- **Recommendation:** Keep unwrapped private key seeds strictly in-memory / Web Worker `KeyHandle` (or non-extractable `CryptoKey` wrapping) and never serialize hex private keys to `sessionStorage`.

### C693-HIGH-09 — `030_support_crm.sql` Broken Column-Level `REVOKE` on `storage_connections`
- **ID:** `C693-HIGH-09` (`Remediated in Migration 076 on disposable DBs; pending Gate A on active byos`) | **Release blocker:** Until Gate A
- **Component:** `infra/postgres/migrations/030_support_crm.sql:41, 45-46`, `076_c695_storage_acl_and_api_runtime_role.sql`
- **Remediation:** Migration `076` revokes table-level `SELECT` on `storage_connections` from `role_support_agent` and `PUBLIC`, granting `SELECT` on 16 non-secret columns only (`credentials_enc` and `config` excluded).

### C693-HIGH-10 — Hardcoded / Insecure Mail-Router Masked Alias & Support Routing
- **ID:** `C693-HIGH-10` (`Confirmed vulnerability`) | **Release blocker:** Yes (before mail delivery)
- **Component:** `services/mail-router/main.go:352-392, 440-470, 1205-1225`
- **Evidence:** `verifyRecipientHandler` checks `masked_email_aliases` while `processRecipient` queries `masked_aliases` and omits `mailbox_xwing_pk` (downgrading to classical X25519); `isSupportRecipient` accepts wildcard `*@*support.*` without domain verification and posts to nonexistent `/v1/support/inbound-email` without `X-Internal-Key`.
- **Recommendation:** Unify masked-alias table/X-Wing lookup, restrict support inbound routing to verified domains + `X-Internal-Key`.

### C693-HIGH-11 — `services/api` Connects as PostgreSQL Superuser `byos` & Redis Runs Unauthenticated
- **ID:** `C693-HIGH-11` (`role_api_runtime provisioned in Migration 076 & verified in disposable tests; pending Gate A/B; Redis auth & workers remain`) | **Release blocker:** Yes
- **Component:** `infra/docker-compose.yml:48-62, 157, 217, 258`, `076_c695_storage_acl_and_api_runtime_role.sql`
- **Remediation:** Migration `076` provisions non-superuser `role_api_runtime` (`NOSUPERUSER`); full `services/api` suite passed under `role_api_runtime` (`ok 103.414s`). Active DSN cutover awaits Gate A/B; `mail-router`, `storage-worker`, and Redis auth remain for C6.9.6+.

---

## Medium, Low & Informational Findings

- **`C693-MED-01` (Medium, Release blocker: Yes for prod):** `linkedAccountsHandler` (`services/api/auth.go:1425`) ignores `user_passkeys` (allowing password-only linking of passkey-only accounts) and fails open when Redis is nil (`1384-1408`); `registerHandler` (`auth.go:415`) has no rate limit.
- **`C693-MED-02` (Medium, Release blocker: Yes for prod):** Session revocation in `changePasswordHandler`, `revokeOtherSessionsHandler`, `terminateUserHandler`, `recoveryFlowResetPasswordHandler`, `exceptionalRecoveryResetHandler`, and `rootRotationHandler` does not purge `byos:session_links:` (and several omit Redis `auth:session:` purge; `rootRotationHandler` ignores `byos_webmail_session`/`byos_cp_session`).
- **`C693-MED-03` (Medium, Release blocker: No):** `aliases.go:175-192` and `mailboxes.go:763-767` allow org `admin`/`owner` to view/mutate employee masked/standard aliases; `devices.go:108-114` allows org admin/owner to insert `device_mailbox_access` rows on employee mailboxes; `rbac.go:202` lets any org `member` enumerate all org members.
- **`C693-MED-04` (Medium, Release blocker: No):** `events.go:57-65` accepts `?token=` query parameter (exposing session tokens in logs and bypassing `detectClient` cookie isolation); `apps/webmail/index.html` lacks an app-level CSP and `RichTextEditor.tsx`/`SignaturesTab.tsx` do not forbid `<svg>` in `DOMPurify.sanitize`.
- **`C693-MED-05` (Medium, Release blocker: No):** `outbound-worker` (`main.rs:765, 903-925`) forces `NoTls` + hardcoded `postgres:5432/byos` when `OUTBOUND_WORKER_DB_PASSWORD_FILE` is set, double-counts scheduled rate limits (`1087, 3115`), and hashes unsanitized filenames in `attachments.rs:472`.
- **`C693-MED-06` (Medium, Release blocker: Yes for prod):** `tools/byos-backup/crypto.go:43-45` treats any 32-char `--key-file` path as raw AES key bytes; `wal.go:219, 303, 313` has broken fallback SHA-256 and silent `v1`/active-key fallback; `EnvKeyProvider.RotateKey` is ephemeral; `infra/docker-compose.yml` omits remote backup/KMS env vars on `postgres`.
- **`C693-MED-07` (Medium, Release blocker: No):** Unhardened containers (`admin-api`, `apps/*`, DB/Redis/MinIO running as `root` with unpinned `:latest`/`nightly-slim` tags, `byos-net` unused by services, plaintext DB passwords in `DATABASE_URL` env vars).
- **`C693-MED-08` (Medium, Release blocker: No):** Zero `.github/workflows/` CI pipelines; 52/74 Go test files skip silently without `TEST_DATABASE_URL`; `recovery_flow_test.go` / `otp_delivery_test.go` call `Redis FlushDB`; 2 Webmail test files (`eml_export.test.ts`, `documentExport.test.ts`) are orphaned and 5 Vitest files are excluded from `npm test`.
- **`C693-LOW-01` (Low):** `crypto/core/combiner.go:222-225` `CompareConstantTime` calls `bytes.Equal`; `packages/crypto-core/src/xwing.rs:137` lacks `#[cfg(test)]` on `encapsulate_deterministic`.
- **`C693-LOW-02` (Low):** `services/api/health.go:73-97` only performs 2s TCP dials for `postfix`/`rspamd` and returns HTTP `200` even when `status = "degraded"`.
- **`C693-LOW-03` (Low):** `packages/crypto-core/Cargo.toml:58-61` uses `rsa 0.9` (`RUSTSEC-2023-0071`, mitigated via blinding); `inbound-bridge` lacks `go.sum`.
- **`C693-INFO-01` (Info):** `apps/support-crm` and `apps/public-site` have zero automated unit tests.
