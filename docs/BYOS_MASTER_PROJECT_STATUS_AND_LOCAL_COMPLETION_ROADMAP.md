# BYOS Master Project Status and Local Completion Roadmap

Audit date: 2026-12-28 (workspace date). Scope: read-only inspection of the present worktree, selected source, Compose configuration, and existing reports. No service-dependent tests or application startup were performed for this audit. This report is the first consolidated project status document; existing files were left as found.

## 1. Executive summary

BYOS is a substantial multi-service email application with working implementation surfaces for account and session flows, mailbox and alias management, message APIs, inbound and outbound pipeline components, encrypted object storage, storage-provider adapters, browser mail UI, and several administration/support applications. It is not yet a complete, reproducible local product. The most concrete local blocker is the storage worker's required dedicated database login secret: `infra/secrets/storage_worker_database_url.txt` is absent, migration 077 is untracked and has not been applied to the existing local database as part of the documented setup, and there is no automatic safe role/secret bootstrap. The existing local database's migration and ACL state is unknown.

A synthetic isolated PostgreSQL 16.16 exercise is recorded in C6.9.7.15. It supports the intended worker identity and column-privilege model in that fixture, and exposed PostgreSQL PUBLIC defaults for TEMPORARY, CONNECT, and function EXECUTE. The test removed those PUBLIC permissions only inside its disposable database. It does not establish the state of the existing BYOS database. The C6.9.7.13/14 reports likewise document useful static work but describe incomplete real-database provisioning.

A meaningful portion of the UI and service code is present, but local end-to-end completion remains unproven. Billing is explicitly simulated; Google Drive requires real OAuth configuration while a mock provider exists; message delivery crosses plaintext processing boundaries in SMTP workers; attachment owner wrapping is still X25519 in the v2 protocol; and browser acceptance notes are old and show unresolved accessibility/typography items. No single percentage is defensible from this evidence.

Recommended next action: approve one isolated, disposable local-stack acceptance plan after the owner reviews this report. Start with fresh-database migration and worker-identity bootstrap, then verify one real local email round trip through MinIO and webmail. Do not point that exercise at the current persistent database until its state is separately inventoried.

## 2. Current repository baseline

**Observed facts:** Repository root is `F:\Codex\byos-email`; branch `main`; HEAD `863b246f7d343a6afcfded39295d48759884491d`; upstream `origin/main`; ahead/behind `0/0`. The worktree was already dirty before this report. This audit did not change those pre-existing files.

Raw baseline evidence:

```text
## main...origin/main
 M docs/05-local-dev-start.md
 M infra/docker-compose.yml
 M services/storage-worker/main.go
 M services/storage-worker/retrieve_stream_test.go
 M services/storage-worker/roundtrip_test.go
 M services/storage-worker/storage_c697_test.go
?? docs/c697_storage_routing_remediation_c6_9_7_13.md
?? docs/c697_storage_worker_database_identity_c6_9_7_14.md
?? docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md
?? infra/postgres/migrations/077_storage_worker_least_privilege.sql
?? services/storage-worker/storage_routing_test.go
?? tools/storage_worker_db_identity_verify.sql
```

The tracked diff at audit start contained 260 insertions and 197 deletions in the six listed modified files. These are owner work and were preserved. The three C6.9.7.13–15 reports, migration 077, routing test, and identity SQL are untracked at this baseline. Do not infer they are committed or part of `origin/main`.

Raw repository and tracking evidence:

```text
F:/Codex/byos-email
863b246f7d343a6afcfded39295d48759884491d
0	0
```

The repository has 76 numbered migration files in the 001–077 range, with 005 absent. The docs directory contains 335 files. There is no existing single current project-status report. The root README is a webmail refinement/accessibility document rather than a project-wide setup and architecture guide. The current code and current worktree take precedence over older milestone prose.

Main directories include `apps/{control-plane,public-site,support-crm,webmail}`, `services/{admin-api,api,inbound-bridge,mail-router,native-crypto-worker,outbound-worker,storage-worker}`, `packages/crypto-core`, `crypto`, `infra`, `scripts`, `tests`, and `tools`. Host tool inventory observed: Go 1.27.0, Node 24.4.1, npm.cmd 11.4.2; Rust compiler and Cargo were not found on PATH. This prevents host-side Rust verification without installing/configuring tooling. No tests were run for this audit.

## 3. Actual architecture inventory

### Services and applications

- `services/api`: Go HTTP API. Its route table includes registration, login, recovery, session/user, mailbox, alias, contacts/folders/message, outbound preparation/scheduling, storage, billing and related APIs (`services/api/main.go:355+`). Exact route behavior and authorization are implemented across handlers and middleware; route presence alone does not prove a complete UI journey.
- `services/admin-api`: Go local/control administration API. Compose enables a dev-mode path for local use. This is a development convenience, not production authentication evidence.
- `services/mail-router`: Go mail routing service.
- `services/inbound-bridge`: Go inbound SMTP-facing bridge in optional `mail` Compose profile.
- `services/outbound-worker`: Rust outbound processing worker. Source decrypts outbound content before MIME/SMTP delivery (`services/outbound-worker/src/main.rs:3505`). Compose sets SIGTERM and a 30 second stop grace period (`infra/docker-compose.yml:377-393`).
- `services/storage-worker`: Go worker with provider adapters and mailbox route lookup (`services/storage-worker/main.go`, functions around `lookupMailboxStorageRoute`, `getStorageForMailbox`, and `storageFromConfig`).
- `services/native-crypto-worker` builds the native worker from `packages/crypto-core` using its Dockerfile; crypto implementation also exists as Go/WASM-facing code under `crypto` and generated web assets.
- Webmail and control panel use SolidJS/Vite; public-site uses Astro/SolidJS; support CRM is a separate SolidJS application.

### Database and local services

Compose default configuration has 14 services: MinIO, PostgreSQL, Redis, migrations, API, control panel, crypto worker, MinIO initialization, storage worker, admin API, support CRM, webmail, mail router, and public site. The optional `mail` profile adds inbound bridge, outbound worker, Postfix, Rspamd, and Mailpit. Compose configuration parsing was read-only; no service was started.

Raw Compose service-list evidence:

```text
minio
postgres
redis
migrate
api
control-plane
crypto-worker
minio-init
storage-worker
admin-api
support-crm
webmail
mail-router
public-site
```

Compose and `docs/05-local-dev-start.md` describe local PostgreSQL, Redis, MinIO, and mail simulation. Compose contains development credentials/defaults (including PostgreSQL and MinIO); they are unsuitable for production. Several optional integration variables are unset in the current shell and Compose emitted warnings. `apps/webmail/.env` and `apps/public-site/.env` exist as ignored local files; their contents were not read. The expected storage-worker secret file is absent. Do not copy local secret material into reports.

## 4. Functional feature inventory

Status terms below describe code presence and evidence, not a claim that the complete user journey was exercised.

| Area | Current evidence | Status and gap |
|---|---|---|
| Registration/authentication/sessions | API routes and handlers for register, login, logout, `/me`, recovery, device and organization-member flows; session/security and API authorization milestone reports exist. | Substantial implementation. Current end-to-end signup and session journeys were not exercised in this audit; prior evidence is historical. Local admin mock login is dev-only. |
| Mailboxes, domains, aliases | Mailbox and alias APIs, schema/migrations, control-plane UI/API client, routing code. | Implemented surfaces; custom domain DNS and real inbound delivery require external setup. Complete onboarding and actual end-to-end linkage need local acceptance. |
| Inbound/outbound email | Mail router, inbound bridge, outbound worker and optional local mail stack; historic pipeline/shutdown reports. | Pipeline components exist. Local full loop is not established by this audit. Outbound worker necessarily decrypts for SMTP MIME delivery; do not describe all processing as server-blind. |
| Messages, attachments, retrieval | Message APIs, encrypted object storage path and attachment protocol docs/code. | Implemented surfaces with protocol limitations. Attachment protocol v2 explicitly defers PQ owner CEK wrapping (`docs/attachment_encryption_protocol_v2.md:34`); v2 uses X25519 wrapping. |
| Search, folders, labels, contacts, threading | API route/handler and UI source exist, with tests in repository. | Broadly implemented surfaces; complete user journeys and data consistency were not re-run. |
| Storage connections and assignment | API management, `storage_connections`, `mailbox_storage`, explicit mailbox route resolution and organization checks in storage worker. | S3-compatible/MinIO and Google Drive adapters plus mock Drive path exist. Route remediation is present in current dirty/untracked worktree, but real local database identity provisioning remains a blocker. |
| Webmail | Login, mailbox list, reading, compose, replies/forwarding, attachments, search/settings and feature modules appear in source. DOMPurify and sandboxed iframe are used for HTML display in `ReadingPane.tsx:1793-1803`. | Broad UI surface; no current browser acceptance run. Historical accessibility report lists unresolved target-size and micro-text checks. Error/loading coverage varies by flow and needs journey-level acceptance. |
| Notes | Current `notesStore.ts` encrypts note-sensitive payloads with WASM AES-GCM and mailbox-key AAD; notes sync queues and API calls exist in `notesSync.ts`. | Present as an additional feature. This corrects older docs that described notes as only plaintext/local, but actual sync and migration journeys were not exercised here. Labels and sync queue metadata are stored in localStorage; do not assume all metadata is encrypted. |
| Control panel | Registration/onboarding, organization, domain/mailbox, storage, user, and billing screens/API clients exist. | Connected in part. Billing checkout text and API explicitly use simulation / require production gateway verification; real payment processing is absent. |
| Google Drive | OAuth handlers require client ID and redirect URI; worker has real and mock provider paths. | Mockable locally; real authorization needs Google credentials, redirect registration and live external service. Current Compose does not establish a complete OAuth setup. |

## 5. Security and reliability status

### Cryptography and privacy boundary

`packages/crypto-core` contains Rust cryptographic code and dependencies for X25519/HPKE, ML-KEM-768, X-Wing, AES-GCM, HKDF, Ed25519, Argon2 and zeroization. Go and browser/WASM integration paths also exist. The implementation includes mailbox key material and wrapped-key flows, and message body hybrid encryption code. This source inventory does not establish that every persisted object or every UI path is user-decryptable in a fresh local setup.

There are two material boundaries to disclose:

1. Attachment protocol v2 says owner CEK wrapping with X-Wing is deferred; its owner wrap remains X25519. See `docs/attachment_encryption_protocol_v2.md:34-38`.
2. Inbound SMTP and outbound delivery workers process plaintext at mail integration boundaries; outbound decryption is at `services/outbound-worker/src/main.rs:3505`. “Zero knowledge” must be scoped to stored-content and key-management behavior, not asserted as an absolute property of all mail processing.

Legacy organization-managed mailbox/key remnants remain in schema and code. The project must decide whether they are supported compatibility, a migration path, or code to remove; local completion should include a documented supported mode and tests for that mode.

### Web and service controls

Source includes CORS allowlisting and cookie-request Origin checks (`services/api/cors.go:62-88`), security response headers/CSP (`services/api/security.go:51-59`), session auth and per-handler authorization, HTML email sanitization/isolation, and storage route failure checks. These are implementation observations; no adversarial runtime review was performed here. The existence of tests does not establish their current execution.

### Storage-worker database identity

Migration 077 grants a group role limited routing-column SELECT and schema/database access. The dedicated login and secret are not created by migrations or startup scripts. The C6.9.7.15 report records PostgreSQL 16.16 synthetic-fixture evidence for role flags, exact one-role membership with `INHERIT TRUE`, `SET FALSE`, no admin option, column allow/deny behavior, write/admin denial, role-switch denial, migration repeatability, and PUBLIC-derived privileges. The fixture initially exposed PUBLIC TEMPORARY, CONNECT, and function EXECUTE; those were revoked only within that disposable test database, after recording their effect. No existing local BYOS database ACLs were queried by the fixture.

The current actual database, role membership, migration application, PUBLIC ACLs, and backup-restore behavior remain unknown. The C6.9.7.15 report itself notes restore scripts suppress role restore failures (`docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md:191-195`). This is a local acceptance blocker.

### Reliability and operations

Historical C6.9.7.11 report describes SIGTERM shutdown drills for the outbound worker. Present source and Compose still contain shutdown handling and grace-period settings, but this audit did not rerun the drills. Migration/restore safety needs attention: an older migration discrepancy investigation documented a non-linear local migration state and repair risk; that cannot be resolved from current source alone, and this audit did not connect to the database. Logging/privacy, backup restore, service health and worker failure recovery need a fresh-stack acceptance run.

## 6. Historical milestone reconciliation

Classification reflects the evidence available now. “Historical claim not reconfirmed” means the report may contain raw evidence, but this audit did not rerun its runtime procedure or establish it against current deployment state.

| Milestone/report family | Classification | Reconciliation |
|---|---|---|
| C1.2 email HTML isolation | HISTORICAL CLAIM NOT RECONFIRMED | Sanitization/sandbox code remains present. Current browser exploit/isolation acceptance was not rerun. |
| C2 crypto/API/attachment hardening | HISTORICAL CLAIM NOT RECONFIRMED | Current source and protocol docs show encryption paths; attachment v2's deferred X-Wing owner wrap remains a stated limitation. |
| C3.2 fail-closed environment | HISTORICAL CLAIM NOT RECONFIRMED | Current source contains configuration guards, but no full startup/failure-injection run was performed. |
| C4 session lifecycle | HISTORICAL CLAIM NOT RECONFIRMED | Session/auth handlers and security code remain present. Current browser/session lifecycle tests were not run. |
| C5 cross-mailbox authorization | HISTORICAL CLAIM NOT RECONFIRMED | Authorization code/tests exist; no current multi-tenant runtime adversarial run was done. |
| C6 email pipeline integrity | HISTORICAL CLAIM NOT RECONFIRMED | Pipeline components and old evidence exist. End-to-end local SMTP delivery is not established today. |
| C6.7, C6.8, C6.9 earlier security/backup/provider work | HISTORICAL CLAIM NOT RECONFIRMED | Reports are useful evidence sources, but exact live environment and present full-stack behavior were not revalidated. |
| C6.9.7.11 outbound shutdown | HISTORICAL CLAIM NOT RECONFIRMED | Report records runtime shutdown drills and counts; current source still has shutdown controls. Present runtime was not rerun. |
| C6.9.7.13 storage routing remediation | IMPLEMENTED, VERIFICATION INCOMPLETE | Current dirty source/test and untracked report describe fail-closed explicit route handling and static/package evidence. Existing local DB and real MinIO route were not exercised in this audit. |
| C6.9.7.14 storage worker database identity | PARTIALLY IMPLEMENTED | Code/config requires dedicated secret and rejects wrong identity; report says no real role/secret provision or effective ACL check. Current secret file is absent. |
| C6.9.7.15 PostgreSQL 16 identity | IMPLEMENTED, VERIFICATION INCOMPLETE | Isolated fixture report includes executed PostgreSQL 16.16 tests and cleanup evidence. It does not establish the existing BYOS database's state or complete schema-wide ACLs. |

Relevant reports include `docs/email_html_isolation_release_c1_2_final_closure_report.md`, `docs/crypto_api_attachment_hardening_release_c2_report.md`, `docs/fail_closed_environment_hardening_release_c3_2_report.md`, `docs/session_security_lifecycle_release_c4_report.md`, `docs/api_authorization_cross_mailbox_release_c5_report.md`, `docs/email_pipeline_integrity_release_c6_report.md`, and C6.9.7.13–15 reports. They contain historical assertions and varying raw outputs; they should not be treated as a current complete release test suite.

## 7. Missing and incomplete functionality

- Storage worker cannot be brought up from the documented clean setup without an operator-created dedicated login DSN secret. Role/migration/secret setup is manual and not repeatable from a clean developer environment.
- The actual persistent local PostgreSQL migration and privilege state is unknown. An older migration discrepancy report described divergent schema/migration state; no database inspection was permitted here.
- A single local mail loop (compose/send, SMTP delivery, inbound receive, storage, retrieve/decrypt, reply) lacks current end-to-end evidence. UI screens and API handlers alone do not close that gap.
- Payment provider is simulated; production billing cannot be accepted as integrated.
- Google Drive has a real OAuth code path but no evidence of configured credentials; mock provider is the local option.
- Storage providers beyond local MinIO/mock and real Drive require live provider credentials/service; provider breadth should not block local completion.
- Current UX acceptance is incomplete. `TEST_READY.md` is a historical matrix that marks some items awaiting implementation, including >=36px desktop and >=44px mobile targets and >=12px type. Current source still includes text classes below 12px. No browser test was run in this audit, so stale checklist items need refreshed execution rather than assumption.
- Existing migration/backup restoration paths need acceptance on a fresh disposable database; restore scripts' suppressed errors make role/membership verification important.
- Legacy organization-managed key behavior and plaintext SMTP processing need an explicit supported security statement and test coverage.
- Some report claims conflict with current source (notably notes); the documentation set needs consolidation after facts are established. This master report is a snapshot, not a rewrite of prior reports.

## 8. Local infrastructure readiness

Compose architecture is present and parses. A developer can see the intended database/cache/object-store and application services, plus an optional local mail profile. However, documented startup is not demonstrably turnkey: storage-worker secret provisioning is manual; host Rust tooling is unavailable in this inspected environment; optional Compose variables warn when unset; existing database state is unknown; and the historic instructions need a clean-machine run. The local mail profile includes an inbound bridge published on host port 25 without a loopback-only bind, which can conflict with a host service and should be narrowed or explicitly documented before recommending that profile on varied developer machines.

The current Docker inventory showed BYOS containers stopped and persistent volumes present; no existing resources were touched. Their stopped state provides no service readiness evidence. Local dev defaults (database/MinIO/mail credentials) are intentionally convenient and must remain clearly development-only.

## 9. Local development completion requirements

Required to call local development complete:

1. Define a supported fresh local setup that provisions schema, dedicated storage role, secret file and correct ACLs repeatably without using production data or credentials.
2. Demonstrate a clean database migration from the repository's canonical migration set and a post-restore identity/ACL assertion.
3. Start the documented stack and establish healthy API, workers, PostgreSQL, Redis and MinIO with no missing required secrets.
4. Complete one local synthetic mail journey through compose/send, SMTP simulation, router/crypto/storage, retrieval and webmail decryption; include attachment and error-path coverage.
5. Exercise individual mailbox route assignment, no-assignment failure, cross-organization rejection, and provider failure against isolated local services.
6. Run real-login browser acceptance for core webmail/control-panel journeys at mobile and desktop sizes, record network/storage/console at assertions, and resolve or explicitly accept current accessibility failures.
7. Document plaintext processing boundaries, supported key mode, recovery behavior, mock/external integration boundaries, and backup/restore procedure.

## 10. Production readiness requirements

Production requires separate work beyond local completion: real DNS/MX/SPF/DKIM/DMARC and domain verification; production SMTP reputation and delivery operations; real Google OAuth registration/credentials and any other provider credentials; real payment provider and webhook verification; production-grade secret manager and key lifecycle; hardened cloud database/object storage/network/identity; deployment pipeline and rollback; monitoring/alerting and privacy-safe logs; backup/restore drills with tested RPO/RTO; incident response, abuse/spam handling, rate limits and operational runbooks; production threat model and independent security review; legal/privacy/retention controls; load/failure testing; and explicit key recovery, legacy-mode migration, and SMTP plaintext threat-boundary review.

Production-only external integrations should not block local completion where mocks are representative and clearly labeled. Local SMTP can use Postfix/Mailpit/Rspamd; local S3 can use MinIO; Google Drive can use the mock adapter; billing can use a deterministic local fake. Real providers are required for production acceptance.

## 11. Future improvements

Optional improvements after local completion: broader storage-provider coverage, richer offline sync/conflict UX, collaboration features, calendar/notes polish, additional accessibility refinement, performance/load optimization, and optional product integrations. Notes and calendar are already in source; these are improvements to their completeness and reliability, not evidence that the mail core is absent.

## 12. Prioritized remaining-work roadmap

Effort is engineer-days for implementation plus focused verification. Dependencies matter; tasks can be combined within the phases shown, but not by weakening acceptance criteria.

| ID | Area / task | Why; current evidence and gap | Dependencies | Risk | Estimate | Acceptance criteria and verification |
|---|---|---|---|---|---:|---|
| LOC-01 | Clean local database and worker identity bootstrap | Compose and docs require dedicated login/secret; secret is absent; migration 077 is not applied to a known current database. | None; use fresh disposable DB only. | Critical | 1–2 d | Fresh setup creates schema and least-privilege login/secret through documented local-only path; read-only assertion succeeds; wrong/missing DSN fails closed. Capture SQL output and secret-free setup logs. |
| LOC-02 | Fresh-stack startup and health | 14 default services and optional mail profile exist; stopped current containers do not establish health. | LOC-01 | High | 1–2 d | Clean local start reaches health checks for required services; missing-variable behavior is explicit; no production secrets. Capture exact commands and health output. |
| LOC-03 | Synthetic email round trip | Pipeline services exist; no current integrated journey evidence. | LOC-02 | Critical | 2–4 d | Authenticated synthetic mailbox composes and sends via local SMTP, routes/encrypts/stores in MinIO, retrieves/decrypts in webmail; reply and one attachment tested; failures are observable and do not leak plaintext into logs. |
| LOC-04 | Storage routing and provider acceptance | Explicit mapping and worker routes exist; actual DB + MinIO route not tested here. | LOC-01, LOC-02 | High | 2–3 d | Test mailbox-scoped route, shared connection policy, missing/invalid/cross-org mappings, MinIO failure, and mock Drive; assert no fallback to another mailbox/org. |
| LOC-05 | Key lifecycle and plaintext boundary acceptance | Hybrid crypto/key paths exist; attachment X-Wing wrap is deferred, legacy org mode remains, SMTP workers process plaintext. | LOC-03 | High | 2–4 d | Document supported local mode; test mailbox key enrollment, decrypt, logout/key zeroization, recovery and stored attachment; verify stated SMTP boundary and ensure scope claims match behavior. |
| LOC-06 | Browser acceptance and accessibility closure | Webmail/control panel surfaces exist; historical `TEST_READY.md` lists pending target-size and typography items and is stale. | LOC-02, LOC-03 | High | 2–4 d | Real login and core actions on 375px/mobile and desktop; assert real backend data, capture console/network/storage and screenshot; resolve or owner-record each remaining acceptance exception. |
| LOC-07 | Migration, backup and restore acceptance | Migration sequence has 001–077 with 005 absent; historical discrepancy and suppressed restore errors are documented. | LOC-01 | High | 2–3 d | Fresh migration and isolated backup/restore preserve schema, worker role and grants; all command failures are surfaced; post-restore SQL assertion and relevant `\\d` output retained. |
| LOC-08 | Reproducible developer guide and integration matrix | Current guide describes manual storage provisioning; root README and old reports are not a single current workflow. | LOC-01–07 findings | Medium | 1–2 d | A new developer follows one documented clean path, knows mock vs real integrations and gets to tested local acceptance without undocumented secret steps. |

**Count:** 8 local completion tasks. LOC-01 is the first blocker; LOC-02–08 are not claims that work is already done. Combined implementation/acceptance estimate: 13–24 engineer-days, with some overlap possible. LOC-03 and LOC-05 carry the most uncertainty because full pipeline and key-state behavior are broad.

Production work is a separate track, not included in the eight local tasks: payment and OAuth integration, DNS and production SMTP, cloud infrastructure/secrets/monitoring, deployment and rollback, operational controls, load/failure testing, and independent security/privacy review.

## 13. Effort estimates and assumptions

1. **Minimum functional local BYOS:** 11–20 engineer-days (about 2–4 engineer-weeks). Assumes existing core code is usable, no major source defect is uncovered, MinIO/PostgreSQL/Redis and local SMTP are adequate, and one developer owns the work. This is the eight LOC tasks above, with browser acceptance at a basic core-journey level.
2. **Thoroughly tested local release candidate:** 18–32 engineer-days (about 4–7 engineer-weeks). Adds broader multi-tenant/security negative tests, restore drills, failure injection, provider matrix, responsive/browser coverage and stabilized docs. It excludes unrelated feature expansion.
3. **Additional production readiness:** 35–75+ engineer-days (about 7–15+ engineer-weeks), plus calendar time for external accounts, DNS propagation, provider approvals and independent review. The estimate is wide because billing/payment, deliverability and deployment/security choices are not specified in this repository evidence.

These are planning ranges, not a completion percentage. They assume no necessary refactor and no schema redesign. If local migration 005 gap or previous database divergence represents a source-history defect rather than an old-volume issue, add investigation/repair time. No estimate for production launch can be precise until target cloud, billing provider, operational SLO/RPO/RTO and real OAuth scope are selected.

## 14. Critical blockers

1. Missing `infra/secrets/storage_worker_database_url.txt` and absent repeatable local role setup block a documented clean storage-worker start.
2. Existing local PostgreSQL state is unknown; the isolated C6.9.7.15 fixture is not evidence about it.
3. No current end-to-end local email round-trip evidence exists in this audit; a visually complete UI is not sufficient.
4. Rust host tooling is absent in the inspected environment, so local host-side worker tests require toolchain availability or documented container-based test commands.
5. The mail-profile inbound host port 25 bind may conflict or expose a listener on all interfaces.
6. Security/product language must accurately disclose SMTP plaintext processing, legacy key mode and attachment PQ wrapping scope.

## 15. Recommended implementation order

1. LOC-01: fresh disposable database bootstrap and exact worker ACL assertion.
2. LOC-02 and LOC-07 together: deterministic startup, migration and restore checks on disposable data.
3. LOC-04 and LOC-03: storage routing first, then local email send/retrieve integration.
4. LOC-05: test and document key lifecycle and mail processing boundaries with the integrated journey.
5. LOC-06: real-login browser coverage and accessibility closure.
6. LOC-08: publish the clean developer path based on commands that actually succeeded.

Do not use the existing persistent local database for setup experiments until its schema, migration history, role state and volume identity have been separately inventoried and approved.

## 16. Definition of DONE for local development

Local development is done when a new developer can use documented, reproducible commands and synthetic credentials to create a fresh local database, apply canonical migrations, provision the dedicated storage-worker identity safely, start all required services, and complete a browser-visible synthetic email send/receive/retrieve journey with an encrypted object in local MinIO. Core webmail and control-panel actions must work against the running backend, storage routing must fail closed across invalid/foreign mappings, key and attachment behavior must match the documented threat boundary, and the focused test/browser/restore suite must retain raw outputs. The process must not require production credentials or data, undocumented manual database edits, or reuse of an unexplained pre-existing database volume.

## Raw evidence excerpts

The following output is copied verbatim from the existing C6.9.7.15 report, Section 13. It is evidence for that isolated fixture only; it is not output from a test run during this master audit.

```text
initial_assert_exit=3
psql:/tmp/storage_worker_db_identity_verify.sql:238: ERROR:  login has effective TEMPORARY privilege, including any PUBLIC-derived grant
CONTEXT:  PL/pgSQL function inline_code_block line 99 at RAISE

public_temp | login_temp
t           | t

datname  | login_connect
postgres | t

function                 | public_execute | login_execute
c697_public_exec_probe() | t              | t
```

The same source report records the disposable database-only ACL changes, followed by this raw assertion output:

```text
                            result
---------------------------------------------------------------
 storage worker role assertions satisfied for current database
(1 row)
roleid               | member                | inherit_option | set_option | admin_option
role_storage_worker  | storage_worker_login | t              | f          | f
public_temp | login_temp
f           | f
public_connect_postgres | login_connect_postgres
f                       | f
public_function_execute | login_function_execute
f                       | f
```

Current worktree baseline output is pasted in Section 2. Compose service-list output is pasted in Section 3. These are the principal raw command outputs retained in this audit report. Source observations elsewhere are linked to file paths and line locations; they are not represented as runtime results.
## Evidence limits

This audit inspected source, historical reports, Git metadata, local file names and read-only Compose/Docker state. It did not start services, inspect database contents, read secret contents, run application tests, execute SMTP journeys, or independently repeat C6.9.7.11–15 runtime procedures. All such current-state claims remain untested in this audit. Existing milestone evidence can support a scoped historical claim only; it cannot establish the status of an unknown persistent local database.


