# BYOS Project Explorer — Independent Classification Challenge, Evidence Audit & Completeness Review

**Audit date:** 2026-12-28
**Mode:** Strictly read-only investigation (only this new report created; zero edits to existing files, code, infrastructure, Explorer data, Docker, DB, or Git state).
**Repository:** `F:\Codex\byos-email`
**Starting Branch / HEAD:** `main` / `863b246f7d343a6afcfded39295d48759884491d`

---

## 1. Executive Summary

This independent audit challenged **all 53** component records in `docs/project-map/explorer/data/components.json`, cross-checked `FINAL_PROJECT_BASELINE.md`, `areas.json`, `diagrams/*.mmd`, `verification-results.json`, `app.js`, `server.mjs`, and actual repository layout/source files.

**Bottom line:** The Explorer is **directionally honest** about production readiness (`NOT_READY`) and major blockers, **but it is NOT yet fully accurate or complete.** This challenge audit found:

- **15** `CONFIRMED`
- **31** `CONFIRMED_WITH_LIMITATIONS`
- **7** `MISCLASSIFIED` (`webmail`, `storage-worker-identity`, `email-quality`, `rust-tests`, `oauth-provider`, `control-onboarding`, `legacy-org-recovery`)
- **0** `INSUFFICIENT_EVIDENCE` at the component level *(note: specific historical claims remain unopened/insufficiently evidenced — notably C6.8.4 restore claim, C6.8.3, C6.9.7.9 runtime, and C6.9.7.9H runtime)*
- **16 genuine missing components / responsibilities / hygiene gaps** absent from the 53-record inventory (including two entire Go CLI tools — `tools/byos-bridge` and `tools/byos-export` — a 1,855-line CalDAV server with server-side `MailboxSk` unwrap, a 275-line SSRF-hardened feed proxy, a 292-line email open-tracking pixel subsystem, an undocumented `startup_guard.go` containing `devCandidatePasswords`, a legacy Go outbound worker with compiled `.exe`, and a missing migration number `005`).
- **Multiple systemic Explorer/metadata defects:**
  1. `server.mjs:38-41` blindly prepends `docs/` to non-`docs/` allowlist paths, causing **HTTP 404** on 3 linked references (`TEST_READY.md`, `TEST_INFRA.md`, `apps/public-site/REDESIGN_NOTES.md`).
  2. **Flagged report still served:** `docs/controlled_wal_activation_and_first_recovery_chain_c6_8_4_report.md` remains in `backup-restore.docs` allowlist and is actively served HTTP `200` on `/reference/` despite the baseline stating the 12 flagged reports were excluded.
  3. **Stale dashboard metrics:** `verification-results.json` was not updated with the 2026-12-28 offline Go seal runs (`storage-worker` 24 top-level/103 subtests, `api` 4, `mail-router` 2), so the dashboard displays `Prior captured pass: 738` and leaves `verification.testRunIds` empty on 6 tested components.
  4. **`worktreeModified` inaccuracy:** **7 false negatives** (`redis`, `inbound-bridge`, `google-drive`, `backup-restore`, `release-acceptance`, `production-platform`, `monitoring`) and **2 path-mismatch flags** (`mail-stack`, `service-trust-boundaries`).
  5. **Undocumented legacy `org_managed` code beyond `auth.go:1062`:** `services/api/org_search.go:134`, `services/api/onboarding.go:128,549-558`, and stale comment `services/api/invitations.go:627`.
  6. **Stale diagrams & area statuses:** `07-status-map.mmd` still shows `UNKNOWN` for OAuth and Production platform (old legend); `areas.json` retains old single-dimension statuses.

---

## 2. Audit Scope and Limitations

- **Inspected (read-only):** `areas.json`, `diagrams.json`, `components.json`, `verification-results.json`, `app.js`, `02-service-architecture.mmd`, `07-status-map.mmd`, `MASTER_INDEX.md`, `PROJECT_OVERVIEW.md`, `explorer/README.md`, directory/route/file inventories across `apps/`, `services/`, `packages/`, `tools/`, `infra/`, `scripts/`, `tests/`, and targeted non-secret excerpts of `onboarding.go`, `invitations.go`, `org_search.go`, `startup_guard.go`, `caldav.go`, `calendar_feed_proxy.go`, `tracking.go`, `billing.go`, `storage.go`, `tools/byos-bridge/main.go`, `tools/byos-export/main.go`, and `services/outbound-worker/legacy/main.go`.
- **Excluded / Unopened:** All 12 flagged historical reports (C6.8.3, C6.8.4, C6.9.7.9 runtime, C6.9.7.9H runtime, 8 long base64/hex reports), `infra/secrets/`, recovery material, and live credentialed endpoints.
- **Not executed:** Docker, Compose, PostgreSQL, Redis, MinIO, SMTP, browser UI, Cargo, Go tests (prior seal outputs referenced as recorded evidence only; no runtime tests executed in this read-only audit).
- **Sensitive-output discipline:** Zero password values, DB fallback URI values, tokens, private keys, or Windows SIDs are reproduced in this report.

---

## 3. Starting Git State (Preserved)

```text
## main...origin/main
 M docs/05-local-dev-start.md
 M infra/docker-compose.yml
 M services/storage-worker/main.go
 M services/storage-worker/retrieve_stream_test.go
 M services/storage-worker/roundtrip_test.go
 M services/storage-worker/storage_c697_test.go
?? docs/BYOS_MASTER_PROJECT_STATUS_AND_LOCAL_COMPLETION_ROADMAP.md
?? docs/c697_storage_routing_remediation_c6_9_7_13.md
?? docs/c697_storage_worker_database_identity_c6_9_7_14.md
?? docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md
?? docs/project-map.zip
?? docs/project-map/
?? infra/postgres/migrations/077_storage_worker_least_privilege.sql
?? services/storage-worker/storage_routing_test.go
?? tools/storage_worker_db_identity_verify.sql
HEAD=863b246f7d343a6afcfded39295d48759884491d
STAGED=
```

---

## 4. Actual Component Inventory Count

- `components.json` unique component records: **53** (0 duplicates, 0 orphan components outside `areas.json`).
- `areas.json`: **7** areas, **49** grouped subareas, **56** total component references across areas because `storage-worker-identity` appears in 3 areas (`infrastructure`, `security`, `storage`) and `outbound-worker` appears in 2 areas (`infrastructure`, `email`).
- `diagrams.json`: **7** Mermaid source files.
- `components.json` allowlist (`docs`): **62** unique paths (3 non-`docs/` paths fail `server.mjs`; 1 flagged path `c6_8_4` remains allowlisted).
- Actual `infra/postgres/migrations/`: **76** files (`001_init.sql`.. `077_storage_worker_least_privilege.sql`; **missing `005`**).
- Actual `services/api/`: **59** non-test Go files, **77** test files, **221** lines matching `HandleFunc`/feature route keywords in `main.go`.

### Compact Summary Table (All 53 Components)

| Component | Current Implementation | Current Verification | Independent Verdict | Main Reason | Evidence |
|---|---|---|---|---|---|
| `webmail` | `IMPLEMENTED` | `HISTORICALLY_VERIFIED` | `MISCLASSIFIED` | F-001 breaks ordinary inbound X-Wing message opening in apps/webmail/src/message_crypto.ts:245; also carries HISTORICALLY_VERIFIED despite having empty verification.testRunIds while webmail-tests/mail-router/go-tests/dns are rated lower. | components.json (runs=[]), apps/webmail/src/message_crypto.ts:245, CONFIRMED_FINDINGS.md (F-001) |
| `control-plane` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Routes exist across login/register/onboarding/dashboard (14 route files), including dashboard/support.tsx omitted from description; own npm test script is unrepresented and unexecuted. | apps/control-plane/src/routes/*, apps/control-plane/package.json (test script present) |
| `public-site` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | 8 Astro pages exist (index, pricing, security, privacy, support, blog, login, signup); no build check or test script exists. | apps/public-site/src/pages/*.astro, apps/public-site/package.json (no test script) |
| `support-crm` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | UI and admin-api exist (including DynamicPricingCalculator.tsx, DeliveryOperationsConsole.tsx, and services/admin-api/rbac_c694_test.go), but admin-api.exe compiled binary sits in source dir and no test script exists in support-crm package.json. | apps/support-crm/src/components/*, services/admin-api/* |
| `billing` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | services/api/billing.go:357-358 explicitly blocks production checkout without payment gateway verification. | services/api/billing.go:357-358 |
| `compose` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | Structural scan verified profiles=["mail"] on exactly 5 services, mail-router in core, separate signing keys, and storage_worker_database_url secret grant (uncommitted worktree edit). | infra/docker-compose.yml, RECOVERED_HISTORICAL_EVIDENCE_INTEGRATION.md |
| `postgres` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | 76 SQL migrations exist (001..077), NOT 77 — migration number 005 is missing (gap undocumented in FINAL_PROJECT_BASELINE.md). Migration 077 is untracked and unapplied to persistent DB. | infra/postgres/migrations/*.sql (COUNT=76, MISSING_NUMS=5) |
| `redis` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Redis definition exists; live daemon uninspected. worktreeModified is FALSE even though paths includes modified infra/docker-compose.yml. | infra/redis, infra/docker-compose.yml (worktreeModified mismatch) |
| `minio` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Compose and historical C6.9.7.9H1 loopback binding (127.0.0.1:9000/9001) exist; live MinIO bucket/object state uninspected and TestRetrieveStreamLiveMinIOOptIn skipped. | infra/minio, infra/docker-compose.yml, c692_gate_b_stage_d_final_safety_check_c6_9_7_9h1.md |
| `mail-stack` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Five mail services are isolated behind profiles=["mail"] in Compose, excluding mail-router. However components.json marks worktreeModified=true while omitting infra/docker-compose.yml from paths. | infra/docker-compose.yml (L85, L115, L335, L374, L416) |
| `migration-tool` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | tools/byos-migrate contains Go source + migrator_test.go + Dockerfile (plus compiled byos-migrate.exe binary). Migration 077 is untracked. | tools/byos-migrate/*, infra/postgres/migrations/077_storage_worker_least_privilege.sql |
| `identity` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Auth/passkey/recovery/session files exist, but paths omits services/api/two_factor.go, devices.go, webauthn_config.go, sessions.go, otp_delivery.go, and startup_guard.go (contains devCandidatePasswords). | services/api/{auth.go,passkeys.go,recovery.go,two_factor.go,devices.go,webauthn_config.go,startup_guard.go} |
| `authorization` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Storage capability & prefix checks passed offline Go unit tests (24 top-level/103 subtests in storage-worker, 4 in api), yet verification.testRunIds is empty and verification-results.json was not updated with those seal runs. Legacy auth.go:1062 and services/api/rbac.go omission remain. | services/storage-worker/storage_capability.go, services/api/{auth.go:1050,1062,rbac.go} |
| `crypto-core` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Rust crypto-core source and 7 test files exist, plus Go crypto/hpke; host Cargo absent blocks test execution. Note packages/crypto/ is only a 6-line placeholder README. | packages/crypto-core/{src,tests}, packages/crypto/README.md |
| `attachment-crypto` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Webmail and API attachment v1/v2 source files exist; services/outbound-worker/src/attachments.rs is omitted from paths. | apps/webmail/src/attachment_crypto.ts, services/api/{attachments.go,outbound_attachments_v2.go}, services/outbound-worker/src/attachments.rs |
| `browser-security` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | ReadingPane.tsx DOMPurify + iframe sandbox, security.go, and cors.go exist; however services/api/calendar_feed_proxy.go (275-line SSRF blocker) and client_ip.go are omitted from paths, and live browser CSP/HTML isolation was not rerun. | apps/webmail/src/components/ReadingPane.tsx, services/api/{security.go,cors.go,calendar_feed_proxy.go,client_ip.go} |
| `storage-worker-identity` | `BLOCKED` | `BLOCKED` | `MISCLASSIFIED` | Code (main.go DATABASE_URL_FILE), Compose secret grant, migration 077, SQL verification script, and offline unit test (TestStorageWorkerDatabaseURLRequiresSecretFile, 4 subtests) are ALL implemented. Only local secret-file provisioning and live DB role application are BLOCKED. | services/storage-worker/main.go:834,853, infra/postgres/migrations/077_storage_worker_least_privilege.sql, tools/storage_worker_db_identity_verify.sql |
| `inbound-bridge` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Go source and GO-INBOUND-01 (1 unit test pass) exist. worktreeModified is FALSE despite paths containing modified infra/docker-compose.yml. | services/inbound-bridge/main.go, infra/docker-compose.yml (worktreeModified mismatch), verification-results.json (GO-INBOUND-01) |
| `mail-router` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | F-001 (ordinary inbound X-Wing wrapped key sent to X25519 Webmail opener) genuinely keeps this PARTIALLY_IMPLEMENTED; mail-router stays in core Compose with separate signing key and 2 offline C6.9.7 tests passing (+ GO-ROUTER-01). | services/mail-router/storage_capability.go:111, services/mail-router/auth_c697_test.go, CONFIRMED_FINDINGS.md (F-001) |
| `outbound-worker` | `IMPLEMENTED` | `HISTORICALLY_VERIFIED` | `CONFIRMED_WITH_LIMITATIONS` | Rust worker exists in services/outbound-worker/src/ (isolated behind profiles=["mail"]), with historical C6.9.7.11 shutdown drills. However services/outbound-worker/legacy/ contains an undocumented 517-line legacy Go worker + outbound-worker.exe with dev DB fallback URI. | services/outbound-worker/src/{main.rs,attachments.rs}, services/outbound-worker/legacy/main.go:44, c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md |
| `message-api` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | F-001 affects X-Wing envelope dispatch (services/api/messages.go:574). However component purpose omits major API files (aliases.go, snooze.go, autoreply.go, rules.go, filters.go, tracking.go, import.go, bridge.go, events.go, scheduled_path_a_delivery.go). | services/api/messages.go:574, services/api/main.go (221 HandleFunc/route refs) |
| `html-rendering` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | ReadingPane.tsx uses DOMPurify and iframe sandbox="allow-popups allow-popups-to-escape-sandbox"; no live browser isolation rerun in seal pass. | apps/webmail/src/components/ReadingPane.tsx:2,1802 |
| `email-quality` | `IMPLEMENTED` | `VERIFICATION_STALE` | `MISCLASSIFIED` | This is a documentation/acceptance-evidence bucket (tests/, TEST_READY.md), NOT an implemented software component; marking it impl=IMPLEMENTED inflates the implemented-component count. Also TEST_READY.md link 404s via server.mjs. | components.json (email-quality), docs/project-map/explorer/server.mjs:38-41 |
| `storage-routing` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | Explicit same-org routing code and 5 offline Go tests exist (uncommitted worktree edits); live DB/provider routing unverified and dependent on storage-worker-identity. | services/storage-worker/main.go:916-995, services/storage-worker/storage_routing_test.go |
| `s3-storage` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | S3/MinIO adapter and capability enforcement exist with offline Go suite passing (24 top-level/103 subtests, 1 MinIO skip). Live provider round trip unexecuted. | services/storage-worker/main.go, storage_capability.go |
| `google-drive` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | OAuth handler + mock path exist; no live credentialed Drive test. worktreeModified is FALSE even though paths includes modified services/storage-worker/. | services/api/storage.go:43-99, services/storage-worker/ |
| `storage-encryption` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | F-001 leaves ordinary stored inbound X-Wing compatibility unresolved; offline crypto/storage unit tests exist. | services/storage-worker/, apps/webmail/src/attachment_crypto.ts, CONFIRMED_FINDINGS.md (F-001) |
| `backup-restore` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Overlaps heavily with backup-recovery (same tools/byos-backup path!). Links flagged report c6_8_4 in Explorer allowlist (actively served HTTP 200 by server.mjs despite baseline stating 12 flagged reports were excluded!). worktreeModified=false despite modified infra/docker-compose.yml in paths. | tools/byos-backup/* (15 test files), components.json (c6_8_4 link), server.mjs |
| `go-tests` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Over 111 Go test files exist across services/ and tools/ (api:77, admin-api:2, mail-router:6, inbound-bridge:2, storage-worker:5, byos-backup:15, byos-migrate:1, byos-export:1, byos-bridge:1, outbound-worker/legacy:1). Seal ran 30 top-level offline tests (all passed, 1 skipped), yet verification-results.json still only shows 3 prior tests. | services/*/*_test.go, tools/*/*_test.go, verification-results.json |
| `rust-tests` | `BLOCKED` | `BLOCKED` | `MISCLASSIFIED` | Test suite SOURCE exists (7 .rs test files in packages/crypto-core/tests/ + outbound-worker Rust tests). Only test EXECUTION (verification) is blocked by missing host cargo — NOT implementation! Directly inconsistent with browser-tests and release-acceptance (both impl=IMPLEMENTED, ver=BLOCKED). | packages/crypto-core/tests/*.rs (7 files), services/outbound-worker/Cargo.toml |
| `webmail-tests` | `IMPLEMENTED` | `HISTORICALLY_VERIFIED` | `CONFIRMED_WITH_LIMITATIONS` | WEB-UNIT-01 (735 pass, 0 fail on 2026-12-28) is recorded in verification-results.json, though TEST_INFRA.md link 404s via server.mjs. apps/control-plane test script is absent from testing area. | apps/webmail/package.json, verification-results.json (WEB-UNIT-01) |
| `browser-tests` | `IMPLEMENTED` | `BLOCKED` | `CONFIRMED_WITH_LIMITATIONS` | 120+ Puppeteer scripts exist under tests/browser/; execution is genuinely blocked inside a read-only audit with no approved isolated app/account target, though it is an environment gate rather than a permanent vendor blocker. TEST_READY.md/TEST_INFRA.md links 404. | tests/browser/*.mjs |
| `security-tests` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Offline C6.9.7 tests in storage-worker, api, and mail-router passed during seal, and tools/ has c67_security_boundary_audit.sql & c661_least_privilege_verification.sql omitted from paths. Dynamic DB/replay/authz suites not run. | services/storage-worker/storage_c697_test.go, tools/storage_worker_db_identity_verify.sql, tools/c67_security_boundary_audit.sql |
| `release-acceptance` | `IMPLEMENTED` | `BLOCKED` | `CONFIRMED_WITH_LIMITATIONS` | Acceptance docs/scripts exist; aggregate run blocked by missing live stack/accounts/F-001/storage-worker-identity. worktreeModified is FALSE despite paths containing docs/ (modified docs/05-local-dev-start.md + untracked docs). TEST_READY.md link 404s. | docs/, tests/, TEST_READY.md |
| `local-launch` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | start_dev.ps1 (-WithMail, COMPOSE_PROFILES guard, mail-router core) and docs/05-local-dev-start.md are implemented; however paths omits start_dev.ps1 and start_dev.bat, and scripts/deploy-path-a.ps1 / verify_complete_local_stack.ps1 are unmentioned. | start_dev.ps1, infra/docker-compose.yml, docs/05-local-dev-start.md |
| `dns` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Domain record builder + DNS verification code exist with GO-DNS-01 (1 unit test pass). No external DNS lookup or production domain setup. | services/api/domains.go, verification-results.json (GO-DNS-01) |
| `billing-provider` | `NOT_IMPLEMENTED` | `NOT_APPLICABLE` | `CONFIRMED` | No real payment gateway or webhook integration exists; NOT_APPLICABLE is properly justified for verification of unimplemented scope. | services/api/billing.go:357-358 |
| `oauth-provider` | `BLOCKED` | `BLOCKED` | `MISCLASSIFIED` | OAuth authorize/callback handlers and state table writes ARE implemented in services/api/storage.go:43-99 (returning 503 if GOOGLE_DRIVE_CLIENT_ID/REDIRECT_URI unset). Only live external OAuth credentials/execution are BLOCKED — identical to google-drive. | services/api/storage.go:43-99 |
| `production-platform` | `NOT_IMPLEMENTED` | `NOT_APPLICABLE` | `CONFIRMED_WITH_LIMITATIONS` | No cloud IaC, Kubernetes/VM manifests, or production platform config exist. worktreeModified is FALSE even though paths is "infra" (which contains modified docker-compose.yml and untracked migration 077). | infra/ (local Compose only) |
| `monitoring` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Health endpoints and Compose healthchecks exist; no alerting/telemetry/SLO backend. worktreeModified is FALSE despite broad paths ["infra","services"]. | services/api/health.go, infra/docker-compose.yml |
| `operations` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | Support CRM, outbound worker, and backup tools exist; production runbooks, abuse handling, and incident ownership remain incomplete. | apps/support-crm, services/outbound-worker, tools/byos-backup |
| `webmail-calendar-notes` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Calendar/notes UI & crypto exist; however services/api/caldav.go (1,855 lines) and calendar_feed_proxy.go (275 lines) are missing from paths, and calendar server-side MailboxSk unwrap trust boundary is undocumented here. | apps/webmail/src/components/{calendar,notes}, services/api/{caldav.go:35,calendar_feed_proxy.go} |
| `webmail-settings` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | 11 settings tabs exist (including BridgeTab.tsx, MaskedEmailTab.tsx, ImportTab.tsx, CalendarTab.tsx) whose backend counterparts (bridge.go, aliases.go, import.go) lack separate entries in components.json. | apps/webmail/src/routes/settings/*.tsx (11 tabs) |
| `control-onboarding` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `MISCLASSIFIED` | services/api/onboarding.go:549-558 explicitly rejects Individual and Hybrid storage modes ("coming soon. Only Organization-managed storage is currently supported.") and defaults storage_mode to "org_managed" (L128), plus contains a hardcoded dev DB fallback URI (L562). | services/api/onboarding.go:128,549-558,562 |
| `control-org-admin` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Dashboard routes exist (including support.tsx not mentioned in purpose); org search in services/api/org_search.go:134 uses COALESCE(m.mode, "org_managed"). | apps/control-plane/src/routes/dashboard/*.tsx, services/api/org_search.go:134 |
| `product-design-system` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | App-local UI components exist across all 4 apps; no product-wide 375px/a11y audit executed in seal pass. | apps/*/src/components |
| `api-services` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Go services exist with 4 offline API unit tests + 2 mail-router tests passing during seal; however services/api/ has 59 non-test Go files including undocumented CalDAV, tracking, bridge, import, aliases, feed-proxy, and startup_guard.go. | services/api/*.go (59 non-test files), services/admin-api/* |
| `crypto-worker` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | Dockerfile and Rust source exist; Compose grants outbound_delivery_sk and crypto_worker_internal_key with zero capability private keys. Runtime check unexecuted. | services/native-crypto-worker/Dockerfile, packages/crypto-core/src/bin/native-crypto-worker.rs, infra/docker-compose.yml:303 |
| `backup-recovery` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | Duplicates/overlaps backup-restore (both point to tools/byos-backup). tools/byos-backup has 15 test files not run in seal; compiled binaries byos-backup.exe and byos-backup-linux sit in source dir; C6.8.4 remains unopened. | tools/byos-backup/*, scripts/backup_db.ps1, scripts/restore_db.ps1 |
| `private-mailbox-keys` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | Create/claim/unlock paths exist; key-version and multi-device recovery policy remains unresolved. Also CalDAV server-side MailboxSk unwrap (caldav.go:35) warrants explicit inclusion. | services/api/{mailboxes.go,invitations.go,recovery_flow.go,caldav.go:35}, apps/webmail/src/crypto_worker_ops.ts |
| `message-crypto-flows` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | F-001 (X-Wing wrapped key vs X25519 Webmail opener) directly supports PARTIALLY_IMPLEMENTED; runtime reproduction untested. | apps/webmail/src/message_crypto.ts:245, services/api/messages.go:574, CONFIRMED_FINDINGS.md (F-001) |
| `service-trust-boundaries` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | Separate api/mail-router signing keys, public-key-only storage-worker, replay cache, and fail-closed enforcement exist in source and offline unit tests. However paths omits infra/docker-compose.yml (making worktreeModified a path mismatch), caldav.go:35, calendar_feed_proxy.go, and tracking.go. | infra/docker-compose.yml, services/storage-worker/storage_capability.go, services/api/{caldav.go:35,calendar_feed_proxy.go,tracking.go} |
| `legacy-org-recovery` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `MISCLASSIFIED` | Marking a "removal intent and remaining compatibility references" tracking item as impl=IMPLEMENTED misleadingly implies cleanup is complete! Direct grep found 5 non-test legacy hotspots beyond baseline: auth.go:1062, org_search.go:134 (COALESCE default to org_managed), onboarding.go:128,549-558, invitations.go:627 (stale comment), and root_rotation.go:14 (comment). | services/api/{auth.go:428,452,487,489,1062,invitations.go:79,627,mailboxes.go:16,23,232,onboarding.go:128,549,org_search.go:134,root_rotation.go:14} |

---

## 5. Component-by-Component Implementation Classification Review

| Component | Current Impl | Complete (Observed) | Incomplete / Absent | Contradicting / Weakening Evidence | Justified? |
|---|---|---|---|---|---|
| `webmail` | `IMPLEMENTED` | Core SolidJS inbox, compose, reading pane, settings, calendar, notes UI and unit suite (WEB-UNIT-01: 735 pass). | X-Wing binary-envelope opener (F-001), current real-login browser E2E, and live HTML isolation rerun. | Marked IMPLEMENTED + HISTORICALLY_VERIFIED while mail-router and message-api are PARTIALLY_IMPLEMENTED for the exact same F-001 boundary. | No (propose `PARTIALLY_IMPLEMENTED`) |
| `control-plane` | `IMPLEMENTED` | UI route surface and API client modules. | Connected onboarding, storage-mode selection beyond org_managed, and customer billing gateway. | No current Control Plane test execution or browser E2E; storage-mode onboarding only supports org_managed. | Yes |
| `public-site` | `IMPLEMENTED` | Static Astro/Solid source pages. | Build verification, broken reference route, runtime deployment check. | Editorial/legal pages (blog, privacy, security, support) omitted from narrow component summary; REDESIGN_NOTES.md link 404s in server.mjs. | Yes |
| `support-crm` | `IMPLEMENTED` | Support console UI and Go admin API source. | Package test script in support-crm, live RBAC/ticket E2E. | Component omits DynamicPricingCalculator, DeliveryOperationsConsole, and admin-api.exe binary hygiene issue. | Yes |
| `billing` | `PARTIALLY_IMPLEMENTED` | Simulated checkout UI/API and seat math. | Real payment processor integration and verified webhooks. | None. | Yes |
| `compose` | `IMPLEMENTED` | Service topology, mail profile separation, secret grants. | Live rendered Compose validation after storage_worker_database_url provisioning. | Worktree contains uncommitted diff; F-002 fallback defaults review remains open; no docker compose config executed in read-only audit. | Yes |
| `postgres` | `IMPLEMENTED` | Migration files and Compose PostgreSQL definition. | Persistent DB schema/role/ACL audit and migration 077 application. | FINAL_PROJECT_BASELINE.md mentions 76 migrations without noting missing sequence 005. | Yes |
| `redis` | `IMPLEMENTED` | Redis config and Compose declaration. | Live Redis health and runtime keyspace check. | worktreeModified=false disagrees with paths intersection against modified infra/docker-compose.yml. | Yes |
| `minio` | `IMPLEMENTED` | MinIO Compose service and loopback-only binding history. | Live MinIO health and opt-in streaming test. | No current runtime health or bucket metadata check. | Yes |
| `mail-stack` | `IMPLEMENTED` | Profile isolation in Compose source. | Runtime --profile mail activation test; local SMTP port collision check with tools/byos-bridge (127.0.0.1:1025 vs Mailpit). | paths omits infra/docker-compose.yml (false-positive worktreeModified flag vs paths) and omits infra/mailpit. | Yes |
| `migration-tool` | `IMPLEMENTED` | Migrator runner and SQL corpus. | Executing migrator_test.go and verifying migration 077 against active DB. | Compiled .exe binary sits in tool dir; migrator_test.go was not executed in baseline seal. | Yes |
| `identity` | `IMPLEMENTED` | Auth/session/passkey/2FA/device source implementations. | Live auth/MFA/recovery E2E and audit of startup_guard.go. | Significant identity files missing from documented scope; live login/MFA/passkey/recovery journeys unexecuted. | Yes |
| `authorization` | `IMPLEMENTED` | Capability authorization matrix and prefix enforcement in source and offline tests. | Live two-user DB ownership matrix and removal of legacy org_managed branch at auth.go:1062. | Missing rbac.go from paths; verification-results.json omits the 2026-12-28 offline C6.9.7 Go test runs. | Yes |
| `crypto-core` | `IMPLEMENTED` | Rust crate implementation and test suite source. | Current Rust test execution and F-001 X-Wing compatibility review. | No host Rust test run; packages/crypto stub could be confused with active crypto-core. | Yes |
| `attachment-crypto` | `IMPLEMENTED` | Client and API attachment encryption/grant modules. | End-to-end encrypted attachment send/receive/decrypt test. | Cross-service Rust outbound attachment path omitted from paths; no current cross-service runtime run. | Yes |
| `browser-security` | `IMPLEMENTED` | Sanitizer, iframe sandbox, CSP/CORS, and SSRF CIDR guards in source. | Live browser HTML isolation and CSRF/CORS header verification. | SSRF-guarded feed proxy absent from documented security controls. | Yes |
| `storage-worker-identity` | `BLOCKED` | Strict secret-file loader, Compose declaration, migration 077 SQL, verification SQL, offline DSN tests. | infra/secrets/storage_worker_database_url.txt absent; migration 077 unapplied on active DB; live SQL verify unexecuted. | Marking implementationStatus=BLOCKED hides the substantial implemented code/migration/test work; distinct from capability-key verification identity (which is NOT blocked). | No (propose `PARTIALLY_IMPLEMENTED`) |
| `inbound-bridge` | `IMPLEMENTED` | SMTP bridge source and address normalization unit test. | SMTP-to-router integration test. | worktreeModified=false disagrees with paths; has 1 passing unit test (GO-INBOUND-01) yet rated VERIFICATION_STALE while webmail (no testRunIds) is rated HISTORICALLY_VERIFIED. | Yes |
| `mail-router` | `PARTIALLY_IMPLEMENTED` | HTTP routing, capability minting (Iss="mail-router"), core Compose placement. | F-001 compatibility resolution and live container secret readability check. | verification-results.json omits the 2 C6.9.7 offline passes from the seal run. | Yes |
| `outbound-worker` | `IMPLEMENTED` | Rust outbound worker with graceful shutdown hardening and mail-profile isolation. | Host Cargo execution and cleanup/archival decision on legacy/ Go worker. | Legacy Go worker & binary remain unaccounted; host Cargo absent blocks re-running current Rust tests; C6.9.7.11 is not linked in verification-results.json. | Yes |
| `message-api` | `PARTIALLY_IMPLEMENTED` | Broad REST message/folder/label/draft/contact/thread API surface. | F-001 X-Wing compatibility dispatch; runtime API tests. | Scope summary understates breadth of services/api/. | Yes |
| `html-rendering` | `IMPLEMENTED` | DOMPurify sanitization and sandboxed iframe. | Current real-browser HTML isolation test execution. | None. | Yes |
| `email-quality` | `IMPLEMENTED` | Historical acceptance doc and PowerShell/MJS test scripts exist. | No current SMTP-to-mailbox acceptance run; broken reference link. | Conflates historical acceptance docs with an implemented runtime feature; broken /reference/TEST_READY.md link. | No (propose `PARTIALLY_IMPLEMENTED`) |
| `storage-routing` | `PARTIALLY_IMPLEMENTED` | Lookup, validation, fail-closed checks, zero global fallback, unit tests. | Uncommitted worktree changes; live DB + provider verification. | verification-results.json omits the 5 new offline routing test passes. | Yes |
| `s3-storage` | `IMPLEMENTED` | S3 adapter, transport security checks, capability checks. | Live MinIO/S3 round-trip test. | verification-results.json omits the 24-test offline storage-worker pass. | Yes |
| `google-drive` | `PARTIALLY_IMPLEMENTED` | OAuth authorize/callback handlers and local mock. | Live external OAuth credentials and end-to-end Drive provider verification. | worktreeModified=false disagrees with paths referencing modified services/storage-worker/. | Yes |
| `storage-encryption` | `PARTIALLY_IMPLEMENTED` | Client attachment crypto and storage-worker encrypted blob handling. | F-001 inbound X-Wing wrapper compatibility and live MinIO round trip. | verification-results.json only links WEB-UNIT-01, omitting storage-worker offline tests. | Yes |
| `backup-restore` | `IMPLEMENTED` | Backup/restore Go tooling and 15 test files. | Unopened C6.8.4 historical evidence, restore drill execution, deduplication with backup-recovery. | Overlap with backup-recovery; worktreeModified mismatch; flagged C6.8.4 doc remains in /reference/ allowlist; restore unexecuted. | Yes |
| `go-tests` | `IMPLEMENTED` | Comprehensive Go test file corpus and 30+ offline passing tests. | DB-backed integration Go suites and full offline run across admin-api/tools. | Dashboard count (priorPassed=738) severely undercounts seal offline Go runs; DB-backed Go suites remain unexecuted. | Yes |
| `rust-tests` | `BLOCKED` | 7 crypto-core integration test files and outbound-worker Cargo test definitions. | Execution of Rust tests on host or approved container. | Conflates missing host Cargo toolchain with missing test implementation. | No (propose `IMPLEMENTED`) |
| `webmail-tests` | `IMPLEMENTED` | Legacy runner verified 735 assertions on 2026-12-28. | Vitest target status and Control Plane tests uninventoried. | Broken /reference/TEST_INFRA.md link; not re-executed during baseline seal; vitest suite separate from legacy runner. | Yes |
| `browser-tests` | `IMPLEMENTED` | Extensive browser verification script corpus. | Current isolated live-stack browser execution. | Two broken /reference/ links; static artifact banner_error_dom.png sits directly in tests/browser/. | Yes |
| `security-tests` | `IMPLEMENTED` | Security unit tests and SQL audit scripts. | Live dynamic security tests and DB identity SQL execution. | verification-results.json omits seal Go security tests; omits c67/c661 SQL scripts from paths. | Yes |
| `release-acceptance` | `IMPLEMENTED` | Acceptance matrices and scripts. | End-to-end release acceptance run. | worktreeModified mismatch; broken TEST_READY.md link; blends documentation artifact with component implementation. | Yes |
| `local-launch` | `IMPLEMENTED` | Opt-in mail profile gating and Compose/PS1 startup scripts. | Live runtime check of start_dev.ps1 default vs -WithMail. | Primary launch script start_dev.ps1 is missing from paths array. | Yes |
| `dns` | `IMPLEMENTED` | Expected DNS record construction and local verification logic. | External DNS lookup/verification and F-002 defaults review. | F-002 flags dev fallback value in services/api/domains.go. | Yes |
| `billing-provider` | `NOT_IMPLEMENTED` | None (intentionally simulated). | Real payment processor integration. | None. | Yes |
| `oauth-provider` | `BLOCKED` | OAuth redirect/callback/state-persistence handler code. | External Google OAuth app credentials and live callback verification. | Inconsistent with google-drive (PARTIALLY_IMPLEMENTED + SOURCE_CONFIRMED) for the exact same handler code. | No (propose `PARTIALLY_IMPLEMENTED`) |
| `production-platform` | `NOT_IMPLEMENTED` | None. | Entire production hosting target, IaC, TLS, secrets manager. | worktreeModified mismatch against broad "infra" path. | Yes |
| `monitoring` | `PARTIALLY_IMPLEMENTED` | Service health endpoints and Compose healthchecks. | Metrics backend, alerting, SLO ownership. | worktreeModified mismatch against broad paths. | Yes |
| `operations` | `PARTIALLY_IMPLEMENTED` | Operational tooling and local console code. | Production runbooks, abuse/deliverability operations, ownership. | None. | Yes |
| `webmail-calendar-notes` | `IMPLEMENTED` | Frontend calendar/notes modules and backend API/CalDAV code. | Whole-module browser E2E and CalDAV trust-boundary review. | Major backend CalDAV + SSRF feed proxy subsystems omitted from component paths. | Yes |
| `webmail-settings` | `IMPLEMENTED` | Settings tab UI modules. | Per-tab end-to-end persistence verification. | Per-tab persistence unverified; bridge/masked-email/import backend subsystems omitted from Explorer. | Yes |
| `control-onboarding` | `IMPLEMENTED` | Registration, wizard UI, checkout screen (simulated), domain/org setup. | Individual/Hybrid storage-mode onboarding, real payment checkout, connected E2E test. | Marked IMPLEMENTED despite storage-mode step explicitly returning mode_not_supported for non-org_managed modes. | No (propose `PARTIALLY_IMPLEMENTED`) |
| `control-org-admin` | `IMPLEMENTED` | Control Plane admin dashboard UI and API client. | Isolated org-admin vs private-mailbox isolation test; cleanup of org_search.go:134 fallback. | Undocumented COALESCE default to org_managed in org_search.go:134; live authz matrix unexecuted. | Yes |
| `product-design-system` | `IMPLEMENTED` | App-local components and Tailwind configs. | Current product-wide responsive and accessibility audit. | No unified shared component package (packages/shared is a 6-line README stub). | Yes |
| `api-services` | `IMPLEMENTED` | Core API and service container source code. | Live container secret mounts, DB runtime role, and decomposition of large api-services bucket. | verification-results.json omits seal Go tests; services/api/startup_guard.go (devCandidatePasswords) and services/admin-api/admin-api.exe are unmentioned. | Yes |
| `crypto-worker` | `IMPLEMENTED` | Worker binary source and Compose secret boundaries. | Live internal-key authentication check and Rust test execution. | Host Cargo absent; live worker auth unverified. | Yes |
| `backup-recovery` | `IMPLEMENTED` | Backup/WAL/PITR CLI tooling, scripts, and runbook. | Deduplicating component model, running Go unit tests, and executing isolated restore drill. | Duplicate component overlap with backup-restore; no current test/restore execution. | Yes |
| `private-mailbox-keys` | `PARTIALLY_IMPLEMENTED` | Private mailbox creation, claim, browser unwrap. | Multi-device and recovery/version policy. | CalDAV server-memory MailboxSk unwrap not documented alongside key ownership boundary. | Yes |
| `message-crypto-flows` | `PARTIALLY_IMPLEMENTED` | Draft, Path A, X25519 open, and outbound worker encryption paths. | F-001 inbound X-Wing compatibility resolution. | None. | Yes |
| `service-trust-boundaries` | `IMPLEMENTED` | Core capability and internal-key separation boundaries. | Live container :ro mount verification, replay check, and documenting CalDAV/proxy/tracking boundaries. | Missing key trust-boundary paths (Compose, CalDAV, SSRF proxy, tracking pixel); verification-results.json omits seal Go test passes. | Yes |
| `legacy-org-recovery` | `IMPLEMENTED` | Migration 058 and rejection of org_managed on invitations.go:79 & mailboxes.go:232. | Active fallback/branch code in auth.go:1062, org_search.go:134, onboarding.go:128/549, stale comments, and nullable DB column. | Baseline only mentioned auth.go:1062 and organizations.org_recovery_pk — missed org_search.go:134, onboarding.go:128/549, and invitations.go:627! | No (propose `PARTIALLY_IMPLEMENTED`) |

---

## 6. Component-by-Component Verification Classification Review

| Component | Current Ver | `testRunIds` | `wtMod` | Required to Upgrade Verification | Justified? |
|---|---|---|---|---|---|
| `webmail` | `HISTORICALLY_VERIFIED` | `none` | No | Resolve F-001 and execute an isolated real-login browser E2E with captured output artifact linked in verification-results.json. | No (propose `VERIFICATION_STALE`) |
| `control-plane` | `VERIFICATION_STALE` | `none` | No | Run apps/control-plane test script and isolated browser onboarding/admin journey. | Yes |
| `public-site` | `SOURCE_CONFIRMED` | `none` | No | Run Astro build/typecheck and fix server.mjs /reference/ path handling. | Yes |
| `support-crm` | `VERIFICATION_STALE` | `none` | No | Run admin-api Go tests and isolated Support CRM browser verification. | Yes |
| `billing` | `SOURCE_CONFIRMED` | `none` | No | Implement payment gateway + webhook signature verification and run sandbox tests. | Yes |
| `compose` | `SOURCE_CONFIRMED` | `none` | Yes | Run docker compose config --quiet and inspect rendered secrets in an approved session. | Yes |
| `postgres` | `VERIFICATION_STALE` | `none` | Yes | Verify migration sequence gap 005 is intentional and inspect live persistent DB read-only. | Yes |
| `redis` | `VERIFICATION_STALE` | `none` | No | Fix worktreeModified accuracy and inspect running Redis during core-stack check. | Yes |
| `minio` | `VERIFICATION_STALE` | `none` | Yes | Run TestRetrieveStreamLiveMinIOOptIn against isolated MinIO. | Yes |
| `mail-stack` | `SOURCE_CONFIRMED` | `none` | Yes | Add infra/docker-compose.yml and infra/mailpit to paths; test explicit -WithMail in isolated session. | Yes |
| `migration-tool` | `SOURCE_CONFIRMED` | `none` | Yes | Run go test in tools/byos-migrate and document migration 005 gap. | Yes |
| `identity` | `VERIFICATION_STALE` | `none` | No | Expand documented paths and run isolated auth/session/passkey/2FA tests. | Yes |
| `authorization` | `SOURCE_CONFIRMED` | `none` | No | Record seal Go runs in verification-results.json; audit auth.go:1062; run isolated two-user authz matrix. | Yes |
| `crypto-core` | `VERIFICATION_STALE` | `none` | No | Run cargo test in a container or host Rust toolchain. | Yes |
| `attachment-crypto` | `VERIFICATION_STALE` | `none` | No | Add outbound-worker attachments.rs to paths and run isolated attachment v2 E2E. | Yes |
| `browser-security` | `SOURCE_CONFIRMED` | `none` | No | Add calendar_feed_proxy.go to scope and rerun isolated browser security tests. | Yes |
| `storage-worker-identity` | `BLOCKED` | `none` | Yes | Reclassify impl to PARTIALLY_IMPLEMENTED (provisioning blocker), keep ver=BLOCKED until secret provisioned, migration 077 applied, and tools/storage_worker_db_identity_verify.sql passes on target DB. | Yes |
| `inbound-bridge` | `VERIFICATION_STALE` | `GO-INBOUND-01` | No | Harmonize verification rubric, fix worktreeModified flag, and test under isolated -WithMail. | Yes |
| `mail-router` | `SOURCE_CONFIRMED` | `GO-ROUTER-01` | No | Update verification-results.json with seal runs; resolve F-001 before full inbound E2E. | Yes |
| `outbound-worker` | `HISTORICALLY_VERIFIED` | `none` | No | Run containerized cargo test and document/archive legacy/ Go worker. | Yes |
| `message-api` | `SOURCE_CONFIRMED` | `none` | No | Resolve F-001 and split/document secondary API subsystems. | Yes |
| `html-rendering` | `SOURCE_CONFIRMED` | `none` | No | Rerun tests/browser/test_reading_pane_security_isolation.mjs against isolated stack. | Yes |
| `email-quality` | `VERIFICATION_STALE` | `none` | No | Reframe as evidence artifact (or NOT_APPLICABLE for impl) and fix server.mjs root-relative doc resolution. | Yes |
| `storage-routing` | `SOURCE_CONFIRMED` | `none` | Yes | Record seal test run in verification-results.json; verify against isolated DB after migration 077. | Yes |
| `s3-storage` | `SOURCE_CONFIRMED` | `none` | Yes | Record seal test run; run TestRetrieveStreamLiveMinIOOptIn on isolated MinIO. | Yes |
| `google-drive` | `SOURCE_CONFIRMED` | `none` | No | Fix worktreeModified flag; verify with test Google OAuth credentials when available. | Yes |
| `storage-encryption` | `SOURCE_CONFIRMED` | `WEB-UNIT-01` | Yes | Resolve F-001 and rerun encrypted round trip. | Yes |
| `backup-restore` | `VERIFICATION_STALE` | `none` | No | Merge/distinguish from backup-recovery; decide on C6.8.4 allowlist; fix worktreeModified; run tools/byos-backup go tests. | Yes |
| `go-tests` | `VERIFICATION_STALE` | `GO-INBOUND-01, GO-ROUTER-01, GO-DNS-01` | Yes | Record seal Go test runs in verification-results.json; execute full offline Go suite across all modules. | Yes |
| `rust-tests` | `BLOCKED` | `none` | No | Change implementationStatus from BLOCKED to IMPLEMENTED; retain verificationStatus=BLOCKED until cargo test runs. | Yes |
| `webmail-tests` | `HISTORICALLY_VERIFIED` | `WEB-UNIT-01` | No | Fix TEST_INFRA.md link; clarify test vs test:vitest coverage. | Yes |
| `browser-tests` | `BLOCKED` | `none` | No | Run prioritized browser smoke suite against an approved isolated stack. | Yes |
| `security-tests` | `SOURCE_CONFIRMED` | `WEB-UNIT-01` | Yes | Add tools/c67_*.sql & c661_*.sql to paths; record seal tests in verification-results.json. | Yes |
| `release-acceptance` | `BLOCKED` | `none` | No | Resolve prerequisites and fix broken doc link. | Yes |
| `local-launch` | `SOURCE_CONFIRMED` | `none` | Yes | Add start_dev.ps1 and start_dev.bat to paths; run controlled default startup check. | Yes |
| `dns` | `SOURCE_CONFIRMED` | `GO-DNS-01` | No | Review F-002 defaults and verify on a real staging domain. | Yes |
| `billing-provider` | `NOT_APPLICABLE` | `none` | No | Select provider, implement gateway/webhooks, and test against sandbox. | Yes |
| `oauth-provider` | `BLOCKED` | `none` | No | Reclassify impl to PARTIALLY_IMPLEMENTED (or clarify scope strictly as "external credential config"); keep ver=BLOCKED. | Yes |
| `production-platform` | `NOT_APPLICABLE` | `none` | No | Fix worktreeModified or narrow path; define hosting target when ready. | Yes |
| `monitoring` | `SOURCE_CONFIRMED` | `none` | No | Narrow paths to actual health files; add telemetry when targeting production. | Yes |
| `operations` | `SOURCE_CONFIRMED` | `none` | No | Author operational runbooks prior to production launch. | Yes |
| `webmail-calendar-notes` | `VERIFICATION_STALE` | `none` | No | Separate CalDAV/feed-proxy or expand paths; execute isolated calendar/notes browser journey. | Yes |
| `webmail-settings` | `VERIFICATION_STALE` | `none` | No | Smoke-test all settings tabs in isolated runtime. | Yes |
| `control-onboarding` | `SOURCE_CONFIRMED` | `none` | No | Reclassify impl to PARTIALLY_IMPLEMENTED and clarify storage_mode naming vs post-058 private-mailbox mode. | Yes |
| `control-org-admin` | `SOURCE_CONFIRMED` | `none` | No | Run isolated authz matrix and fix org_search.go:134 legacy default. | Yes |
| `product-design-system` | `VERIFICATION_STALE` | `none` | No | Run automated + visual 375px/a11y audit when UI changes resume. | Yes |
| `api-services` | `SOURCE_CONFIRMED` | `none` | No | Record seal runs in verification-results.json; audit startup_guard.go; verify live startup in isolated stack. | Yes |
| `crypto-worker` | `SOURCE_CONFIRMED` | `none` | No | Run isolated internal-key auth check and containerized cargo test. | Yes |
| `backup-recovery` | `VERIFICATION_STALE` | `none` | No | Consolidate with backup-restore and run tools/byos-backup tests. | Yes |
| `private-mailbox-keys` | `SOURCE_CONFIRMED` | `none` | No | Finalize policy and document CalDAV key-unwrap boundary. | Yes |
| `message-crypto-flows` | `SOURCE_CONFIRMED` | `none` | No | Owner decision on X-Wing envelope format + regression test. | Yes |
| `service-trust-boundaries` | `SOURCE_CONFIRMED` | `none` | Yes | Expand paths; record seal tests; verify live :ro mounts in isolated session. | Yes |
| `legacy-org-recovery` | `SOURCE_CONFIRMED` | `none` | No | Reclassify impl to PARTIALLY_IMPLEMENTED; audit and remove/clarify each legacy reference separately. | Yes |

### Key Verification Rubric Inconsistency Found

- `webmail` has **empty** `verification.testRunIds` and F-001 open, yet is marked `HISTORICALLY_VERIFIED`.
- `inbound-bridge` (`GO-INBOUND-01`), `go-tests` (30+ offline Go tests), `dns` (`GO-DNS-01`), `mail-router` (`GO-ROUTER-01` + 2 C6.9.7 tests), `authorization`, `s3-storage`, `storage-routing`, `api-services`, and `security-tests` all have recorded passing unit tests, yet are rated `VERIFICATION_STALE` or `SOURCE_CONFIRMED`.
- `verification-results.json` still lists only **4 runs (738 total passed)** because the 2026-12-28 offline Go seal runs were pasted into `FINAL_PROJECT_BASELINE.md` without updating structured JSON.

---

## 7. Detailed Analysis of Every Blocked Item

| Component | What Is Blocked | Blocker Type | Still Valid? | Smallest Concrete Unblocker | Evidence of Resolution |
|---|---|---|---|---|---|
| `storage-worker-identity` | Provisioning worker DB login secret + applying migration `077` to persistent DB | **Missing local secret / DB provisioning** *(NOT code missing; NOT capability-key identity)* | **Yes** | Create `infra/secrets/storage_worker_database_url.txt`, apply migration `077`, run `tools/storage_worker_db_identity_verify.sql` | SQL verify output showing `role_storage_worker` non-superuser, column-only `SELECT`, `storage-worker` startup succeeds |
| `rust-tests` | Executing 7 `packages/crypto-core/tests/*.rs` + outbound-worker Cargo tests | **Host toolchain unavailable** (`cargo` missing on PATH; Docker excluded in read-only audit) | **Yes (host only)** | Run `cargo test` in approved container image or install Rust toolchain | Full `cargo test` stdout/exit `0` |
| `browser-tests` | Executing 120+ Puppeteer scripts in `tests/browser/` | **Runtime environment unavailable** (no approved isolated live stack/account in read-only audit) | **Yes (read-only session)** | Launch isolated stack with synthetic test account and run targeted smoke scripts | Saved screenshots in `tests/browser/artifacts/` + exit `0` console output |
| `release-acceptance` | Aggregate release acceptance run | **Composite prerequisite blocker** (`storage-worker-identity`, F-001, Rust tests, browser E2E) | **Yes** | Resolve individual prerequisites sequentially | Passing isolated acceptance matrix |
| `oauth-provider` | Live Google Drive OAuth flow | **External credentials/callback unavailable** (`GOOGLE_DRIVE_CLIENT_ID` / `GOOGLE_DRIVE_REDIRECT_URI`) | **Yes** | Configure test Google OAuth app and isolated callback URL | Successful authorize → callback → token-refresh round trip |

*Distinction preserved:* `storage-worker` **database identity** (`storage_worker_login` / `DATABASE_URL_FILE` / migration `077` — currently `BLOCKED` at provisioning) is completely separate from `storage-worker` **capability verification identity** (public-key-only `storage_capability_public_keys`, zero private signing keys — implemented in source and covered by offline unit tests).

---

## 8. Findings About Stale Verification (16 `VERIFICATION_STALE` Components)

| Component | Area | Impl | Evidence / Reason Stale | Required to Upgrade |
|---|---|---|---|---|
| `control-plane` | `product` | `IMPLEMENTED` | apps/control-plane/src/routes/*, apps/control-plane/package.json (test script present) | Run apps/control-plane test script and isolated browser onboarding/admin journey. |
| `support-crm` | `product` | `IMPLEMENTED` | apps/support-crm/src/components/*, services/admin-api/* | Run admin-api Go tests and isolated Support CRM browser verification. |
| `postgres` | `infrastructure` | `IMPLEMENTED` | infra/postgres/migrations/*.sql (COUNT=76, MISSING_NUMS=5) | Verify migration sequence gap 005 is intentional and inspect live persistent DB read-only. |
| `redis` | `infrastructure` | `IMPLEMENTED` | infra/redis, infra/docker-compose.yml (worktreeModified mismatch) | Fix worktreeModified accuracy and inspect running Redis during core-stack check. |
| `minio` | `infrastructure` | `IMPLEMENTED` | infra/minio, infra/docker-compose.yml, c692_gate_b_stage_d_final_safety_check_c6_9_7_9h1.md | Run TestRetrieveStreamLiveMinIOOptIn against isolated MinIO. |
| `identity` | `security` | `IMPLEMENTED` | services/api/{auth.go,passkeys.go,recovery.go,two_factor.go,devices.go,webauthn_config.go,startup_guard.go} | Expand documented paths and run isolated auth/session/passkey/2FA tests. |
| `crypto-core` | `security` | `IMPLEMENTED` | packages/crypto-core/{src,tests}, packages/crypto/README.md | Run cargo test in a container or host Rust toolchain. |
| `attachment-crypto` | `security` | `IMPLEMENTED` | apps/webmail/src/attachment_crypto.ts, services/api/{attachments.go,outbound_attachments_v2.go}, services/outbound-worker/src/attachments.rs | Add outbound-worker attachments.rs to paths and run isolated attachment v2 E2E. |
| `inbound-bridge` | `email` | `IMPLEMENTED` | services/inbound-bridge/main.go, infra/docker-compose.yml (worktreeModified mismatch), verification-results.json (GO-INBOUND-01) | Harmonize verification rubric, fix worktreeModified flag, and test under isolated -WithMail. |
| `email-quality` | `email` | `IMPLEMENTED` | components.json (email-quality), docs/project-map/explorer/server.mjs:38-41 | Reframe as evidence artifact (or NOT_APPLICABLE for impl) and fix server.mjs root-relative doc resolution. |
| `backup-restore` | `storage` | `IMPLEMENTED` | tools/byos-backup/* (15 test files), components.json (c6_8_4 link), server.mjs | Merge/distinguish from backup-recovery; decide on C6.8.4 allowlist; fix worktreeModified; run tools/byos-backup go tests. |
| `go-tests` | `testing` | `IMPLEMENTED` | services/*/*_test.go, tools/*/*_test.go, verification-results.json | Record seal Go test runs in verification-results.json; execute full offline Go suite across all modules. |
| `webmail-calendar-notes` | `product` | `IMPLEMENTED` | apps/webmail/src/components/{calendar,notes}, services/api/{caldav.go:35,calendar_feed_proxy.go} | Separate CalDAV/feed-proxy or expand paths; execute isolated calendar/notes browser journey. |
| `webmail-settings` | `product` | `IMPLEMENTED` | apps/webmail/src/routes/settings/*.tsx (11 tabs) | Smoke-test all settings tabs in isolated runtime. |
| `product-design-system` | `product` | `IMPLEMENTED` | apps/*/src/components | Run automated + visual 375px/a11y audit when UI changes resume. |
| `backup-recovery` | `infrastructure` | `IMPLEMENTED` | tools/byos-backup/*, scripts/backup_db.ps1, scripts/restore_db.ps1 | Consolidate with backup-restore and run tools/byos-backup tests. |

*Note:* `VERIFICATION_STALE` does **not** mean broken — it means prior evidence is dated, partial, or lacks a current live-stack run.

---

## 9. Missing Components, Responsibilities & Hygiene Gaps

| # | Missing Item / Gap | Repository Location | Classification | Why It Matters |
|---|---|---|---|---|
| 1 | **Local IMAP/SMTP Bridge (Section 19)** | `tools/byos-bridge/main.go` (685 LOC + `imap_fetch_test.go` + `.exe`), `services/api/bridge.go`, `BridgeTab.tsx` | `MISSING_COMPONENT` | Full desktop-client loopback proxy listening on `127.0.0.1:1143` (IMAP) and **`127.0.0.1:1025` (SMTP — port conflict with Mailpit!)**. Absent from `components.json` and `02-service-architecture.mmd`. |
| 2 | **Independent Mailbox Export Tool (Section 24)** | `tools/byos-export/main.go` (186 LOC + `main_test.go` + `.exe`) | `MISSING_COMPONENT` | Raw opaque copy + SHA-256 manifest only; `--mnemonic` explicitly exits `2` (unimplemented decrypted export). Absent from `components.json` and diagrams. |
| 3 | **CalDAV Server (RFC 4791/4918/6764/6578)** | `services/api/caldav.go` (1,855 LOC; 10 routes `/.well-known/caldav`, `/dav/*`) | `MISSING_COMPONENT` | **Major security trust boundary:** `CalDavUser.MailboxSk []byte` (L35) is unwrapped server-side in memory with user password! |
| 4 | **SSRF-Hardened Calendar Feed Proxy** | `services/api/calendar_feed_proxy.go` (275 LOC; `/v1/calendar/feed-proxy`) | `MISSING_COMPONENT` | Blocks RFC1918, loopback, link-local, `169.254.169.254`, IPv6 ULA/link-local; omitted from `browser-security` & `service-trust-boundaries`. |
| 5 | **Email Open-Tracking Pixel Subsystem** | `services/api/tracking.go` (292 LOC; `/v1/mailboxes/{id}/tracking*`) | `MISSING_COMPONENT` | Privacy-sensitive feature storing plaintext `Subject` and `Recipient` alongside 1×1 GIF open tracking. |
| 6 | **Email Import & OAuth Importer** | `services/api/import.go`, `apps/webmail/src/routes/import/OAuthCallback.tsx` (7 routes) | `MISSING_COMPONENT` | External OAuth import flow separate from Google Drive OAuth. |
| 7 | **Aliases & Masked Email Subsystem** | `services/api/aliases.go`, `MaskedEmailTab.tsx` (7 routes) | `MISSING_COMPONENT` | Distinct mailbox privacy feature not tracked in `components.json`. |
| 8 | **Control Plane Test Suite** | `apps/control-plane/package.json` (`test` script) | `MISSING_COMPONENT` | `testing/testing.md` cites "Webmail and control-panel tests", yet no `control-plane-tests` component exists. |
| 9 | **`startup_guard.go` Dev Key Helper** | `services/api/startup_guard.go` (347 LOC) | `MISSING_RESPONSIBILITY` | Contains `devCandidatePasswords` slice (L26–33) and `DeriveEd25519PubkeyFromWrappedSeed`; completely unmentioned in `FINAL_PROJECT_BASELINE.md`. |
| 10 | **Legacy Go Outbound Worker** | `services/outbound-worker/legacy/` (517 LOC + `main_test.go` + `outbound-worker.exe`) | Legacy residue | Deprecated worker with dev DB fallback URI (`legacy/main.go:44`) still sitting next to active Rust worker. |
| 11 | **Compiled Binaries & Tunnel Artifacts** | Root (`api.exe`, `admin-api.exe`, `admin-api.test.exe`, `handlers.test.exe`, `tmp_api_build.exe`, `cloudflared.exe`, `CURRENT_TUNNEL_URL.txt`, `tmp_fix.sql`), `services/admin-api/admin-api.exe`, `tools/*/*.exe`, `byos-backup-linux` | Hygiene / supply-chain gap | Uninventoried executables and tunnel URL artifact in working tree. |
| 12 | **Secondary API Subsystems** | `services/api/{autoreply,snooze,rules,rules_eval,filters,tours,events,profile_photo,org_search,two_factor,devices,webauthn_config,root_rotation,otp_delivery,scheduled_completion,scheduled_path_a_delivery,support_notifications,support_tickets,client_ip,rbac}.go` | Under-scoped in `api-services`/`message-api` | 20 substantial Go modules collapsed silently into generic buckets. |
| 13 | **Support CRM & Public Site Sub-Features** | `DynamicPricingCalculator.tsx`, `DeliveryOperationsConsole.tsx`, `control-plane/src/routes/dashboard/support.tsx`, `public-site/src/pages/{blog,privacy,security,support}.astro` | Under-scoped | Real product surfaces omitted from component summaries. |
| 14 | **Migration Numbering Gap (`005`)** | `infra/postgres/migrations/` (`COUNT=76`, `001..077`) | Documentation omission | Missing migration `005` is undocumented in `FINAL_PROJECT_BASELINE.md` and `data-and-migrations.md`. |
| 15 | **Operational Scripts & Verification SQL Corpus** | `scripts/{deploy-path-a,bootstrap_storage,verify_complete_local_stack}.ps1`, `clean-test-data.ps1`, 15+ `tools/*.sql` | Under-scoped | Only `storage_worker_db_identity_verify.sql` is highlighted; `c67_security_boundary_audit.sql` & `c661_*.sql` omitted. |
| 16 | **Placeholder Shared Packages** | `packages/{crypto,shared,storage}/README.md` | Intentional stubs | 6-line README placeholders — not implemented shared libraries. |

---

## 10. Documentation / Source / Test / Explorer Contradictions

| # | Contradiction | Exact Locations | Impact |
|---|---|---|---|
| 1 | **3 broken `/reference/` links (guaranteed HTTP 404)** | `server.mjs:38-41` vs `components.json` (`TEST_READY.md`, `apps/public-site/REDESIGN_NOTES.md`, `TEST_INFRA.md`) | Clicking those docs in Explorer returns 404 because `server.mjs` blindly prepends `docs/`. |
| 2 | **Flagged report still served by Explorer** | `components.json` (`backup-restore.docs`) includes `docs/controlled_wal_activation_and_first_recovery_chain_c6_8_4_report.md` | Contradicts baseline claim that the 12 flagged reports were excluded from Explorer. |
| 3 | **`verification-results.json` out of sync with baseline seal** | `verification-results.json` (`testCasesPassed: 738`, 4 runs) vs `FINAL_PROJECT_BASELINE.md` Section C (+30 offline Go passes) | Verification Dashboard undercounts tested components and leaves `testRunIds` empty on 6 seal-tested components. |
| 4 | **`worktreeModified` flag mismatches** | False negatives: `redis`, `inbound-bridge`, `google-drive`, `backup-restore`, `release-acceptance`, `production-platform`, `monitoring`; Path mismatches: `mail-stack`, `service-trust-boundaries` | Misleading "Worktree" badges in Explorer UI. |
| 5 | **`07-status-map.mmd` contradicts `components.json`** | `07-status-map.mmd:10-11` says `OAuth: UNKNOWN`, `Deployment: UNKNOWN` vs `components.json` (`BLOCKED`, `NOT_IMPLEMENTED`) | Visual diagram disagrees with live cards/table. |
| 6 | **`areas.json` retains old single-dimension statuses** | `areas.json` (`product`, `infrastructure`, `security`, `email`, `testing` all `IMPLEMENTED_VERIFICATION_STALE`) | Area cards show legacy badges rather than derived dual statuses. |
| 7 | **`backup-restore` vs `backup-recovery` duplicate ownership** | Both map to `tools/byos-backup` in `components.json` | Double-counts backup tooling in the 53-component total. |
| 8 | **Undocumented `org_managed` code beyond `auth.go:1062`** | `org_search.go:134`, `onboarding.go:128,549-558`, `invitations.go:627` | Legacy naming/defaults remain more widespread than baseline states. |
| 9 | **`app.js` dead code & incomplete search index** | `app.js:60` (`parseStatusTable` unused); `app.js:66` (`buildSearchIndex` omits `currentSourceEvidence`, `outstandingIssue`, dual statuses) | Users cannot search by issue ID (`F-001`, `F-002`) or new status labels. |
| 10 | **Historical report naming mismatch** | `c692_compose_capability_enforcement_c6_9_7_5.md` (title `C6.9.7.9`); `c692_compose_capability_enforcement_c6_9_7_9_verification.md` (title `C6.9.7.9A`) | Confuses human readers cross-referencing milestones. |

---

## 11. Security and Architectural Reassessment (Known & Newly Surfaced Items)

| Item | Current Status Justified? | Evidence / Finding | Needed Action / Decision |
|---|---|---|---|
| **F-001** (inbound X-Wing vs Webmail X25519 opener) | **Yes — still OPEN** | `mail-router`, `message-api`, `storage-encryption`, `message-crypto-flows` properly reflect it; **`webmail` should align too** (`message_crypto.ts:245`). | Owner design decision: JSON-envelope inbound storage vs algorithm-aware binary X-Wing opener. |
| **F-002** (dev fallback defaults) | **Yes — still OPEN** | Additional dev fallback DB URIs spotted at `services/api/onboarding.go:562` and `services/outbound-worker/legacy/main.go:44` (values omitted), plus `devCandidatePasswords` in `services/api/startup_guard.go:26-33`. | Security review of all dev defaults before any staging/production exposure. |
| **Legacy `auth.go:1062` + broader residue** | **Under-reported in baseline** | Found `org_search.go:134` (`COALESCE(m.mode, 'org_managed')`), `onboarding.go:128,549-558` (storage-mode hardcode), and `invitations.go:627` (stale comment). | Audit & clean each site separately; distinguish storage mode from mailbox privacy mode. |
| **CalDAV server-side `MailboxSk` unwrap** | **NEW finding (missing from map)** | `services/api/caldav.go:35` holds unwrapped 32-byte mailbox SK in server memory. | Document explicitly in zero-knowledge/trust-boundary docs and verify threat model alignment. |
| **Email open-tracking pixel** | **NEW finding (missing from map)** | `services/api/tracking.go` stores plaintext `Subject` and `Recipient`. | Verify privacy-policy & zero-knowledge alignment. |
| **Bridge vs Mailpit port 1025 collision** | **NEW finding** | `tools/byos-bridge/main.go:23` defaults to `127.0.0.1:1025`, same port as Mailpit local SMTP. | Document conflict when running `-WithMail` alongside local bridge. |
| **Storage-worker DB identity vs capability identity** | **Distinction intact, impl misclassified** | DB identity (`DATABASE_URL_FILE`, migration `077`) is code-complete + provisioning-blocked; capability identity (public-key-only, replay cache, fail-closed) is implemented + offline-tested. | Reclassify `storage-worker-identity` impl to `PARTIALLY_IMPLEMENTED`; keep DB provisioning blocker explicit. |
| **API & mail-router signing separation** | **Yes** | Separate Ed25519 signing keys in Compose and source; live `:ro` mount check unexecuted. | Verify live container mounts in approved isolated session. |
| **Mail-stack containment & `start_dev.ps1 -WithMail`** | **Yes** | `profiles: ["mail"]` on exactly 5 services; `mail-router` core; `COMPOSE_PROFILES` guard present. | Test live script behavior in approved session. |
| **Project Explorer browser UI validation** | **Still `UNTESTED`** | Static `node --check` and HTTP 200 checks exist; no interactive browser click-through or 375px screenshot saved. | Run interactive browser check when authorized. |

---

## 12. Historical Evidence Limitations

- **12 flagged historical reports remain unopened** (C6.8.3, C6.8.4, C6.9.7.9 deployment runtime, C6.9.7.9H runtime, and 8 long base64/hex reports). Zero claims from unopened reports are treated as verified.
- **Note on C6.8.4:** `docs/controlled_wal_activation_and_first_recovery_chain_c6_8_4_report.md` was **not** opened during this audit; it is flagged here solely because its path appears in `components.json` (`backup-restore.docs`), causing `server.mjs` to serve it via `/reference/`.
- Only the **6** previously reviewed reports (`c6_9_7_5`, `c6_9_7_9_verification`, `c6_9_7_9b`, `c6_9_7_9d`, `c6_9_7_9h1`, `c6_9_7_9l`) carry safe recovered historical summaries, and all 6 are static/config-only relative to current runtime.

---

## 13. Proposed Classification Corrections (NOT Applied)

| Component | Current (`impl` / `ver`) | Proposed (`impl` / `ver`) | Supporting Reason | Required Before Applying |
|---|---|---|---|---|
| `webmail` | `IMPLEMENTED` / `HISTORICALLY_VERIFIED` | `PARTIALLY_IMPLEMENTED` / `VERIFICATION_STALE` | F-001 breaks ordinary inbound X-Wing message opening in apps/webmail/src/message_crypto.ts:245; also carries HISTORICALLY_VERIFIED despite having empty verification.testRunIds while webmail-tests/mail-router/go-tests/dns are rated lower. | Resolve F-001 and execute an isolated real-login browser E2E with captured output artifact linked in verification-results.json. |
| `storage-worker-identity` | `BLOCKED` / `BLOCKED` | `PARTIALLY_IMPLEMENTED` / `BLOCKED` | Code (main.go DATABASE_URL_FILE), Compose secret grant, migration 077, SQL verification script, and offline unit test (TestStorageWorkerDatabaseURLRequiresSecretFile, 4 subtests) are ALL implemented. Only local secret-file provisioning and live DB role application are BLOCKED. | Reclassify impl to PARTIALLY_IMPLEMENTED (provisioning blocker), keep ver=BLOCKED until secret provisioned, migration 077 applied, and tools/storage_worker_db_identity_verify.sql passes on target DB. |
| `email-quality` | `IMPLEMENTED` / `VERIFICATION_STALE` | `PARTIALLY_IMPLEMENTED` / `VERIFICATION_STALE` | This is a documentation/acceptance-evidence bucket (tests/, TEST_READY.md), NOT an implemented software component; marking it impl=IMPLEMENTED inflates the implemented-component count. Also TEST_READY.md link 404s via server.mjs. | Reframe as evidence artifact (or NOT_APPLICABLE for impl) and fix server.mjs root-relative doc resolution. |
| `rust-tests` | `BLOCKED` / `BLOCKED` | `IMPLEMENTED` / `BLOCKED` | Test suite SOURCE exists (7 .rs test files in packages/crypto-core/tests/ + outbound-worker Rust tests). Only test EXECUTION (verification) is blocked by missing host cargo — NOT implementation! Directly inconsistent with browser-tests and release-acceptance (both impl=IMPLEMENTED, ver=BLOCKED). | Change implementationStatus from BLOCKED to IMPLEMENTED; retain verificationStatus=BLOCKED until cargo test runs. |
| `oauth-provider` | `BLOCKED` / `BLOCKED` | `PARTIALLY_IMPLEMENTED` / `BLOCKED` | OAuth authorize/callback handlers and state table writes ARE implemented in services/api/storage.go:43-99 (returning 503 if GOOGLE_DRIVE_CLIENT_ID/REDIRECT_URI unset). Only live external OAuth credentials/execution are BLOCKED — identical to google-drive. | Reclassify impl to PARTIALLY_IMPLEMENTED (or clarify scope strictly as "external credential config"); keep ver=BLOCKED. |
| `control-onboarding` | `IMPLEMENTED` / `SOURCE_CONFIRMED` | `PARTIALLY_IMPLEMENTED` / `SOURCE_CONFIRMED` | services/api/onboarding.go:549-558 explicitly rejects Individual and Hybrid storage modes ("coming soon. Only Organization-managed storage is currently supported.") and defaults storage_mode to "org_managed" (L128), plus contains a hardcoded dev DB fallback URI (L562). | Reclassify impl to PARTIALLY_IMPLEMENTED and clarify storage_mode naming vs post-058 private-mailbox mode. |
| `legacy-org-recovery` | `IMPLEMENTED` / `SOURCE_CONFIRMED` | `PARTIALLY_IMPLEMENTED` / `SOURCE_CONFIRMED` | Marking a "removal intent and remaining compatibility references" tracking item as impl=IMPLEMENTED misleadingly implies cleanup is complete! Direct grep found 5 non-test legacy hotspots beyond baseline: auth.go:1062, org_search.go:134 (COALESCE default to org_managed), onboarding.go:128,549-558, invitations.go:627 (stale comment), and root_rotation.go:14 (comment). | Reclassify impl to PARTIALLY_IMPLEMENTED; audit and remove/clarify each legacy reference separately. |

*(Additionally, harmonize `verificationStatus` rubric across `inbound-bridge`, `go-tests`, `mail-router`, `dns`, `security-tests`, and `webmail-tests`, and populate `verification-results.json` with the 2026-12-28 offline Go seal runs.)*

---

## 14. Prioritized List of Genuine Gaps

1. **P0 — Provision `storage-worker-identity` & verify DB ACLs:** Create `infra/secrets/storage_worker_database_url.txt`, apply migration `077`, run `tools/storage_worker_db_identity_verify.sql`.
2. **P0 — Resolve F-001 (X-Wing inbound vs X25519 Webmail opener):** Owner architecture decision before full mail E2E.
3. **P1 — Security & privacy doc/source review:** Review `startup_guard.go` (`devCandidatePasswords`), `caldav.go:35` (server-memory `MailboxSk`), `tracking.go` (plaintext metadata), F-002 dev defaults (`domains.go`, `onboarding.go:562`, `outbound-worker/legacy/main.go:44`), and legacy `org_managed` sites (`auth.go:1062`, `org_search.go:134`, `onboarding.go:128,549`).
4. **P1 — Fix Explorer metadata/server defects:** Fix `server.mjs` non-`docs/` `/reference/` handling (3 broken links), remove/review `c6_8_4` from allowlist, sync `verification-results.json` with seal Go runs, fix `worktreeModified` mismatches, refresh `07-status-map.mmd`, and deduplicate `backup-restore` / `backup-recovery`.
5. **P2 — Inventory genuine missing components:** Add `byos-bridge`, `byos-export`, `caldav`, `calendar-feed-proxy`, `email-tracking`, `email-import`, `aliases-masked-email`, and `control-plane-tests`; document migration `005` gap and `1025` port collision.
6. **P2 — Repo binary & legacy cleanup decision:** Audit committed `.exe` / `byos-backup-linux` / `cloudflared.exe` / `CURRENT_TUNNEL_URL.txt` / `services/outbound-worker/legacy/`.
7. **P3 — Runtime & toolchain verification:** Run containerized `cargo test`, live MinIO opt-in test, isolated browser E2E (including Explorer UI 375px check), and `start_dev.ps1` default vs `-WithMail`.
8. **P3 — Commercial/production readiness (deferred):** Real billing gateway, live Google OAuth app credentials, production IaC/hosting, monitoring/alerting, and runbooks.

---

## 15. Exact Next Actions and Evidence Needed

| Priority | Next Action | Evidence Needed to Close |
|---|---|---|
| 1 | Apply the 7 classification corrections + Explorer bug fixes (separate doc-only commit/task after review). | Clean diff + `node --check` + all `/reference/` links return `200` (except intentionally excluded flagged docs). |
| 2 | Unblock `storage-worker-identity` on local dev DB. | `tools/storage_worker_db_identity_verify.sql` output + healthy `storage-worker` startup log (zero secret values printed). |
| 3 | Make owner decision on F-001 (X-Wing envelope format) and F-002 / `startup_guard.go` / `caldav.go` review. | Recorded decision + targeted regression test. |
| 4 | Run isolated core-stack verification (Go DB suites, MinIO opt-in, two-user authz, live `:ro` secret mounts, Explorer UI browser check). | Raw command output + screenshots in `tests/browser/artifacts/`. |
| 5 | Run containerized `cargo test` for `crypto-core` and `outbound-worker`. | Full `cargo test` output with exit `0`. |

---

## 16. Final Audit Confidence and Unresolved Uncertainties

- **Confidence — HIGH** for: inventory count (53), missing components/tools (`byos-bridge`, `byos-export`, `caldav.go`, `calendar_feed_proxy.go`, `tracking.go`, `startup_guard.go`, `outbound-worker/legacy/`), Explorer/server defects (3 broken links, `c6_8_4` allowlist exposure, stale `verification-results.json`, `worktreeModified` mismatches, `07-status-map.mmd` drift), migration `005` gap, and extra `org_managed` code sites.
- **Confidence — MEDIUM** for: `storage-worker-identity` vs `control-onboarding` proposed `impl` labels (depends on whether the team wants component labels scoped to *code* vs *operational readiness*).
- **Unresolved uncertainties:** Active persistent DB state/ACLs/migration history, live container secret readability, runtime reproduction of F-001, contents of the 12 unopened flagged reports, and interactive browser rendering of the Explorer UI.
