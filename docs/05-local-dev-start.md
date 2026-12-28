# Local Development Start

## Prerequisites

Install these first:

- Docker Desktop
- Git
- Go
- Node.js
- pnpm or npm

Docker is required before the local infrastructure can run.

## Storage Worker Database Identity

The storage worker reads its PostgreSQL DSN only from
`infra/secrets/storage_worker_database_url.txt` through the Compose secret
`storage_worker_database_url`. The DSN must identify the dedicated login
`storage_worker_login`; the worker rejects an absent, empty, malformed, or
different-user DSN. It does not use `DATABASE_URL` as a fallback.

Before starting the Compose stack, an authorized local database administrator
must apply the canonical migrations and provision `storage_worker_login` with
only the `role_storage_worker` membership. The login should have
`NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS NOINHERIT`.
On PostgreSQL 16, grant the worker role with explicit membership options:

```sql
GRANT role_storage_worker TO storage_worker_login
    WITH INHERIT TRUE, SET FALSE;
```

Use a local-only password and a DSN shaped like this placeholder; replace
`<LOCAL_ONLY_PASSWORD>` before writing the file:

```text
postgresql://storage_worker_login:<LOCAL_ONLY_PASSWORD>@postgres:5432/byos
```

Create the secret file at `infra/secrets/storage_worker_database_url.txt` and
restrict its filesystem permissions to the local operator and Docker. Do not
put the real DSN in source control, shell history, documentation, or logs. No
login role or secret is created automatically by the migrations or startup
scripts.

Migration 077 grants only the routing query's required columns on
`storage_connections`, `mailbox_storage`, and `mailboxes`, plus database
CONNECT and schema USAGE. The login must not have other role memberships or
direct grants. PostgreSQL 16's default database ACL gives `PUBLIC` CONNECT and
TEMPORARY unless changed; removing TEMPORARY for just this login requires a
database-wide PUBLIC ACL change and is not performed by this setup.

For an authorized isolated database, run the read-only assertions in
`tools/storage_worker_db_identity_verify.sql` after applying migrations and
provisioning the login. Do not run that setup against a shared or production
database as part of ordinary local startup.

## Start Infrastructure

From PowerShell:

```powershell
cd F:\Codex\byos-email\infra
docker compose up
```

To run in the background:

```powershell
cd F:\Codex\byos-email\infra
docker compose up -d
```

## Local Service URLs

```text
PostgreSQL: localhost:5432
Redis:      localhost:6379
MinIO API:  http://localhost:9000
MinIO UI:   http://localhost:9001
SMTP:       localhost:1025
Rspamd UI:  http://localhost:11334
```

## MinIO Login

```text
Username: byosminio
Password: byosminio_dev_password
```

## First Build Target

Build the smallest working loop:

```text
Local test email
  -> Postfix
  -> Rspamd
  -> mail-router service
  -> crypto-worker boundary
  -> storage-worker
  -> encrypted object in MinIO
  -> webmail reads object
```

## Important Rule

Do not add real cryptography directly inside the mail router or webmail app.

Keep cryptography behind the crypto package and crypto-worker boundary until the cryptographic specification is approved.

