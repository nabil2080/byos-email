# Status and Classification

## Status codes

- `COMPLETED_AND_VERIFIED`: implementation and explicit recent evidence support the stated scope. Never apply to an entire product based only on code or test-file presence.
- `CURRENTLY_VERIFIED` *(dual-dimension `verificationStatus`)*: requires documented, reproducible execution against the **current relevant source revision** (with commit SHA recorded), zero failures in the scoped run, and explicit disclosure of any skipped/ignored tests, aliases, or environment limitations (e.g., unit/ephemeral-DB vs. live production runtime). Does **not** imply production readiness or unexecuted E2E coverage.
- `IMPLEMENTED_VERIFICATION_STALE`: implementation is present and prior evidence exists, but relevant verification is old or not reconfirmed for current state.
- `PARTIALLY_IMPLEMENTED`: meaningful implementation exists, while a stated essential path/capability is absent or incomplete.
- `NOT_IMPLEMENTED`: repository evidence shows no implementation for the stated scope.
- `BLOCKED`: a stated dependency prevents the scoped work or use.
- `UNKNOWN`: evidence is insufficient to classify.

### Dual-dimension Explorer status model (`components.json`)

The Project Explorer tracks two orthogonal fields per record alongside the legacy single-field `status` summary:

- `implementationStatus`: `IMPLEMENTED`, `PARTIALLY_IMPLEMENTED`, `NOT_IMPLEMENTED`, `BLOCKED`, `UNKNOWN`.
- `verificationStatus`: `CURRENTLY_VERIFIED`, `HISTORICALLY_VERIFIED`, `SOURCE_CONFIRMED`, `VERIFICATION_STALE`, `BLOCKED`, `NOT_VERIFIED`, `NOT_APPLICABLE`.

Status applies to the named scope only. Evidence fields below distinguish source, automated test presence, actual test execution, integration, E2E, runtime, and historical evidence.

## Area inventory

| Component / scope | Status | Source present | Tests present | Executed evidence | Integration / E2E / runtime evidence | Historical evidence / notes |
|---|---|---:|---:|---|---|---|
| Webmail product surface | IMPLEMENTED_VERIFICATION_STALE | Yes | Yes, `apps/webmail/src` and `tests/browser` | Not run for this map | Several dated reports; no current login-to-mail journey in this map | TEST_READY and webmail design/refinement reports. |
| Control plane | IMPLEMENTED_VERIFICATION_STALE | Yes | App test runner exists | Not run for this map | Prior control-panel reports, scope-specific | `docs/control_panel_ui_report.md`, billing/onboarding reports. |
| Public site | IMPLEMENTED_VERIFICATION_STALE | Yes | No dedicated site test script observed in package scripts | Not run | Build/runtime not exercised | `apps/public-site/package.json`. |
| Support CRM | IMPLEMENTED_VERIFICATION_STALE | Yes | No test script observed in app package | Not run | Prior support reports only | `docs/support_platform_phase_01_completion_report.md`, related reports. |
| API/auth/organization/message endpoints | IMPLEMENTED_VERIFICATION_STALE | Yes | Go tests present | Not run for this map | Historical API/auth reports; current production-like E2E not re-established | `services/api`; C1–C6 reports. |
| Inbound mail and routing | IMPLEMENTED_VERIFICATION_STALE | Yes | Go tests; SMTP retry integration test file | Not run for this map | Prior pipeline/mail-stack reports | `services/inbound-bridge`, `services/mail-router`. |
| Outbound worker | IMPLEMENTED_VERIFICATION_STALE | Yes | Rust tests present | Not run for this map; host Cargo absent | C6.9.7.11 report records historical shutdown drills | `services/outbound-worker`. |
| Crypto core and WASM | IMPLEMENTED_VERIFICATION_STALE | Yes | Go/Rust/browser test files present | Not run for this map; host Rust unavailable | Historical crypto/API/attachment evidence | `packages/crypto-core`, `crypto`, generated web bindings. |
| Storage routing/provider adapters | PARTIALLY_IMPLEMENTED | Yes | Go storage tests present | Not run for this map | C6.9.7.13 static/package evidence; no current existing DB route test | Explicit mapping and provider code exist. |
| Storage worker DB identity in existing local DB | BLOCKED | Required config exists in code; secret file absent | SQL assertion file exists | No query against existing DB | C6.9.7.15 fixture only | Current persistent DB state is UNKNOWN. |
| C6.9.7.15 synthetic PostgreSQL 16.16 identity fixture | IMPLEMENTED_VERIFICATION_STALE | Yes, recorded commands and report | SQL assertions present | Report records runtime execution on disposable fixture | Runtime evidence is scoped to synthetic DB; test resources cleaned up | `docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md`. |
| Billing/payment integration | PARTIALLY_IMPLEMENTED | UI/API simulation exists | Handler tests may cover local logic | Not run for this map | No real processor integration evidence | Billing source says simulation / production gateway verification required. |
| Real Google Drive OAuth | PARTIALLY_IMPLEMENTED | OAuth and adapter paths exist | Provider-related tests may exist | Not run for this map | No live credentialed integration evidence | Mock provider is available for local use. |
| Production deployment / monitoring | UNKNOWN | Compose/local operational config exists; full production target not established | N/A | No deployment performed | No current prod runtime evidence | Requires target platform/SLO choices. |
| Backup/restore operations | IMPLEMENTED_VERIFICATION_STALE | Tools and procedures exist | Some test/rehearsal evidence in reports | Not run for this map | Prior controlled WAL/restore reports | Role restoration errors have been called out in C6.9.7.15 report. |

## Historical milestone reconciliation

C1.2 through C6 reports should be read as historical evidence, not as an assertion that a whole current product is release-ready. C6.9.7.11 records outbound shutdown testing. C6.9.7.13 documents routing work with verification gaps; C6.9.7.14 documents missing production-like role/secret provisioning; C6.9.7.15 records a synthetic PostgreSQL 16.16 exercise and PUBLIC privilege effects. The prior master audit at `docs/BYOS_MASTER_PROJECT_STATUS_AND_LOCAL_COMPLETION_ROADMAP.md` holds more detail.

## Known blockers and unknowns

- Missing `infra/secrets/storage_worker_database_url.txt`; documented startup requires a dedicated worker login and migration 077 grants.
- The existing persistent PostgreSQL volume/database was not queried; migration sequence, role memberships and ACLs are unknown.
- Current full browser and mail round-trip acceptance has not been run as part of this documentation work.
- No production cloud/deployment target or production service evidence is established.
- The absence of host Cargo/rustc limits host-side Rust test execution in the inspected environment; container-based alternatives need an explicit documented path.

## Evidence rule

A test file is “tests present” only. “Executed evidence” requires a dated command/output or report with exact scope. Integration/E2E/runtime status is separate. A historical run is retained as historical; it is not converted into a current claim. No application tests were run to create this map.

