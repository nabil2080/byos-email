# Storage and Data Management

## Purpose

Map database schema evolution, mailbox-level storage selection, provider adapters, object encryption, backup/restore and storage isolation.

## Responsibilities

Associate mailboxes with allowed provider connections; route object operations to the selected provider; protect stored content; validate provider capabilities; and maintain database/backup lifecycle.

## Features and subcomponents

- PostgreSQL application schema and numbered migrations under `infra/postgres/migrations`.
- `storage_connections` organization/provider configuration and `mailbox_storage` explicit assignment.
- `services/storage-worker` route lookup, config validation, provider adapters, encrypt/decrypt and object operations.
- Local MinIO/S3-compatible provider; Google Drive OAuth/adapter plus mock path.
- Backup and restore tools in `tools/byos-backup`, WAL/recovery configuration in Compose.
- Migration tool `tools/byos-migrate`; worker identity SQL artifact `tools/storage_worker_db_identity_verify.sql`.

## Relevant repository paths

`services/storage-worker`, `services/api/storage.go`, `infra/postgres/migrations`, `infra/minio`, `infra/docker-compose.yml`, `tools/byos-migrate`, `tools/byos-backup`, `tools/storage_worker_db_identity_verify.sql`, C6.9 storage reports, `docs/c69_storage_architecture_decision.md`.

## Related applications and services

Control plane configures organization storage connections and mailbox assignments through API. API validates policy and coordinates operations. Storage worker resolves mailbox route and talks to MinIO/S3/Drive. PostgreSQL stores mapping metadata and role grants.

## Dependencies and connections

A storage operation depends on mailbox-to-connection assignment, org consistency, valid provider config, worker service auth/capability validation, database grants, secret delivery and provider availability. No-assignment/invalid route should fail closed rather than use an unrelated default. Storage provider auth is separate from BYOS user's mailbox decryption key.

## Existing implementation

Source includes provider-neutral worker interfaces and S3-compatible/MinIO and Google Drive paths (`GoogleDriveStorage` at `services/storage-worker/main.go:94`), plus a mock Drive provider. API has connection management, connection test, Drive OAuth and storage migration endpoints — note that `services/api/onboarding.go:625-634` currently rejects non-MinIO providers during onboarding as `"coming soon"`, contradicting the runtime adapter. Worker route code resolves explicit mailbox mapping and validates org relationship. Migration 077 defines least-privilege group grants for routing columns. The expected dedicated login DSN secret is absent. Current route and migration artifacts include worktree changes/untracked files and may not exist in HEAD.

## Existing design and architectural decisions

`docs/c69_storage_architecture_decision.md` states provider-neutral object storage intent. C6.9.7.1 docs describe storage capability authorization. C6.9.7.13 reports route remediation; C6.9.7.14/15 address DB identity. C6.9.7.15 found PostgreSQL PUBLIC TEMPORARY, CONNECT and function EXECUTE in its synthetic database; it revoked these only inside that disposable fixture. Existing DB PUBLIC state remains unknown. The explicit assignment model and no silent fallback are key decisions reflected in source.

## Available testing evidence

Go worker tests exist, including `storage_routing_test.go` in the current untracked worktree. C6.9.7.13 has static/package testing evidence. C6.9.7.15 records a PostgreSQL 16.16 isolated runtime exercise with role attributes/membership, permission allow/deny, migration repeatability and cleanup evidence. This is not evidence about the persistent local database or all schema objects. No storage test ran for this map.

## Known limitations and issues

The missing worker secret blocks documented local startup. Migration 077 and setup SQL are untracked at audit baseline. Existing persistent DB schema, grants, route data and migration state are unknown. Google Drive live OAuth requires external setup; mock Drive is the local option. Backup/restore scripts need post-restore role assertion because prior report notes suppressed role-restore failures.

## Unverified assumptions

Complete provider behavior, real local MinIO route, every cross-org denial, provider outage behavior, key rotation, migration on a clean database, and actual database ACLs need scoped disposable testing.

## Future improvement ideas

Establish repeatable local worker-login provisioning, post-restore ACL checks, provider-specific acceptance and explicit boundaries for PUBLIC ACL policy. Do not broaden provider support before core mailbox isolation is measured.

## Related diagrams

[Storage architecture](../diagrams/05-storage.mmd), [service architecture](../diagrams/02-service-architecture.mmd), [security and crypto](../diagrams/04-security-crypto.mmd).

## Related documentation

[Infrastructure](../infrastructure/infrastructure.md), [Security](../security/security.md), C6.9.7.1, C6.9.7.13–15, `docs/c69_storage_architecture_decision.md`, and `docs/BYOS_MASTER_PROJECT_STATUS_AND_LOCAL_COMPLETION_ROADMAP.md`.

## Diagram: Storage

The embedded block is a snapshot. Canonical editable source: [05-storage.mmd](../diagrams/05-storage.mmd). Keep both synchronized under the implementation update rules.

```mermaid
flowchart LR
  Org[Organization storage connection]
  Mailbox[Mailbox]
  Mapping[(mailbox_storage explicit assignment)]
  Connection[(storage_connections provider config)]
  API[API validates/configures assignment]
  Worker[Storage Worker route lookup and fail-closed checks]
  S3[S3-compatible / local MinIO]
  Drive[Google Drive adapter]
  Mock[Mock Drive adapter]
  Payload[Encrypted object payload]
  DBRole[(PostgreSQL worker role: narrow routing reads)]
  Org --> Connection
  Mailbox --> Mapping
  Mapping --> Connection
  API --> Mapping
  API --> Connection
  Worker --> Mapping
  Worker --> Connection
  Worker --> DBRole
  Worker --> S3
  Worker --> Drive
  Worker --> Mock
  Worker --> Payload
  Payload --> S3
  Payload --> Drive
  Payload --> Mock
```


