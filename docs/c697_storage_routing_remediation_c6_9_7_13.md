# C6.9.7.13 Storage Routing Remediation Report

## 1. Initial Git and environment baseline

The initial checkout was `main` at `863b246f7d343a6afcfded39295d48759884491d`. Its working tree was clean and tracking `origin/main`. Docker inspection showed `byos-storage-worker` and `byos-postgres` stopped. No container lifecycle operation was performed.

The requested prior Gate A report, `docs/c697_storage_isolation_fail_closed_audit.md`, was not present in this checkout. The findings from the preceding conversation were compared directly with current source.

The repository migration sequence ended at 076 before this task. Migration 077 is added below and was not applied.

## 2. Historical Gate A finding comparison

### Finding A: global default fallback

The prior source behavior was present at task start. It selected the worker-wide adapter on PostgreSQL connection errors and mapping lookup errors. The implementation now returns a routing error for database failures, a not-configured error when the mapping query has no row, and never supplies platform storage to mailbox operations.

```text
services/storage-worker/main.go:908-945 (current)
func (w *StorageWorker) lookupMailboxStorageRoute(ctx context.Context, mailboxID string) (mailboxStorageRoute, error) {
    ...
    err = conn.QueryRow(ctx, `
        SELECT m.org_id::text,
               ms.status,
               COALESCE(sc.org_id::text, ''),
               COALESCE(sc.mailbox_id::text, ''),
               COALESCE(sc.status, ''),
               COALESCE(sc.is_active, false),
               COALESCE(sc.provider, sc.provider_type, ''),
               COALESCE(sc.config, '{}'::jsonb)::text,
               COALESCE(sc.encrypted, false),
               COALESCE(sc.bucket_name, '')
        FROM mailboxes m
        JOIN mailbox_storage ms ON ms.mailbox_id = m.id
        LEFT JOIN storage_connections sc ON sc.id = ms.storage_connection_id
        WHERE m.id = $1`, mailboxID).Scan(...)
```

```text
services/storage-worker/main.go:948-970 (current)
route, err := w.lookupMailboxStorageRoute(ctx, cleanMailboxID)
if err != nil {
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, "", ErrStorageNotConfigured
    }
    ...
    return nil, "", ErrStorageRouting
}
if route.MappingStatus != "active" || route.ConnectionStatus != "active" || !route.ConnectionActive {
    return nil, "", ErrStorageDisconnected
}
if route.ConnectionOrgID == "" || route.ConnectionOrgID != route.MailboxOrgID ||
   (route.ConnectionMailboxID != "" && route.ConnectionMailboxID != cleanMailboxID) {
    return nil, "", ErrStorageAssignment
}
```

`getStorageForMailbox` is used by store, retrieve, retrieve-stream, delete, list, and head handlers. Platform storage remains a separate health-check adapter and is not returned by the routing function.

### Finding B: organization ownership and assignment

The worker now loads the mailbox organization, mapping status, connection organization, optional mailbox owner, and connection state in one query. A non-null connection `mailbox_id` must equal the requested mailbox. A null `mailbox_id` is accepted only when the active mapping explicitly assigns the connection and both records have the same organization ID. This supports explicitly assigned company-shared storage.

Mailbox creation and invitation code already select an active connection by organization and insert `mailbox_storage` in the same transaction (`services/api/mailboxes.go:321-352`, `services/api/invitations.go:164-170, 233-242`). Those paths were not changed.

The database still has no same-organization constraint between mailbox and connection. `infra/postgres/migrations/001_init.sql:125-153` defines independent foreign keys and `UNIQUE(mailbox_id)`. No data inventory was available, so this task did not add a constraint that could reject existing assignments. Runtime validation is present; database-level enforcement remains a follow-up.

### Finding C: status validation

The worker requires exact `active` mapping status, exact `active` connection status, and `is_active=true`. Null, pending, disabled, deleted, error, revoked, and unknown connection states therefore do not reach the provider. Unknown or non-active mapping statuses also fail closed.

```text
services/storage-worker/main.go:965-970
if route.MappingStatus != "active" || route.ConnectionStatus != "active" || !route.ConnectionActive {
    return nil, "", ErrStorageDisconnected
}
if route.ConnectionOrgID == "" || route.ConnectionOrgID != route.MailboxOrgID || (route.ConnectionMailboxID != "" && route.ConnectionMailboxID != cleanMailboxID) {
    log.Printf("storage route rejected reason=assignment_mismatch")
    return nil, "", ErrStorageAssignment
}
```

### Finding D: configuration inheritance

Customer connection construction no longer fills missing S3 endpoint, bucket, access key, or secret key from global `MINIO_*` values. A connection's own `storage_connections.bucket_name` may supply its bucket when its encrypted config omits the `bucket` property. The worker rejects an empty effective bucket. Google Drive mock root and Google Drive token/folder are required in the connection config.

```text
services/storage-worker/main.go:627-647
if endpoint == "" { return nil, errors.New("storage endpoint required") }
if bucket == "" { return nil, errors.New("storage bucket required") }
if accessKey == "" || secretKey == "" { return nil, errors.New("storage credentials required") }
...
if root == "" { return nil, errors.New("storage root required") }
...
if accessToken == "" || folderID == "" {
    return nil, errors.New("Google Drive credentials and folder are required")
}
```

The platform MinIO values remain in `main()` for the platform storage health adapter. They are not inputs to `storageFromConfig` for a customer connection.

### Finding E: database privileges

The prior Compose service used the `byos` DSN directly. Compose now reads the worker DSN from `/run/secrets/storage_worker_database_url`; the worker requires `DATABASE_URL_FILE` and no longer supplies a hard-coded superuser DSN. Migration 077 creates `role_storage_worker` as a non-login group role with column-level SELECT grants needed by the routing query.

The login principal, role membership, actual secret content, and effective database privileges were not inspected. The referenced secret file does not exist in this checkout, so runtime DB access is not ready to start. Migration 077 was not applied.

## 3. Implemented / partial / missing matrix

| Requirement | Status | Evidence |
|---|---|---|
| No global fallback | Implemented | `main.go:948-970`; all six mailbox handlers call `getStorageForMailbox`; test `TestStorageRoutingRejectsLookupAndAssignmentFailuresWithoutAdapterCall`. |
| Missing mapping fails closed | Implemented | `main.go:952-956`; test case `missing mapping` asserts 503 and zero adapter calls. |
| DB failure fails closed | Implemented | `main.go:957-963`; tests cover database error and deadline error with a platform adapter present and zero calls. |
| Explicit mailbox assignment | Implemented | `main.go:930-933, 968-970`; explicit mapping row is required. |
| Same-organization validation | Implemented in worker | `main.go:968-970`; mismatched org test asserts no adapter operation. No database constraint was added. |
| Active mapping validation | Implemented | `main.go:965`; pending and unknown mapping tests. |
| Active connection validation | Implemented | `main.go:965`; status and `is_active` are checked. |
| No global credential inheritance | Implemented | `main.go:625-635`; incomplete-config tests set global values and still expect rejection. |
| No global bucket inheritance | Implemented | `main.go:628-632, 1018-1025`; missing connection bucket fails after connection-specific resolution. |
| Least-privilege worker DB access | Partial | Migration 077 grants only needed columns and Compose uses a secret-file DSN; secret is absent and effective login grants are unverified. |
| Safe error handling | Implemented for mailbox operations | `main.go:1027-1050`; routing responses do not include DB errors; provider response is generic and logs only operation plus Go error type. |
| Regression tests | Implemented; local execution evidence below | `storage_routing_test.go`; exact command output is in Section 7. |

## 4. Exact changes made

- Removed default adapter return paths from mailbox routing. A DB outage or timeout returns `storage_routing_unavailable`; no mapping returns `storage_not_configured`.
- Replaced two-step connection lookup with a single query joining mailbox, mapping, and connection.
- Enforced organization match, mailbox-specific connection ownership where present, active mapping, active status, and active legacy flag.
- Removed global S3 endpoint, credential, and bucket inheritance from customer connection provider construction; required customer config fields.
- Added sanitized 503 routing errors and generic 502 provider errors. Provider error text and routing DB error text are no longer returned to callers.
- Added `DATABASE_URL_FILE` loading and removed the hard-coded database URL. Compose references a storage-worker-only secret path.
- Added migration 077 with a non-login routing group role and narrow column SELECT grants.
- Updated existing worker test fixtures to inject explicit routes rather than using an unreachable DB plus a default adapter.
- Added focused local tests for routing errors, assignment models, statuses, incomplete provider config, decryption failure, provider failure, and secret-file DSN handling.

## 5. Files modified and why

| File | Reason |
|---|---|
| `services/storage-worker/main.go` | Enforce explicit mapping and ownership, active-state checks, fail-closed routing, strict provider config, sanitized errors, and secret-file DB URL loading. |
| `services/storage-worker/storage_routing_test.go` | Add mocked route and adapter tests for failure and valid individual/shared assignment cases. |
| `services/storage-worker/roundtrip_test.go` | Update fixtures to use explicit routes and match sanitized provider failure behavior. |
| `services/storage-worker/retrieve_stream_test.go` | Update fixtures to use explicit routes instead of platform fallback. |
| `services/storage-worker/storage_c697_test.go` | Update existing authorization test fixtures to use explicit route injection. |
| `infra/docker-compose.yml` | Configure storage-worker DB URL through a dedicated secret file and reference that secret. |
| `infra/postgres/migrations/077_storage_worker_least_privilege.sql` | Add a non-login group role and least-privilege routing column grants; not applied. |
| `docs/c697_storage_routing_remediation_c6_9_7_13.md` | Record the baseline, evidence, changes, tests, and outstanding deployment requirements. |

## 6. Database privilege findings and limitations

The source migration creates `role_storage_worker` as `NOLOGIN`, `NOSUPERUSER`, `NOCREATEDB`, `NOCREATEROLE`, `NOREPLICATION`, and `NOBYPASSRLS`. It grants database connect, schema usage, and SELECT only on:

- `storage_connections`: `id`, `org_id`, `mailbox_id`, `provider`, `provider_type`, `config`, `encrypted`, `bucket_name`, `status`, `is_active`.
- `mailbox_storage`: `mailbox_id`, `storage_connection_id`, `status`.
- `mailboxes`: `id`, `org_id`.

Migration 077 has not been applied. No database was queried. A separate login principal must be provisioned outside this migration, made a member of `role_storage_worker`, and placed in `infra/secrets/storage_worker_database_url.txt`. The file is currently absent. Therefore, effective privileges and runtime DB connectivity remain unverified.

## 7. Tests and checks

Executed from `services/storage-worker`:

```text
go test ./... -count=1
ok  	byos.email/services/storage-worker	5.065s
GO_TEST_EXIT=0
```

```text
go vet ./...
GO_VET_EXIT=0
```

```text
git diff --check
warning: in the working copy of 'infra/docker-compose.yml', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/main.go', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/retrieve_stream_test.go', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/roundtrip_test.go', LF will be replaced by CRLF the next time Git touches it
warning: in the working copy of 'services/storage-worker/storage_c697_test.go', LF will be replaced by CRLF the next time Git touches it
DIFF_CHECK_EXIT=0
```

The live MinIO test `TestRetrieveStreamLiveMinIOOptIn` was not run against a provider: `BYOS_TEST_MINIO_ENDPOINT` was absent. Its source skips when that variable is unset (`retrieve_stream_test.go:115-119`). All other storage-worker tests in the package ran under the full command above.

Compose validation from the repository root:

```text
docker compose -f infra/docker-compose.yml config --quiet
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"GREENWEB_TOKEN\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"SMS_GATEWAY_KEY\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"SMTP_HOST\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"TWILIO_AUTH_TOKEN\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"SMS_GATEWAY_URL\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"TWILIO_ACCOUNT_SID\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"TWILIO_FROM_NUMBER\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"BYOS_DEV_MODE\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"OTP_HMAC_SECRET\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"SMTP_PASSWORD\" variable is not set. Defaulting to a blank string."
time="2026-12-28T12:39:57+06:00" level=warning msg="The \"SMTP_USERNAME\" variable is not set. Defaulting to a blank string."
COMPOSE_CONFIG_EXIT=0
```

The first Compose validation attempt used the repository-relative path from `services/storage-worker` and failed. Exact command and output:

```text
docker compose -f infra/docker-compose.yml config --quiet
compose file "F:\Codex\byos-email\services\storage-worker\infra\docker-compose.yml" is invalid: open F:\Codex\byos-email\services\storage-worker\infra\docker-compose.yml: The system cannot find the path specified.
```

It was rerun from the repository root with the same command; the output is shown above.

## 8. Migration status

`infra/postgres/migrations/077_storage_worker_least_privilege.sql` was added and not applied. No database mutations were performed.

## 9. Remaining risks and unresolved questions

1. The DB secret file is absent. The storage-worker will now refuse to start until a dedicated login URL is provisioned.
2. Effective login membership and privileges have not been inspected against a database.
3. Same-organization consistency is checked by the worker but is not enforced by a database constraint. Adding such a constraint requires an assignment inventory so legitimate existing mappings are preserved.
4. No live provider operation was run. Provider behavior is covered by local adapter tests and an opt-in MinIO test that was skipped here.
5. No API test suite was run. API source was not modified; existing mailbox-creation paths were inspected and already scope connection selection by organization.

## 10. State preservation record

The initial Git working tree was clean. Customer mailbox mappings, stored objects, production secrets, and production databases were not changed. Migration 077 was not applied. No container was started, stopped, rebuilt, or recreated, and no deployment or activation occurred. The storage-worker and Postgres containers remained stopped in the final read-only Docker inspection.

## 11. Gate result

Storage-worker routing and local regression coverage now reject implicit default routing, invalid assignment/organization relationships, non-active states, and incomplete provider config. The runtime database account is not ready for deployment because the new secret file and login membership are not provisioned or verified. Database-level organization consistency also remains unimplemented pending a safe data inventory.

This report does not claim deployment readiness.
