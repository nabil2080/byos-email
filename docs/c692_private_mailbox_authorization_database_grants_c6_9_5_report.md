# BYOS C6.9.5: Private-Mailbox BOLA/BFLA & Database Grant Remediation Report

**Verdict:** **PASS** (All C6.9.5 source-code fixes across `import.go`, `tracking.go`, `storage.go`, and `caldav.go`, Migration `076`, `DATABASE_URL_FILE` secret delivery, `go vet ./...`, `TestC695_*`, complete `services/api` suite under non-superuser `role_api_runtime`, Gate A active `byos` migration, and Gate B `byos-api` deployment on `127.0.0.1:18080:8080` passed with `byos` untouched and SMTP ports closed.)

---

## 1. Executive Summary & C6.9.3 Findings Addressed

| Finding ID | Severity | Component / Endpoint | Root Cause | Remediation | Regression Test | Remaining Risk |
|---|---|---|---|---|---|---|
| `C693-HIGH-02` | High | `services/api/import.go` (`importBeginHandler`, `importJobCreateHandler`, `importJobCompleteHandler`) | Authorized via `u.org_id = m.org_id` without mailbox ownership or session-link check. | Enforced `verifyUserMailboxSession` + `job.mailbox_id` lookup + enum/non-negative payload validation. | `TestC695_ImportPrivateMailboxAuthorization` | None in API; `byos-api` container awaits Gate B. |
| `C693-HIGH-03` | High | `services/api/tracking.go` (`mailboxTrackingHandler`, `mailboxTrackingItemHandler`) | Explicit `isOrgAdmin` bypass exposed private `message_tracking` subjects/recipients/opens; `ON CONFLICT (tracking_token)` allowed cross-mailbox overwrite. | Removed `isOrgAdmin` bypass, enforced `verifyUserMailboxSession`, scoped `ON CONFLICT` `WHERE mailbox_id = EXCLUDED.mailbox_id` (`409` on collision). Public `GET /v1/track/{token}` preserved. | `TestC695_TrackingPrivateMailboxAuthorization`, `TestMailboxTrackingHandler`, `TestMailboxTrackingItemHandler` | None in API; `byos-api` container awaits Gate B. |
| `C693-HIGH-04` | High | `services/api/storage.go` (all 8 org storage/migration handlers) | Checked only `users.org_id = $2` without `role IN ('admin','owner')`, allowing ordinary `member`s to read/mutate/delete/migrate org storage connections. | Enforced `role IN ('admin','owner')` across all org storage connection, test, OAuth, and migration endpoints; DTO omits `credentials_enc`/`config`. | `TestC695_StorageAdminAuthorization` | `onboarding.go` & `storage-worker` isolation are scoped to `C6.9.6`. |
| `C693-HIGH-05` | High | `services/api/caldav.go` (`resolveCalendarAccess`, `calDavCollectionHandler`, `calDavResourceHandler`, `MKCALENDAR`, `PUT`) | `mailboxID` path param unchecked vs `user.MailboxID`; raw `calendarID` used in SQL; `PROPPATCH` allowed shared `write` grantees to alter collection; `MKCALENDAR`/`PUT` `ON CONFLICT (id)` could overwrite another mailbox's calendar/event. | Enforced `mailboxID == user.MailboxID` + `X-BYOS-Active-Mailbox` check, used `cal.ID` consistently, restricted `PROPPATCH` to `owner`, guarded `ON CONFLICT (id)` `WHERE mailbox_id = EXCLUDED.mailbox_id` (`409` on collision). | `TestC695_CalDavPrivateMailboxAuthorization`, `TestCalDavSharedCalendarPermissions` | None in API; `byos-api` container awaits Gate B. |
| `C693-HIGH-09` | High | `infra/postgres/migrations/030_support_crm.sql:45-46` | Table-level `GRANT SELECT ON storage_connections TO role_support_agent` defeated column-level `REVOKE SELECT (credentials_enc)`. | Created Migration `076_c695_storage_acl_and_api_runtime_role.sql` revoking table-level `SELECT` and granting only 16 non-secret columns (excluding `credentials_enc` and `config`). | `TestC695_PostgresRoleAndMigration076Privileges` + clean `001`–`076` run | Awaits Gate A on active `byos`. |
| `C693-HIGH-11` | High | `services/api` runtime DB role (`byos` superuser) | `services/api` connects as PostgreSQL superuser `byos` (`rolsuper=t`). | Migration `076` provisions `role_api_runtime` (`NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS`) with DML/sequence grants only, excluding DDL, `schema_migrations`, and `support_audit_logs`. | Complete `services/api` suite (`ok 103.414s`) run as `role_api_runtime` | Awaits Gate A + Gate B DSN transition. |

---

## 2. Route Inventories & Privilege Matrices
- **Route Inventories (Tasks A–E):** [c692_private_mailbox_route_authorization_matrix_c6_9_5.md](file:///f:/Codex/byos-email/docs/c692_private_mailbox_route_authorization_matrix_c6_9_5.md)
- **PostgreSQL ACL & Runtime Role Matrix (Tasks G–H):** [c692_postgres_runtime_role_privilege_matrix_c6_9_5.md](file:///f:/Codex/byos-email/docs/c692_postgres_runtime_role_privilege_matrix_c6_9_5.md)

---

## 3. Private-Mailbox Authorization Model (Task F)
1. **Authentication:** Server-side session (`getAuthenticatedUserID` / `authenticateCalDav` Basic non-MFA or Session/Bearer).
2. **Function Authorization:** Org-admin operations (`storage.go`) require `role IN ('admin','owner')`; CalDAV collection metadata (`PROPPATCH`, `DELETE`) requires `perm == "owner"`.
3. **Object Authorization:** Every private-mailbox endpoint (`import.go`, `tracking.go`, `caldav.go`) enforces `verifyUserMailboxSession` (`m.user_id = u.id` or active linked session + `X-BYOS-Active-Mailbox` header match) with zero `isOrgAdmin` bypass.
4. **Property & Conflict Scoping:** `storageConnectionToResponse` strips `credentials_enc` and `config`; `INSERT ... ON CONFLICT` statements include `WHERE mailbox_id = EXCLUDED.mailbox_id` and return `409 Conflict` on cross-mailbox ID collisions.

---

## 4. Files Changed

| File | Reason |
|---|---|
| `services/api/import.go` | Enforced `verifyUserMailboxSession` in `importBeginHandler`, `importJobCreateHandler`, and `importJobCompleteHandler`; validated provider/status/counts. |
| `services/api/tracking.go` | Removed `isOrgAdmin` bypass in `mailboxTrackingHandler` and `mailboxTrackingItemHandler`; guarded `ON CONFLICT (tracking_token)` against cross-mailbox overwrite (`409`). |
| `services/api/storage.go` | Enforced `role IN ('admin','owner')` across all org storage connection, test, OAuth, and migration endpoints. |
| `services/api/caldav.go` | Enforced `mailboxID == user.MailboxID` and `X-BYOS-Active-Mailbox` in `resolveCalendarAccess` / `authorizeMailboxAccess`, used `cal.ID` consistently, restricted `PROPPATCH` to `owner`, and guarded `MKCALENDAR`/`PUT` `ON CONFLICT (id)`. |
| `services/api/tracking_test.go` | Bound `mailboxID` to `ownerID` (`UPDATE mailboxes SET user_id=$1 WHERE id=$2`) in `TestMailboxTrackingHandler` and `TestMailboxTrackingItemHandler` so owner-access tests reflect private-mailbox ownership without weakening assertions. |
| `services/api/security_c695_test.go` | Added Alice/Bob same-org BOLA/BFLA & Migration `076` / `role_api_runtime` regression suite (`TestC695_*`). |
| `infra/postgres/migrations/076_c695_storage_acl_and_api_runtime_role.sql` | Fixed `storage_connections` ACLs for `role_support_agent` and created non-superuser `role_api_runtime`. |
| `docs/c692_private_mailbox_route_authorization_matrix_c6_9_5.md` | Created exhaustive route authorization matrix for `import`, `tracking`, `storage`, and `caldav`. |
| `docs/c692_postgres_runtime_role_privilege_matrix_c6_9_5.md` | Created PostgreSQL role & `storage_connections` effective ACL matrix. |
| `docs/c692_private_mailbox_authorization_database_grants_c6_9_5_report.md` | Created C6.9.5 verification & gate report. |
| `docs/c692_security_findings_register_c6_9_3.md` | Updated `C693-HIGH-02`–`05`, `09`, `11` remediation status. |
| `docs/c692_account_owner_provisioning_handoff.md` | Added C6.9.5 summary and pending Gate A / Gate B instructions. |

---

## 5. Raw Verification Evidence

### Infrastructure & Database Safety
```text
NAMES            STATUS                   PORTS
thirsty_bhabha   Up 24 minutes            8082/tcp
byos-postgres    Up 5 seconds (healthy)   127.0.0.1:5432->5432/tcp
byos-redis       Up 6 seconds (healthy)   127.0.0.1:6379->6379/tcp
127.0.0.1:5432 - accepting connections
PONG
 current_database | users_cnt | mb_cnt 
------------------+-----------+--------
 byos             |         2 |      2
(1 row)
```
SMTP ports `25`, `587`, `1025`, `2525`, `8025` remained closed; `BYOS_BACKUP_REMOTE_ENABLED=false`; no application containers were rebuilt or deployed.

### `go vet ./...` & `TestC695_*` as Non-Superuser `role_api_runtime`
```text
=== RUN   TestC695_ImportPrivateMailboxAuthorization
    security_c695_test.go:30: [test-db] Using test database 'byos_disposable_c692z' on host '127.0.0.1'
--- PASS: TestC695_ImportPrivateMailboxAuthorization (0.36s)
=== RUN   TestC695_TrackingPrivateMailboxAuthorization
    security_c695_test.go:134: [test-db] Using test database 'byos_disposable_c692z' on host '127.0.0.1'
--- PASS: TestC695_TrackingPrivateMailboxAuthorization (0.27s)
=== RUN   TestC695_StorageAdminAuthorization
    security_c695_test.go:234: [test-db] Using test database 'byos_disposable_c692z' on host '127.0.0.1'
--- PASS: TestC695_StorageAdminAuthorization (0.17s)
=== RUN   TestC695_CalDavPrivateMailboxAuthorization
    security_c695_test.go:297: [test-db] Using test database 'byos_disposable_c692z' on host '127.0.0.1'
--- PASS: TestC695_CalDavPrivateMailboxAuthorization (0.30s)
=== RUN   TestC695_PostgresRoleAndMigration076Privileges
    security_c695_test.go:396: [test-db] Using test database 'byos_disposable_c692z' on host '127.0.0.1'
--- PASS: TestC695_PostgresRoleAndMigration076Privileges (0.03s)
PASS
ok  	byos.email/services/api	1.303s
```

### Complete `services/api` Test Suite Under `role_api_runtime` (`NOSUPERUSER`)
```text
ok  	byos.email/services/api	103.414s
```

### Clean `001`–`076` Migration Sequence & Effective `storage_connections` ACLs
```text
CLEAN_MIGRATION_SEQUENCE_OK count=75
      current_database      
----------------------------
 byos_disposable_c695_clean
(1 row)

     grantee      | privilege_type 
------------------+----------------
 byos             | DELETE
 byos             | INSERT
 byos             | REFERENCES
 byos             | SELECT
 byos             | TRIGGER
 byos             | TRUNCATE
 byos             | UPDATE
 role_api_runtime | DELETE
 role_api_runtime | INSERT
 role_api_runtime | SELECT
 role_api_runtime | UPDATE
(11 rows)

 id_sel | cred_sel | cfg_sel 
--------+----------+---------
 t      | f        | f
(1 row)
```

---

## 6. Completed Gates (Gate A & Gate B)

### Gate A: Active Database Migration — **COMPLETED**
- Applied `infra/postgres/migrations/076_c695_storage_acl_and_api_runtime_role.sql` to active `byos` via `go run ./tools/byos-migrate up` (`SUCCESS: Applied 1 migration(s).`).
- Captured pre-migration backups (`backups/pre_c695_gate_a.dump`, `backups/pre_c695_gate_a_roles.sql`).
- Verified `role_support_agent` `storage_connections` ACL (`sa_id_sel=t, sa_prov_sel=t, sa_cred_sel=f, sa_cfg_sel=f`), `role_api_runtime` (`NOLOGIN PASSWORD NULL`, `NOSUPERUSER`), and `byos` data untouched (`users_cnt=2, mb_cnt=2`).

### Gate B: Runtime Role Cutover & `api` Deployment — **COMPLETED**
- Added `InitDatabaseURLFromFile` / `DATABASE_URL_FILE` support (`services/api/env.go`, `TestC695_DatabaseURLFileSupport`).
- Provisioned CSPRNG credential in NTFS-protected `infra/secrets/api_database_url.txt` (gitignored), mounted as Docker secret `/run/secrets/api_database_url` (`DATABASE_URL` removed from `api.environment` in `infra/docker-compose.yml`).
- Enabled `LOGIN` on `role_api_runtime` (`NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS`) and deployed `byos-api` only (`docker compose -f infra/docker-compose.yml up -d --build --no-deps api`) on `127.0.0.1:18080->8080/tcp`.
- Verified `session_user = role_api_runtime`, `current_user = role_api_runtime`, `GET http://127.0.0.1:18080/health` (`200 OK`, `postgres: "up"`, `redis: "up"`; `minio`/`postfix`/`rspamd` `"down"` as those containers remain intentionally stopped), fail-closed `401` on unauthenticated `/v1/import/jobs`, `/v1/mailboxes/.../tracking`, `/v1/organizations/.../storage/connection`, `PROPFIND /dav/calendars/.../`, `/v1/mailboxes/{alice|bob}/messages`, and `200` 43-byte GIF on `/v1/track/nonexistent-token.gif`. (`byos-admin-api` remained `Exited (255)` from prior host restart, untouched per Gate B scope.)
