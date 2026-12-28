# Project-Wide Evidence Register

> **Reconciliation note (2026-12-28):** This register has been reconciled with [RUST_TEST_SUITE_COMPLETION_REPORT.md](RUST_TEST_SUITE_COMPLETION_REPORT.md), [SECOND_INDEPENDENT_PROJECT_EXPLORER_AUDIT.md](SECOND_INDEPENDENT_PROJECT_EXPLORER_AUDIT.md), and [SECOND_AUDIT_RECONCILIATION.md](SECOND_AUDIT_RECONCILIATION.md). The canonical baseline now covers **58** Explorer records and **11** non-overlapping baseline/current runs (**992** passed, **103** subtests, **1** skipped, **0** failed), plus **6** separately indexed `historicalRuns` (`countedInCurrentTotals: false`). Original pre-investigation counts (53 records / 25 `UNKNOWN`) are preserved below as historical baseline context.

## Baseline and inventory evidence

The pre-investigation repository state is captured in [UNKNOWN_INVENTORY.md](UNKNOWN_INVENTORY.md). The structured inventory and item plans are [unknown-inventory.json](data/unknown-inventory.json) and [verification-plan.json](data/verification-plan.json). The original counts are 0 `UNKNOWN` area records and 25 `UNKNOWN` component records across 7 areas, 53 components, and 7 diagrams.

The exact original `git status --short --branch` output is included in the inventory report. All pre-existing modified and untracked paths remain present. Current status changes are restricted to the Project Explorer component metadata under `docs/project-map/`.

## Executed test runs

The files linked below contain the full captured terminal output for each command. Output is kept in the repository and contains synthetic test data only.

| Run ID | Scope | Command | Result counts | Raw output |
|---|---|---|---:|---|
| `WEB-UNIT-01` | Existing Webmail unit runner | `npm.cmd test` in `apps/webmail` | 735 checks reported passed, 0 failed | [webmail-unit-output.txt](evidence/webmail-unit-output.txt) |
| `GO-INBOUND-01` | SMTP address normalization | `go test . -run '^TestNormalizeSMTPAddress$' -count=1` in `services/inbound-bridge` | 1 selected test, 0 failed | [inbound-bridge-unit-output.txt](evidence/inbound-bridge-unit-output.txt) |
| `GO-ROUTER-01` | Message-ID normalization | `go test . -run '^TestPhase1_MessageID_CasePreservationAndCleaning$' -count=1` in `services/mail-router` | 1 selected test, 0 failed | [mail-router-unit-output.txt](evidence/mail-router-unit-output.txt) |
| `GO-DNS-01` | DNS record construction | `go test . -run '^TestBuildExpectedDNSRecords$' -count=1` in `services/api` | 1 selected test, 0 failed | [api-dns-unit-output.txt](evidence/api-dns-unit-output.txt) |

For the three Go runs, the process used `GOPROXY=off` and `GOTOOLCHAIN=local`; no dependency download or service connection was requested. The Webmail run uses synthetic/in-memory unit fixtures. It does not represent browser or service integration.

Two ad hoc Webmail runner invocations failed before invoking tests because the one-line TypeScript command used a CommonJS evaluation mode for a WebAssembly import. The repository's existing runner then executed successfully. These invocation errors are not counted as test assertions.

The Webmail output includes simulated failure logs from assertions that test fail-closed behavior, plus one background relative-URL warning in the Node test environment. The runner's final summary is in the linked full output file.

## Per-component evidence and current outcome

| ID | Current outcome | Current source references | Historical references or limitation |
|---|---|---|---|
| `compose` | `IMPLEMENTED_VERIFICATION_STALE` | `infra/docker-compose.yml` | No Docker daemon or service lifecycle operation was used. |
| `postgres` | `IMPLEMENTED_VERIFICATION_STALE` | `infra/postgres/migrations/`, `tools/byos-migrate/` | C6.9.7.15 documents isolated PostgreSQL identity work; it is not a current full-stack database run. |
| `redis` | `IMPLEMENTED_VERIFICATION_STALE` | `infra/redis/`, `infra/docker-compose.yml` | C6.9.2J recovery report exists; no current service state was queried. |
| `minio` | `IMPLEMENTED_VERIFICATION_STALE` | `infra/minio/`, `infra/docker-compose.yml`, `services/storage-worker/` | C6.9.7.9F containment report exists; no current provider round trip was run. |
| `mail-stack` | `IMPLEMENTED_VERIFICATION_STALE` | `infra/postfix/`, `infra/rspamd/`, `services/inbound-bridge/`, `services/outbound-worker/` | Optional service profile exists; no SMTP round trip was run. |
| `migration-tool` | `IMPLEMENTED_VERIFICATION_STALE` | `tools/byos-migrate/`, `infra/postgres/migrations/` | No migration command was invoked. |
| `inbound-bridge` | `IMPLEMENTED_VERIFICATION_STALE` | `services/inbound-bridge/`, `infra/docker-compose.yml` | `GO-INBOUND-01` covers address normalization only; SMTP integration was not run. |
| `mail-router` | `PARTIALLY_IMPLEMENTED` | `services/mail-router/main.go`, `packages/crypto-core/src/lib.rs` | `GO-ROUTER-01` covers message-ID normalization only. F-001 documents the ordinary X-Wing incompatibility. |
| `message-api` | `PARTIALLY_IMPLEMENTED` | `services/api/messages.go`, `apps/webmail/src/message_crypto.ts`, `apps/webmail/src/App.tsx` | F-001 documents the retrieval-to-opener mismatch. No DB-backed body request was run. |
| `html-rendering` | `IMPLEMENTED_VERIFICATION_STALE` | `apps/webmail/src/components/ReadingPane.tsx`, `apps/webmail/src/composer_sanitizer.ts` | Unit run is not a real-browser rendering journey; historical browser report was not repeated. |
| `email-quality` | `IMPLEMENTED_VERIFICATION_STALE` | `tests/`, `TEST_READY.md` | Historical email pipeline report exists; no current SMTP-to-mailbox acceptance journey was run. |
| `s3-storage` | `IMPLEMENTED_VERIFICATION_STALE` | `services/storage-worker/`, `infra/minio/` | C6.9.7.13 includes local tests; no live provider was contacted. |
| `storage-encryption` | `PARTIALLY_IMPLEMENTED` | `services/storage-worker/`, `packages/crypto-core/`, `apps/webmail/src/message_crypto.ts` | Synthetic crypto tests ran, but ordinary stored inbound X-Wing is not covered by them; see F-001. |
| `go-tests` | `IMPLEMENTED_VERIFICATION_STALE` | 115 Go test files across the inspected `services/` and `tools/` paths | Three targeted pure tests ran; no full Go suite was run. |
| `rust-tests` | `COMPLETED_AND_VERIFIED` (`CURRENTLY_VERIFIED`) | `crypto-core`, `packages/crypto-core`, `services/outbound-worker` | Reconciled @ HEAD `863b246f` via Docker `rustlang/rust:nightly-slim` (`--locked --offline`): 224 passed / 222 unique (0 failed, 0 ignored, 0 skipped), incl. 38 ephemeral PG16 integration tests. See [RUST_TEST_SUITE_COMPLETION_REPORT.md](RUST_TEST_SUITE_COMPLETION_REPORT.md). |
| `webmail-tests` | `IMPLEMENTED_VERIFICATION_STALE` (`VERIFICATION_STALE`) | `apps/webmail/package.json`, `apps/webmail/src/run_test.node.js` (72 modules), `apps/webmail/vitest.config.ts` | `WEB-UNIT-01` ran 735 assertions across 72 legacy modules only; 5 Vitest-only TSX files were NOT executed, and 2 utils files (`documentExport.test.ts`, `eml_export.test.ts`) are orphaned from BOTH runners. |
| `control-plane-tests` | `IMPLEMENTED_VERIFICATION_STALE` (`VERIFICATION_STALE`) | `apps/control-plane/package.json`, `apps/control-plane/src/run_test.node.js` (13 suites) | Reclassified from `NOT_VERIFIED`: historical runs exist in `docs/control_panel_ui_report.md` (8 suites, 146 pass, committed `2026-10-18`) and `docs/support_platform_phase_01_completion_report.md` (12 suites, 172 pass, committed `2026-11-01`). `client.test.ts` has no indexed run; predates `9c08843` (`2026-12-04`). |
| `browser-tests` | `IMPLEMENTED_VERIFICATION_STALE` | `tests/browser/` | No authenticated application target or account was used. |
| `security-tests` | `IMPLEMENTED_VERIFICATION_STALE` | security-focused Go and Webmail test paths | Webmail unit checks ran; dynamic scans and service-backed suites did not. |
| `release-acceptance` | `IMPLEMENTED_VERIFICATION_STALE` | `TEST_READY.md`, `TEST_INFRA.md`, `tests/` | Aggregate release acceptance was not run because it can involve service, database, and browser state. |
| `local-launch` | `IMPLEMENTED_VERIFICATION_STALE` | `scripts/`, `infra/docker-compose.yml`, `docs/05-local-dev-start.md` | No BYOS service was started. |
| `dns` | `IMPLEMENTED_VERIFICATION_STALE` | `services/api/domains.go`, `apps/control-plane/src/` | `GO-DNS-01` covers record construction only; no external DNS lookup or provider change was performed. |
| `oauth-provider` | `BLOCKED` | `services/api/storage.go`, `apps/control-plane/src/` | Live provider execution was not attempted; no external credentials or callback target were used. |
| `production-platform` | `NOT_IMPLEMENTED` | Local `infra/` and `scripts/` paths were inspected | No production platform manifests or operational target were found in the inspected repository paths. |
| `monitoring` | `PARTIALLY_IMPLEMENTED` | `infra/docker-compose.yml`, `services/api/`, `services/mail-router/`, `services/storage-worker/` | Health endpoints and Compose checks exist; no monitoring backend or alerting target was found in inspected paths. |
| `operations` | `PARTIALLY_IMPLEMENTED` | `scripts/backup_db.ps1`, `scripts/restore_db.ps1`, `tools/byos-backup/` | Backup/restore and lifecycle commands were not executed; production ownership and runbooks remain unestablished. |

Machine-readable records, current statuses, run IDs, limitations, and blockers are in [verification-results.json](data/verification-results.json). The Explorer component records link back to source and historical documents.

## Findings

- [F-001](crypto-compatibility-investigation.md): ordinary stored inbound messages encrypted with a non-empty mailbox X-Wing public key follow a binary wrapped-key path that Webmail opens as X25519 HPKE. This is a compatibility finding; no remediation was made.
- [F-002](CONFIRMED_FINDINGS.md#f-002--source-inspection-emitted-development-fallback-credential-values): two inspection outputs emitted existing local-development fallback values. They are omitted from all artifacts. No production credentials or customer data were accessed.

## Not executed

The following remain untested and require these exact safe steps before a future execution:

- **PostgreSQL, Redis, MinIO, SMTP, Compose, and migration integration:** identify and preflight a named disposable environment; verify IDs, mounts, ports, network isolation, and synthetic-only data; run each plan item against that isolated target; capture output before cleanup; recheck identities before removing only those resources.
- **Rust tests:** make the approved local Rust toolchain available, then run the relevant package test command against synthetic fixtures with network dependency retrieval disabled.
- **Browser tests and HTML isolation:** start only an explicitly isolated local app target with synthetic accounts, use the real app login flow, exercise the relevant user path, capture network/storage/console state, and save screenshots under `tests/browser/artifacts/`.
- **Google Drive OAuth and real DNS:** use a dedicated test provider account and approved callback/domain; no production credentials or live DNS changes are permitted.
- **Production platform, monitoring, and operational recovery:** remain source-only until a production-like non-customer environment and explicit operation-specific approval exist.

No database, Docker resource, production service, external provider, or user account was touched in this audit.
