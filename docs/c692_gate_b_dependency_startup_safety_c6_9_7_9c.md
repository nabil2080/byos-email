# C6.9.7.9C Infrastructure Dependency Startup Safety Assessment

**Date:** 2026-12-06  
**Milestone:** C6.9.7.9C (Read-Only Pre-Startup Assessment)  
**Scope:** Read-only inspection of `byos-postgres`, `byos-redis`, `byos-minio`, `api`, and `mail-router`. Zero containers started/stopped/rebuilt; zero volumes, DBs, queues, ACLs, Compose files, or Git state modified.

---

## 1. Stopped Infrastructure Containers & Root Cause of Exit `255`

| Container | ID | Image ID | Exit / FinishedAt | RestartPolicy | Persistent Volumes | Ports |
|---|---|---|---|---|---|---|
| `byos-postgres` | `72e2b4cee994633b528f6efddaa5678a1c6db5ae5068e70727408f10aa83774e` | `sha256:cf78e76683b9ca8c5733cbbdce6c9262b45b6767934dd0a95e671f9a0fc20685` (`postgres:16-alpine`) | `255` at `2026-12-04T14:37:03.699988608Z` | `no` | `byos-email_postgres-data` (`/var/lib/postgresql/data`), `byos-email_postgres-archive` (`/var/byos/archive`) | `127.0.0.1:5432->5432` |
| `byos-redis` | `7199c4dceb5f75d419c1ba6d68dab0f1b93b50a4f3048b09a6feda36fff0c646` | `sha256:ff02b58f971e7d7d156a1267e283fcbbeee91773b6aa36c49dac28ecfe28eadf` (`redis:7-alpine`) | `255` at `2026-12-04T14:37:03.70040392Z` | `no` | `byos-email_redis-data` (`/data`) | `127.0.0.1:6379->6379` |
| `byos-minio` | `227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0` | `sha256:14cea493d9a34af32f524e538b8346cf79f3321eff8e708c1e2960462bd8936e` (`minio/minio:latest`) | `255` at `2026-12-04T14:37:03.699524938Z` | `no` | `byos-email_minio-data` (`/data`) | `127.0.0.1:9000-9001` |

- **Root Cause of Exit `255`:** All three containers (and all other BYOS containers) exited simultaneously at `2026-12-04T14:37:03.70Z` when Docker Desktop / the Windows host shut down. With `RestartPolicy=no`, they did not auto-start when Docker Engine later resumed.
- **WAL Archiving in `byos-postgres`:** `infra/docker-compose.yml` configures local encrypted WAL archiving to `/var/byos/archive` (`byos-email_postgres-archive`). No remote backup upload/sync runs automatically.

---

## 2. Required vs Optional Dependencies

- **`byos-postgres` (REQUIRED for Stage C & Stage D):**
  - `services/api/main.go:316-318` calls `pgx.Connect(ctx, dsn)` at startup and `log.Fatalf` if unreachable.
  - `services/mail-router/main.go:203-205` calls `pool.Ping(ctx)` at startup and `log.Fatalf` if unreachable.
- **`byos-redis` (REQUIRED/RECOMMENDED for Stage C API auth/rate-limits; OPTIONAL for Stage D):**
  - `services/api/main.go:301` initializes `redisClient` lazily; auth/rate-limit middleware uses Redis during HTTP requests.
  - `services/mail-router/main.go:207-214` initializes `redisClient` lazily and only calls `Publish` inside `/v1/inbound`.
- **`byos-minio` (REQUIRED ONLY for positive storage-worker object operations & `byos-storage-worker` `/health` 200; NOT required for `api`/`mail-router` startup):**
  - Needed if Stage D runs a live positive `PutObject` store-capability test against `byos-storage-worker` and if `byos-storage-worker` `/health` is expected to return `200 healthy`.

---

## 3. `mail-router` Side-Effect Assessment (Mandatory Pre-Stage D)

Direct inspection of `services/mail-router/main.go` and all `services/mail-router/*.go` files confirms:
- **Goroutines started from `main()`:** Only `http.ListenAndServe(":"+cfg.HealthPort, healthMux)` on `:8082` (`main.go:234-239`).
- **Main listener:** `http.ListenAndServe(":"+cfg.Port, mux)` on `:8081` (`main.go:243`) serving `/health`, `/v1/inbound`, `/v1/messages/latest`, and `/v1/recipients/verify`.
- **SMTP/TCP listeners:** None. (Inbound SMTP is `byos-inbound-bridge`, which remains stopped.)
- **Queue consumers / background workers / timers:** None.
- **Automatic mail processing on startup:** None. `/v1/inbound` is purely reactive HTTP and gated by `requireMailRouterInternalKey`.

**Conclusion:** Starting `byos-mail-router` (with `byos-postgres` running) will **not** receive, queue, or deliver real email.

---

## 4. Queue & Data Safety Findings

- **Live queue row counts:** **UNTESTED** (read-only constraint; `byos-postgres` and `byos-redis` are currently stopped).
- **Mail processors:** `byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, and `byos-rspamd` are all stopped (`Exited (255)`).
- **Migrations:** `byos-migrate` is a separate container; starting `byos-postgres` does **not** run migrations or `docker-entrypoint-initdb.d` (existing `byos-email_postgres-data` volume is already initialized).
- **API background goroutines note:** `services/api/main.go` starts `startScheduledPathADelivery` (polls `scheduled_messages WHERE status='pending' AND is_path_a=true AND scheduled_at <= now() AND expires_at > now()` every 5s for internal-only delivery, no SMTP), `startStorageHealthMonitor` (every 300s), `startJanitor` (every 3600s), and `StartCalendarExpirationWorker` (every 60s).

---

## 5. Controlled Startup Plan (Exact Existing Containers, No Rebuild/Recreate)

Start only the existing infrastructure containers (preserving all volumes, schemas, users, mailboxes, single `storage-worker` instance, stopped mail processors, and disabled remote backups):

```powershell
# 1. Start existing infrastructure containers without recreating
docker start byos-postgres byos-redis byos-minio

# 2. Wait for healthchecks (read-only status check)
docker inspect byos-postgres --format "{{.State.Health.Status}}"
docker inspect byos-redis --format "{{.State.Health.Status}}"
docker inspect byos-minio --format "{{.State.Health.Status}}"

# 3. Stage C: Recreate/start api only (--no-deps)
docker compose -f infra/docker-compose.yml up -d --no-deps api

# 4. Stage D: Recreate/start mail-router only (--no-deps)
docker compose -f infra/docker-compose.yml up -d --no-deps mail-router
```

---

## 6. Readiness Verdicts & Approval Request

- **Stage C (`api`):** **READY (Pending Infrastructure Startup Approval)** — safe to run after `docker start byos-postgres byos-redis`. Will verify API startup, `api_storage_cap_sk` readability, `role_api_runtime` DB role, `/v1/auth/me` 401, private-mailbox authorization, and user/mailbox count invariance.
- **Stage D (`mail-router`):** **READY (Pending Infrastructure Startup Approval)** — proven safe (no SMTP listener, no queue consumer, no startup mail processing). Will verify `mail_router_storage_cap_sk` readability, `mail-router` store-only issuer restriction, `crypto-worker` internal auth, and synthetic store-only capability verification (with `byos-minio` started if live object-store test is desired).

**Stopped after read-only assessment.** Explicit operator approval is requested to start `byos-postgres`, `byos-redis`, and `byos-minio` and execute Stage C and Stage D.
