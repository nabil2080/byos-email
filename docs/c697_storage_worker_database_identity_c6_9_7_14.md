# C6.9.7.14 Storage Worker Database Identity Report

## 1. Current-state inventory

The C6.9.7.13 work remains in the worktree. This milestone did not use Git reset, checkout, clean, commit, or push operations. The storage-worker and PostgreSQL services were not started, stopped, rebuilt, or recreated. No database or secret contents were read.

At the start of this milestone, migration 077 already created `role_storage_worker` as a non-login role and granted narrow column-level reads. It did not provision a login or membership. Compose pointed the storage worker at `/run/secrets/storage_worker_database_url`, with the host-side source `infra/secrets/storage_worker_database_url.txt`. That file is absent. The Go loader required a non-empty `DATABASE_URL_FILE`, but it accepted any non-empty value and did not reject the old `byos` superuser username.

The source history contains two other storage-role generations: migrations 006 and 007 mention a broad `storage_worker` role, while migration 077 uses the distinct name `role_storage_worker`. The source history contains no provisioning or membership for `storage_worker_login` or `role_storage_worker`. The only ignored dev-bootstrap role helper found is for the unrelated outbound worker; it does not configure storage-worker identity. No catalog query was made, so existing database role state is unknown.

Other role precedents are not copied: migration 002 creates `outbound_worker_login` with a development password in migration SQL and grants its group membership without explicit PostgreSQL 16 membership options. This identity's policy is instead documented without creating credentials.

Backup scripts `tools/backup_encrypted.ps1` and `.sh` export cluster globals with `pg_dumpall --globals-only`; restore scripts attempt to restore those roles and memberships before the database archive. Their restore commands suppress errors with `|| true`, so a restored role file does not establish that membership restoration succeeded. Restores require the role assertions below afterward. The simpler `scripts/backup_db.ps1` only dumps the database and does not include cluster roles.

## 2. Work already present from C6.9.7.13

- Mailbox routing joins mailbox, assignment, and storage connection and rejects lookup errors, absent mappings, cross-organization routes, invalid mailbox ownership, and non-active states.
- Mailbox operations no longer fall back to the platform adapter.
- Customer S3/provider configuration no longer inherits global endpoint or credentials.
- Compose uses the file secret path and `DATABASE_URL_FILE`; the Go worker has no direct `DATABASE_URL` fallback.
- Existing regression tests exercise individual and explicitly assigned company-shared routes.
- Migration 077 is not applied, and the dedicated secret file/login are not present.

## 3. New changes in C6.9.7.14

- The loader now accepts only a PostgreSQL URL with an explicit URL username, a database path, and the username `storage_worker_login`. Parse failures and other usernames return generic errors; the old `DATABASE_URL` variable is ignored.
- Tests now cover direct-URL non-fallback, missing and empty files, malformed URLs, missing URL username/database, rejection of the old `byos` username, and selection of a valid dedicated URL. The test password is synthetic and not a credential.
- Migration 077 now resets direct database, schema, and target-table privileges for `role_storage_worker` before granting CONNECT, schema USAGE, and only the routing query's SELECT columns. It pins the group to NOLOGIN, NOINHERIT, PASSWORD NULL, and the required non-elevated role attributes. It still creates no login and grants no membership.
- Local startup documentation describes the separate login provisioning boundary, PostgreSQL 16 membership options, placeholder DSN, secret-file location, and isolated privilege assertion script.
- Added a read-only SQL assertion script for an authorized isolated PostgreSQL 16 database. It checks role attributes, membership shape, group-role memberships, required routing-column SELECT permissions, and absence of public-schema table/column write access or unrelated-column SELECT.

## 4. Migration 077 review

Migration 077 is repeatable for the role attributes and the directly granted database, schema, and three target-table privileges it controls. Its target-column grants match the worker's routing query: `mailboxes(id, org_id)`, `mailbox_storage(mailbox_id, storage_connection_id, status)`, and `storage_connections(id, org_id, mailbox_id, provider, provider_type, config, encrypted, bucket_name, status, is_active)`.

The migration does not prove the group's absence of memberships in other roles or direct privileges on unrelated tables. It does not provision the login, and it has not been applied to a database. The read-only SQL assertions are intended to detect those extra memberships and effective table/column privileges after an authorized isolated setup.

The Compose image is PostgreSQL 16 (`postgres:16-alpine`). PostgreSQL 16 supports membership-specific `INHERIT` and `SET` options. The proposed login is `NOINHERIT`; the one expected membership is granted `WITH INHERIT TRUE, SET FALSE`, so the worker can use the narrow permissions without `SET ROLE`. PostgreSQL documents that the role-level `INHERIT` attribute sets defaults, while membership options can override inheritance and role switching. [PostgreSQL 16 role membership](https://www.postgresql.org/docs/16/role-membership.html), [GRANT membership options](https://www.postgresql.org/docs/16/sql-grant.html).

PostgreSQL grants `PUBLIC` CONNECT and TEMPORARY on databases by default. The migration does not revoke TEMPORARY from `PUBLIC`, because doing so would alter a database-wide ACL and needs a broader client inventory. Therefore, the dedicated login may still receive TEMPORARY through `PUBLIC`; this is a known exception to an absolute “only CONNECT” database privilege claim. [PostgreSQL 16 privileges](https://www.postgresql.org/docs/16/ddl-priv.html).

## 5. Role membership and privilege analysis

The target login must be created separately with `LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS`. Its only membership should be `role_storage_worker`, granted with `INHERIT TRUE, SET FALSE` and no ADMIN option. PostgreSQL 16's `INHERIT` role attribute alone is not an account-level privilege boundary: role memberships can carry explicit inheritance and SET options, and privileges can also arise from other memberships or direct grants.

The read-only assertion script checks that the login has exactly one membership, to `role_storage_worker`, with inheritance enabled, SET disabled, and no ADMIN option; the group has no parent memberships or public objects; both roles have non-elevated attributes; and the login has no effective write access to public relations or SELECT access outside the routing columns. The script also checks schema CREATE and database CREATE are absent. It does not assert that TEMPORARY is absent because PostgreSQL's default PUBLIC database ACL supplies it unless a database-wide ACL is changed.

No actual login, membership, ACL, or effective privilege inspection was possible: no database was queried, no login was created, and no migration was applied. The SQL assertion script remains unexecuted.

## 6. Secret provisioning design and local development

Compose's variable and mount agree: `DATABASE_URL_FILE=/run/secrets/storage_worker_database_url`, secret name `storage_worker_database_url`, and source `./secrets/storage_worker_database_url.txt` relative to the Compose file in `infra/`. The source file is absent. The worker now rejects non-PostgreSQL strings, missing URL usernames, missing database paths, parse failures, and any username except `storage_worker_login`; a separate `DATABASE_URL` value cannot override the file.

`docs/05-local-dev-start.md` tells a local operator to provision the login with an authorized database administrator, put a local-only DSN in the ignored secret location, and restrict filesystem ACLs. `.gitignore` already ignores `infra/secrets/`, so no new ignore rule was needed. It includes only a clearly marked placeholder. No login or secret is generated automatically. Production credentials were neither created nor rotated.

## 7. Database assignment integrity

The current model stores `mailboxes.org_id` and `storage_connections.org_id`, while `mailbox_storage` independently references the mailbox and connection. Existing foreign keys do not enforce matching organization IDs. A composite organization foreign key would require an organization key on `mailbox_storage` plus matching unique keys and additional handling for `storage_connections.mailbox_id IS NULL` company-shared connections. An unconditional mailbox-to-connection mailbox foreign key would reject shared connections. A trigger or revised mapping model could enforce the conditional rule, but either is a domain/schema change and could invalidate existing rows.

Before proposing a constraint, inventory every mapping joined to its mailbox and connection, classifying (a) individually assigned connections whose `mailbox_id` is non-null and equal to the mailbox, (b) shared connections whose `mailbox_id` is null and whose organization IDs match, and (c) missing, cross-organization, or otherwise inconsistent rows. Preserve the two valid categories and resolve any inconsistent rows before migration design. No assignment or schema was changed in this milestone.

## 8. Backup and restore implications

Encrypted backup scripts include cluster-global roles and memberships; the ordinary database dump script does not. Restore scripts suppress errors while restoring globals, so the dedicated login and membership must be rechecked after a restore. The secret DSN file is external to PostgreSQL globals and must be provisioned through the local/operations secret process after restore. No backup or restore was run or edited.

## 9. Files edited

| File | Reason |
|---|---|
| `services/storage-worker/main.go` | Validate URL shape and require the dedicated login name before returning a DSN. |
| `services/storage-worker/storage_routing_test.go` | Add DSN identity, malformed URL, missing database/user, empty file, and no-fallback cases. |
| `infra/postgres/migrations/077_storage_worker_least_privilege.sql` | Make the group role attributes explicit and reset its direct target privileges before the narrow grants. |
| `docs/05-local-dev-start.md` | Document safe local DSN placement and the external role-membership prerequisites. |
| `tools/storage_worker_db_identity_verify.sql` | Add read-only isolated-database assertions for role and effective object privileges. |
| `docs/c697_storage_worker_database_identity_c6_9_7_14.md` | Record inventory, implementation, evidence, limits, and verdict. |

The following pre-existing C6.9.7.13 worktree changes were preserved without edits in this milestone: `infra/docker-compose.yml`, `services/storage-worker/retrieve_stream_test.go`, `services/storage-worker/roundtrip_test.go`, `services/storage-worker/storage_c697_test.go`, `services/storage-worker/storage_routing_test.go` before its DSN-test additions, and `docs/c697_storage_routing_remediation_c6_9_7_13.md`. The routing test file is listed above because this milestone added test cases to it.

## 10. Tests and exact results

Storage-worker package tests:

```text
go test ./... -count=1
ok  	byos.email/services/storage-worker	4.552s
EXIT=0
```

Static Go analysis:

```text
go vet ./...
EXIT=0
```

Compose configuration parse, from repository root:

```text
docker compose -f infra/docker-compose.yml config --quiet
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"TWILIO_AUTH_TOKEN\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"SMS_GATEWAY_URL\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"SMTP_PASSWORD\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"BYOS_DEV_MODE\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"SMTP_HOST\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"SMS_GATEWAY_KEY\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"SMTP_USERNAME\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"GREENWEB_TOKEN\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"TWILIO_ACCOUNT_SID\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"TWILIO_FROM_NUMBER\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:51:48+06:00" level=warning msg="The \"OTP_HMAC_SECRET\" variable is not set. Defaulting to a blank string."
EXIT=0
```

Diff whitespace check:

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

Secret presence check (the command checked only existence, not contents):

```text
Test-Path infra/secrets/storage_worker_database_url.txt; (Get-Content infra/docker-compose.yml | Select-String -Pattern 'storage_worker_database_url|DATABASE_URL_FILE' | Measure-Object).Count
False
5
EXIT=0
```

The local PostgreSQL client is unavailable, so the read-only role/privilege SQL assertions were not run:

```text
$cmd=Get-Command psql -ErrorAction SilentlyContinue; if ($cmd) { psql --version } else { 'psql unavailable' }
psql unavailable
EXIT=0
```

Source excerpts for the DSN guard, target role, and Compose secret wiring:

```text
rg -n -C 2 "DATABASE_URL_FILE|parsedURL|storage_worker_login" services/storage-worker/main.go; rg -n -C 1 "NOLOGIN|NOINHERIT|PASSWORD NULL|REVOKE ALL|GRANT SELECT" infra/postgres/migrations/077_storage_worker_least_privilege.sql; rg -n -C 1 "DATABASE_URL_FILE|storage_worker_database_url" infra/docker-compose.yml; rg -n "func TestStorageWorkerDatabaseURLRequiresSecretFile|malformed URL|wrong role|missing database|missing URL username" services/storage-worker/storage_routing_test.go
832-
833-func loadStorageWorkerDatabaseURL() (string, error) {
834:	if path := strings.TrimSpace(os.Getenv("DATABASE_URL_FILE")); path != "" {
835-		contents, err := os.ReadFile(path)
836-		if err != nil {
--
841-			return "", errors.New("database URL secret file is empty")
842-		}
843:		parsedURL, err := url.Parse(value)
844:		if err != nil || (parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql") || parsedURL.User == nil || parsedURL.User.Username() == "" || strings.Trim(parsedURL.Path, "/") == "" {
845-			return "", errors.New("database URL secret file is invalid")
846-		}
847-		config, err := pgx.ParseConfig(value)
848:		if err != nil || config.User != "storage_worker_login" {
849:			return "", errors.New("database URL secret file must identify storage_worker_login and a database")
850-		}
851-		return value, nil
852-	}
853:	return "", errors.New("DATABASE_URL_FILE is required")
854-}
855-
8-        CREATE ROLE role_storage_worker WITH
9:            NOLOGIN
10-            NOSUPERUSER
--
14-            NOBYPASSRLS
15:            NOINHERIT
16:            PASSWORD NULL;
17-    ELSE
18-        ALTER ROLE role_storage_worker WITH
19:            NOLOGIN
20-            NOSUPERUSER
--
24-            NOBYPASSRLS
25:            NOINHERIT
26:            PASSWORD NULL;
27-    END IF;
--
31-BEGIN
32:    EXECUTE format('REVOKE ALL PRIVILEGES ON DATABASE %I FROM role_storage_worker', current_database());
33:    EXECUTE format('GRANT CONNECT ON DATABASE %I TO role_storage_worker', current_database());
--
35-
36:REVOKE ALL PRIVILEGES ON SCHEMA public FROM role_storage_worker;
37:GRANT USAGE ON SCHEMA public TO role_storage_worker;
38-
39:REVOKE ALL PRIVILEGES ON TABLE public.storage_connections FROM role_storage_worker;
40:REVOKE ALL PRIVILEGES ON TABLE public.mailbox_storage FROM role_storage_worker;
41:REVOKE ALL PRIVILEGES ON TABLE public.mailboxes FROM role_storage_worker;
42-
43:GRANT SELECT (id, org_id, mailbox_id, provider, provider_type, config, encrypted, bucket_name, status, is_active)
44-    ON TABLE public.storage_connections TO role_storage_worker;
45:GRANT SELECT (mailbox_id, storage_connection_id, status)
46-    ON TABLE public.mailbox_storage TO role_storage_worker;
47:GRANT SELECT (id, org_id)
48-    ON TABLE public.mailboxes TO role_storage_worker;
158-    environment:
159:      DATABASE_URL_FILE: /run/secrets/api_database_url
160-      REDIS_ADDR: "redis:6379"
--
270-    environment:
271:      DATABASE_URL_FILE: /run/secrets/storage_worker_database_url
272-      MINIO_ENDPOINT: "minio:9000"
--
282-    secrets:
283:      - storage_worker_database_url
284-      - storage_dek
--
508-secrets:
509:  storage_worker_database_url:
510:    file: ./secrets/storage_worker_database_url.txt
284:func TestStorageWorkerDatabaseURLRequiresSecretFile(t *testing.T) {
302:		"malformed URL":        "not a postgres URL",
303:		"wrong role":           "postgres://byos:test-only@db.example/byos",
304:		"missing database":     "postgres://storage_worker_login:test-only@db.example/",
305:		"missing URL username": "postgres://db.example/byos",
EXIT=0
```

Secret path ignore-rule check:

```text
git check-ignore -v infra/secrets/storage_worker_database_url.txt
.gitignore:44:infra/secrets/	infra/secrets/storage_worker_database_url.txt
EXIT=0
```

Ignored dev-bootstrap helper search (only storage-identity terms were selected; no credential values were read):

```text
Select-String -Path infra/postgres/dev-bootstrap/001_outbound_worker_dev_password.sql -Pattern 'role_storage_worker|storage_worker_login|storage_worker_database_url|DATABASE_URL_FILE'
EXIT=1
```

## 11. Remaining prerequisites and verdict

- An authorized isolated PostgreSQL 16 database must receive migration 077, then an operator must create `storage_worker_login` with the documented role flags and grant exactly one `role_storage_worker` membership with `INHERIT TRUE, SET FALSE` and no ADMIN option.
- The isolated read-only SQL assertion script must be run and its output recorded. It must confirm effective privileges and no unrelated role membership before this identity is accepted.
- A local or production secret DSN must be provisioned outside source control. The current secret file is absent. Production login and privilege state are unknown.
- PostgreSQL's default PUBLIC TEMPORARY grant remains an exception until a database-wide privilege review decides whether to revoke it.
- Backup restore currently suppresses global-role restore errors; check role and membership assertions after restores.
- The assignment organization constraint remains a separate design/data-inventory task.

**IMPLEMENTATION PARTIAL**

The worker-side identity boundary, local guidance, migration source, focused tests, and read-only privilege assertions are prepared. Deployment readiness is not claimed: no login, secret, effective database privileges, or isolated database assertions were established in this milestone.
