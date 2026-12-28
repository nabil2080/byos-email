# Infrastructure Data, Migrations, and Persistence

## PostgreSQL

The canonical Compose service uses PostgreSQL 16, the `postgres-data` named volume at the data directory, read-only mounts of initialization/migration sources, and a separate `postgres-archive` volume for WAL archive output. It also mounts the backup executable and a host-provided backup key file. No volume contents were inspected.

`infra/postgres/init/000_run_migrations.sh` initializes `schema_migrations` and applies unseen SQL files in its mounted migration directory for standalone first-init use. The Compose `migrate` service instead builds `tools/byos-migrate` and runs against PostgreSQL after its health check. `tools/byos-migrate` tracks migration version/name/checksum in the database. The canonical SQL sequence is under `infra/postgres/migrations`; proposed/unapplied files are separately marked under `migrations_unapplied/README.md` and are not the canonical active directory.

The database contains application, identity, mailbox, message, attachment, organization, support, calendar, storage-connection, mailbox-storage mapping, outbound-queue, and operational metadata according to migration and handler sources. The canonical `infra/postgres/migrations/` directory contains **76** SQL files spanning `001_init.sql`..`077_storage_worker_least_privilege.sql` (sequence number `005` is absent). During the isolated ephemeral PG16 run (`RUST-OUTBOUND-PG-01`), `049_masked_domain_dkim.sql` failed on a blank database unless org `00000000-0000-0000-0000-000000000aaa` was pre-seeded. Do not equate migration-file presence with the actual schema in an existing data volume. Current persistent database state was not queried. The project status register records manual provisioning and an unknown existing DB state for the storage-worker login; migration 077 grants routing query privileges but does not create its login or secret.

## Redis

Compose uses Redis 7, enables append-only persistence, and mounts `redis-data`. The repository’s `infra/redis/README.md` describes Redis as operational state (queues, rate-limit counters, short-lived locks, temporary job state), not readable long-term mailbox content or readable private keys. API and worker code use Redis for selected rate limiting, events, and queue/coordination behaviors; Redis absence/behavior is specific to each service, not a universal database fallback.

## MinIO and object storage

Compose runs MinIO with `minio-data` and a one-shot `minio-init` job. The latter configures the local `byos-mailbox` bucket. Storage worker environment names select endpoint, access material, bucket, encryption key file, and capability key file. Only configuration names are documented; local values and secret contents are omitted.

Storage routing uses PostgreSQL connection and explicit mailbox assignment records and provider adapters in the storage worker. The storage worker stores encrypted object payloads; the API/router provide authorization and routing context. Provider implementations include S3-compatible/MinIO and Google Drive paths plus a mock. Live provider access is not demonstrated by this repository inspection. See [storage area](../storage/storage.md) and the C6.9.7.13–15 reports.

## Backup and recovery

The Compose PostgreSQL command enables WAL archiving to the archive volume through `tools/byos-backup`. `tools/byos-backup` includes encrypted base backup/WAL archive, catalog, remote storage, retention, verification, and restore/PITR code. PowerShell/shell wrappers and `scripts/backup_db.ps1`, `scripts/restore_db.ps1`, plus `tools/backup_encrypted.*` and `tools/restore_encrypted.*` are present. Detailed procedures are in `docs/runbooks/backup_and_disaster_recovery.md` and `docs/runbooks/deployment_and_migration.md`.

Historical C6.8/C6.8.1 reports describe backup, remote/offsite, and restore exercises. Those records are retained as historical scope; no backup or restore was run in this task and no current backup completeness, key availability, RPO/RTO, or recoverability is asserted.
