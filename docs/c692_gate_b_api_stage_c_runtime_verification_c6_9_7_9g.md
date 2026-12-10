# C6.9.7.9G API Stage C Runtime Verification Report

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9G (`APPROVE API STAGE C C6.9.7.9G`)  
**Verdict:** **CONDITIONAL PASS** (`byos-api` deployed cleanly with background worker guards, secret mounts, `role_api_runtime`, unauthenticated `401` rejections, and 100% database invariance proven; authenticated cross-mailbox session ownership checks and live MinIO-backed capability calls remain **UNTESTED** because creating sessions/data and starting MinIO were disallowed)

---

## 1. Pre-Deployment Snapshot & Temporary Override

- **Compose SHA-256 (`infra/docker-compose.yml`):** `2358E32BE6174F9E56841B91A32D3EA69B27F2287A18077CAA8A6099E48106C8` (unchanged)
- **Previous `byos-api` container:** `f26a08833aa72660b7175ba432026f20a629157d372bef9865d7a1d9e09f5a5c` (`Image=sha256:99b53a0f477c567ea7a82c3199a58e8afe5e5e5273978cf25e8b383e6cde857d`, `Status=exited`)
- **Pre-built C6.9.7.9 `byos-email-api` image:** `sha256:9f970036d5be41e20b423d48bf1fb7b10063ac29df1892a8111474cfd74dd6a3`
- **All 5 secret-file ACLs:** `icacls /verify` exited `0` on all 5 files (`crypto_worker_internal_key.txt`, `outbound_delivery_sk.b64`, `api_storage_cap_sk.b64`, `mail_router_storage_cap_sk.b64`, `storage_capability_public_keys.json`).

### Temporary Override (`scratch/c6_9_7_9g_api_override.yml`)
```yaml
services:
  api:
    environment:
      JANITOR_INTERVAL: "0"
      STORAGE_HEALTH_INTERVAL: "0"
```
Validated via `docker compose -f infra/docker-compose.yml -f scratch/c6_9_7_9g_api_override.yml config --format json` (`non_api_services_changed=0`):
```text
API secrets : outbound_delivery_pk->/run/secrets/outbound_delivery_pk, storage_worker_internal_key->/run/secrets/storage_worker_internal_key, crypto_worker_internal_key->/run/secrets/crypto_worker_internal_key, api_storage_cap_sk->/run/secrets/api_storage_cap_sk, internal_api_key->/run/secrets/internal_api_key, api_database_url->/run/secrets/api_database_url
API ports   : 127.0.0.1:18080->8080/tcp
API env[JANITOR_INTERVAL] = 0
API env[STORAGE_HEALTH_INTERVAL] = 0
API env[STORAGE_CAPABILITY_REQUIRED] = true
API env[STORAGE_CAPABILITY_SIGNING_KEY_FILE] = /run/secrets/api_storage_cap_sk
API env[CRYPTO_WORKER_INTERNAL_KEY_FILE] = /run/secrets/crypto_worker_internal_key
API env[DATABASE_URL_FILE] = /run/secrets/api_database_url
```
After verification, `scratch/c6_9_7_9g_api_override.yml` was deleted (`override_exists=False`) without affecting the running `byos-api` container (`POST_CLEANUP_ME_STATUS=401`).

---

## 2. Deployment, Runtime Identity, Secret Mounts & DB Role

Command: `docker compose -f infra/docker-compose.yml -f scratch/c6_9_7_9g_api_override.yml up -d --no-deps --no-build --pull never --force-recreate api`

```text
API_UP_EXIT=0
Name=/byos-api Id=394ecb3482196574375e8f78ad6657cd7434b2efe81a46fce8c7f6ee547568a1 Image=sha256:9f970036d5be41e20b423d48bf1fb7b10063ac29df1892a8111474cfd74dd6a3 Status=running Running=true Ports={"8080/tcp":[{"HostIp":"127.0.0.1","HostPort":"18080"}]}
```

```text
uid=65534(nobody) gid=65534(nobody) groups=65534(nobody)
total 0
-rwxrwxrwx    1 root     root           111 Dec  4 05:58 api_database_url
-rwxrwxrwx    1 root     root            45 Dec  4 16:06 api_storage_cap_sk
-rwxrwxrwx    1 root     root            65 Sep 19 11:02 crypto_worker_internal_key
-rwxrwxrwx    1 root     root            64 Oct  1 11:38 internal_api_key
-rwxrwxrwx    1 root     root            44 Aug 29 11:41 outbound_delivery_pk
-rwxrwxrwx    1 root     root            64 Sep  8 07:56 storage_worker_internal_key
API_CAP_SK_READABLE=true
API_CAP_SK_READONLY=true
CRYPTO_IK_READABLE=true
CRYPTO_IK_READONLY=true
MR_CAP_SK_ABSENT=true
ENV STORAGE_CAPABILITY_REQUIRED=true
ENV STORAGE_CAPABILITY_SIGNING_KEY_FILE=/run/secrets/api_storage_cap_sk
ENV JANITOR_INTERVAL=0
ENV STORAGE_HEALTH_INTERVAL=0
api_db_user=role_api_runtime
```

PostgreSQL role privilege verification (`psql -U byos -d byos`):
```text
     rolname      | rolsuper | rolcreaterole | rolcreatedb | rolcanlogin | rolbypassrls 
------------------+----------+---------------+-------------+-------------+--------------
 byos             | t        | t             | t           | t           | t
 role_api_runtime | f        | f             | f           | t           | f
```

---

## 3. Startup Logs & Background-Worker Verification

```text
2026/12/07 08:03:42 rate cache loaded 6 plans
2026/12/07 08:03:42 storage health monitor disabled
2026/12/07 08:03:42 credential janitor disabled
2026/12/07 08:03:42 startup check: scheduled_messages.is_path_a present
2026/12/07 08:03:45 startup pollution check: minio probe skipped (Get "http://minio:9000/": context deadline exceeded (Client.Timeout exceeded while awaiting headers))
2026/12/07 08:03:45 [STARTUP] key-mismatch check skipped (BYOS_DEV_MODE not set)
2026/12/07 08:03:45 [scheduled-path-a] goroutine started
2026/12/07 08:03:46 [calendar-recovery] expiration worker started (interval 1m0s)
2026/12/07 08:03:46 BYOS API service starting on port 8080
```
- `ValidateStartupEnv()` and `ValidateStorageCapabilityStartup()` passed cleanly (zero `[FATAL]` errors).
- `storage health monitor disabled` and `credential janitor disabled` confirmed in startup logs.
- Zero Path A deliveries, zero calendar modifications, and zero secret values in logs.

---

## 4. API Security Smoke Tests (`http://127.0.0.1:18080`)

```text
GET /health -> 200 | body={"status":"degraded","services":{"minio":"down","postfix":"down","postgres":"up","redis":"up","rspamd":"down"},"timestamp":"2026-12-07T08:04:16.408562409Z"}
GET /v1/auth/me -> 401 | body=
GET /v1/users/me/mailboxes -> 401 | body=
GET /v1/mailboxes/00000000-0000-0000-0000-000000000000/messages -> 401 | body=
GET /v1/mailboxes/00000000-0000-0000-0000-000000000000/storage/list -> 401 | body=
GET /v1/organizations/00000000-0000-0000-0000-000000000000 -> 401 | body=
GET /v1/organizations/00000000-0000-0000-0000-000000000000/mailboxes -> 401 | body=
GET /v1/internal/outbound/00000000-0000-0000-0000-000000000000/attachments -> 401 | body=
GET /v1/auth/organization-members -> 401
GET /v1/auth/change-member-role -> 405
GET /v1/auth/terminate-user -> 405
```

### Bounded Untested Items (Per Section 10 Boundaries)
- **Authenticated mailbox-ownership / cross-mailbox authorization tests (e.g. Alice vs Bob session token checks):** **UNTESTED** (requires creating/using an authenticated session, which Section 10 prohibits without persistent-data-free approved harness).
- **Live API -> `storage-worker` -> MinIO positive capability flow:** **UNTESTED** (`byos-minio` intentionally stopped).

---

## 5. Before-and-After Database Invariance & Port/Service Status

| Metric | Pre-Deployment | Post-Deployment | Change |
|---|---:|---:|---|
| `users_total` | `2` | `2` | `0` |
| `mailboxes_total` | `2` | `2` | `0` |
| `sessions_total` | `1104` | `1104` | `0` |
| `sessions_janitor_purgeable` | `286` | `286` | `0` |
| `recovery_challenges_total` | `0` | `0` | `0` |
| `scheduled_messages_total` | `0` (`path_a_pending_all=0`) | `0` | `0` |
| `calendar_event_migrations` (`finalized` / `staged`) | `3` / `0` | `3` / `0` | `0` |
| `schema_migrations_count` / latest | `75` / `076` | `75` / `076` | `0` |
| `storage_connections` (`active`) | `1` | `1` | `0` |
| Redis `ping` / `dbsize` | `PONG` / `0` | `PONG` / `0` | `0` |

### Post-Deployment Host Ports & Services
```text
LocalAddress LocalPort OwningProcess
------------ --------- -------------
127.0.0.1         3000         15560
127.0.0.1         3001         15560
127.0.0.1         5432         15560
127.0.0.1         6379         15560
127.0.0.1         8087         15560
127.0.0.1        18080         15560
```
- `byos-api` bound exclusively to `127.0.0.1:18080`.
- `byos-postgres` (`healthy`) and `byos-redis` (`healthy`) running.
- `byos-minio`, `byos-mail-router`, `byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd` remain stopped; SMTP ports `25`, `1025`, `2525`, `8025`, `8085` remain closed.

Stopped after Stage C. Requesting separate explicit authorization before **Stage D (`mail-router`)**.
