# Security Operations and Evidence

## Configuration and secrets

Compose declares file-backed internal keys and outbound-delivery key material (`infra/docker-compose.yml`), and API startup supports file-backed database configuration with fail-closed non-development behavior (`services/api/env.go`). The exact local secret files, values, ACLs, production secret manager, rotation schedule, and service environment values were not read. Do not copy development defaults into a production configuration.

Security-relevant startup gates include API environment validation, native crypto worker required key loading, storage-worker internal-key and capability-key loading, and migration-defined database grants. A source guard proves only the code condition, not which environment was used by a running process.

## Logging and sensitive data

Source has request/error logs across API and workers. Worker delivery logs use IDs/status/timing in the inspected paths, while inbound mail-router logs include mailbox identifiers and delivery identifiers. A repository-wide privacy/logging audit was not repeated, so no blanket “no plaintext or identifiers in logs” claim is made. Historical privacy findings should be checked before operational release.

## Database role evidence

Migration 077 defines `role_storage_worker` attributes and exact routing-column grants. The C6.9.7.15 report records a disposable PostgreSQL 16.16 synthetic fixture, including observed PUBLIC privilege effects, but says the existing local database was not queried. The storage-worker dedicated login/provisioning remains blocked in project status. Never infer live role memberships or ACLs from migration source.

## Historical reports as evidence

Use the source report, not its milestone label alone. Record the source revision, environment, command/output, and touched state for every operational claim. This documentation update ran no tests, migrations, crypto experiments, Docker commands, or live queries.

References: `docs/c692_architecture_and_trust_boundaries_c6_9_3.md`, C6.9.4/5 auth and database-grant reports, C6.9.7 storage/capability reports, and `docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md`.

