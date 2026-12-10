# C6.9.7.9D API Background Worker Startup Safety Verification

**Date:** 2026-12-06  
**Milestone:** C6.9.7.9D (Read-Only Assessment Before Stage C Authorization)  
**Scope:** Read-only inspection of `services/api/main.go`, `scheduled_path_a_delivery.go`, `storage_monitor.go`, `janitor.go`, `calendar.go`, `startup_guard.go`, `internal_delivery.go`, and `events.go`. Zero containers started/stopped; zero files in `services/` or `infra/` modified; zero DB or Git changes.

---

## 1. Inventory of API Background Workers

| Worker | Source Location | Startup Trigger / Disable Flag | Interval / Trigger | PostgreSQL | Redis | MinIO / Storage-Worker | Modifies Users/Mailboxes or Deletes/Migrates Objects | Queues/Sends/Delivers Email or Acts Without Request |
|---|---|---|---|---|---|---|---|---|
| **Rate Cache Refresh** (`startRateCacheRefresh`) | `services/api/main.go:172-179` (called at `303`) | Starts **unconditionally** (no env flag) | Every `5 * time.Minute` | **Read-only** (`SELECT ... FROM rate_limits`) | No | No | No | No / Yes (reads `rate_limits` periodically) |
| **Storage Health Monitor** (`startStorageHealthMonitor`) | `services/api/storage_monitor.go:22-145` (called at `main.go:304`) | Starts if `STORAGE_HEALTH_INTERVAL > 0` (Compose default `300s`). **`STORAGE_HEALTH_INTERVAL=0`** disables it. | Every `300s` (first tick at +5m) | **Reads & Updates** `storage_connections` (`status`, `last_checked`, `error_message`) | No | Calls `storage-worker` `/internal/test-encrypted` (provider connectivity check; no MinIO direct call) | Does NOT touch users/mailboxes; does NOT delete/migrate objects | No email; **mutates `storage_connections.status='error'`** for active external/S3 connections if `storage-worker` cannot reach MinIO after 300s |
| **Expired-Credential Janitor** (`startJanitor`) | `services/api/janitor.go:28-126` (called at `main.go:305`) | Starts if `JANITOR_INTERVAL > 0` (default `3600s` / `1h`). **`JANITOR_INTERVAL=0`** disables it. | Every `1h` (first tick at +1h) | **Deletes** expired/consumed `recovery_challenges` & >7d-expired/revoked `sessions`; runs `ReconcileRestoredMigrations()` | No | No | Does NOT touch users/mailboxes/objects | No email; deletes dead challenge/session rows & reconciles expired calendar migrations at +1h |
| **Path A Scheduled Delivery** (`startScheduledPathADelivery`) | `services/api/scheduled_path_a_delivery.go:27-263`, `internal_delivery.go:275-350` (called at `main.go:345`) | Starts **unconditionally** (no env flag) | Every `5 * time.Second` (first tick at **+5s**) | **Reads & Updates** `scheduled_messages`; if due pending `is_path_a=true` rows exist, **inserts** `message_metadata` / `message_labels` or marks `failed` | No | Calls `storage-worker` `/api/store` **only if** pending due `is_path_a=true` rows exist | Does NOT change user/mailbox counts or delete/migrate objects; **writes** delivered encrypted messages if due rows exist | **YES (internal Path A delivery only, no SMTP):** if pending due `scheduled_messages` (`is_path_a=true`) exist, delivers them or marks them `failed` within 5s |
| **Calendar Expiration Worker** (`StartCalendarExpirationWorker`) | `services/api/calendar.go:488-533` (called at `main.go:353`) | Starts **unconditionally** (`60*time.Second` hardcoded in `main.go:353`; `interval<=0` falls back to `60s`) | Every `60s` (first tick at +60s) | **Reads & Updates** `calendar_event_migrations` & `calendar_events` where `status='staged' AND expires_at < now()` | No | No | Does NOT touch users/mailboxes/mail objects | No email; rolls back expired staged calendar migrations |

*(Note: `events.go:117` uses a 25s ticker only inside active SSE HTTP request handlers, and `calendar_feed_proxy.go:18` `func init()` only parses static `forbiddenCIDRs` in memory.)*

---

## 2. Automatic Startup Database Operations (Synchronous Before HTTP Listen)

Executed sequentially in `services/api/main.go:301-351`:
1. **Migrations:** **None.** `main.go:309-332` runs a read-only `SELECT EXISTS (...)` on `information_schema.columns` for `scheduled_messages.is_path_a` and `log.Fatalf`s if missing.
2. **`loadRateLimits()` (`main.go:129-170`):** Read-only `SELECT` from `rate_limits` into memory.
3. **`RunStartupPollutionCheck()` (`startup_guard.go:325-347`):** Read-only diagnostic query against PostgreSQL + MinIO check; logs warnings only, zero mutations.
4. **`RunStartupMigrationReconciliation()` (`calendar.go:457-484`):** Automatically checks `calendar_event_migrations`; if any rows have `status='staged' AND expires_at < now()`, executes `ReconcileRestoredMigrations()` to restore `legacy_payload` and mark them `rolled_back`.

---

## 3. Safe Stage C Operating Assessment & Environmental Guards

### Documented Environment Flags (Existing in Source / Compose)
- `STORAGE_HEALTH_INTERVAL=0` (`services/api/storage_monitor.go:38-49`, wired in `infra/docker-compose.yml:168` as `${STORAGE_HEALTH_INTERVAL:-300}`): cleanly disables `startStorageHealthMonitor()`.
- `JANITOR_INTERVAL=0` (`services/api/janitor.go:44-55`): cleanly disables `startJanitor()` (not wired in `docker-compose.yml`, defaults to 1h).
- `startRateCacheRefresh()`, `startScheduledPathADelivery()`, and `StartCalendarExpirationWorker()` have **no** environment disable flags.

### Risks & Required Pre-API DB Gate
1. **Critical Gate — `scheduled_messages` (`is_path_a=true`):** Because `startScheduledPathADelivery` runs every **5 seconds** unconditionally and calls `storage-worker` `/api/store` (which requires MinIO when storing objects), starting `api` while MinIO is stopped would mark any due pending `is_path_a=true` rows in `scheduled_messages` as `status='failed'` (and expire past-window pending rows).
   - **Mitigation (Zero code/Compose changes):** Start `byos-postgres` and `byos-redis` **first**, and immediately run a **read-only** SQL pre-check on `scheduled_messages WHERE status='pending' AND is_path_a=true` (and `calendar_event_migrations WHERE status='staged' AND expires_at < now()`, plus `storage_connections WHERE status IN ('active','error')`) **before** starting `api`. Only start `api` if `pending_path_a_count == 0`!
2. **Storage Health Monitor (`300s` interval):** Without MinIO running, `startStorageHealthMonitor` would mark active `storage_connections` as `status='error'` after **300 seconds**.
   - **Mitigation:** Pass `STORAGE_HEALTH_INTERVAL=0` in the `docker compose` shell environment when running `docker compose -f infra/docker-compose.yml up -d --no-deps api` (since `infra/docker-compose.yml:168` interpolates `${STORAGE_HEALTH_INTERVAL:-300}` without editing Compose!), or stop/inspect within `<300s`. Using `$env:STORAGE_HEALTH_INTERVAL="0"` when launching `api` prevents any `storage_connections` status mutation cleanly without modifying `infra/docker-compose.yml`!

---

## 4. Exact Proposed Stage C Plan (Pending Explicit Approval)

1. **Start existing `byos-postgres`:** `docker start byos-postgres` (verify `pg_isready` healthy; preserves `byos-email_postgres-data`).
2. **Start existing `byos-redis`:** `docker start byos-redis` (verify `redis-cli ping` `PONG`; preserves `byos-email_redis-data`).
3. **Read-only DB Pre-Check (before starting `api`):**
   - Query `SELECT count(*) FROM scheduled_messages WHERE status = 'pending' AND is_path_a = true;` — **STOP if > 0**.
   - Query `calendar_event_migrations` (`status='staged' AND expires_at < now()`), `storage_connections` counts/statuses, and baseline `users` & `mailboxes` counts.
   - Verify MinIO and `mail-router` remain **stopped**.
4. **Deploy only `api` (`--no-deps`):**
   ```powershell
   $env:STORAGE_HEALTH_INTERVAL = "0"
   docker compose -f infra/docker-compose.yml up -d --no-deps api
   ```
5. **Verify `api` startup, secret mounts, and DB role:**
   - Startup validation logs (`ValidateStartupEnv`, `ValidateStorageCapabilityStartup` pass; no private keys in logs).
   - `/run/secrets/api_storage_cap_sk` & `/run/secrets/crypto_worker_internal_key` readable & `:ro` as runtime UID/GID, zero `mail_router_storage_cap_sk`.
   - Confirm active Postgres runtime role (`current_user` = `role_api_runtime`, not superuser/owner).
6. **Execute read-only authentication & authorization smoke tests:**
   - Unauthenticated `GET http://127.0.0.1:18080/v1/auth/me` -> `401`.
   - Protected routes enforce auth / cross-mailbox denial using read-only checks.
7. **Verify DB invariance:** Re-query `users` and `mailboxes` counts and confirm zero changes.

**Verdict:** **SAFE TO PROCEED TO STAGE C** provided the Step 3 pre-API `scheduled_messages` SQL check confirms `0` pending Path A rows and `STORAGE_HEALTH_INTERVAL=0` is set in the shell environment for `api` startup.

Stopped after reporting. Requesting explicit operator approval to execute **Stage C**.
