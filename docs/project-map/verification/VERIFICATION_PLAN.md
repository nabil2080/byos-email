# Project-Wide Verification Plan

## Gate and scope

This plan was created before running tests. Static source and documentation review comes first. Tests run only after inspecting their commands and side effects. No database connection, migration, service lifecycle operation, production credential access, customer-data access, or external provider call is included.

The structured source is [verification-plan.json](data/verification-plan.json). High-risk items are source-only or require explicit isolated-target approval before runtime work. A safe-test gate permits only deterministic, hermetic checks after reviewing actual commands and test code. It does not authorize launching services, browsers, databases, or contacting external systems.

## Per-component plans

### compose — Docker Compose

- Expected behavior: Canonical local Compose topology: core data services, apps and workers, with a separate optional mail profile.
- Implementation evidence: infra/docker-compose.yml
- Historical evidence: docs/project-map/infrastructure/local-development.md, docs/project-map/infrastructure/architecture.md
- Verification method: Read Compose definitions, resolve references and inspect profile/network/port/volume declarations without contacting the Docker daemon.
- Test prerequisites: Read-only source review
- Risk: HIGH
- Data impact: None for static inspection; starting any profile is excluded until isolated-target approval.
- Dependencies: local-launch, postgres, redis, minio, mail-stack
- Success criteria: Service graph, profiles, ports, networks, mounts and health checks are described from current YAML.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### postgres — PostgreSQL and migrations

- Expected behavior: PostgreSQL metadata persistence, canonical migration runner, WAL archive volume, and backup integration.
- Implementation evidence: infra/postgres/migrations, tools/byos-migrate
- Historical evidence: docs/project-map/infrastructure/data-and-migrations.md, docs/c692_postgres_controlled_startup_recovery_report.md
- Verification method: Inspect Compose config, migrations, database call sites and documentation; do not connect to a running database.
- Test prerequisites: Compose review
- Risk: HIGH
- Data impact: No database access or mutation.
- Dependencies: compose, migration-tool
- Success criteria: Declared image/configuration, migration ownership and app dependencies are traced.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### redis — Redis

- Expected behavior: Operational rate-limit, queue/event, and short-lived coordination state for selected services.
- Implementation evidence: infra/redis, infra/docker-compose.yml
- Historical evidence: docs/project-map/infrastructure/data-and-migrations.md, docs/c692_redis_controlled_startup_recovery_report.md
- Verification method: Inspect Compose config and source clients; no daemon query or service start.
- Test prerequisites: Compose review
- Risk: HIGH
- Data impact: None.
- Dependencies: compose
- Success criteria: Configured Redis use and health/dependency behavior are documented.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### minio — MinIO

- Expected behavior: Local S3-compatible object provider, initialized bucket, and storage-worker integration.
- Implementation evidence: infra/minio, infra/docker-compose.yml
- Historical evidence: docs/project-map/infrastructure/data-and-migrations.md, docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md
- Verification method: Inspect Compose config, storage adapters and docs; no daemon query or service start.
- Test prerequisites: Compose review
- Risk: HIGH
- Data impact: None.
- Dependencies: compose, s3-storage
- Success criteria: Local S3-compatible endpoint, credentials source, bucket setup and consumers are traced without printing secrets.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### mail-stack — Local SMTP services

- Expected behavior: Optional Postfix relay/submission, Rspamd filtering, inbound bridge, outbound worker, and Mailpit sink.
- Implementation evidence: infra/postfix, infra/rspamd, services/inbound-bridge, services/outbound-worker
- Historical evidence: docs/project-map/infrastructure/service-inventory.md, docs/project-map/infrastructure/architecture.md, docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md
- Verification method: Inspect optional Compose profile, mail service configs and application integration points.
- Test prerequisites: Compose review
- Risk: HIGH
- Data impact: None.
- Dependencies: compose, inbound-bridge, mail-router
- Success criteria: Mail service topology and local-only exposure are established from source.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### migration-tool — Migration tool

- Expected behavior: One-shot Compose migration service and canonical SQL migration files for PostgreSQL.
- Implementation evidence: tools/byos-migrate, infra/postgres/migrations
- Historical evidence: docs/project-map/infrastructure/data-and-migrations.md, docs/project-map/infrastructure/local-development.md
- Verification method: Inspect migration files, runner scripts and migration call sites; do not invoke migration commands.
- Test prerequisites: Migration inventory
- Risk: HIGH
- Data impact: No DB access or schema mutation.
- Dependencies: postgres
- Success criteria: Ordering, runner, idempotency expectations and current migration head are recorded.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### inbound-bridge — Inbound Bridge

- Expected behavior: Receives inbound mail and coordinates filtering and routing.
- Implementation evidence: services/inbound-bridge, infra/docker-compose.yml
- Historical evidence: docs/09-imap-bridge-architecture.md
- Verification method: Trace inbound service source, routes, queue/storage calls, tests and historical docs.
- Test prerequisites: Static call-path review
- Risk: MEDIUM
- Data impact: Static only first; tests reviewed for external/service side effects before any execution.
- Dependencies: mail-stack, mail-router, message-api
- Success criteria: Inbound path and missing integration edges are evidence-backed.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### mail-router — Mail Router

- Expected behavior: Resolves recipient and mailbox policy and coordinates inbound processing.
- Implementation evidence: services/mail-router
- Historical evidence: docs/email_pipeline_integrity_release_c6_report.md
- Verification method: Trace router source, configuration, downstream calls, tests and historical docs.
- Test prerequisites: Static call-path review
- Risk: MEDIUM
- Data impact: Static only first; no live SMTP or service calls.
- Dependencies: mail-stack, message-api
- Success criteria: Routing decisions, delivery boundaries and failure paths are mapped.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### message-api — Message API

- Expected behavior: Message body, folders, labels, attachments, drafts, contacts, threads, and outbound endpoints.
- Implementation evidence: services/api/main.go, services/api
- Historical evidence: docs/email_pipeline_integrity_release_c6_report.md
- Verification method: Inspect handlers, authorization, persistence and clients; review targeted tests for mutation/network use.
- Test prerequisites: Static call-path review
- Risk: MEDIUM
- Data impact: Tests only if hermetic and non-mutating outside isolated test state.
- Dependencies: postgres, storage-encryption
- Success criteria: Endpoints and frontend/worker consumers are mapped with authorization evidence.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### html-rendering — HTML message rendering

- Expected behavior: Sanitizes and constrains HTML email display in the browser.
- Implementation evidence: apps/webmail/src/components/ReadingPane.tsx
- Historical evidence: docs/email_html_isolation_release_c1_2_final_closure_report.md
- Verification method: Inspect sanitizer/rendering implementation and run focused pure unit tests if they do not start services or write external state.
- Test prerequisites: Test command/source review
- Risk: LOW
- Data impact: Local test process only.
- Dependencies: message-api
- Success criteria: Rendering boundary and existing security assertions are identified; eligible focused tests have captured output.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### email-quality — Email acceptance evidence

- Expected behavior: Historical integration and release acceptance records for email behavior.
- Implementation evidence: tests, TEST_READY.md
- Historical evidence: TEST_READY.md
- Verification method: Inspect email lint/quality checks and targeted tests; run only deterministic local checks with no service startup.
- Test prerequisites: Test command/source review
- Risk: LOW
- Data impact: Local test process only.
- Dependencies: mail-router, release-acceptance
- Success criteria: Quality checks and their real coverage are listed with raw output for eligible commands.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### s3-storage — S3-compatible provider

- Expected behavior: Storage worker provider adapter used with MinIO and compatible object stores.
- Implementation evidence: services/storage-worker, infra/minio
- Historical evidence: docs/c69_storage_architecture_decision.md
- Verification method: Trace S3 adapter and storage-worker routing; inspect tests and endpoint defaults before execution.
- Test prerequisites: Static call-path review
- Risk: MEDIUM
- Data impact: No live bucket access; unit tests only if hermetic.
- Dependencies: minio, storage-encryption
- Success criteria: Provider operations, error handling and actual call sites are mapped.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### storage-encryption — Stored object encryption

- Expected behavior: Encrypts mailbox objects before provider persistence and retrieves them through mailbox paths.
- Implementation evidence: services/storage-worker, apps/webmail/src/attachment_crypto.ts
- Historical evidence: docs/c692_storage_crypto_worker_security_remediation_c6_9_7_report.md
- Verification method: Review crypto boundary, implementation and tests; run isolated deterministic unit tests only if they do not use credentials or external services.
- Test prerequisites: Crypto boundary review
- Risk: MEDIUM
- Data impact: Synthetic in-memory test data only.
- Dependencies: s3-storage
- Success criteria: Encrypt/decrypt boundaries, key sources and tested failure cases are evidenced without protocol changes.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### go-tests — Go service tests

- Expected behavior: Unit and handler suites across Go services.
- Implementation evidence: services
- Historical evidence: No historical report reference in current metadata.
- Verification method: Inventory Go test packages and inspect side effects; execute only hermetic package tests after static review.
- Test prerequisites: Per-package side-effect review
- Risk: LOW
- Data impact: Local process; service-backed tests excluded absent isolated target approval.
- Dependencies: None declared.
- Success criteria: Eligible command set is explicit and raw output captured; skipped packages are named with reason.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### rust-tests — Rust tests

- Expected behavior: Crypto-core and outbound worker test suites.
- Implementation evidence: packages/crypto-core/tests, services/outbound-worker
- Historical evidence: docs/web_app_architecture_and_tooling_audit_report.md
- Verification method: Inspect Cargo workspace/manifests and test side effects; run only available hermetic Rust tests if toolchain exists.
- Test prerequisites: Rust toolchain path check; Per-package side-effect review
- Risk: LOW
- Data impact: Local process only.
- Dependencies: None declared.
- Success criteria: Toolchain availability and eligible test output or exact blocker are recorded.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### webmail-tests — Webmail tests

- Expected behavior: Custom runner and Vitest files for webmail logic/components.
- Implementation evidence: apps/webmail/src
- Historical evidence: TEST_INFRA.md
- Verification method: Inspect package scripts and test code for network/service/browser side effects; run eligible pure tests only.
- Test prerequisites: Package script review
- Risk: LOW
- Data impact: Local process only; no browser login or service mutation.
- Dependencies: None declared.
- Success criteria: Test suites, command coverage and eligible output are reported.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### browser-tests — Browser tests

- Expected behavior: Puppeteer-based scripts for user-facing, viewport, and accessibility checks.
- Implementation evidence: tests/browser
- Historical evidence: TEST_READY.md, TEST_INFRA.md
- Verification method: Inspect browser test scripts, targets, credentials and artifact paths; do not launch browser or app during this phase.
- Test prerequisites: Target and account isolation review
- Risk: HIGH
- Data impact: Potential account/service state and artifacts; requires explicit isolated target approval.
- Dependencies: webmail-tests, local-launch
- Success criteria: Target, account, side effects and required approval are specified before any execution.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Blocked pending explicit approval for an isolated target and account.

### security-tests — Security and failure tests

- Expected behavior: Authorization, crypto, storage isolation, and controlled failure cases.
- Implementation evidence: services, packages/crypto-core/tests, tools/storage_worker_db_identity_verify.sql
- Historical evidence: docs/c692_residual_security_findings_matrix_c6_9_6.md
- Verification method: Inspect security test commands and fixtures; run only isolated static/unit checks after reviewing scope.
- Test prerequisites: Test command/source review
- Risk: MEDIUM
- Data impact: No live targets; dynamic scans require separate approval.
- Dependencies: None declared.
- Success criteria: Security assertions and boundaries are mapped; dynamic target tests remain gated.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute only after prerequisite source and test-side-effect review; skip if live services or persistent state are required.

### release-acceptance — Release acceptance

- Expected behavior: Historical release reports and acceptance matrices for scoped product and service checks.
- Implementation evidence: docs, tests
- Historical evidence: TEST_READY.md
- Verification method: Inspect acceptance criteria and evidence; do not invoke aggregate release target until every constituent command/data effect is known.
- Test prerequisites: Component test inventory
- Risk: HIGH
- Data impact: Potentially broad service and browser effects.
- Dependencies: go-tests, rust-tests, webmail-tests, browser-tests, security-tests, local-launch
- Success criteria: A command-by-command safe subset and excluded checks are recorded.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Blocked pending command-by-command impact review and explicit approval for integrated execution.

### local-launch — Local launch

- Expected behavior: Local Compose and scripts for starting development services.
- Implementation evidence: scripts, infra/docker-compose.yml, docs/05-local-dev-start.md
- Historical evidence: docs/05-local-dev-start.md
- Verification method: Read launch scripts/docs and resolve required services/config statically; do not start anything.
- Test prerequisites: Compose review
- Risk: HIGH
- Data impact: Starting may mutate local services and DB state; excluded absent explicit target approval.
- Dependencies: compose, postgres, redis, minio, mail-stack
- Success criteria: Documented startup sequence, prerequisites and health checks are traced.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### dns — DNS and mail authentication

- Expected behavior: Domain ownership and production mail authentication require customer DNS records.
- Implementation evidence: services/api
- Historical evidence: docs/00-system-architecture.md
- Verification method: Inspect DNS code/docs and identify external calls; no DNS writes or provider access.
- Test prerequisites: Static source review
- Risk: HIGH
- Data impact: None for source review; live DNS mutation excluded.
- Dependencies: None declared.
- Success criteria: Local mockability and production-only provider requirements are documented.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### oauth-provider — Live OAuth configuration

- Expected behavior: Google Drive OAuth code exists; live client configuration and integration are not established.
- Implementation evidence: services/api/storage.go
- Historical evidence: docs/c69_storage_architecture_decision.md
- Verification method: Inspect OAuth integration boundaries, config key names only, callback handlers and mocks; never read secret values or call providers.
- Test prerequisites: Static source review
- Risk: HIGH
- Data impact: No credentials or external provider access.
- Dependencies: None declared.
- Success criteria: Mock versus real-provider coverage and callback/security boundaries are documented.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### production-platform — Production platform

- Expected behavior: Production cloud target and runtime are not established in this map.
- Implementation evidence: infra
- Historical evidence: No historical report reference in current metadata.
- Verification method: Inspect deployment manifests and infrastructure docs without connecting to cloud accounts or reading secrets.
- Test prerequisites: Static source review
- Risk: HIGH
- Data impact: None.
- Dependencies: dns, monitoring, operations
- Success criteria: Production-only dependencies and unimplemented infrastructure are separated from local requirements.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### monitoring — Monitoring and operations

- Expected behavior: Production alerting, telemetry, incident response, and SLO ownership are not established.
- Implementation evidence: infra, services
- Historical evidence: No historical report reference in current metadata.
- Verification method: Inspect observability config and code; no external telemetry or production endpoint access.
- Test prerequisites: Static source review
- Risk: HIGH
- Data impact: None.
- Dependencies: production-platform, operations
- Success criteria: Implemented signals, privacy exposure and operational gaps are mapped.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

### operations — Customer and delivery operations

- Expected behavior: Support, abuse, deliverability, recovery, and customer operations.
- Implementation evidence: apps/support-crm, services/outbound-worker, tools/byos-backup
- Historical evidence: docs/support_platform_phase_01_completion_report.md
- Verification method: Inspect runbooks, backup/restore scripts and shutdown behavior; do not run backup, restore, or service lifecycle commands.
- Test prerequisites: Static source review
- Risk: HIGH
- Data impact: Potential destructive service/data impact if executed; source-only during audit.
- Dependencies: production-platform, monitoring, backup-restore
- Success criteria: Operational procedures and evidence gaps are listed; execution remains gated.
- Failure criteria: Fail if inspected current source does not support the stated behavior or reachable application flow.; Fail if an eligible test produces a reproducible assertion or runtime error.; Classify environmental inability separately from an implementation failure.
- Execution decision: Safe to execute: read-only source/document inspection only.

## Execution order

1. Validate the baseline, inventory JSON, plan JSON, unique IDs, and one-to-one coverage. Record raw command output.
2. Review metadata and source for infrastructure and local launch components without querying Docker or databases.
3. Review application, mail, and storage call paths and historical claims.
4. Review test commands and fixtures for side effects. Execute only safe, hermetic tests whose repository implementation does not require live services.
5. Keep browser tests, aggregate release acceptance, database-backed tests, migration execution, service startup, dynamic scans, and external integrations gated until an isolated target and necessary approval are established.
6. Update statuses only when current source or captured test output supports the classification. Preserve uncertainty explicitly.

## Status and evidence rules

Each finding distinguishes observed current source, historical report claims, executed test evidence, and inference. A test is not described as run unless its command and output are captured. Items not exercised are labeled `UNTESTED`, with exact manual steps. No acceptance criterion is weakened to obtain a passing result. Existing worktree changes are outside this initiative and remain untouched.
