# C6.9.7.15 PostgreSQL 16 Storage Worker Identity Security Review

## 1. Executive verdict: PARTIAL

The source migration limits the new group's direct database, schema, and table privileges, and the worker now requires a DSN username of `storage_worker_login`. Runtime verification was executed against an isolated synthetic PostgreSQL 16.16 database. The login, membership, and effective ACL assertion script returned its success row after the test database's PUBLIC TEMPORARY, other-database CONNECT, and synthetic-function EXECUTE grants were revoked locally. The initial runtime showed all three PUBLIC-derived privileges before revocation. No production or existing BYOS database was contacted. The isolated resources were removed after evidence was saved.

## 2. Initial repository state

The initial checkout for this milestone was branch `main`, HEAD `863b246f7d343a6afcfded39295d48759884491d`. Existing uncommitted C6.9.7.13 and C6.9.7.14 work was present. No reset, checkout, stash, cleanup, commit, or discard operation was used.

```text
git branch --show-current; git rev-parse HEAD; git status --short
main
863b246f7d343a6afcfded39295d48759884491d
 M docs/05-local-dev-start.md
 M infra/docker-compose.yml
 M services/storage-worker/main.go
 M services/storage-worker/retrieve_stream_test.go
 M services/storage-worker/roundtrip_test.go
 M services/storage-worker/storage_c697_test.go
?? docs/c697_storage_routing_remediation_c6_9_7_13.md
?? docs/c697_storage_worker_database_identity_c6_9_7_14.md
?? infra/postgres/migrations/077_storage_worker_least_privilege.sql
?? services/storage-worker/storage_routing_test.go
?? tools/storage_worker_db_identity_verify.sql
```

No existing database, secret contents, container, volume, or network was accessed or changed. A read-only exact-name inventory for the proposed disposable resources returned no names:

```text
docker ps -a --filter "name=^/byos-c697-15-pg16$" --format "{{.Names}}"; docker volume ls --filter "name=^byos-c697-15-pgdata$" --format "{{.Name}}"; docker network ls --filter "name=^byos-c697-15-net$" --format "{{.Name}}"
EXIT=0
```

Final preflight found the existing BYOS containers below; every listed container is exited. None has the proposed container name, and none is attached to the not-yet-created proposed network:

```text
docker ps -a --filter "name=byos" --no-trunc --format "{{.ID}}|{{.Names}}|{{.Status}}|{{.Networks}}"
5885b1201a0edc832b82b6a92c972bb0f9ac104886f5c2f9780b5ec4037d983d|byos-mail-router|Exited (1) 15 hours ago|byos-email_default
394ecb3482196574375e8f78ad6657cd7434b2efe81a46fce8c7f6ee547568a1|byos-api|Exited (1) 15 hours ago|byos-email_default
d2a8466d6ddd80e12839e818e833f4cb4eb9bf075d12b17d31f4456c064a93ba|byos-crypto-worker|Exited (255) 2 hours ago|byos-email_default
711f14e1f30178cebfe8e15e0029f4793ee38e17e842bb9935f41aca3fc96933|byos-storage-worker|Exited (255) 2 hours ago|byos-email_default
ad7670ac3e9768091c42aa786a66181d4a16a86fbb28cb15e1e9b369509754dc|byos-admin-api|Exited (255) 2 hours ago|byos-email_default
d55706a2d60c373c590775c7cf11fe683f93a86d412a5d159dcd6e4c3bec1d1b|byos-webmail|Exited (255) 2 hours ago|byos-email_default
1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a|byos-outbound-worker|Exited (137) 15 hours ago|byos-email_default
72e2b4cee994633b528f6efddaa5678a1c6db5ae5068e70727408f10aa83774e|byos-postgres|Exited (255) 2 hours ago|byos-email_default
da70e9e2b0f4a6d7673e25bb556d5a81ff79edb01a3c19b61eba86b3abef4c19|byos-support-crm|Exited (143) 4 weeks ago|byos-email_default
41e62c2517768cd921358ac0a73e20d2dfc6f89dab9e5ccb30032b4037e35295|byos-migrate|Exited (0) 15 hours ago|byos-email_default
aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7|byos-postfix|Exited (143) 15 hours ago|byos-email_default
07f89a01d218d99c048d6dc4c29c4706fd777a59a0619dcb3b87272d23a2e767|byos_relb_redis|Exited (255) 2 hours ago|bridge
2f8732ec21f3adfdf2d0150fdf85f7743947b3baf5c7478da30a11d3fea71e1b|byos_relb_pg|Exited (255) 2 hours ago|bridge
6ad4ea19667fcdd0a994c61ed96c55f95e056c4565ede1e0cdb423391273128a|byos-control-plane|Exited (255) 2 hours ago|byos-email_default
93ee134bcf9f4994f3383a648a042ff2479729ca8c95e654b10b252cae3a8f5f|byos-public-site|Exited (255) 2 hours ago|byos-email_default
f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb|byos-inbound-bridge|Exited (0) 15 hours ago|byos-email_default
7199c4dceb5f75d419c1ba6d68dab0f1b93b50a4f3048b09a6feda36fff0c646|byos-redis|Exited (255) 2 hours ago|byos-email_default
4b0a180f2dc6a49b187664077167be9520dd730dec1e6867433698b7523b2b92|byos-minio-init|Exited (0) 15 hours ago|byos-email_default
1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc|byos-mailpit|Exited (0) 15 hours ago|byos-email_byos-net,byos-email_default
2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245|byos-rspamd|Exited (0) 15 hours ago|byos-email_default
227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0|byos-minio|Exited (255) 2 hours ago|byos-email_default
EXIT=0
```

The existing named BYOS volumes and networks are separate from the proposed names. The proposed container command mounts only the new `byos-c697-15-pgdata` named volume; it contains no host-path bind mount or reference to an existing volume.

```text
docker volume ls --filter "name=byos" --format "{{.Name}}"
byos-cargo-cache
byos-email_minio-data
byos-email_postgres-archive
byos-email_postgres-data
byos-email_redis-data
byos-rust-target
byos-worker-target
byos_cargo_cache
EXIT=0

docker network ls --no-trunc --format "{{.ID}}|{{.Name}}|{{.Driver}}|{{.Scope}}"
d123ecf1ec81df2c936760e676d3a22d52ceda046a9bfb38271591f186997754|byos-email_byos-net|bridge|local
3cd72472d8a5c6abd3e5f239b57c3ba5cff4e8f256409cc75b181dd6c96e6f4b|byos-email_default|bridge|local
EXIT=0
```

The local host has no listener on PostgreSQL's default port, and the specified image is not present locally. No image pull was performed:

```text
$listeners = Get-NetTCPConnection -State Listen -LocalPort 5432 -ErrorAction SilentlyContinue; if ($listeners) { $listeners | Select-Object LocalAddress,LocalPort,OwningProcess } else { 'NO_LISTENER_ON_5432' }
NO_LISTENER_ON_5432
EXIT=0

docker image inspect postgres:16.16-alpine --format "{{.Id}}|{{json .RepoDigests}}|{{.Os}}|{{.Architecture}}"
Error response from daemon: No such image: postgres:16.16-alpine
EXIT=1
```

Docker Hub lists the requested tag as PostgreSQL 16.16 with index digest `sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93` and `linux/amd64` manifest digest `sha256:a21b89cba8b1d2fde2c32d6bf5b50d540ab370ac05e93dfc63ad36a8893341ae`. The proposed command pins the index digest. The proposed network will be created with Docker `--internal`; no BYOS services are attached to it, and the container command publishes no host port. The login uses no password and no production credentials or existing secrets are passed to the container.

Files edited in this milestone:

| File | Reason |
|---|---|
| `tools/storage_worker_db_identity_verify.sql` | Expand read-only assertions to effective PostgreSQL 16 membership, PUBLIC, database, schema, table/column, sequence, and function privileges. |
| `docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md` | Record source review, privilege gaps, static evidence, runtime plan, and approval boundary. |

## 3. Files inspected

- `infra/postgres/migrations/077_storage_worker_least_privilege.sql`
- `tools/storage_worker_db_identity_verify.sql`
- `services/storage-worker/main.go`
- `services/storage-worker/storage_routing_test.go`
- `infra/docker-compose.yml`
- `docs/05-local-dev-start.md`
- `tools/backup_encrypted.ps1`, `tools/backup_encrypted.sh`
- `tools/restore_encrypted.ps1`, `tools/restore_encrypted.sh`
- Earlier role/privilege migrations `002`, `006`, `007`, and `076`
- PostgreSQL 16 role membership, role attribute, privilege, and system-information documentation

## 4. Migration 077 findings

The migration is repeatable for the privileges and role attributes it explicitly manages. It creates or alters `role_storage_worker` as `NOLOGIN`, `NOINHERIT`, `PASSWORD NULL`, `NOSUPERUSER`, `NOCREATEDB`, `NOCREATEROLE`, `NOREPLICATION`, and `NOBYPASSRLS` (`infra/postgres/migrations/077_storage_worker_least_privilege.sql:8-26`). It revokes this role's direct privileges on the current database, `public` schema, and the three routing tables, then grants database CONNECT, schema USAGE, and SELECT on the exact routing columns (`infra/postgres/migrations/077_storage_worker_least_privilege.sql:32-48`). It does not create a login or grant membership.

The revocations apply only to `role_storage_worker` (`077:32-41`). The migration does not revoke or grant privileges for unrelated application roles. It does not clear this group's grants on other schemas, tables, columns, sequences, or functions; nor does it remove role memberships. Those states are not represented in the canonical migration history for this new role, but could exist in a database provisioned outside that history. The migration alone therefore is not a complete privilege-convergence mechanism for a pre-existing manually altered role.

Earlier migrations 006 and 007 reference a distinct role named `storage_worker` and give it table-level SELECT on `storage_connections` and `mailbox_storage` if it exists. Migration 077 uses the different name `role_storage_worker`. There is no canonical migration assigning either identity as a member of the other. Catalog state is unknown, so the assertion script checks the login's entire membership graph.

The static role-grant excerpt is:

```text
rg -n "CREATE ROLE role_storage_worker|REVOKE ALL PRIVILEGES|GRANT SELECT|NOINHERIT|PASSWORD NULL" infra/postgres/migrations/077_storage_worker_least_privilege.sql
8:        CREATE ROLE role_storage_worker WITH
15:            NOINHERIT
16:            PASSWORD NULL;
25:            NOINHERIT
26:            PASSWORD NULL;
32:    EXECUTE format('REVOKE ALL PRIVILEGES ON DATABASE %I FROM role_storage_worker', current_database());
36:REVOKE ALL PRIVILEGES ON SCHEMA public FROM role_storage_worker;
39:REVOKE ALL PRIVILEGES ON TABLE public.storage_connections FROM role_storage_worker;
40:REVOKE ALL PRIVILEGES ON TABLE public.mailbox_storage FROM role_storage_worker;
41:REVOKE ALL PRIVILEGES ON TABLE public.mailboxes FROM role_storage_worker;
43:GRANT SELECT (id, org_id, mailbox_id, provider, provider_type, config, encrypted, bucket_name, status, is_active)
45:GRANT SELECT (mailbox_id, storage_connection_id, status)
47:GRANT SELECT (id, org_id)
EXIT=0
```

## 5. PostgreSQL 16 membership findings

PostgreSQL 16 supports per-membership `INHERIT`, `SET`, and `ADMIN` options. `NOINHERIT` on the login controls defaults; it does not override a membership explicitly granted `WITH INHERIT TRUE`. `SET FALSE` prevents the login from switching to the group role. `pg_has_role(..., 'MEMBER'|'USAGE'|'SET')` reports membership, immediately usable inherited privileges, and role-switch capability separately. [PostgreSQL 16 role membership](https://www.postgresql.org/docs/16/role-membership.html), [PostgreSQL 16 `pg_has_role`](https://www.postgresql.org/docs/16/functions-info.html).

The intended relationship remains: login `storage_worker_login`, `NOINHERIT`, exactly one membership in `role_storage_worker`, with `INHERIT TRUE`, `SET FALSE`, and no ADMIN option. The source setup documentation proposes that shape. The repository migration source does not create the login or membership. The isolated catalog state and assertion results are recorded in Section 13; no existing PostgreSQL catalog was queried.

The worker loader statically requires a PostgreSQL URL containing an explicit username and database path, then checks that `pgx.ParseConfig` resolves the username as `storage_worker_login`. The direct `DATABASE_URL` fallback is not used. This validates DSN selection only; it does not prove the account behind that DSN has intended database privileges.

## 6. Effective privilege and PUBLIC analysis

The `has_database_privilege`, `has_schema_privilege`, `has_table_privilege`, `has_column_privilege`, `has_sequence_privilege`, and `has_function_privilege` calls in the assertion script name `storage_worker_login` (or its role OID). These functions evaluate effective permissions, including applicable PUBLIC and membership grants. `aclexplode` separately checks direct database, schema, table, and column ACL entries for the login/group, plus table/column ACL entries for PUBLIC. Role-catalog checks reject additional memberships, an ADMIN option, an ability to use unrelated roles, and `SET ROLE` to the group. Application type/language/tablespace privileges are outside this script's scope and remain a follow-up if they enter the worker threat model.

The migration's database ACL block revokes/grants only to `role_storage_worker` (`077:32-33`); it does not remove database ACLs from PUBLIC. PostgreSQL's documented defaults give PUBLIC CONNECT and TEMPORARY on databases. Consequently, unless those ACLs are changed in a database, this login gets effective TEMPORARY on its target database and may get CONNECT on other non-template databases. The assertion script explicitly fails for either condition (`tools/storage_worker_db_identity_verify.sql:103-110`). PostgreSQL documents these default database privileges in [Privileges](https://www.postgresql.org/docs/16/ddl-priv.html).

PostgreSQL also grants EXECUTE on functions and procedures to PUBLIC by default. Migration 077 has no function grants or revocations (`077:32-48`). Canonical migrations define application functions in `public`; the source search found no `REVOKE EXECUTE` or function default-privilege revocation. The effective function check in the assertion script (`tools/storage_worker_db_identity_verify.sql:230-236`) therefore is expected to flag application functions unless the database has additional ACL hardening. The static search output is:

```text
rg -n -i "REVOKE .*EXECUTE|ALTER DEFAULT PRIVILEGES.*FUNCTION|CREATE( OR REPLACE)? FUNCTION|SECURITY DEFINER" infra/postgres/migrations
infra/postgres/migrations\030_support_crm.sql:60:CREATE OR REPLACE FUNCTION prevent_audit_log_modification()
infra/postgres/migrations\052_contacts_metadata.sql:10:CREATE OR REPLACE FUNCTION update_contacts_updated_at()
infra/postgres/migrations\059_calendars_and_events.sql:38:CREATE OR REPLACE FUNCTION update_calendar_updated_at()
infra/postgres/migrations\070_attachment_encryption_v2_and_delivery.sql:67:CREATE OR REPLACE FUNCTION enforce_attachments_v2_immutable()
infra/postgres/migrations\071_outbound_delivery_operations.sql:55:CREATE OR REPLACE FUNCTION public.prevent_delivery_audit_modification()
infra/postgres/migrations\075_support_agent_least_privilege_hardening.sql:6:CREATE OR REPLACE FUNCTION enforce_support_agent_outbound_queue_boundaries()
EXIT=0
```

This source search does not establish the actual ACLs of functions in any existing database. It also does not establish whether any other database or schema ACL has been altered manually. The PUBLIC TEMPORARY and function EXECUTE allowances are not accepted as “only CONNECT and routing-column SELECT” for the stated least-privilege target. Their removal needs a separate ACL inventory and decision because removing privileges from PUBLIC can affect unrelated clients. No such change was made.

## 7. Assertion script review

The original script checked exact role membership catalog rows and some effective `has_*_privilege` results, but missed PostgreSQL 16 `pg_has_role`, PUBLIC TEMPORARY, CONNECT to other databases, unrelated schemas, sequences, and function EXECUTE. This milestone expanded the script to cover those cases and to inspect direct ACLs and role ownership.

The current script checks:

- Role flags, one exact login membership, no ADMIN, group no-parent-membership, `pg_has_role` MEMBER/USAGE/SET behavior, and no membership in other roles.
- Effective database CONNECT and denial of CREATE/TEMPORARY and CONNECT to other non-template databases.
- Effective schema USAGE/CREATE across application schemas.
- Required routing-column SELECT and no unexpected SELECT on any other application column/table.
- Direct table grants and direct column grants to login/group/PUBLIC.
- Effective table and column INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES, and TRIGGER denial.
- Effective sequence USAGE/SELECT/UPDATE denial and function/procedure EXECUTE denial.
- No application object/database ownership by the login or group.

The assertion script is read-only: it contains catalog/privilege queries and raises exceptions; it does not create roles or change ACLs. It evaluates the named login, rather than assuming the group's privileges describe the login. Its PostgreSQL 16 syntax and behavior were exercised against the disposable fixture; exact outputs are recorded in Section 13. This does not establish ACL state in an existing database.

## 8. Backup and restore findings

The encrypted backup scripts export cluster globals using `pg_dumpall --globals-only`, which includes cluster role definitions and memberships, and package the globals file with the database archive. The simple `scripts/backup_db.ps1` database-only dump does not export roles.

The encrypted PowerShell and shell restore scripts run `psql ... -f restore_globals.sql` with output suppressed and `|| true`, then also suppress `pg_restore` failures. A restore can therefore continue after role or membership errors. The database may restore while the worker login/membership is absent or incorrect. A post-restore role/privilege assertion is needed. Backup/restore behavior was not changed in this milestone.

## 9. Static checks and exact outputs

Storage-worker tests:

```text
go test ./... -count=1
ok  	byos.email/services/storage-worker	3.842s
EXIT=0
```

Go analysis:

```text
go vet ./...
EXIT=0
```

Compose parse, without starting services:

```text
docker compose -f infra/docker-compose.yml config --quiet
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"SMS_GATEWAY_KEY\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"SMTP_USERNAME\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"TWILIO_FROM_NUMBER\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"SMS_GATEWAY_URL\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"BYOS_DEV_MODE\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"GREENWEB_TOKEN\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"SMTP_PASSWORD\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"TWILIO_ACCOUNT_SID\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"OTP_HMAC_SECRET\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"SMTP_HOST\" variable is not set. Defaulting to a blank string."
time="2026-12-28T13:13:57+06:00" level=warning msg="The \"TWILIO_AUTH_TOKEN\" variable is not set. Defaulting to a blank string."
EXIT=0
```

Whitespace check:

```text
git diff --check
warning: in the working copy of 'docs/05-local-dev-start.md', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'infra/docker-compose.yml', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/main.go', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/retrieve_stream_test.go', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/roundtrip_test.go', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/storage_c697_test.go', LF will be replaced by CRLF the next time Git touches it
EXIT=0
```

Local PostgreSQL client availability:

```text
$cmd=Get-Command psql -ErrorAction SilentlyContinue; if ($cmd) { psql --version } else { 'psql unavailable' }
psql unavailable
EXIT=0
```

No SQL migration, role assertion, direct connection, permission probe, or runtime PostgreSQL command was executed.

## 10. Runtime verification status

Runtime verification has now been executed against the disposable synthetic database described in Section 13. It does not establish ACL state in any existing or production database. The initial exact-name inventory found no proposed resources. Only the specifically named disposable network, volume, and container were created; those resources were removed after identity checks and evidence capture. No existing BYOS resource lifecycle operation was run.

The runtime test used an isolated PostgreSQL 16.16 Alpine container, synthetic schema and data, and disposable network/volume. The official image currently publishes `postgres:16.16-alpine`; the PostgreSQL version policy lists 16.16 as the current PostgreSQL 16 minor. [Docker Official Image tags](https://hub.docker.com/_/postgres/tags?name=16-alpine), [PostgreSQL versioning policy](https://www.postgresql.org/support/versioning/).

### Isolated runtime plan and executed commands

Exact resource names:

| Resource | Proposed name |
|---|---|
| Container | `byos-c697-15-pg16` |
| Image | `postgres:16.16-alpine` (PostgreSQL 16.16) |
| Network | `byos-c697-15-net` |
| Volume | `byos-c697-15-pgdata` |
| Database | `c697_identity_test` |

Preflight commands (read-only; stop if any output is non-empty):

```powershell
docker ps -a --filter "name=^/byos-c697-15-pg16$" --format "{{.Names}}"
docker volume ls --filter "name=^byos-c697-15-pgdata$" --format "{{.Name}}"
docker network ls --filter "name=^byos-c697-15-net$" --format "{{.Name}}"
```

Creation commands (executed after explicit approval):

```powershell
docker network create --driver bridge --internal --label codex.milestone=C6.9.7.15 byos-c697-15-net
docker volume create --label codex.milestone=C6.9.7.15 byos-c697-15-pgdata
docker run --detach --name byos-c697-15-pg16 --label codex.milestone=C6.9.7.15 --label codex.resource=disposable --network none --env POSTGRES_HOST_AUTH_METHOD=trust --env POSTGRES_DB=c697_identity_test --mount type=volume,source=byos-c697-15-pgdata,target=/var/lib/postgresql/data postgres:16.16-alpine@sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -Atqc "SHOW server_version"
docker inspect --type container --format "{{.Id}}" byos-c697-15-pg16
docker network inspect --format "{{.Id}}" byos-c697-15-net
docker volume inspect --format "{{.Name}}|{{.Driver}}|{{index .Labels \"codex.milestone\"}}" byos-c697-15-pgdata
```

The named `byos-c697-15-net` resource is created with `--internal` and stays empty. The test container uses Docker's built-in `none` network, so it has no network interface or route and is not attached to the named network; tests connect to PostgreSQL's loopback from inside the container through `docker exec`. This avoids access to the host or other Docker networks. No host port is published, no bind mount is used, and only the new labeled named volume is mounted. `trust` is limited to container-local loopback and uses no database password. No existing BYOS service is attached to the named test network.

After PostgreSQL is ready, create fixture tables with synthetic columns, copy and apply migration 077, then create the passwordless test login and exact membership:

```powershell
@'
CREATE TABLE public.mailboxes (id uuid PRIMARY KEY, org_id uuid NOT NULL, private_fixture text);
CREATE TABLE public.mailbox_storage (mailbox_id uuid, storage_connection_id uuid, status text);
CREATE TABLE public.storage_connections (id uuid PRIMARY KEY, org_id uuid NOT NULL, mailbox_id uuid, provider text, provider_type text, config jsonb, encrypted boolean, bucket_name text, status text, is_active boolean, private_fixture text);
'@ | docker exec -i byos-c697-15-pg16 psql -U postgres -d c697_identity_test -v ON_ERROR_STOP=1
docker cp infra/postgres/migrations/077_storage_worker_least_privilege.sql byos-c697-15-pg16:/tmp/077_storage_worker_least_privilege.sql
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -v ON_ERROR_STOP=1 -f /tmp/077_storage_worker_least_privilege.sql
@'
CREATE ROLE storage_worker_login WITH LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD NULL;
GRANT role_storage_worker TO storage_worker_login WITH INHERIT TRUE, SET FALSE;
INSERT INTO public.mailboxes VALUES ('11111111-1111-4111-8111-111111111111', 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', 'synthetic-private');
'@ | docker exec -i byos-c697-15-pg16 psql -U postgres -d c697_identity_test -v ON_ERROR_STOP=1
docker cp tools/storage_worker_db_identity_verify.sql byos-c697-15-pg16:/tmp/storage_worker_db_identity_verify.sql
```

Before continuing after `docker run`, poll only the disposable container until it accepts local connections:

```powershell
$postgresReady = $false
for ($attempt = 0; $attempt -lt 30; $attempt++) {
    docker exec byos-c697-15-pg16 pg_isready -U postgres -d c697_identity_test *> $null
    if ($LASTEXITCODE -eq 0) { $postgresReady = $true; break }
    Start-Sleep -Seconds 1
}
if (-not $postgresReady) { throw 'Disposable PostgreSQL did not become ready' }
```

Before adjusting any ACL, capture the effective PUBLIC-derived TEMPORARY and other-database CONNECT results and demonstrate a temporary table can be created by the test login. The assertion script is expected to raise on the default TEMPORARY exception. In this disposable database only, revoke those PUBLIC grants, rerun the assertion, and test that temporary-table creation and connection to the default `postgres` database are then denied:

```powershell
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -c "SELECT has_database_privilege('public', current_database(), 'TEMPORARY') AS public_temp, has_database_privilege('storage_worker_login', current_database(), 'TEMPORARY') AS login_temp;"
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -c "SELECT datname, has_database_privilege('storage_worker_login', oid, 'CONNECT') AS login_connect FROM pg_database WHERE datname <> current_database() AND NOT datistemplate;"
docker exec byos-c697-15-pg16 psql -U storage_worker_login -d c697_identity_test -c "CREATE TEMP TABLE temp_privilege_probe (id integer)"
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -f /tmp/storage_worker_db_identity_verify.sql
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -v ON_ERROR_STOP=1 -c "REVOKE TEMPORARY ON DATABASE c697_identity_test FROM PUBLIC; REVOKE CONNECT ON DATABASE postgres FROM PUBLIC;"
docker exec byos-c697-15-pg16 psql -U storage_worker_login -d c697_identity_test -c "CREATE TEMP TABLE temp_privilege_probe_after_revoke (id integer)"
docker exec byos-c697-15-pg16 psql -U storage_worker_login -d postgres -c "SELECT 1"
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -v ON_ERROR_STOP=1 -f /tmp/storage_worker_db_identity_verify.sql
docker exec byos-c697-15-pg16 psql -U storage_worker_login -d c697_identity_test -c "SELECT id, org_id FROM public.mailboxes"
```

The runtime plan will also run the following as `storage_worker_login`, expecting each permission-denied command to return a nonzero status: SELECT `private_fixture`, INSERT/UPDATE/DELETE a fixture row, TRUNCATE `mailboxes`, create a table in `public`, and `SET ROLE role_storage_worker`. The assertion script checks REFERENCES/TRIGGER and sequence privileges through effective privilege functions. Reapply migration 077 inside this disposable database, rerun the assertions, and repeat permitted/denied operations to check repeatability.

Preflight-documented cleanup template (superseded by the JSON-based PowerShell identity checks recorded in Section 13; its nested Go-template quoting did not survive PowerShell argument parsing):

```powershell
if (-not $capturedContainerId -or -not $capturedNetworkId) { throw 'Captured resource IDs are required' }
$containerIdentity = docker inspect --type container --format '{{.Id}}|{{index .Config.Labels "codex.milestone"}}|{{index .Config.Labels "codex.resource"}}|{{.HostConfig.NetworkMode}}|{{range .Mounts}}{{.Name}}:{{.Destination}};{{end}}' byos-c697-15-pg16
if ($LASTEXITCODE -ne 0 -or $containerIdentity -ne "$capturedContainerId|C6.9.7.15|disposable|none|byos-c697-15-pgdata:/var/lib/postgresql/data;") { throw 'Container identity, network mode, or mounts do not match this milestone' }
$networkIdentity = docker network inspect --format '{{.Id}}|{{index .Labels "codex.milestone"}}|{{.Internal}}|{{range .Containers}}{{.Name}};{{end}}' byos-c697-15-net
if ($LASTEXITCODE -ne 0 -or $networkIdentity -ne "$capturedNetworkId|C6.9.7.15|true|") { throw 'Network identity or attachments do not match this milestone' }
$volumeIdentity = docker volume inspect --format '{{.Name}}|{{.Driver}}|{{index .Labels "codex.milestone"}}' byos-c697-15-pgdata
if ($LASTEXITCODE -ne 0 -or $volumeIdentity -ne 'byos-c697-15-pgdata|local|C6.9.7.15') { throw 'Volume identity does not match this milestone' }

docker rm -f byos-c697-15-pg16
if ($LASTEXITCODE -ne 0) { throw 'Disposable container removal failed; keep volume and network' }
if (docker ps -a --filter "volume=byos-c697-15-pgdata" --format "{{.ID}}|{{.Names}}") { throw 'Unexpected container still references disposable volume' }
$networkIdentity = docker network inspect --format '{{.Id}}|{{index .Labels "codex.milestone"}}|{{.Internal}}|{{range .Containers}}{{.Name}};{{end}}' byos-c697-15-net
if ($LASTEXITCODE -ne 0 -or $networkIdentity -ne "$capturedNetworkId|C6.9.7.15|true|") { throw 'Network changed or has an unexpected attachment; preserve it' }
$volumeIdentity = docker volume inspect --format '{{.Name}}|{{.Driver}}|{{index .Labels "codex.milestone"}}' byos-c697-15-pgdata
if ($LASTEXITCODE -ne 0 -or $volumeIdentity -ne 'byos-c697-15-pgdata|local|C6.9.7.15') { throw 'Volume changed; preserve it' }
docker volume rm byos-c697-15-pgdata
if ($LASTEXITCODE -ne 0) { throw 'Disposable volume removal failed; keep network' }
$networkIdentity = docker network inspect --format '{{.Id}}|{{index .Labels "codex.milestone"}}|{{.Internal}}|{{range .Containers}}{{.Name}};{{end}}' byos-c697-15-net
if ($LASTEXITCODE -ne 0 -or $networkIdentity -ne "$capturedNetworkId|C6.9.7.15|true|") { throw 'Network changed or has an unexpected attachment; preserve it' }
docker network rm byos-c697-15-net
```

No broad Docker cleanup command is used. Rerun the exact-name preflight immediately before creation; if any proposed name exists, stop without deleting or reusing it. Capture the container and network IDs before testing, and save all test output in the repository report before evaluating these cleanup guards. Cleanup is gated by the captured IDs, milestone labels, expected network mode, exact named-volume mount, internal empty network, and repeated identity checks. It does not remove a same-named resource whose captured identity differs.

The official Docker Hub page lists `postgres:16.16-alpine` with multi-platform index digest `sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93`; the `linux/amd64` manifest digest is `sha256:a21b89cba8b1d2fde2c32d6bf5b50d540ab370ac05e93dfc63ad36a8893341ae`. The local daemon does not currently have this image. The proposed run command pins the index digest. [Docker Official Image tag and digest](https://hub.docker.com/layers/library/postgres/16.16-alpine/images/sha256-a21b89cba8b1d2fde2c32d6bf5b50d540ab370ac05e93dfc63ad36a8893341ae), [Docker internal network behavior](https://docs.docker.com/reference/cli/docker/network/create/).

## 11. Remaining risks and exact next milestone

- No login or effective ACL state in an existing or production database is established.
- The isolated runtime showed PUBLIC database TEMPORARY and CONNECT and synthetic-function EXECUTE before local test revocation; migration 077 does not change those PUBLIC defaults.
- Actual existing-database function and PUBLIC ACL effects remain unknown and need an authorized ACL inventory before any remediation.
- Migration 077 doesn't remove role memberships or unrelated-object grants that may have been added outside canonical migrations.
- Encrypted restore suppresses role-restore errors; role and effective privilege assertions must be part of post-restore acceptance.
- The runtime fixture is synthetic and does not model every application schema object; the assertion script's runtime coverage is limited to the fixture objects and catalogs present in that disposable database.

**Runtime scope:** the isolated runtime evidence is recorded in Section 13. No production or existing BYOS database was connected to or changed.

**Cleanup status:** exact disposable resources were removed after the evidence was captured and the recorded identities were rechecked. Cleanup evidence is recorded in Section 13.

## 12. Final preflight decision

The read-only inventory found none of the three proposed resource names in use. Existing BYOS containers, volumes, and networks are separate and are not reused by the plan. The new named network is intended to be internal and remain unattached; the PostgreSQL container uses Docker's built-in `none` network. Therefore the container has no host port, no host bind mount, no connection to existing BYOS services, and no network route to a production database or customer data. Only the newly created named volume is mounted. The run command supplies only the `POSTGRES_HOST_AUTH_METHOD=trust` setting and synthetic database name; it supplies no production credentials, copied secrets, or existing environment file. No password is generated.

At preflight time, the exact image tag was not cached locally. After approval, the pinned image was pulled and its digest, platform, and resulting runtime evidence were recorded in Section 13.

The preflight approval gate was subsequently approved. Runtime execution and cleanup are recorded in Section 13 with command outputs and captured resource identities.

## 13. Isolated PostgreSQL 16.16 runtime evidence

The user explicitly approved creation of the three named disposable resources and the synthetic passwordless login. The exact-name preflight was rerun immediately before creation and returned no proposed resource names. The run command used `--network none`, no `-p` option, no host bind, and mounted only the new labeled volume. The internal named network remained empty. The container used no production credentials, env file, or existing secrets.

### Resource creation and identity

Creation command output:

```text
docker network create --driver bridge --internal --label codex.milestone=C6.9.7.15 byos-c697-15-net
b107add7e0a9798c15d4c817f65b2c7ae296659237ccf2d57322c43842c63e3a
docker volume create --label codex.milestone=C6.9.7.15 byos-c697-15-pgdata
byos-c697-15-pgdata
```

The pinned image pull completed and `docker run` returned this container ID:

```text
Digest: sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93
Status: Downloaded newer image for postgres@sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93
e8d38184e4a9d5e45e702ae7e94c1e67a712fd85f47d8ec1bdd91a40b3d1d032
```

The readiness command returned the server version; image and resource inspections returned:

```text
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -Atqc "SHOW server_version"
16.16
docker inspect --type container --format "{{.Id}}|{{.HostConfig.NetworkMode}}|{{json .Config.Labels}}|{{json .Mounts}}" byos-c697-15-pg16
e8d38184e4a9d5e45e702ae7e94c1e67a712fd85f47d8ec1bdd91a40b3d1d032|none|{"codex.milestone":"C6.9.7.15","codex.resource":"disposable"}|[{"Destination":"/var/lib/postgresql/data","Driver":"local","Mode":"z","Name":"byos-c697-15-pgdata","Propagation":"","RW":true,"Source":"/var/lib/docker/volumes/byos-c697-15-pgdata/_data","Type":"volume"}]
docker network inspect --format "{{.Id}}|{{.Internal}}|{{json .Labels}}|{{json .Containers}}" byos-c697-15-net
b107add7e0a9798c15d4c817f65b2c7ae296659237ccf2d57322c43842c63e3a|true|{"codex.milestone":"C6.9.7.15"}|{}
docker volume inspect --format "{{.Name}}|{{.Driver}}|{{json .Labels}}" byos-c697-15-pgdata
byos-c697-15-pgdata|local|{"codex.milestone":"C6.9.7.15"}
docker image inspect postgres:16.16-alpine@sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93 --format "{{.Id}}|{{json .RepoDigests}}|{{.Os}}|{{.Architecture}}"
sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93|["postgres@sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93"]|linux|amd64
```

One earlier attempt to use nested quotes inside a Go-template inspection format failed in PowerShell with template parsing errors. It did not change resources. The JSON-format inspections above returned the identity, mount, network, and labels used for cleanup checks.

### Fixture, migration, login, and membership

The synthetic schema command created the three required routing tables. Migration 077 applied, then the dedicated login was created with `PASSWORD NULL` and exactly one membership. The provisioning output was:

```text
CREATE TABLE
CREATE TABLE
CREATE TABLE
DO
DO
REVOKE
GRANT
REVOKE
REVOKE
REVOKE
GRANT
GRANT
GRANT
CREATE ROLE
GRANT ROLE
INSERT 0 1
```

Runtime role-attribute, password, and membership queries returned:

```text
rolname             | rolcanlogin | rolinherit | rolsuper | rolcreatedb | rolcreaterole | rolreplication | rolbypassrls
role_storage_worker | f           | f          | f        | f           | f             | f              | f
storage_worker_login| t           | f          | f        | f           | f             | f              | f

rolname              | password_is_null
role_storage_worker  | t
storage_worker_login | t

member  | usage | can_set
t       | t     | f

roleid               | member                | inherit_option | set_option | admin_option
role_storage_worker  | storage_worker_login | t              | f          | f
```

The assertion script checks all login memberships and rejected no unrelated role membership. Initial run before PUBLIC ACL adjustment produced the expected failure:

```text
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -f /tmp/storage_worker_db_identity_verify.sql
psql:/tmp/storage_worker_db_identity_verify.sql:238: ERROR:  login has effective TEMPORARY privilege, including any PUBLIC-derived grant
CONTEXT:  PL/pgSQL function inline_code_block line 99 at RAISE
initial_assert_exit=3
```

### PUBLIC-derived privileges and their effects

Before changing ACLs, the database reported `PUBLIC` and the login both had TEMPORARY on `c697_identity_test`; the login had CONNECT to `postgres`. A synthetic SQL function demonstrated the default PUBLIC EXECUTE grant and was callable by the login:

```text
public_temp | login_temp
t           | t

datname  | login_connect
postgres | t

function                 | public_execute | login_execute
c697_public_exec_probe() | t              | t

result
synthetic-public-exec
```

These are actual least-privilege findings in the disposable database. They are accepted only as observed defaults for this experiment; they are not accepted privileges for the intended least-privilege login. In the disposable database only, the test revoked `TEMPORARY` on `c697_identity_test` from PUBLIC, `CONNECT` on `postgres` from PUBLIC, and EXECUTE on the synthetic function from PUBLIC. The login's `CREATE TEMP TABLE`, connection to `postgres`, and call to the synthetic function then each failed with permission denied. No ACL in an existing BYOS database was changed.

### Effective privileges and routing operations

After those isolated revokes, runtime effective privilege queries showed database CONNECT and public schema USAGE allowed; database CREATE/TEMPORARY and schema CREATE denied. The specified routing columns had SELECT; unrelated `private_fixture` columns did not. Table write/admin privileges and all three checked sequence privileges were false. The login had no EXECUTE on the synthetic function.

```text
db_connect | db_create | db_temp | schema_usage | schema_create
t          | f         | f       | t            | f

relname             | ins | upd | del | trunc | refs | trig
mailbox_storage     | f   | f   | f   | f     | f    | f
mailboxes           | f   | f   | f   | f     | f    | f
storage_connections | f   | f   | f   | f     | f    | f

seq_usage | seq_select | seq_update
f         | f          | f

function_execute
f
```

The login successfully selected `id, org_id` from the synthetic mailbox row and executed all three permitted routing-column SELECT statements. The actual mailbox result was:

```text
id                                   | org_id
11111111-1111-4111-8111-111111111111 | aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa
```

Each following negative probe returned nonzero with the pasted denial:

```text
PROBE=unrelated_mailboxes_column_select
ERROR:  permission denied for table mailboxes
EXIT=1
PROBE=unrelated_storage_connections_column_select
ERROR:  permission denied for table storage_connections
EXIT=1
PROBE=insert
ERROR:  permission denied for table mailboxes
EXIT=1
PROBE=update
ERROR:  permission denied for table mailboxes
EXIT=1
PROBE=delete
ERROR:  permission denied for table mailboxes
EXIT=1
PROBE=truncate
ERROR:  permission denied for table mailboxes
EXIT=1
PROBE=schema_create
ERROR:  permission denied for schema public
LINE 1: CREATE TABLE public.unauthorized_probe (id integer)
                     ^
EXIT=1
PROBE=temporary_table
ERROR:  permission denied to create temporary tables in database "c697_identity_test"
EXIT=1
PROBE=function_execute
ERROR:  permission denied for function c697_public_exec_probe
EXIT=1
PROBE=set_role
ERROR:  permission denied to set role "role_storage_worker"
EXIT=1
PROBE=create_role
ERROR:  permission denied to create role
DETAIL:  Only roles with the CREATEROLE attribute may create roles.
EXIT=1
PROBE=create_database
ERROR:  permission denied to create database
EXIT=1
PROBE=unrelated_database_connect
psql: error: connection to server on socket "/run/postgresql/.s.PGSQL.5432" failed: FATAL:  permission denied for database "postgres"
DETAIL:  User does not have CONNECT privilege.
EXIT=2
```

The assertion script returned its success row after the isolated PUBLIC revokes and again after migration 077 was reapplied. The repeat run also retained the exact membership options and denied unrelated-column SELECT:

```text
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -v ON_ERROR_STOP=1 -f /tmp/077_storage_worker_least_privilege.sql
DO
DO
REVOKE
GRANT
REVOKE
REVOKE
REVOKE
GRANT
GRANT
GRANT
docker exec byos-c697-15-pg16 psql -U postgres -d c697_identity_test -v ON_ERROR_STOP=1 -f /tmp/storage_worker_db_identity_verify.sql
DO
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

The post-repeat allowed mailbox SELECT returned the synthetic row shown above. The repeated unrelated-column SELECT returned `ERROR:  permission denied for table mailboxes` with exit code 1. Migration 077 repeatability was therefore demonstrated for this synthetic fixture; the function and PUBLIC ACL hardening were explicit local test setup and are not performed by migration 077.

### Cleanup

Evidence above was saved before cleanup. The identity guards compared captured container ID `e8d38184e4a9d5e45e702ae7e94c1e67a712fd85f47d8ec1bdd91a40b3d1d032`, network ID `b107add7e0a9798c15d4c817f65b2c7ae296659237ccf2d57322c43842c63e3a`, milestone labels, the `none` container network mode, empty port bindings, the exact named-volume mount, and the internal empty network.

```text
PRE_CLEANUP_GUARDS=OK|e8d38184e4a9d5e45e702ae7e94c1e67a712fd85f47d8ec1bdd91a40b3d1d032|b107add7e0a9798c15d4c817f65b2c7ae296659237ccf2d57322c43842c63e3a|byos-c697-15-pgdata|network=none|port_bindings={}|mount=byos-c697-15-pgdata:/var/lib/postgresql/data|internal=True|attachments=0
```

The exact container was the only container referencing the disposable volume. After removing it, Docker showed no remaining references. The network and volume identities still matched before their individual removals:

```text
e8d38184e4a9d5e45e702ae7e94c1e67a712fd85f47d8ec1bdd91a40b3d1d032|byos-c697-15-pg16
byos-c697-15-pg16
NETWORK_AFTER_CONTAINER_REMOVAL=b107add7e0a9798c15d4c817f65b2c7ae296659237ccf2d57322c43842c63e3a|True|attachments=0|label=C6.9.7.15
VOLUME_BEFORE_REMOVAL=byos-c697-15-pgdata|local|label=C6.9.7.15
VOLUME_REMOVAL_GUARDS=OK|byos-c697-15-pgdata|local|C6.9.7.15|no_container_references
byos-c697-15-pgdata
NETWORK_REMOVAL_GUARDS=OK|b107add7e0a9798c15d4c817f65b2c7ae296659237ccf2d57322c43842c63e3a|True|attachments=0|C6.9.7.15
byos-c697-15-net
```

The executed cleanup gates and exact-resource removals were:

```powershell
$capturedContainerId='e8d38184e4a9d5e45e702ae7e94c1e67a712fd85f47d8ec1bdd91a40b3d1d032'
$capturedNetworkId='b107add7e0a9798c15d4c817f65b2c7ae296659237ccf2d57322c43842c63e3a'
$c=@(docker inspect --type container byos-c697-15-pg16 | ConvertFrom-Json)[0]
$portJson=$c.HostConfig.PortBindings | ConvertTo-Json -Compress
if ($c.Id -ne $capturedContainerId -or $c.Config.Labels.'codex.milestone' -ne 'C6.9.7.15' -or $c.Config.Labels.'codex.resource' -ne 'disposable' -or $c.HostConfig.NetworkMode -ne 'none' -or $portJson -ne '{}' -or $null -ne $c.HostConfig.Binds -or @($c.Mounts).Count -ne 1 -or $c.Mounts[0].Name -ne 'byos-c697-15-pgdata' -or $c.Mounts[0].Destination -ne '/var/lib/postgresql/data' -or $c.Mounts[0].Type -ne 'volume') { throw 'Container identity or isolation mismatch; preserve all resources' }
$n=@(docker network inspect byos-c697-15-net | ConvertFrom-Json)[0]
if ($n.Id -ne $capturedNetworkId -or $n.Labels.'codex.milestone' -ne 'C6.9.7.15' -or -not $n.Internal -or @($n.Containers.PSObject.Properties).Count -ne 0) { throw 'Network identity or attachments mismatch; preserve all resources' }
$v=@(docker volume inspect byos-c697-15-pgdata | ConvertFrom-Json)[0]
if ($v.Name -ne 'byos-c697-15-pgdata' -or $v.Driver -ne 'local' -or $v.Labels.'codex.milestone' -ne 'C6.9.7.15') { throw 'Volume identity mismatch; preserve all resources' }
docker ps -a --filter "volume=byos-c697-15-pgdata" --no-trunc --format "{{.ID}}|{{.Names}}"
docker rm -f byos-c697-15-pg16
$remaining=@(docker ps -a --filter "volume=byos-c697-15-pgdata" --format "{{.ID}}|{{.Names}}")
if ($remaining.Count -ne 0) { throw 'Unexpected container still references disposable volume; preserve volume and network' }
# Re-inspected and compared the same captured network and volume IDs/labels before each removal.
docker volume rm byos-c697-15-pgdata
# Re-inspected and compared captured network ID, label, Internal=true, and zero attachments.
docker network rm byos-c697-15-net
```

The exact-name removal checks printed no output for the three disposable names. The post-cleanup BYOS inventory was pasted below; its BYOS IDs, names, statuses, mounts' volume names, and network IDs matched the inventory taken before cleanup.

The post-cleanup exact-name inventory produced no lines for the disposable container, volume, or network. The BYOS container IDs, names, exit codes, network attachments, volume names, and network IDs matched the pre-cleanup inventory; elapsed-time text advanced:

```text
5885b1201a0edc832b82b6a92c972bb0f9ac104886f5c2f9780b5ec4037d983d|byos-mail-router|Exited (1) 16 hours ago|byos-email_default
394ecb3482196574375e8f78ad6657cd7434b2efe81a46fce8c7f6ee547568a1|byos-api|Exited (1) 16 hours ago|byos-email_default
d2a8466d6ddd80e12839e818e833f4cb4eb9bf075d12b17d31f4456c064a93ba|byos-crypto-worker|Exited (255) 2 hours ago|byos-email_default
711f14e1f30178cebfe8e15e0029f4793ee38e17e842bb9935f41aca3fc96933|byos-storage-worker|Exited (255) 2 hours ago|byos-email_default
ad7670ac3e9768091c42aa786a66181d4a16a86fbb28cb15e1e9b369509754dc|byos-admin-api|Exited (255) 2 hours ago|byos-email_default
d55706a2d60c373c590775c7cf11fe683f93a86d412a5d159dcd6e4c3bec1d1b|byos-webmail|Exited (255) 2 hours ago|byos-email_default
1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a|byos-outbound-worker|Exited (137) 16 hours ago|byos-email_default
72e2b4cee994633b528f6efddaa5678a1c6db5ae5068e70727408f10aa83774e|byos-postgres|Exited (255) 2 hours ago|byos-email_default
da70e9e2b0f4a6d7673e25bb556d5a81ff79edb01a3c19b61eba86b3abef4c19|byos-support-crm|Exited (143) 4 weeks ago|byos-email_default
41e62c2517768cd921358ac0a73e20d2dfc6f89dab9e5ccb30032b4037e35295|byos-migrate|Exited (0) 16 hours ago|byos-email_default
aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7|byos-postfix|Exited (143) 16 hours ago|byos-email_default
07f89a01d218d99c048d6dc4c29c4706fd777a59a0619dcb3b87272d23a2e767|byos_relb_redis|Exited (255) 2 hours ago|bridge
2f8732ec21f3adfdf2d0150fdf85f7743947b3baf5c7478da30a11d3fea71e1b|byos_relb_pg|Exited (255) 2 hours ago|bridge
6ad4ea19667fcdd0a994c61ed96c55f95e056c4565ede1e0cdb423391273128a|byos-control-plane|Exited (255) 2 hours ago|byos-email_default
93ee134bcf9f4994f3383a648a042ff2479729ca8c95e654b10b252cae3a8f5f|byos-public-site|Exited (255) 2 hours ago|byos-email_default
f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb|byos-inbound-bridge|Exited (0) 16 hours ago|byos-email_default
7199c4dceb5f75d419c1ba6d68dab0f1b93b50a4f3048b09a6feda36fff0c646|byos-redis|Exited (255) 2 hours ago|byos-email_default
4b0a180f2dc6a49b187664077167be9520dd730dec1e6867433698b7523b2b92|byos-minio-init|Exited (0) 16 hours ago|byos-email_default
1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc|byos-mailpit|Exited (0) 16 hours ago|byos-email_byos-net,byos-email_default
2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245|byos-rspamd|Exited (0) 16 hours ago|byos-email_default
227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0|byos-minio|Exited (255) 2 hours ago|byos-email_default

byos-cargo-cache
byos-email_minio-data
byos-email_postgres-archive
byos-email_postgres-data
byos-email_redis-data
byos-rust-target
byos-worker-target
byos_cargo_cache

561a340b3a7a4ba606d0388eef0d10602f3780026cdf2caf33aac61a09068a4c|bridge|bridge|local
d123ecf1ec81df2c936760e676d3a22d52ceda046a9bfb38271591f186997754|byos-email_byos-net|bridge|local
3cd72472d8a5c6abd3e5f239b57c3ba5cff4e8f256409cc75b181dd6c96e6f4b|byos-email_default|bridge|local
7c4dde9fbbcc137eb756936cf2aaac23d86bf5305d7e99be4d38c5d36abdadaf|host|host|local
e6d00e133b17dbc873bd1958b54d5b9d7c011e73c0ce2da72af1a3af2e511bc6|none|null|local
```

Two inspection attempts and one initial cleanup guard stopped before deletion. Their raw output was:

```text
template parsing error: template: :1: unterminated quoted string
docker: 'docker volume inspect' requires at least 1 argument
Usage:  docker volume inspect [OPTIONS] VOLUME [VOLUME...]
See 'docker volume inspect --help' for more information
Unable to find image 'postgres:16.16-alpine@sha256:e7642ac3e515e24afb33f63eb6a21f3326e4c0ae6110129f5ef206ee48502c93' locally
```

The pinned image pull and test container start continued in that same command after the inspection-format errors. A subsequent nested template-format attempt returned `template parsing error: template: :1: function "codex" not defined` three times. The initial PowerShell guard then returned:

```text
Container identity or isolation mismatch; preserve all resources
At line:2 char:693
+ ... 'volume') { throw 'Container identity or isolation mismatch; preserve ...
+                 ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
    + CategoryInfo          : OperationStopped: (Container ident...e all resources:String) [], RuntimeException
    + FullyQualifiedErrorId : Container identity or isolation mismatch; preserve all resources
```

The inspection-format errors came from nested Go-template quoting through PowerShell. The guard false alarm came from PowerShell treating an empty `{}` port-bindings object as truthy. No removal command ran in those attempts. The final identity check read Docker JSON and compared serialized port bindings with `{}`; it returned the `PRE_CLEANUP_GUARDS=OK` evidence above. The digest-pinned PostgreSQL image remains in the local image cache; cleanup removed only the approved disposable container, volume, and network.
