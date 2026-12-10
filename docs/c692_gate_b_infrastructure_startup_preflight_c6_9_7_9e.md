# C6.9.7.9E PostgreSQL & Redis Startup with Read-Only Safety Preflight

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9E (`APPROVE C6.9.7.9E POSTGRES REDIS ONLY`)  
**Result:** **STOP CONDITION TRIGGERED BEFORE API STAGE C** (`byos-postgres` and `byos-redis` are running & healthy, `path_a_due_pending=0`, `cal_mig_expired_staged=0`, but **Janitor cleanup is enabled by default** with `JANITOR_INTERVAL` unmapped in `infra/docker-compose.yml` and `286` purgeable `sessions` rows present; additionally, the operator's startup also started MinIO, mail processors, and old `byos-mail-router`).

---

## 1. Preserved State & Container Metadata (`byos-postgres` & `byos-redis`)

Both containers were already started by the operator (`"The container now started"`) prior to Antigravity running `docker start`, preserving their exact container IDs, image IDs, restart policies, and persistent volumes:

```text
=== PRE-START INSPECT: byos-postgres ===
Id=72e2b4cee994633b528f6efddaa5678a1c6db5ae5068e70727408f10aa83774e
Image=sha256:cf78e76683b9ca8c5733cbbdce6c9262b45b6767934dd0a95e671f9a0fc20685
RestartPolicy=no
Status=running ExitCode=0
Volumes: byos-email_postgres-data (/var/lib/postgresql/data), byos-email_postgres-archive (/var/byos/archive)
Network: byos-email_default (172.18.0.13)

=== PRE-START INSPECT: byos-redis ===
Id=7199c4dceb5f75d419c1ba6d68dab0f1b93b50a4f3048b09a6feda36fff0c646
Image=sha256:ff02b58f971e7d7d156a1267e283fcbbeee91773b6aa36c49dac28ecfe28eadf
RestartPolicy=no
Status=running ExitCode=0
Volumes: byos-email_redis-data (/data)
Network: byos-email_default (172.18.0.11)
```

### Health Checks & Active Containers Observed
```text
=== RUNNING CONTAINERS ===
CONTAINER ID   NAMES                  IMAGE                                     STATUS                        PORTS
8f600f8060d9   boring_williamson      ghcr.io/github/github-mcp-server:latest   Up About a minute             8082/tcp
d2a8466d6ddd   byos-crypto-worker     byos-email-crypto-worker                  Up About a minute (healthy)   8084/tcp
711f14e1f301   byos-storage-worker    byos-email-storage-worker                 Up About a minute (healthy)   8083/tcp
ad7670ac3e97   byos-admin-api         bb388a514fcb                              Up About a minute             127.0.0.1:8087->8087/tcp
d55706a2d60c   byos-webmail           byos-email-webmail                        Up About a minute             127.0.0.1:3001->3001/tcp
1702eb9f77e0   byos-outbound-worker   byos-email-outbound-worker                Up About a minute             8086/tcp
72e2b4cee994   byos-postgres          postgres:16-alpine                        Up About a minute (healthy)   127.0.0.1:5432->5432/tcp
aeb6297be7fb   byos-postfix           boky/postfix:latest                       Up About a minute (healthy)   127.0.0.1:2525->587/tcp
6ad4ea19667f   byos-control-plane     byos-email-control-plane                  Up About a minute             127.0.0.1:3000->3000/tcp
f399ff5592be   byos-inbound-bridge    byos-email-inbound-bridge                 Up About a minute (healthy)   0.0.0.0:25->25/tcp, [::]:25->25/tcp, 127.0.0.1:8085->8085/tcp
a14bce40a487   byos-mail-router       3569c82e3ac5                              Up About a minute (healthy)   8081-8082/tcp
7199c4dceb5f   byos-redis             redis:7-alpine                            Up About a minute (healthy)   127.0.0.1:6379->6379/tcp
1e033ca556e8   byos-mailpit           axllent/mailpit:latest                    Up About a minute (healthy)   127.0.0.1:1025->1025/tcp, 127.0.0.1:8025->8025/tcp
2db15b1d6278   byos-rspamd            rspamd/rspamd:latest                      Up About a minute (healthy)   11332-11334/tcp
227c39d14808   byos-minio             minio/minio:latest                        Up About a minute (healthy)   127.0.0.1:9000-9001->9000-9001/tcp

=== HEALTH CHECKS ===
byos-postgres status=running health=healthy
127.0.0.1:5432 - accepting connections
byos-redis status=running health=healthy
PONG
0
```

> **Note:** Antigravity did **not** start or stop any containers. The operator's container startup brought up the broader stack (including `byos-minio`, `byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`, and the old `byos-mail-router` image `3569c82e3ac5`) alongside `byos-postgres` and `byos-redis`. `byos-api` remains stopped.

---

## 2. Read-Only Database Safety Checks & Baseline Counts

### Exact Worker SQL Predicates Checked
1. **`startScheduledPathADelivery`** (`services/api/scheduled_path_a_delivery.go:76-80, 112`):
   - `WHERE status = 'pending' AND is_path_a = true AND scheduled_at <= now() AND expires_at > now()`
   - `WHERE status = 'pending' AND is_path_a = true AND expires_at <= now()`
2. **`RunStartupMigrationReconciliation` & `StartCalendarExpirationWorker`** (`services/api/calendar.go:365-367, 457-533`):
   - `FROM calendar_event_migrations WHERE status='staged' AND expires_at < now()`
3. **`startJanitor`** (`services/api/janitor.go:103-105, 117-119`):
   - `FROM recovery_challenges WHERE expires_at < now() OR (consumed_at IS NOT NULL AND consumed_at < now() - interval '1 hour')`
   - `FROM sessions WHERE expires_at < now() - interval '7 days' OR (revoked_at IS NOT NULL AND revoked_at < now() - interval '7 days')`

### Raw Read-Only Query Output (`psql -U byos -d byos`)
```text
      check       |                              val                               
------------------+----------------------------------------------------------------
 migration_tables | storage_migrations,calendar_event_migrations,schema_migrations
(1 row)

     check     | val 
---------------+-----
 has_is_path_a | t
(1 row)

             check             | val 
-------------------------------+-----
 has_calendar_event_migrations | t
(1 row)

       check        | val 
--------------------+-----
 path_a_due_pending |   0
(1 row)

          check           | val 
--------------------------+-----
 path_a_expirable_pending |   0
(1 row)

 status | is_path_a | count 
--------+-----------+-------
(0 rows)

            check             | val 
------------------------------+-----
 janitor_challenges_purgeable |   0
(1 row)

           check            | val 
----------------------------+-----
 janitor_sessions_purgeable | 286
(1 row)

 status | count 
--------+-------
 active |     1
(1 row)

    check    | val 
-------------+-----
 users_count |   2
(1 row)

      check      | val 
-----------------+-----
 mailboxes_count |   2
(1 row)

 schema_migrations_count 
-------------------------
                      75
(1 row)

 version |                        name                        |                             checksum                             |          applied_at           | execution_time_ms 
---------+----------------------------------------------------+------------------------------------------------------------------+-------------------------------+-------------------
 076     | 076_c695_storage_acl_and_api_runtime_role.sql      | 731ca8c2bd6578d8e686cd43e6bc1710c48fdd66d8a48930a6ab292a3c9c33f5 | 2026-12-04 05:54:48.215281+00 |                11

         check          | val 
------------------------+-----
 cal_mig_expired_staged |   0
(1 row)

  status   | count 
-----------+-------
 finalized |     3
(1 row)
```

---

## 3. Effective Compose Background-Worker Configuration

```text
API_ENV STORAGE_HEALTH_INTERVAL='300' JANITOR_INTERVAL=''
```

- `STORAGE_HEALTH_INTERVAL`: **NOT disabled by default** (renders to `'300'` from `${STORAGE_HEALTH_INTERVAL:-300}` in `infra/docker-compose.yml:168`, though overridable at runtime via `$env:STORAGE_HEALTH_INTERVAL="0"`).
- `JANITOR_INTERVAL`: **NOT mapped in `infra/docker-compose.yml` (`''`)**, so `services/api/janitor.go:44-55` defaults to `3600s` (`1h`) — **Janitor cleanup IS enabled**, and `286` expired/revoked `sessions` rows match its purge predicate (`+1h` after API startup).

---

## 4. Stop Conditions & Remaining Blockers Before Stage C

| Stop Condition | Observed State | Status |
|---|---|---|
| Pending due Path A message exists | `path_a_due_pending=0`, `path_a_expirable_pending=0` | Clear |
| Expired staged calendar migration exists | `cal_mig_expired_staged=0` (`3` finalized rows) | Clear |
| Janitor cleanup unexpectedly enabled | `JANITOR_INTERVAL` unmapped in Compose (defaults to `1h`) + `286` purgeable `sessions` rows | **STOP CONDITION TRIGGERED** |
| Database counts / schema unexpected | `users_count=2`, `mailboxes_count=2`, `schema_migrations=75` (latest `076`) | Clear |
| Postgres or Redis unhealthy | `byos-postgres` `healthy`, `byos-redis` `healthy` (`PONG`, `dbsize=0`) | Clear |
| Unauthorized services currently running | `byos-inbound-bridge` (port 25), `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`, `byos-minio`, old `byos-mail-router` (`3569c82e3ac5`) are running | **OPERATIONAL BLOCKER** (should be stopped if Stage C/D must stay isolated from mail processing) |

**Stopped after read-only checks.** Separate authorization is required before proceeding with API Stage C (and deciding whether to stop mail-processing containers / old `byos-mail-router` and/or keep `STORAGE_HEALTH_INTERVAL=0` and finish Stage C well under 1h or map `JANITOR_INTERVAL=0`).
