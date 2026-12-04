# BYOS C6.9.3: Consolidated Security & Deployment Readiness Audit

**Audit Date:** `2026-11-28`  
**Repository:** `F:/Codex/byos-email` (`main` @ `33c0526fb2221609242e76248f883fa8c79f99f4`)  
**Companion Deliverables:**
- [Architecture & Trust Boundaries](file:///f:/Codex/byos-email/docs/c692_architecture_and_trust_boundaries_c6_9_3.md)
- [Security Findings Register](file:///f:/Codex/byos-email/docs/c692_security_findings_register_c6_9_3.md)

---

## 1. Executive Summary & Verdicts

### Security Assessment: **FAIL**
While C6.9.2X–C6.9.2AE successfully remediated private-mailbox listing (`/v1/users/me/mailboxes`), Webmail/Control-Plane cookie selection (`X-BYOS-Client`), password/recovery/MFA step-up isolation, and `audit_log` actor attribution, this whole-platform audit identified **4 Critical** and **11 High** unresolved findings across adjacent endpoints and services:
1. `POST /v1/auth/2fa/recovery-methods` (`two_factor.go:598-636`) permits unverified overwrite of `recovery_email`/`recovery_phone` without password, step-up MFA, or OTP proof (`C693-CRIT-01`).
2. `services/admin-api` lacks RBAC role checks on all routes outside `queue_operations.go` and writes hardcoded/random actor UUIDs to `support_audit_logs` (`C693-CRIT-02`).
3. `services/storage-worker` skips `mailboxes/<id>/` prefix isolation when `mail-router` omits `MailboxID`, honors arbitrary `Bucket` overrides, and hardcodes `Secure: false` for S3 (`C693-CRIT-03`), while `native-crypto-worker` `/v1/encrypt` and `/v1/encrypt-outbound` lack `x-internal-key` (`C693-HIGH-01`).
4. `tools/byos-backup` `ExecuteLiveBaseBackup` packages only `backup_label` without copying PGDATA (`C693-CRIT-04`).
5. Same-org BOLA/BFLA in `import.go`, `tracking.go`, `storage.go`, `onboarding.go`, and cross-tenant `ON CONFLICT` overwrite in `caldav.go`, plus plaintext private keys persisted in `sessionStorage["byos_session_vault"]` (`C693-HIGH-02`–`08`).

### Deployment Readiness Verdicts (Independent)
- **READY FOR LIMITED STAGING:** **NO — NOT READY FOR LIMITED STAGING** (blocked by `C693-CRIT-01`, `C693-CRIT-02`, `C693-CRIT-03`, `C693-HIGH-01`–`05`)
- **NOT READY FOR EXTERNAL CUSTOMER DATA:** **CONFIRMED NOT READY**
- **NOT READY FOR REAL CUSTOMER EMAIL:** **CONFIRMED NOT READY**
- **NOT READY FOR PRODUCTION:** **CONFIRMED NOT READY**

*(Why the distinction matters: Core user auth, passkey/TOTP lifecycle, and `byos-api`/`byos-webmail` UI protections passed isolated tests, but production/staging readiness is independently blocked by `admin-api` missing RBAC, `storage-worker`/`native-crypto-worker` internal boundary gaps, `ExecuteLiveBaseBackup` lacking PGDATA, lack of TLS/DNS/Redis auth/non-superuser DB roles, and zero CI pipelines.)*

---

## 2. Current Repository & Runtime State (Phase 0)

- **Branch / Commit:** `main` @ `33c0526fb2221609242e76248f883fa8c79f99f4` (with C6.9.2AB–AE working-tree changes present and preserved).
- **Toolchains:** `go version go1.27.0 windows/amd64`, `node v24.4.1`, `Docker version 29.9.2, build a82e528` (`rustc` not on default Windows PATH; built in `rustlang/rust:nightly-slim` container).
- **Containers (as of `2026-11-28T11:44+06:00`):** All `byos-*` containers are `Exited` (`17 hours ago` for core/mail services, `21 hours ago` for `byos-migrate`/`byos-minio-init`, `37 hours ago` for `byos-admin-api`/`byos-support-crm`).
- **Host Listeners:** `netstat -ano` shows no SMTP (`25`, `587`, `1025`, `2525`, `8025`) or Postgres/Redis/MinIO/Webmail listeners active on host (`127.0.0.1:8080` held by local PID `20488`, `steamwebhelper.exe`).
- **Migrations:** `74` SQL files in `infra/postgres/migrations/` (`001`–`075`, skipping `057`? Count = `74`).

---

## 3. Architecture & Trust-Boundary Diagram (Phase 2)

See [c692_architecture_and_trust_boundaries_c6_9_3.md](file:///f:/Codex/byos-email/docs/c692_architecture_and_trust_boundaries_c6_9_3.md) for the full component table, Mermaid trust-boundary diagram, plaintext exposure points, and role data-access matrix.

---

## 4. Postfix / Rspamd Health Discrepancy Resolution (Phase 1)

1. **Why `postfix: up` and `rspamd: up` appeared in C6.9.2AE:**
   - `docker inspect` proves `byos-postfix`, `byos-rspamd`, `byos-inbound-bridge`, and `byos-outbound-worker` were started at `2026-11-27T08:20:37Z`–`08:20:45Z` (during Docker Desktop stack startup), **before** C6.9.2AE recreated only `byos-api` and `byos-webmail` at `2026-11-27T09:57:00Z`.
   - C6.9.2AE's `--no-deps api webmail` command did **not** start or restart Postfix or Rspamd; they were already running from `08:20Z`.
2. **What `/health` actually checks (`services/api/health.go:73-125`):**
   - `checkSMTP()` performs only a 2s `net.DialTimeout("tcp", "postfix:25")` (no SMTP `EHLO` or delivery check).
   - `checkRspamd()` performs only a 2s `net.DialTimeout("tcp", "rspamd:11334")` (no `/check` scan check).
   - `healthHandler` always returns HTTP `200` even when `status = "degraded"`.
3. **Port Exposure & Delivery Readiness:**
   - `infra/docker-compose.yml:320` binds `inbound-bridge` to `25:25` (`0.0.0.0:25`) whenever running; `postfix` binds `127.0.0.1:2525:587` and relays to `[mailpit]:1025` (`line 86`), so external internet delivery is disabled in dev config. Currently all mail containers are `Exited`.
   - **Report Note:** No historical report needs retroactive alteration, but future deployment reports must inspect `docker ps` for mail containers rather than relying on `/health` as proof that mail services are stopped.

---

## 5. Authentication & Session Security (Phase 3)

- **Strengths (Verified):** Session cookies use `HttpOnly: true`, `SameSite: Lax`, `Path: "/"`, `Secure: IsCookieSecure()`; `detectClient` isolates `byos_webmail_session` vs `byos_cp_session` and rejects conflicts; WebAuthn step-up verifies RP ID, origin, UP, UV, clone warning, and operation+session binding when `purpose` is supplied; password change and recovery reset revoke sessions in PostgreSQL.
- **Gaps:** `C693-CRIT-01` (`recoveryMethodsHandler` unverified overwrite), `C693-HIGH-06` (legacy `'passkey'`/`'totp'` fallback bypasses purpose+session binding; `totpDisableHandler` & `recoveryEnrollHandler` omit step-up), `C693-HIGH-07` (recovery enumeration + unauth `wrapped_sk_user` leak), `C693-MED-01` (passkey-only account linking bypass & un-rate-limited `/register`), `C693-MED-02` (incomplete Redis `byos:session_links:` / `auth:session:` purge on revocation), `C693-MED-04` (`events.go` `?token=` query param).

---

## 6. API Authorization & Tenant Isolation (Phase 3)

- Core message/attachment/draft/mailbox endpoints properly enforce `verifyMailboxSession` / `isMailboxAuthorizedForSession`.
- **Gaps:** `C693-CRIT-02` (`admin-api` missing RBAC), `C693-HIGH-02` (`import.go` same-org BOLA), `C693-HIGH-03` (`tracking.go` admin bypass), `C693-HIGH-04` (`storage.go`/`onboarding.go` missing admin/owner check), `C693-HIGH-05` (`caldav.go` `ON CONFLICT (id)` cross-tenant overwrite), `C693-MED-03` (`aliases.go`/`mailboxes.go` admin alias access, `devices.go` admin grant insertion, `rbac.go` member enumeration).

---

## 7. Private-Mailbox Security Assessment (Phase 4)

- Migration `058` cleanly removed `org_managed` mailboxes and `wrapped_sk_org`, and `role_support_agent` is excluded from key/ciphertext columns (`030`, `067`, `075`).
- **Violations:** `tracking.go` (`C693-HIGH-03`), `import.go` (`C693-HIGH-02`), `aliases.go`/`mailboxes.go` (`C693-MED-03`), `030_support_crm.sql:45-46` broken `storage_connections` `REVOKE` + `drafts.subject` exposure (`C693-HIGH-09`), and `storage-worker` missing `MailboxID` / `Bucket` isolation (`C693-CRIT-03`).

---

## 8. Cryptographic & Key-Management Assessment (Phase 5)

- **Verified:** X-Wing (`X25519 + ML-KEM-768`) per `draft-connolly-cfrg-xwing-kem` (`SHAKE256` + `SHA3-256` combiner), RFC 9180 HPKE KDF, Argon2id (`m=65536, t=3, p=2`) + AES-256-GCM with domain-separated AADs.
- **Gaps:** `C693-HIGH-08` (plaintext private key hex persisted in `sessionStorage["byos_session_vault"]`; plaintext offline drafts/pending sends in IndexedDB/`sessionStorage`; WASM string boundary + main-thread fallback), `C693-LOW-01` (`CompareConstantTime` uses `bytes.Equal`; `packages/crypto-core` `encapsulate_deterministic` lacks `#[cfg(test)]`).

---

## 9. Inbound / Outbound Email & Rendering Assessment (Phase 6)

- **Rendering (`ReadingPane`):** `DOMPurify` (`svg: false`) + `<iframe sandbox="allow-popups allow-popups-to-escape-sandbox">` + strict `srcdoc` meta CSP (`default-src 'none'; script-src 'none'`). Minor gaps: no app-wide CSP in `index.html`, CSS escape bypasses in `sanitizeInlineStyle`, SVG not disabled in `RichTextEditor`/`SignaturesTab` (`C693-MED-04`).
- **Inbound:** `C693-HIGH-01` (`native-crypto-worker` `/v1/encrypt` unauthenticated), `C693-CRIT-03` (`mail-router` omits `MailboxID` to `storage-worker`), `C693-HIGH-10` (masked-alias table mismatch & X-Wing downgrade; support wildcard routing).
- **Outbound:** Lease state machine (`reap_stale_and_expired`, `outcome_unknown`) prevents blind auto-retry of accepted mail, but `C693-MED-05` flags `NoTls` DB override, double rate-limit counting on scheduled mail, and filename-hash mismatch (`attachments.rs:472`).

---

## 10. Database & Docker Infrastructure Assessment (Phase 7)

- **Strengths:** `outbound_worker` and `role_support_agent` DB roles + `075` trigger enforce strong column/state isolation; 6 backend services in Compose run as `65534:65534`, `read_only`, `cap_drop: [ALL]`.
- **Gaps:** `C693-HIGH-11` (`api`/`mail-router`/`storage-worker` connect as PostgreSQL superuser `byos`; Redis has no auth), `C693-MED-07` (`admin-api` and all Dockerfiles run as `root`, unpinned `nightly-slim`/`latest` tags, `byos-net` unused, hardcoded MinIO/DB creds in `docker-compose.yml`).

---

## 11. Backup & Disaster-Recovery Assessment (Phase 8)

- **Strengths:** `ArchiveWALSegment` encrypts WALs with `BYOSENC1` (AES-256-GCM + segment/version AAD) and checks conflicts; S3 adapter enforces TLS, path validation, Object Lock on `wal/`+`backups/`, and ETag CAS on manifests.
- **Critical/Medium Gaps (`C693-CRIT-04`, `C693-MED-06`):** `ExecuteLiveBaseBackup` does not copy PGDATA; `CreateBaseBackupPackage` writes empty SHA-256s in embedded `manifest.json`; `AWSKMSKeyProvider` PITR/completeness checks fail on rotated keys (`Key: nil`); `crypto.go` 32-char `--key-file` path ambiguity; `EnvKeyProvider.RotateKey` is ephemeral; Compose `postgres` omits remote backup/KMS env vars (local-only WALs = single-host SPOF, so **RPO/RTO off-host is currently unachieved**).

---

## 12. Audit Logging & Observability Assessment (Phase 9)

- C6.9.2AE fixed `auditLog` actor attribution (`users.org_id` resolution, atomic `tx` logging on passkey/TOTP mutations, non-secret `details`).
- **Remaining Gaps:** `admin-api` hardcodes/randomizes `agent_id` in `support_audit_logs` (`C693-CRIT-02`), `health.go` performs shallow TCP dials and returns HTTP `200` on degraded status (`C693-LOW-02`), and no centralized log retention/alerting exists.

---

## 13. Dependency & Supply-Chain Assessment (Phase 10)

- **Gaps (`C693-MED-07`, `C693-MED-08`, `C693-LOW-03`):** Zero `.github/workflows/` CI pipelines; Go version/dependency skew across 8 `go.mod` files (`inbound-bridge` has no `go.sum`); dual Rust crypto crates (`crypto-core` vs `packages/crypto-core`) + `rsa 0.9` (`RUSTSEC-2023-0071`); `apps/*/Dockerfile` run `npm install` instead of `npm ci`; floating `rustlang/rust:nightly-slim` and `:latest` image tags. *(Note: Live CVE database scanning was not performed offline.)*

---

## 14. Test Coverage & Evidence Quality (Phase 11)

- C6.9.2AB–AE security tests (`services/api`), `apps/webmail` `npm test`/`build`, and Puppeteer virtual WebAuthn tests passed in C6.9.2AE.
- **Structural Gaps (`C693-MED-08`, `C693-INFO-01`):** 52/74 Go test files skip silently without `TEST_DATABASE_URL`; `0` `t.Parallel()` calls; `recovery_flow_test.go` & `otp_delivery_test.go` run `Redis FlushDB` and mutate package globals; `apps/webmail` `npm test` omits 5 Vitest files and orphans 2 test files (`eml_export.test.ts`, `documentExport.test.ts`); `apps/support-crm` and `apps/public-site` have zero unit tests.

---

## 15. Deployment-Readiness Matrix (Phase 12)

| Gate | Blocking Findings |
|---|---|
| **1. Before Any External Customer / Staging** | `C693-CRIT-01` (`recoveryMethodsHandler`), `C693-CRIT-02` (`admin-api` RBAC), `C693-CRIT-03` (`storage-worker` prefix/bucket/TLS), `C693-HIGH-01` (`native-crypto-worker` auth), `C693-HIGH-02`–`05` (`import`, `tracking`, `storage`, `caldav` BOLA/BFLA), `C693-HIGH-06`–`07` (step-up/recovery hardening) |
| **2. Before Handling Real Customer Data** | `C693-HIGH-08` (remove `sessionStorage` plaintext keys), `C693-HIGH-09` (`030_support_crm.sql` `storage_connections` grant fix), `C693-HIGH-11` (non-superuser DB roles + Redis auth), `C693-MED-01`–`02` (linked-account passkey MFA & Redis session purge) |
| **3. Before Enabling External Email Delivery** | `C693-HIGH-10` (masked-alias table/X-Wing + support routing), `C693-MED-05` (`outbound-worker` DB TLS & double rate-limit), DNS/SPF/DKIM/DMARC & external TLS |
| **4. Before Remote Cloud Storage** | `C693-CRIT-03` (`NewS3Storage` `Secure: true` & bucket isolation), `storage.go` AAD binding on `credentials_enc` |
| **5. Before Production Backups & DR** | `C693-CRIT-04` (real `pg_basebackup` in `ExecuteLiveBaseBackup`, manifest checksums, KMS `GetKeyVersion`), `C693-MED-06` (32-char key path fix, WAL fallback fix, automated offsite sync) |
| **6. Later Operational Improvements** | `C693-MED-07`–`08` (CI/CD, pinned image digests, non-root Dockerfiles, Vitest/Go test hygiene, deep health checks) |

---

## 16. Prioritized Next-Milestone Roadmap (Top 5 Immediate Priorities)

1. **`C6.9.4`: Auth, Recovery & `admin-api` RBAC Hardening**
   - **Addresses:** `C693-CRIT-01`, `C693-CRIT-02`, `C693-HIGH-06`, `C693-HIGH-07`, `C693-MED-01`, `C693-MED-02`.
   - **Evidence/Files:** `services/api/two_factor.go`, `passkeys.go`, `recovery.go`, `recovery_flow.go`, `auth.go`, `services/admin-api/main.go`, `handlers/*.go`.
   - **Tests/Gates:** Go RBAC + recovery + step-up regression tests; no DB schema changes; runtime deploy of `api` + `admin-api` after approval; no cloud resources.
2. **`C6.9.5`: Private-Mailbox BOLA/BFLA & `030_support_crm` Grant Remediation**
   - **Addresses:** `C693-HIGH-02`, `C693-HIGH-03`, `C693-HIGH-04`, `C693-HIGH-05`, `C693-HIGH-09`, `C693-MED-03`.
   - **Evidence/Files:** `services/api/import.go`, `tracking.go`, `storage.go`, `onboarding.go`, `caldav.go`, `aliases.go`, `mailboxes.go`, `devices.go`, new SQL migration `076_revoke_support_storage_creds.sql`.
   - **Tests/Gates:** Requires **DB migration approval** (`076`), BOLA/BFLA + CalDAV cross-tenant tests, runtime `api` deploy.
3. **`C6.9.6`: Internal Worker Boundary & Storage Tenant Isolation**
   - **Addresses:** `C693-CRIT-03`, `C693-HIGH-01`, `C693-HIGH-10`, `C693-MED-05`.
   - **Evidence/Files:** `services/storage-worker/main.go`, `packages/crypto-core/src/bin/native-crypto-worker.rs`, `services/mail-router/main.go`, `services/outbound-worker/src/main.rs`, `attachments.rs`.
   - **Tests/Gates:** Worker auth/prefix/TLS integration tests; no DB schema changes; runtime rebuild of `storage-worker`, `crypto-worker`, `mail-router`, `outbound-worker`.
4. **`C6.9.7`: Client Key-Custody Remediation (`sessionStorage` Removal)**
   - **Addresses:** `C693-HIGH-08`, `C693-MED-04`.
   - **Evidence/Files:** `apps/webmail/src/session_isolation.ts`, `persistent_session.ts`, `App.tsx`, `index.html`, `services/api/events.go`.
   - **Tests/Gates:** Webmail unit + Playwright/Puppeteer tests asserting `sessionStorage` contains zero private key hex; no DB changes; runtime `webmail` + `api` deploy.
5. **`C6.9.8`: Physical Base Backup (`pg_basebackup`), PITR & Backup Key Fixes**
   - **Addresses:** `C693-CRIT-04`, `C693-MED-06`.
   - **Evidence/Files:** `tools/byos-backup/basebackup.go`, `crypto.go`, `wal.go`, `pitr.go`, `kms_aws.go`, `status.go`.
   - **Tests/Gates:** Isolated Postgres PITR restore test with rotated KMS/mock key; no production DB schema changes; requires `byos-backup-linux` rebuild (AWS S3/KMS verification remains gated on account-owner provisioning).

**Longer-Term Improvements (Post-Immediate):** Least-privilege DB roles for `api`/`mail-router`/`storage-worker` + Redis auth (`C693-HIGH-11`), `.github/workflows/` CI + pinned Docker digests + non-root Dockerfiles (`C693-MED-07`, `C693-MED-08`), consolidating `crypto-core` crates (`C693-LOW-01`, `C693-LOW-03`), deep `/health` probes (`C693-LOW-02`), and `support-crm`/`public-site` test suites (`C693-INFO-01`).

---

## 17. Explicit Out-of-Scope Items

- Implementing source-code, configuration, or SQL migration fixes (read-only audit only).
- Live AWS S3 / KMS provisioning, DNS/TLS/SES production setup, or live CVE database scanning.
- Starting, stopping, or restarting Docker containers or modifying active `byos` records.

---

## 18. Remaining Uncertainties & Limitations

1. **Offline Supply-Chain CVE Scan:** `govulncheck`, `cargo audit`, and `npm audit` against live online advisories were not run in this read-only offline audit; dependency risks are based on manifest inspection (`go.mod`, `Cargo.toml`, `package.json`) and inline advisory comments (`RUSTSEC-2023-0071`).
2. **Active `byos` Runtime Query:** Because `byos-postgres` is currently `Exited` (`2026-11-28T11:44+06:00`), live `psql` queries against `byos` were not executed in this turn (last verified `users_cnt = 2, mb_cnt = 2` at C6.9.2AE completion).
3. **`apps/public-site` & `apps/control-plane` Runtime Behavior:** Audited statically; no new browser E2E runs were executed on `public-site` or `support-crm`.
