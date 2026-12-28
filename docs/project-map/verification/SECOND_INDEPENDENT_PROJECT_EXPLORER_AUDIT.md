# BYOS Project Explorer — Second Independent Multi-Model Audit

**Audit date:** 2026-12-28
**Repository:** `F:\Codex\byos-email`
**Branch / HEAD:** `main` / `863b246f7d343a6afcfded39295d48759884491d`
**Mode:** Strictly read-only investigation — **only this new report created**; zero edits to source, tests, infrastructure, migrations, Explorer data, existing reports, Docker resources, databases, secrets, or Git state.

---

## 1. Executive Summary

This second independent audit reviewed **all 58** Explorer records, **all 7** Mermaid diagrams, **all 4** frontend apps, **all 7** backend services, **all 4** Go CLI tools, **all 3** Rust crates, the **unmapped Go `crypto/` package**, **all 13 Dockerfiles**, safe structural `infra/docker-compose.yml` (**19** services), **76** SQL migrations, **26** compiled binaries, and non-excluded historical reports.

**Yes — multiple Rust-like historical verification oversights AND several previously missed source/infra/Explorer defects were discovered.**

| Independent Verdict | Count |
|---|---:|
| `CONFIRMED` | 15 |
| `CONFIRMED_WITH_LIMITATIONS` | 38 |
| `MISCLASSIFIED` | 1 (`control-plane-tests`) |
| `INCORRECT_SCOPE` | 4 (`crypto-core`, `backup-restore`, `backup-recovery`, `api-services`) |
| `INSUFFICIENT_EVIDENCE` | 0 |
| **Total** | **58** |

### Top 10 Most Important New Discoveries
1. **Rust-like oversight #1 — `control-plane-tests` misclassified `NOT_VERIFIED`:** `docs/control_panel_ui_report.md` (`2026-10-17`) and `docs/support_platform_phase_01_completion_report.md` (`2026-10-31`) contain real executed runs of `apps/control-plane/src/run_test.node.js` (8 suites passing; 13 total suites now in runner). It should be `VERIFICATION_STALE`.
2. **Rust-like oversight #2 — Unindexed historical Go test runs:** `c6_7` (`2026-11-24`), `c6_8` (`2026-11-24`), `webmail_settings_and_layout_report.md` (`2026-11-07`), and `security_gap_closure_final_report.md` (`2026-11-01`) record passing `go test` runs for `tools/byos-backup`, `tools/byos-migrate`, `services/admin-api`, `crypto/{core,envelope,hpke}`, and `services/api`.
3. **Orphaned & unexecuted Webmail tests:** `apps/webmail/src/utils/documentExport.test.ts` and `eml_export.test.ts` are **omitted from `run_test.node.js` AND excluded by `vitest.config.ts`**. Five TSX Vitest tests (`ComposeDrawer`, `ErrorBoundary`, `context`, `attachment_upload_pipeline`, `binary_upload`) were **not** executed by `WEB-UNIT-01`.
4. **Unmapped Go `crypto/` package:** `crypto/core`, `crypto/envelope`, and `crypto/hpke` (9 non-test Go files, 7 test files, 2 vector JSON fixtures) are omitted from `crypto-core` (which only lists `crypto/hpke`).
5. **`onboarding.go:625-634` rejects S3 AND Google Drive as "coming soon"** — contradicting the real `GoogleDriveStorage` adapter in `services/storage-worker/main.go:94-193` — plus `simulated` checks at lines `1237, 1306, 1315` and dev MinIO fallback creds at lines `657-658` (values omitted).
6. **`services/api/caldav.go:412-423` deterministic fallback key:** `getEffectiveMailboxKey` falls back to `sha256("byos-caldav-deterministic-key:" + mailboxID)` whenever `BYOS_ENV != "production"` and `len(mailboxSk) != 32`.
7. **`services/api/tracking.go:73-91`:** Unauthenticated `GET /v1/track/{token}` opens a fresh `pgx.Connect` per request (no pool — connection-exhaustion risk note) with a dev DB fallback URI (value omitted).
8. **Infrastructure & Dockerfile defects:** stale `services/outbound-worker/Dockerfile` (Go 1.23); `Dockerfile.rust` copies root `Cargo.lock`, omits `--locked`, exposes `8086`; `inbound-bridge` binds `"25:25"` (all interfaces) under `mail` profile; `api` mounts **6** secrets (incl. `api_database_url`); **7** services lack Docker healthchecks; `storage-worker/Dockerfile` runs `go mod tidy` without `go.sum` or `USER`.
9. **Explorer systemic drift:** **48 stale `dependencies[].knownStatus` entries** still read `"UNKNOWN"` (plus 3 missing pseudo-targets: `go-runtime`, `rust-runtime`, `node-runtime`), and **`CURRENTLY_VERIFIED` is not formally defined in `STATUS_AND_CLASSIFICATION.md`**. 
10. **Expanded binary hygiene count:** **26 compiled binaries** across root (6, incl. 55.4 MB `cloudflared.exe`), `scratch/` (7), `services/` (8), and `tools/` (5).

---

## 2–3. Audit Date, Git HEAD & Initial Worktree State (Preserved)

- **Date:** `2026-12-28` | **Branch / HEAD:** `main` / `863b246f7d343a6afcfded39295d48759884491d` | **Staged:** Empty
- Pre-existing 6 modified tracked files and 9 untracked entries preserved intact.

---

## 4–5. Multi-Model Investigation Assignments & Execution Disclosure

Eight parallel subagents (**Specialists A–G** + **Browser Functional Verifier**) were launched with non-overlapping scopes (plan: `second_audit_plan.md`). **All 8 immediately halted with `RESOURCE_EXHAUSTED (code 429): Individual quota reached`.** No model switching or unauthorized retries were performed.

To finish honestly on `continue`, the **lead model executed Specialists A–H read-only repository, code, infra, documentation, historical-evidence, skeptic, and HTTP/security probes directly**. **Interactive browser rendering (click-through, Mermaid SVG rendering, 375px layout) remains `UNTESTED`** due to browser subagent quota exhaustion.

---

## 6. Actual Repository Inventory

- **Apps (4):** `webmail` (`9c08843`), `control-plane` (`9c08843`), `public-site` (`9c08843`), `support-crm` (`33c0526`).
- **Services (7):** `api`, `admin-api`, `mail-router`, `inbound-bridge`, `storage-worker`, `native-crypto-worker`, `outbound-worker` (+ `legacy/`).
- **Rust crates (3):** `crypto-core/`, `packages/crypto-core/`, `services/outbound-worker/`.
- **Go crypto packages (3 dirs under `crypto/`):** `crypto/core`, `crypto/envelope`, `crypto/hpke` (9 non-test Go files, 7 test files, 2 vector JSON fixtures).
- **CLI tools (4):** `byos-backup`, `byos-migrate`, `byos-bridge`, `byos-export`.
- **Dockerfiles (13)** | **Compose services (19: 14 core + 5 `mail`-profile)** | **Migrations (76 files, `005` missing, `049` blank-DB FK fail)** | **Compiled binaries (26)**.
- **Webmail tests:** `72` in `run_test.node.js`, `5` TSX Vitest-only, `2` orphaned (`documentExport.test.ts`, `eml_export.test.ts`). **Control Plane tests:** `13` in `apps/control-plane/src/run_test.node.js`.

---

## 7. Master Review Table (All 58 Explorer Records)

| Component ID | Implementation Status | Verification Status | Independent Verdict | Evidence Strength | Main Finding | Recommended Action |
|---|---|---|---|---|---|---|
| `webmail` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Core SolidJS UI exists; F-001 scoped defect (message_crypto.ts:245) preserved. New finding: 2 test files (documentExport.test.ts, eml_export.test.ts) are orphaned from BOTH run_test.node.js and vitest.config.ts, and 5 Vitest TSX files were NOT run by WEB-UNIT-01. | Document Vitest vs legacy runner split and fix orphaned test files in a separate test task. |
| `control-plane` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 14 routes exist; storage onboarding contradicts private-mailbox & S3/Drive claims (onboarding.go:549-558,625-634). | Align onboarding docs/UI with actual backend behavior; link historical control-plane runs. |
| `public-site` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 8 Astro pages exist; blog.astro:8 references "Zero-Escrow Storage Interfaces"; no test script or build verification. | Audit marketing claims vs F-001/CalDAV/tracking; run Astro build check. |
| `support-crm` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | UI + admin-api exist; apps/support-crm/src/lib/api.ts:70-76 calls /admin/v1/auth/mock-login on 401 when DEV (gated by IsDevMode() in services/admin-api/main.go:270). | Add admin-api.exe hygiene note and verify mock-login stays disabled in staging/prod. |
| `billing` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | billing.go:357-358 explicitly blocks prod checkout without payment gateway verification. | Keep PARTIALLY_IMPLEMENTED / SOURCE_CONFIRMED. |
| `compose` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 19 services verified structurally: 5 mail-profile, 14 core. New findings: api mounts 6 secrets (incl. api_database_url — earlier summary listed 5); inbound-bridge binds "25:25" (all interfaces, not loopback); 7 services lack healthchecks. | Update baseline/docs to reflect 6 api secrets, "25:25" exposure, and missing healthchecks. |
| `postgres` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 76 migrations (001..077; gap at 005); migration 049 fails on blank DB without pre-seeded org 000...aaa (discovered during Rust ephemeral PG16 run). | Document migration 005 gap and 049 blank-DB FK blocker in data-and-migrations.md. |
| `redis` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Loopback 127.0.0.1:6379, healthcheck true, infra/redis/README.md only. Live daemon uninspected. | Keep IMPLEMENTED / VERIFICATION_STALE. |
| `minio` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Loopback 127.0.0.1:9000/9001, healthcheck true, minio-init core. Live bucket/object state uninspected. | Keep IMPLEMENTED / VERIFICATION_STALE. |
| `mail-stack` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 5 mail-profile services confirmed; infra/postfix/init/10-byos-routing.sh and infra/rspamd/local.d/byos.conf omitted from evidence. inbound-bridge exposes "25:25" on all interfaces. | Add postfix/rspamd config files to paths and note "25:25" binding. |
| `migration-tool` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Historical go test PASS exists in c6_7 (2026-11-24) and c6_8 (2026-11-24) reports (predates 33c0526 on 2026-11-27 by 3 days — missed by prior audit!). | Link c6_7/c6_8 historical runs; change ver to VERIFICATION_STALE or rerun go test. |
| `identity` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Auth/passkey/2FA/device/session/startup_guard files mapped; startup_guard.go devCandidatePasswords helper still needs review. | Run isolated auth/MFA/passkey/recovery E2E. |
| `authorization` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Capability enforcement + prefix checks + rbac.go covered by offline tests. Historical c6_7/c6_8/security_gap_closure runs not linked. Legacy auth.go:1062 still reachable if legacy row existed. | Link historical authz reports; audit/remove auth.go:1062. |
| `crypto-core` | `IMPLEMENTED` | `VERIFICATION_STALE` | `INCORRECT_SCOPE` | `HIGH` | Scope omits Go packages crypto/core and crypto/envelope (9 non-test Go files, 7 test files, 2 vector JSON fixtures — historical PASS 2026-11-07!). Explorer only lists crypto/hpke + Rust crates. | Expand paths to include crypto/ (or add go-crypto component) and link 2026-11-07 Go crypto passes. |
| `attachment-crypto` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Webmail & API v1/v2 modules exist; services/outbound-worker/src/attachments.rs (13/13 unit PASS @ HEAD 863b246f) still missing from paths. | Add services/outbound-worker/src/attachments.rs to paths and attach RUST-OUTBOUND-UNIT-01. |
| `browser-security` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | ReadingPane.tsx DOMPurify/sandbox + security.go + cors.go exist; calendar-feed-proxy SSRF checks are solid (To4, Proxy:nil, pinned dial, redirect check). Live browser check unrun. | Rerun isolated browser HTML isolation & header tests. |
| `storage-worker-identity` | `PARTIALLY_IMPLEMENTED` | `BLOCKED` | `CONFIRMED` | `HIGH` | PARTIALLY_IMPLEMENTED / BLOCKED accurately separates code/mig 077/SQL script/offline DSN test from missing infra/secrets/storage_worker_database_url.txt and live DB apply. Distinct from capability identity. | Provision secret + apply mig 077 + run verify SQL when authorized. |
| `inbound-bridge` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Source exists; Compose binds "25:25" (all interfaces, NOT loopback) when mail profile active — undocumented in baseline. | Document "25:25" binding; test only under isolated -WithMail. |
| `mail-router` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | F-001 (X-Wing wrapper vs X25519 opener) genuinely justifies PARTIALLY_IMPLEMENTED; stays core HTTP; 2 C6.9.7 tests + GO-ROUTER-01 PASS. | Resolve F-001 design decision before inbound E2E. |
| `outbound-worker` | `IMPLEMENTED` | `HISTORICALLY_VERIFIED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Rust worker passed 60/60 unit + 38/38 ephemeral PG16 @ HEAD 863b246f. New findings: services/outbound-worker/Dockerfile is stale Go 1.23; Dockerfile.rust copies root Cargo.lock instead of services/outbound-worker/Cargo.lock, omits --locked, and exposes 8086. | Fix Dockerfile/Dockerfile.rust separately; archive legacy/ Go worker. |
| `message-api` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | F-001 justifies PARTIALLY_IMPLEMENTED. New finding: services/api/outbound.go:1232,1274 inserts empty send_token_hash placeholder bytes; drafts.go:8 notes separate unimplemented scope. | Keep PARTIALLY_IMPLEMENTED; document outbound placeholder nuance. |
| `html-rendering` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | DOMPurify + sandboxed iframe confirmed in ReadingPane.tsx; historical C1.2 closure report has 101 pass markers. | Rerun isolated HTML isolation browser check. |
| `email-quality` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Reframed as evidence_collection — appropriate. Links fixed and C6.8.4 excluded. | Keep evidence_collection kind. |
| `storage-routing` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | Explicit same-org routing implemented (uncommitted worktree) with 5 offline Go tests PASS; live DB routing awaits storage-worker-identity. | Commit C6.9.7.13-15 separately after live DB verification. |
| `s3-storage` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | S3 adapter + capability checks + offline tests PASS. Contradiction: onboarding.go:625-634 rejects non-MinIO providers ("Amazon S3 and Google Drive integrations are coming soon") during onboarding. | Clarify onboarding vs runtime storage-connection capability in docs. |
| `google-drive` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Real GoogleDriveStorage adapter EXISTS in services/storage-worker/main.go:94-193 (googleapis.com v3 upload/list/download) — yet onboarding.go:625-634 blocks Google Drive as "coming soon"! | Document onboarding-vs-adapter contradiction; keep PARTIALLY_IMPLEMENTED. |
| `storage-encryption` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | F-001 justifies PARTIALLY_IMPLEMENTED; offline storage-worker tests PASS. | Resolve F-001 and run live encrypted MinIO round trip. |
| `backup-restore` | `IMPLEMENTED` | `VERIFICATION_STALE` | `INCORRECT_SCOPE` | `HIGH` | Duplicates tools/byos-backup ownership with backup-recovery. Historical c6_7/c6_8 go test PASS (2026-11-24) missed by prior audit (tools/byos-backup last modified 2026-11-27). | Consolidate with backup-recovery or sharply split "backup CLI" vs "DR procedures"; link c6_7/c6_8 runs. |
| `go-tests` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Missed historical evidence (Rust-like!): c6_7 (2026-11-24), c6_8 (2026-11-24), webmail_settings (2026-11-07), and security_gap_closure (2026-11-01) record PASS runs for byos-backup, byos-migrate, admin-api, crypto/{core,envelope,hpke}, and services/api. | Index historical Go runs and clarify which packages are stale vs offline-tested. |
| `rust-tests` | `IMPLEMENTED` | `CURRENTLY_VERIFIED` | `CONFIRMED` | `HIGH` | Independently verified against RUST_TEST_SUITE_COMPLETION_REPORT.md: 3 crates, 4 run IDs, 224 PASS / 222 unique (aliased native-crypto-worker bin confirmed), 0 fail/ignored/skipped @ HEAD 863b246f. Caveat: CURRENTLY_VERIFIED is missing from STATUS_AND_CLASSIFICATION.md! | Add formal CURRENTLY_VERIFIED definition to STATUS_AND_CLASSIFICATION.md. |
| `webmail-tests` | `IMPLEMENTED` | `HISTORICALLY_VERIFIED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | MAJOR test-runner gap: run_test.node.js runs 72 legacy modules, MISSING 7 .test.* files. vitest.config.ts runs 5 TSX files (NOT run by WEB-UNIT-01!), and excludes src/utils/*.test.ts — leaving documentExport.test.ts and eml_export.test.ts orphaned from BOTH runners! | Add separate Vitest run record and wire/reconcile the 2 orphaned utils test files. |
| `browser-tests` | `IMPLEMENTED` | `BLOCKED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 120+ scripts exist; historical runs recorded in c1_2, webmail_settings, control_panel_ui, etc. Current live execution blocked only by absence of approved isolated stack/account. | Keep IMPLEMENTED / BLOCKED (environment gate). |
| `security-tests` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Offline Go C6.9.7 tests + SQL audit scripts exist; historical security_gap_closure_final_report.md (403 pass markers) and c6_7 not linked. | Link historical security reports and run SQL verify scripts on isolated DB. |
| `release-acceptance` | `IMPLEMENTED` | `BLOCKED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Prerequisite-gated aggregate bucket; stale dependencies[].knownStatus entries still read UNKNOWN. | Refresh dependencies[].knownStatus from live metadata. |
| `local-launch` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | start_dev.ps1 (-WithMail, COMPOSE_PROFILES guard) + start_dev.bat + scripts/*.ps1 confirmed; live execution unrun. | Test default startup after storage-worker-identity provisioning. |
| `dns` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | GO-DNS-01 (1 unit test) exists; F-002 dev defaults in domains.go remain open. | Review F-002 defaults; test external DNS on staging domain. |
| `billing-provider` | `NOT_IMPLEMENTED` | `NOT_APPLICABLE` | `CONFIRMED` | `HIGH` | No real payment gateway or webhooks exist. | Keep NOT_IMPLEMENTED / NOT_APPLICABLE. |
| `oauth-provider` | `PARTIALLY_IMPLEMENTED` | `BLOCKED` | `CONFIRMED` | `HIGH` | OAuth handler/state code exists (storage.go:43-99); external credentials absent. | Keep PARTIALLY_IMPLEMENTED / BLOCKED. |
| `production-platform` | `NOT_IMPLEMENTED` | `NOT_APPLICABLE` | `CONFIRMED` | `HIGH` | No cloud IaC or production deployment manifests exist. | Keep NOT_IMPLEMENTED / NOT_APPLICABLE. |
| `monitoring` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Compose shows 7 services have hc=false (api, admin-api, control-plane, webmail, public-site, support-crm, outbound-worker). | Add missing healthcheck summary to monitoring notes. |
| `operations` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 26 compiled binaries discovered across repo (root 6 incl. 55 MB cloudflared.exe, scratch/ 7, services/ 8, tools/ 5) — previously understated. | Record exact binary hygiene inventory; clean/gitignore in separate task. |
| `webmail-calendar-notes` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Frontend modules exist; orphaned documentExport.test.ts affects Notes export verification. | Fix orphaned test wiring and run isolated browser journey. |
| `webmail-settings` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 11 settings tabs + OAuthCallback exist; historical webmail_settings_and_layout_report.md (2026-11-07) reports 663 pass. | Smoke-test critical tabs in isolated runtime. |
| `control-onboarding` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | PARTIALLY_IMPLEMENTED confirmed — even stronger evidence found: onboarding.go:625-634 ALSO rejects S3 & Google Drive ("coming soon"), lines 1237/1306/1315 return "simulated", and lines 657-658 contain dev MinIO fallback creds (values omitted). | Add onboarding.go:625-634,657-658,1237-1315 to component evidence. |
| `control-org-admin` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | 14 routes exist; org_search.go:134 COALESCE defaults NULL m.mode to org_managed. | Run isolated org-admin vs private-mailbox authz check. |
| `product-design-system` | `IMPLEMENTED` | `VERIFICATION_STALE` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | App-local Tailwind components exist; no unified design-system package; packages/shared is a stub. | Audit key views at 375px when UI work resumes. |
| `api-services` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `INCORRECT_SCOPE` | `HIGH` | Combines 59 non-test Go files in services/api + admin-api + mail-router + inbound-bridge (overlapping 4 dedicated components). Also misses mock-login route in admin-api/main.go:297 and 6th secret (api_database_url) on api. | Reframe as umbrella or split admin-api out cleanly; note 6 api secrets and mock-login dev gate. |
| `crypto-worker` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Bin auth tests PASS (RUST-CRYPTO-PKG-01); live container secret mounts unverified; Dockerfile relies on Compose user. | Run live internal-key auth check in isolated stack. |
| `backup-recovery` | `IMPLEMENTED` | `VERIFICATION_STALE` | `INCORRECT_SCOPE` | `HIGH` | Duplicates tools/byos-backup ownership with backup-restore. Historical c6_7/c6_8 go test PASS missed. | Consolidate with backup-restore into one canonical record (or split CLI vs DR drill). |
| `private-mailbox-keys` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | Key lifecycle/recovery/multi-device policy gaps preserved; CalDAV server-memory MailboxSk unwrap cross-referenced. | Finalize multi-device/recovery version policy. |
| `message-crypto-flows` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | F-001 accurately reflected; note 3 distinct crypto implementations exist across Go crypto/, root crypto-core/, and packages/crypto-core/. | Resolve F-001 and clarify canonical crypto package ownership. |
| `service-trust-boundaries` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | Core capability/key separation intact. 04-security-crypto.mmd:57,61 still says admin mock-auth "runtime mode is unknown" (source confirms BYOS_DEV_MODE gate). tracking.go opens a new pgx.Connect per unauthenticated pixel hit (DoS note). | Update 04-security-crypto.mmd and note tracking.go per-request DB connection design. |
| `legacy-org-recovery` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | invitations.go:682-687 unconditionally returns HTTP 403 (stale comment at L626-628 only!). auth.go:1062, org_search.go:134, onboarding.go:128,549-558 remain active legacy code. | Correct baseline note to distinguish 403-hardcoded impersonate handler from active branches. |
| `byos-bridge` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | 685-LOC CLI + API endpoints + BridgeTab.tsx confirmed; port 1025 overlap with Mailpit preserved. | Resolve port 1025 overlap and run tools/byos-bridge go test. |
| `byos-export` | `PARTIALLY_IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | Raw opaque copy + SHA-256 manifest only; --mnemonic exits 2. | Keep PARTIALLY_IMPLEMENTED / SOURCE_CONFIRMED. |
| `caldav` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED_WITH_LIMITATIONS` | `HIGH` | New security-design finding: caldav.go:412-423 getEffectiveMailboxKey falls back to deterministic sha256("byos-caldav-deterministic-key:" + mailboxID) whenever BYOS_ENV != "production" and len(mailboxSk) != 32! | Document deterministic non-prod fallback key in CalDAV review notes alongside server-memory MailboxSk unwrap. |
| `calendar-feed-proxy` | `IMPLEMENTED` | `SOURCE_CONFIRMED` | `CONFIRMED` | `HIGH` | Verified strong SSRF controls in calendar_feed_proxy.go:50-159 (To4 IPv4-mapped IPv6 check, Proxy:nil, pinned dial to ips[0], redirect cap 5 + scheme/host/DNS check). | Run calendar_feed_proxy_test.go in isolated test run. |
| `control-plane-tests` | `IMPLEMENTED` | `NOT_VERIFIED` | `MISCLASSIFIED` | `HIGH` | RUST-LIKE OVERSIGHT! Marked NOT_VERIFIED even though docs/control_panel_ui_report.md (2026-10-17) and docs/support_platform_phase_01_completion_report.md (2026-10-31) contain real executed runs of apps/control-plane/src/run_test.node.js (8 suites; 13 total suites now in runner — 5 newer suites unexecuted historically). | Reclassify verificationStatus from NOT_VERIFIED -> VERIFICATION_STALE and link both historical reports! |

---

## 8–9. Proposed Classification Corrections (NOT Applied)

| Component ID | Current (`impl` / `ver`) | Proposed (`impl` / `ver`) | Evidence |
|---|---|---|---|
| `control-plane-tests` | `IMPLEMENTED` / `NOT_VERIFIED` | `IMPLEMENTED` / `VERIFICATION_STALE` | Executed runs in `docs/control_panel_ui_report.md` (2026-10-17) & `docs/support_platform_phase_01_completion_report.md` (2026-10-31); runner grew from 8 to 13 suites. |
| `crypto-core` | `IMPLEMENTED` / `VERIFICATION_STALE` | Expand scope (add `crypto/`) | `crypto/core` and `crypto/envelope` omitted; `2026-11-07` Go crypto tests PASS. |
| `backup-restore` & `backup-recovery` | Dual `IMPLEMENTED` / `VERIFICATION_STALE` | Deduplicate / split scope | Both claim `tools/byos-backup`; historical `c6_7`/`c6_8` runs (2026-11-24) unindexed. |
| `api-services` | `IMPLEMENTED` / `SOURCE_CONFIRMED` | Narrow scope (split `admin-api`) | Overlaps 4 dedicated components; omits `admin-api/main.go:297` mock-login & 6th `api` secret. |

---

## 10. Historical Evidence Discoveries (Rust-Like Omissions)

| Ecosystem / Package | Historical Report | Date | Recorded Result | Drift vs. Latest Git Commit |
|---|---|---|---|---|
| `apps/control-plane` (`run_test.node.js`) | `control_panel_ui_report.md`, `support_platform_phase_01_completion_report.md` | 2026-10-17, 2026-10-31 | 8 suites PASS (146 assertions) | Stale (`9c08843` 2026-12-04; now 13 suites) |
| `tools/byos-backup` | `c6_7_report.md`, `c6_8_report.md` | 2026-11-24 | `go test` PASS | Stale by 3 days (`33c0526` 2026-11-27) |
| `tools/byos-migrate` | `c6_7_report.md`, `c6_8_report.md` | 2026-11-24 | `go test` PASS | Stale by 3 days (`33c0526` 2026-11-27) |
| `services/admin-api` | `c6_7_report.md`, `c6_8_report.md` | 2026-11-24 | `go test` PASS | Stale (`9c08843` 2026-12-04) |
| `crypto/{core,envelope,hpke}` | `webmail_settings_and_layout_report.md` | 2026-11-07 | PASS (`0.698s`, `0.689s`, `0.911s`) | Prior to `9c08843` |
| `services/api` | `c6_7`, `c6_8`, `security_gap_closure_final_report.md`, `webmail_settings` | 2026-11-01 to 2026-11-24 | Multiple PASS runs | Stale (`9c08843` 2026-12-04) |
| `apps/webmail` | `email_html_isolation_release_c1_2_final_closure_report.md`, `webmail_settings` | 2026-11-07 to 2026-11-14 | Legacy runner `663+` pass | Superseded by `WEB-UNIT-01` (735 pass, 2026-12-28) |

---

## 11. Test Coverage & Verification Gaps

- **2 orphaned Webmail tests:** `documentExport.test.ts` and `eml_export.test.ts` (neither runner executes them).
- **5 Vitest-only TSX tests not run by `WEB-UNIT-01`:** `ComposeDrawer`, `ErrorBoundary`, `context`, `attachment_upload_pipeline`, `binary_upload`.
- **`services/api/outbound.go:1232,1274`:** empty `send_token_hash` placeholder bytes.
- **`packages/crypto-core/src/bin/crypto-client.rs`:** 0 unit tests; `rustfmt` unavailable in cached image.

---

## 12. New Missing Component & Responsibility Discoveries

| # | Missing Item | Path | Kind | Why It Matters |
|---|---|---|---|---|
| 1 | Go `crypto/core` & `crypto/envelope` | `crypto/core/*`, `crypto/envelope/*` | Missing subcomponent | Active Go crypto code + 7 tests + 2 vector JSON fixtures omitted from `crypto-core`. |
| 2 | `outbound-worker/src/attachments.rs` | `services/outbound-worker/src/attachments.rs` | Missing path ref | 13 unit tests omitted from `attachment-crypto`. |
| 3 | Postfix/Rspamd configs | `infra/postfix/init/10-byos-routing.sh`, `infra/rspamd/local.d/byos.conf` | Missing config ref | Actual mail-stack configs omitted from `mail-stack`. |
| 4 | `admin-api` as dedicated record | `services/admin-api/` | Scope split candidate | Currently buried inside `support-crm` + `api-services`; owns mock-login dev gate. |
| 5 | Orphaned Webmail utils test files | `apps/webmail/src/utils/{documentExport,eml_export}.test.ts` | Test gap | Neither test runner executes them. |
| 6 | Compiled binaries (26 total) | `scratch/*.exe`, `cloudflared.exe`, etc. | Hygiene gap | Larger footprint than previously documented. |

---

## 13. Source / Documentation Contradictions

1. `onboarding.go:625-634` rejects S3 & Google Drive as "coming soon" vs real `GoogleDriveStorage` adapter (`services/storage-worker/main.go:94-193`).
2. `invitations.go:626-628` stale comment vs lines `682-687` hard-returning HTTP `403`.
3. `STATUS_AND_CLASSIFICATION.md` omits `CURRENTLY_VERIFIED` even though `components.json`, `app.js`, `07-status-map.mmd`, and `FINAL_PROJECT_BASELINE.md` use it.
4. `components.json` contains **48 stale `dependencies[].knownStatus: "UNKNOWN"`** entries + 3 missing pseudo-targets.
5. `04-security-crypto.mmd:57,61` says admin mock-auth "runtime mode is unknown" vs confirmed `BYOS_DEV_MODE` gate (`admin-api/main.go:270,306-308`).
6. `MASTER_INDEX.md:19` still cites `49 grouped subarea entries`; `EVIDENCE_REGISTER.md:44` & `UNKNOWN_INVENTORY.md:62` still list `rust-tests: BLOCKED`; `BATCH_1_RECONCILIATION_REPORT.md:34` cites `738`.
7. Earlier baseline summary listed 5 secrets on `api` — actual Compose grants **6** (`api_database_url` omitted).
8. `services/outbound-worker/Dockerfile` (Go 1.23) is stale vs active `Dockerfile.rust`.

---

## 14. Security & Privacy Review Findings (No Code Modified)

- **`services/api/caldav.go:412-423` (NEW):** deterministic `sha256("byos-caldav-deterministic-key:" + mailboxID)` fallback when `BYOS_ENV != "production"` and `len(mailboxSk) != 32`.
- **`services/api/tracking.go:73-91` (NEW):** unauthenticated `GET /v1/track/{token}` opens fresh `pgx.Connect` per request + dev DB fallback URI (value omitted).
- **`services/api/onboarding.go:657-658` (NEW):** dev MinIO fallback credential literals inside `BYOS_DEV_MODE == "1"` branch (values omitted — add to **F-002**).
- **`infra/docker-compose.yml:332` (NEW):** `inbound-bridge` binds `"25:25"` on all interfaces under `mail` profile.
- **`services/admin-api/main.go:167-220,269-280`:** mock WebAuthn & `mock-login` gated by `IsDevMode()`; `support-crm/src/lib/api.ts:70` gated by `import.meta.env?.DEV`.
- **`services/api/calendar_feed_proxy.go:50-159` (Positive):** handles IPv4-mapped IPv6 (`To4()`), disables env proxy, pins dial to `ips[0]`, caps redirects at 5.
- **`services/api/invitations.go:682-687` (Positive):** unconditionally returns HTTP `403`.
- **`F-001`, `F-002`, `auth.go:1062`, `startup_guard.go`, `caldav.go:35`:** still open, unchanged.

---

## 15. Infrastructure Discrepancies

- Stale `services/outbound-worker/Dockerfile` (Go 1.23); `Dockerfile.rust` copies root `Cargo.lock`, omits `--locked`, exposes `8086`.
- `services/storage-worker/Dockerfile` runs `go mod tidy` (no `go.sum`) and lacks non-root `USER`.
- 7 services lack Docker healthchecks (`api`, `admin-api`, `control-plane`, `webmail`, `public-site`, `support-crm`, `outbound-worker`).
- `inbound-bridge` `"25:25"` all-interface binding (when `mail` profile active); `public-site` `depends_on: [control-plane]`.
- Blank-DB migration `049` fails without pre-seeded org `000...aaa`.

---

## 16. Explorer Functional Validation (HTTP + Security Probes, Port `4191` — Stopped)

```text
root => HTTP 200 | components => HTTP 200 | areas => HTTP 200 | diagrams => HTTP 200 | vr => HTTP 200 | baseline => HTTP 200
c684_exact => HTTP 404 | c684_UPPER => HTTP 404 | c684_dot => HTTP 404 | c684_enc => HTTP 404
traversal_dotdot => HTTP 404 | secrets_probe => HTTP 404 | map_traversal => HTTP 404
ALL_ALLOWLIST_DOCS=63 NON_200=0 | DIAGS_CHECKED=7
```
- Interactive browser rendering (click-through, filters, Mermaid SVG rendering, 375px layout): **`UNTESTED`** (browser subagent hit quota `429`).

---

## 17–19. Worktree Metadata, Skeptic Corrections & Limitations

- Direct `worktreeModified` flags (`10` records) remain accurate; `48` `dependencies[].knownStatus` fields are stale.
- **Skeptic correction #1:** `invitations.go` admin impersonation is **hard-blocked `403`** despite stale comment.
- **Skeptic correction #2:** `calendar_feed_proxy.go` **does** handle IPv4-mapped IPv6 and DNS rebinding.
- **Skeptic confirmation:** `control-plane-tests` `NOT_VERIFIED` **is** a genuine repeat of the `rust-tests` oversight.
- All **12** excluded historical reports remained unopened.

---

## 20–22. Prioritized Unresolved Work, Confidence & Recommended Next Actions

1. **P0:** Provision `storage-worker-identity` (`infra/secrets/storage_worker_database_url.txt`, migration `077`, verify SQL) & decide **F-001**.
2. **P1:** Review **F-002** (incl. `onboarding.go:657-658`), `caldav.go:35,412-423`, `tracking.go:73-91`, `startup_guard.go`, legacy `org_managed`, and `inbound-bridge` `"25:25"` binding.
3. **P2:** Apply small doc-only Explorer cleanup (`control-plane-tests` -> `VERIFICATION_STALE`, define `CURRENTLY_VERIFIED`, refresh 48 `dependencies[].knownStatus`, add `crypto/` & `attachments.rs`, deduplicate `backup-restore`/`backup-recovery`, link historical Go runs, update `04-security-crypto.mmd`).
4. **P2:** Fix orphaned Webmail tests (`documentExport`, `eml_export`), record Vitest run, fix `outbound-worker/Dockerfile{,.rust}`, `storage-worker/Dockerfile`, and migration `049`.
5. **P3:** Interactive Explorer browser check (375px + Mermaid), live stack E2E, `byos-bridge`/Mailpit port `1025` overlap, 26 compiled binaries cleanup, and deferred commercial/production work.

- **Confidence:** **HIGH** for all source line citations, historical report matches, orphaned test discoveries, Compose structural scan, 48 stale dependency statuses, and HTTP/denylist probe outputs. **LOW/NO evidence** for interactive browser rendering, live container state, active DB ACLs, and the 12 excluded reports.
