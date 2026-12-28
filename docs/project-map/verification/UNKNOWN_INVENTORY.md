> **Superseded notice (2026-12-28):** This document preserves the original **pre-investigation** inventory (53 records, 25 `UNKNOWN`, before Rust Docker execution and the two independent audits). Current reconciled statuses live in [FINAL_PROJECT_BASELINE.md](../FINAL_PROJECT_BASELINE.md), [EVIDENCE_REGISTER.md](EVIDENCE_REGISTER.md), and [SECOND_AUDIT_RECONCILIATION.md](SECOND_AUDIT_RECONCILIATION.md) (58 records, 0 `UNKNOWN`, `rust-tests: CURRENTLY_VERIFIED`).

# Unknown Status Inventory

## Baseline and scope

This is the pre-test inventory for the project-wide verification initiative. It was derived from the seven area records and the Explorer component metadata. Current branch is `main`, HEAD is `863b246f7d343a6afcfded39295d48759884491d`; the worktree already contained unrelated modifications and untracked files. No tests were run for this inventory. The exact pre-existing paths are preserved in this report's Phase 0 capture and remain visible in `git status`.

The structured source for this inventory is [unknown-inventory.json](data/unknown-inventory.json). Records are linked to current Explorer IDs; metadata summaries are not treated as implementation findings.

## Counts

- UNKNOWN area records: **0**
- UNKNOWN component records: **25**
- Unique component IDs requiring investigation: **25**
- Duplicate IDs: **0**; possible overlapping scopes are `email-quality` versus `release-acceptance`, and `go-tests`/`webmail-tests`/`browser-tests`/`security-tests` versus `release-acceptance`. These remain distinct because one describes capability/acceptance evidence while the others describe test families.
- Historical references present in metadata: **22**
- Items needing some functional evidence after static review: **25** (method may be existing tests, integration, browser, or runtime; not every item needs every method).
- Potentially misclassified: infrastructure components `compose`, `postgres`, `redis`, `minio`, `mail-stack`, and `migration-tool` have source/config evidence in their metadata; `UNKNOWN` may be too broad for whether implementation exists but is not changed before source/call-path review. Similar historical evidence exists for HTML rendering, inbound/mail router, storage encryption, and several test families.

## Phase 0 raw baseline evidence

Command: `git status --short --branch`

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
```

Tool availability (version/path inspection only): Node `v24.4.2` was observed in this shell, Go `go1.27.0 windows/amd64`, Git `2.56.0.windows.4`, Docker CLI `29.9.2`; `cargo` was unavailable on PATH. `npm.cmd --version` returned `11.4.2`; invoking `npm.ps1` was blocked by PowerShell execution policy. No Docker daemon state or service was queried.

## Component inventory

| ID | Area / subarea | Existing description | Sources | Existing tests or evidence | Preliminary note |
|---|---|---|---|---|---|
| `compose` | infrastructure / Compose services, profiles, ports, and networks | Canonical local Compose topology: core data services, apps and workers, with a separate optional mail profile. | infra/docker-compose.yml | infra/docker-compose.yml | Historical reference exists; scope requires review. |
| `postgres` | infrastructure / PostgreSQL, migrations, Redis, and MinIO | PostgreSQL metadata persistence, canonical migration runner, WAL archive volume, and backup integration. | infra/postgres/migrations, tools/byos-migrate | infra/postgres/migrations, docs/c692_postgres_controlled_startup_recovery_report.md | Historical reference exists; scope requires review. |
| `redis` | infrastructure / PostgreSQL, migrations, Redis, and MinIO | Operational rate-limit, queue/event, and short-lived coordination state for selected services. | infra/redis, infra/docker-compose.yml | infra/redis, docs/c692_redis_controlled_startup_recovery_report.md | Historical reference exists; scope requires review. |
| `minio` | infrastructure / PostgreSQL, migrations, Redis, and MinIO | Local S3-compatible object provider, initialized bucket, and storage-worker integration. | infra/minio, infra/docker-compose.yml | infra/minio, docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md | Historical reference exists; scope requires review. |
| `mail-stack` | infrastructure / SMTP transport, filtering, and local mail sink | Optional Postfix relay/submission, Rspamd filtering, inbound bridge, outbound worker, and Mailpit sink. | infra/postfix, infra/rspamd, services/inbound-bridge, services/outbound-worker | services/inbound-bridge, services/mail-router, services/outbound-worker | Historical reference exists; scope requires review. |
| `migration-tool` | infrastructure / PostgreSQL, migrations, Redis, and MinIO | One-shot Compose migration service and canonical SQL migration files for PostgreSQL. | tools/byos-migrate, infra/postgres/migrations | tools/byos-migrate | Historical reference exists; scope requires review. |
| `inbound-bridge` | email / SMTP receive, filtering, and inbound delivery | Receives inbound mail and coordinates filtering and routing. | services/inbound-bridge, infra/docker-compose.yml | services/inbound-bridge/*_test.go, docs/09-imap-bridge-architecture.md | Historical reference exists; scope requires review. |
| `mail-router` | email / SMTP receive, filtering, and inbound delivery | Resolves recipient and mailbox policy and coordinates inbound processing. | services/mail-router | services/mail-router/*_test.go, docs/email_pipeline_integrity_release_c6_report.md | Historical reference exists; scope requires review. |
| `message-api` | email / Message, folder, search, draft, and attachment APIs | Message body, folders, labels, attachments, drafts, contacts, threads, and outbound endpoints. | services/api/main.go, services/api | services/api/*message*_test.go, docs/email_pipeline_integrity_release_c6_report.md | Historical reference exists; scope requires review. |
| `html-rendering` | email / HTML mail rendering and browser isolation | Sanitizes and constrains HTML email display in the browser. | apps/webmail/src/components/ReadingPane.tsx | apps/webmail/src/components/ReadingPane.tsx, tests/browser/test_reading_pane_security_isolation.mjs, docs/email_html_isolation_release_c1_2_final_closure_report.md | Historical reference exists; scope requires review. |
| `email-quality` | email / Email pipeline acceptance evidence | Historical integration and release acceptance records for email behavior. | tests, TEST_READY.md | TEST_READY.md, docs/email_pipeline_integrity_release_c6_report.md | Historical reference exists; scope requires review. |
| `s3-storage` | storage / S3-compatible provider | Storage worker provider adapter used with MinIO and compatible object stores. | services/storage-worker, infra/minio | services/storage-worker/*_test.go, docs/c697_storage_routing_remediation_c6_9_7_13.md | Historical reference exists; scope requires review. |
| `storage-encryption` | storage / Stored object encryption | Encrypts mailbox objects before provider persistence and retrieves them through mailbox paths. | services/storage-worker, apps/webmail/src/attachment_crypto.ts | services/storage-worker/*_test.go, apps/webmail/src/attachment_crypto.test.ts | Historical reference exists; scope requires review. |
| `go-tests` | testing / Go service tests | Unit and handler suites across Go services. | services | services/**/**/*_test.go | No linked historical report in component metadata. |
| `rust-tests` | testing / Rust crypto and outbound tests | Crypto-core and outbound worker test suites. | packages/crypto-core/tests, services/outbound-worker | packages/crypto-core, services/outbound-worker | Historical reference exists; scope requires review. |
| `webmail-tests` | testing / Webmail test runner | Custom runner and Vitest files for webmail logic/components. | apps/webmail/src | apps/webmail/src/**/*.test.* | Historical reference exists; scope requires review. |
| `browser-tests` | testing / Browser acceptance | Puppeteer-based scripts for user-facing, viewport, and accessibility checks. | tests/browser | tests/browser/**/*.mjs | Historical reference exists; scope requires review. |
| `security-tests` | testing / Security and failure tests | Authorization, crypto, storage isolation, and controlled failure cases. | services, packages/crypto-core/tests, tools/storage_worker_db_identity_verify.sql | services/**/*security*_test.go, tools/storage_worker_db_identity_verify.sql | Historical reference exists; scope requires review. |
| `release-acceptance` | testing / Release acceptance evidence | Historical release reports and acceptance matrices for scoped product and service checks. | docs, tests | TEST_READY.md, docs | Historical reference exists; scope requires review. |
| `local-launch` | deployment / Local launch | Local Compose and scripts for starting development services. | scripts, infra/docker-compose.yml, docs/05-local-dev-start.md | docs/05-local-dev-start.md, infra/docker-compose.yml | Historical reference exists; scope requires review. |
| `dns` | deployment / DNS and mail authentication | Domain ownership and production mail authentication require customer DNS records. | services/api | services/api, docs/00-system-architecture.md | Historical reference exists; scope requires review. |
| `oauth-provider` | deployment / Live OAuth configuration | Google Drive OAuth code exists; live client configuration and integration are not established. | services/api/storage.go | services/api/storage.go, docs/c69_storage_architecture_decision.md | Historical reference exists; scope requires review. |
| `production-platform` | deployment / Production platform | Production cloud target and runtime are not established in this map. | infra | infra, docs/project-map/deployment/deployment.md | No linked historical report in component metadata. |
| `monitoring` | deployment / Monitoring and operations | Production alerting, telemetry, incident response, and SLO ownership are not established. | infra, services | infra, services | No linked historical report in component metadata. |
| `operations` | deployment / Customer and delivery operations | Support, abuse, deliverability, recovery, and customer operations. | apps/support-crm, services/outbound-worker, tools/byos-backup | apps/support-crm, services/outbound-worker, tools/byos-backup | Historical reference exists; scope requires review. |

## Duplicate, dependency, and evidence notes

No duplicate Explorer component IDs were found. Potentially overlapping meanings are not merged: email pipeline quality (`email-quality`) and general release evidence (`release-acceptance`) can be distinct; test-family records can coexist with release acceptance. The graph may contain dependencies not represented as Explorer records (for example `go-runtime`, `rust-runtime`, and `node-runtime`); these are environment prerequisites, not newly invented project components. Inventory dependencies are preliminary and must be confirmed during item investigation.

Historical report references are pointers only. They do not establish current implementation reachability or current runtime status. Records with empty docs arrays remain in the inventory and need repository-wide report search.

## Test boundary

No tests were run before this inventory and plan were created. Existing database/Compose integration, external OAuth/billing/DNS/provider tests, and tests that could alter development data are not approved by this inventory alone. The execution plan records exact isolation and approval gates.

