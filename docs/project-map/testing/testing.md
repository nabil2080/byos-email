# Testing and Quality

## Purpose

Catalog available test types and distinguish test artifacts from executed evidence.

## Responsibilities

Provide unit/component, service/API, crypto, integration, browser/E2E, security, accessibility, performance/failure and release acceptance evidence.

## Features and subcomponents

- Go tests across API/admin/router/storage/inbound packages.
- Rust tests in crypto core and outbound worker.
- Webmail custom runner, Vitest configuration, app test files; control-plane runner.
- Browser scripts under `tests/browser`; older procedural smoke scripts.
- SQL assertion tools, disposable Compose configurations, test fixtures and release/milestone reports.
- Security/authorization, SMTP retry, migration, storage routing, crypto and UI accessibility test families.

## Relevant repository paths

`services/**/**/*_test.go`, `packages/crypto-core/tests`, Rust source tests, `apps/webmail/src/**/*.test.*`, `apps/control-plane/src`, `tests`, `tools/storage_worker_db_identity_verify.sql`, app package manifests, `TEST_READY.md`, `TEST_INFRA.md`, `docs/c692_api_test_suite_reliability_c6_9_2z_report.md`.

## Related applications and services

Tests target each service/app, PostgreSQL migration and privilege behavior, SMTP stack, local MinIO, browser and cryptographic WASM. Full integration tests require isolated dependencies and explicit service safety.

## Dependencies and connections

Go toolchain for Go tests; Dockerized `rustlang/rust:nightly-slim` (host Cargo/rustc absent) for Rust tests; Node/npm and app dependencies for frontend; Chrome for browser scripts; isolated PostgreSQL/MinIO/SMTP for integration. **Reconciliation note (2026-12-28):** All 3 Rust crates (`crypto-core`, `packages/crypto-core`, `services/outbound-worker`) are `CURRENTLY_VERIFIED` @ HEAD `863b246f` (224 passed / 222 unique; see [RUST_TEST_SUITE_COMPLETION_REPORT.md](../verification/RUST_TEST_SUITE_COMPLETION_REPORT.md)). `apps/webmail/src` contains 79 `.test.*` files: 72 in `run_test.node.js` (`WEB-UNIT-01`), 5 Vitest-only TSX files, and 2 orphaned utils files (`documentExport.test.ts`, `eml_export.test.ts`) excluded from both runners. `apps/control-plane/src/run_test.node.js` contains 13 suites (historically 8 executed in `control_panel_ui_report.md` and 12 in `support_platform_phase_01_completion_report.md`). A command that starts or modifies services needs explicit task authorization and is outside this map task.

## Existing implementation

Test files and runners are broad: the repository has Go service tests, Rust crypto/outbound tests, webmail TS tests, browser scripts, SQL assertions and historical reports. App manifests show test scripts for webmail/control-plane, but no test scripts for public-site/support CRM. This inventory does not represent a test run.

## Existing design and architectural decisions

`TEST_READY.md` and `TEST_INFRA.md` describe browser acceptance and tooling. Historical reports sometimes show raw execution output; preserve test date, command, runtime environment and scope. Prior master audit recorded older UI acceptance items as awaiting implementation; current source differs in some areas, so re-run only when authorized in a test task.

## Available testing evidence

Evidence includes dated release reports, runtime smoke reports, C6.9.7.11 shutdown report, and C6.9.7.15 isolated PostgreSQL report. The latter has fixture SQL output and resource cleanup evidence. No full application test suite was run for the map. Source files/tests are present but current execution status is unknown unless a report provides scoped raw evidence.

## Known limitations and issues

Evidence is spread across hundreds of reports and may be stale or contradictory. Browser scripts can rely on machine-specific Chrome and local services. Host Rust test execution is unavailable without toolchain or a documented container path. API unit success cannot replace real-login browser or end-to-end email journeys.

## Unverified assumptions

Current test pass rates, flaky tests, integration coverage, test isolation, full accessibility status, performance under load and restored-environment acceptance are unknown.

## Future improvement ideas

Create a concise test catalog that links suites to features and current evidence; provide safe disposable integration commands; define core local acceptance and release acceptance separately; retain raw commands/output and do not modify assertions to force a pass.

## Related diagrams

[Status map](../diagrams/07-status-map.mmd), [service architecture](../diagrams/02-service-architecture.mmd), [email processing](../diagrams/03-email-processing.mmd).

## Related documentation

[Status](../STATUS_AND_CLASSIFICATION.md), `TEST_READY.md`, `TEST_INFRA.md`, historical release reports and prior master status report.

## Diagram: Development and evidence status

The embedded block is a snapshot. Canonical editable source: [07-status-map.mmd](../diagrams/07-status-map.mmd). Keep both synchronized under the implementation update rules.

```mermaid
flowchart TB
  Legend[Status legend: COMPLETED_AND_VERIFIED · IMPLEMENTED_VERIFICATION_STALE · PARTIALLY_IMPLEMENTED · NOT_IMPLEMENTED · BLOCKED · UNKNOWN]
  Product[Product surfaces: IMPLEMENTED_VERIFICATION_STALE]
  Email[Email pipeline: IMPLEMENTED_VERIFICATION_STALE]
  Security[Security and crypto: IMPLEMENTED_VERIFICATION_STALE]
  Storage[Storage overall: PARTIALLY_IMPLEMENTED]
  Identity[Worker identity in existing DB: BLOCKED]
  Fixture[PostgreSQL 16.16 isolated fixture: IMPLEMENTED_VERIFICATION_STALE]
  Billing[Real billing provider: NOT_IMPLEMENTED]
  OAuth[Live Google OAuth configuration: UNKNOWN]
  Deployment[Production target readiness: UNKNOWN]
  Tests[Test suites: IMPLEMENTED_VERIFICATION_STALE]
  Legend --> Product
  Legend --> Email
  Legend --> Security
  Legend --> Storage
  Legend --> Identity
  Legend --> Fixture
  Legend --> Billing
  Legend --> OAuth
  Legend --> Deployment
  Legend --> Tests
```


