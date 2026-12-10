# C6.9.7.9 Gate B Deployment & Runtime Security Verification

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9 Gate B (`APPROVE GATE B C6.9.7.9` + `C6.9.7.9G` + `C6.9.7.9H` + `C6.9.7.9I`)  
**Verdict:** **PASS (Core Gate B + Residual Authenticated Verification Complete)** — all 4 affected services (`storage-worker`, `crypto-worker`, `api`, `mail-router`) and `minio` deployed and verified; positive/negative `crypto-worker` `X-Internal-Key` passed; `mail-router` synthetic store, replay rejection, and `api`-scoped delete cleanup passed; isolated `byos_test` authenticated Alice/Bob mailbox isolation, role enforcement, logout, and capability matrix tests all passed with 100% active `byos` DB invariance. (Note: an external server/Docker restart prior to `C6.9.7.9I` auto-started mail-processing containers; see [c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md](file:///f:/Codex/byos-email/docs/c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md).)

---

## 1. Pre-Deployment Runtime Snapshot

- **Compose file SHA-256:** `2358E32BE6174F9E56841B91A32D3EA69B27F2287A18077CAA8A6099E48106C8` (`F:\Codex\byos-email\infra\docker-compose.yml`)
- **All BYOS Compose containers were stopped** (`Exited (255) 47 hours ago`) prior to Gate B (`postgres`, `redis`, `minio`, `api`, `admin-api`, `mail-router`, `storage-worker`, `crypto-worker`, `inbound-bridge`, `outbound-worker`, `postfix`, `mailpit`, `rspamd`, `webmail`, `control-plane`, `public-site`). Only non-BYOS `amazing_euler` (`ghcr.io/github/github-mcp-server:latest`) was running.
- **Host SMTP/DB/API port listeners before Gate B:** None (`25, 465, 587, 1025, 2525, 5432, 6379, 8087, 9000, 9001, 18080` all closed).
- **Pre-deployment affected container/image IDs (preserved, not pruned):**
  - `/byos-storage-worker`: container `5423ae92f7546fa4a374c858b1e8b3af68ad19928c67f1fe942f618a572cf1ed`, image `sha256:38d266096398cf30631dc86df962ef872c80331da1d1c452f285d19b73f04ffe`, `RestartPolicy=no`
  - `/byos-crypto-worker`: container `4273f343ed78271c235b556b167b4c37d0a41cb30d9ebd048f19117e8826fcbe`, image `sha256:b5250764b882e6b1ccdf812acabcf2ddd70cb58c9acc7f2e2f234fd749635c77`, `RestartPolicy=no`
  - `/byos-api`: container `f26a08833aa72660b7175ba432026f20a629157d372bef9865d7a1d9e09f5a5c`, image `sha256:99b53a0f477c567ea7a82c3199a58e8afe5e5e5273978cf25e8b383e6cde857d`, `RestartPolicy=no`
  - `/byos-mail-router`: container `a14bce40a487a468944d8c52511b4d4f198dba8991c82925ee8fd9a845a5a890`, image `sha256:3569c82e3ac5b3dbec033ba89e19df1941d8a54b290c666c6d968fc8ef64d1a2`, `RestartPolicy=no`

### Entrypoint & `mail-router` Preflight Analysis
- `services/mail-router/main.go`: listens on HTTP `:8081` and health `:8082` (does **not** open an SMTP listener; inbound SMTP is `inbound-bridge`, which remains stopped). However, `main.go` lines 203–205 call `pool.Ping(ctx)` on `postgres:5432` and `log.Fatalf` if PostgreSQL is unreachable.
- `services/api/main.go`: lines 316–319 call `pgx.Connect(ctx, dsn)` on `postgres:5432` and `log.Fatalf` if PostgreSQL is unreachable.
- `services/storage-worker/main.go` & `services/native-crypto-worker`: start HTTP listeners without requiring PostgreSQL/Redis/MinIO at startup.

---

## 2. Images Built & Build Results

Built only the 4 affected services (`storage-worker`, `crypto-worker`, `api`, `mail-router`) without `--no-cache` or `--pull`:

```text
BUILD_storage-worker_EXIT=0
BUILD_crypto-worker_EXIT=0
BUILD_api_EXIT=0
BUILD_mail-router_EXIT=0
=== NEW IMAGE IDS ===
Image=byos-email-storage-worker Id=sha256:8dcf0994a791bcfb328dd959b8133d28a5ae31e38d5a3d39445d16f574babad3 Created=2026-12-06T13:32:17.367376276Z
Image=byos-email-crypto-worker Id=sha256:0fe385ad68cfce87a7065c1b3a7b32d087309808bc1d57d3af2cd7b6f35693d7 Created=2026-12-06T13:34:56.103646039Z
Image=byos-email-api Id=sha256:9f970036d5be41e20b423d48bf1fb7b10063ac29df1892a8111474cfd74dd6a3 Created=2026-12-06T13:35:40.019535689Z
Image=byos-email-mail-router Id=sha256:d0a56c0b08602edc0436ea6d3b8acdb178f1e848b1d394dcda51e98d9e556a8d Created=2026-12-06T13:36:40.048144623Z
```

Binary presence verified in `byos-email-api` and `byos-email-mail-router`:
```text
-rwxr-xr-x    1 root     root      24144428 Dec  6 13:35 /app/api
-rwxr-xr-x    1 root     root      17989851 Dec  6 13:36 /app/mail-router
```

---

## 3. Compose Secret Verification & Staged Deployment

`docker compose -f infra/docker-compose.yml config --format json` matched C6.9.7.9A:
- `api`: `api_storage_cap_sk` + `crypto_worker_internal_key`, `STORAGE_CAPABILITY_REQUIRED=true`, `STORAGE_CAPABILITY_SIGNING_KEY_FILE=/run/secrets/api_storage_cap_sk`, no `mail_router_storage_cap_sk`.
- `mail-router`: `mail_router_storage_cap_sk` + `crypto_worker_internal_key`, `STORAGE_CAPABILITY_REQUIRED=true`, `STORAGE_CAPABILITY_SIGNING_KEY_FILE=/run/secrets/mail_router_storage_cap_sk`, no `api_storage_cap_sk`.
- `storage-worker`: `storage_capability_public_keys` only, `STORAGE_CAPABILITY_REQUIRED=true`, `STORAGE_CAPABILITY_PUBLIC_KEYS_FILE=/run/secrets/storage_capability_public_keys`, zero private signing keys.
- `crypto-worker`: `crypto_worker_internal_key` + `outbound_delivery_sk`, zero capability signing keys.

### Stage Deployment Outcomes
- **Stage A (`storage-worker` with `--no-deps`):** **PASS** (`STAGE_A_UP_EXIT=0`). Started cleanly with `ValidateStorageCapabilityStartup()` passing (`2026/12/06 13:37:06 Storage worker starting on port 8083`). Container `/health` returns `HTTP/1.1 503 Service Unavailable` solely because `minio` is intentionally stopped.
- **Stage B (`crypto-worker` with `--no-deps`):** **PASS** (`STAGE_B_UP_EXIT=0`). Started cleanly (`Up 2 minutes (healthy)`), `BYOS native crypto worker using Rust crypto core on 0.0.0.0:8084`.
- **Stage C (`api` with `--no-deps --no-build --pull never --force-recreate` & `JANITOR_INTERVAL=0`, `STORAGE_HEALTH_INTERVAL=0`):** **CONDITIONAL PASS** (`API_UP_EXIT=0`, container `394ecb348219`, image `sha256:9f970036d5be41e20b423d48bf1fb7b10063ac29df1892a8111474cfd74dd6a3`, `uid=65534(nobody)`, `role_api_runtime`, `:ro` `api_storage_cap_sk` & `crypto_worker_internal_key`, no `mail_router_storage_cap_sk`, unauthenticated `/v1/auth/me` & protected routes return `401`, 100% DB invariance across 2 users / 2 mailboxes / 1104 sessions; authenticated ownership tests & live MinIO capability flow remain **UNTESTED**). See [c692_gate_b_api_stage_c_runtime_verification_c6_9_7_9g.md](file:///f:/Codex/byos-email/docs/c692_gate_b_api_stage_c_runtime_verification_c6_9_7_9g.md).
- **Stage D (`minio` + `mail-router` with `--no-deps --no-build --pull never --force-recreate`):** **PASS** (`MINIO_START_EXIT=0`, `MR_UP_EXIT=0`, container `5885b1201a0e`, image `sha256:d0a56c0b08602edc0436ea6d3b8acdb178f1e848b1d394dcda51e98d9e556a8d`, `uid=65534(nobody)`, `:ro` `mail_router_storage_cap_sk` & `crypto_worker_internal_key`, no `api_storage_cap_sk`, `byos-storage-worker` single-instance `healthy`, synthetic `mail-router` `store` `200`, `HEAD` `200`, `jti` replay `401`, `mail-router` `delete` `403`, `api` scoped `delete` `200`, final `HEAD` `404`, 100% DB invariance & loopback-only ports). See [c692_gate_b_stage_d_runtime_verification_c6_9_7_9h.md](file:///f:/Codex/byos-email/docs/c692_gate_b_stage_d_runtime_verification_c6_9_7_9h.md).

---

## 4. Container Secret-Mount & Runtime UID/GID Verification

### `byos-storage-worker`
```text
uid=65534(nobody) gid=65534(nobody) groups=65534(nobody)
total 0
-rwxrwxrwx    1 root     root           125 Dec  4 16:06 storage_capability_public_keys
-rwxrwxrwx    1 root     root            44 Aug 30 13:09 storage_dek
-rwxrwxrwx    1 root     root            64 Sep  8 07:56 storage_worker_internal_key
PUBKEY_READABLE=true
PUBKEY_READONLY=true
=== PUBKEY ISSUERS ===
{  "api": "UqB05tbIhgH0JEZrV1UgLesz4gmyB5QEhE5Phhy/gOU=",  "mail-router": "YjJzQTNusAq0/5AuIJPkX/J7HRrIDsfxHBSHxfCvcYk="}
```

### `byos-crypto-worker`
```text
uid=65534(nobody) gid=65534(nogroup) groups=65534(nogroup)
total 0
-rwxrwxrwx 1 root root 65 Sep 19 11:02 crypto_worker_internal_key
-rwxrwxrwx 1 root root 44 Aug 29 11:41 outbound_delivery_sk
INTERNAL_KEY_READABLE=true
INTERNAL_KEY_READONLY=true
```

- `api` and `mail-router` container secret mounts: **UNTESTED** (containers not started while `byos-postgres` is stopped).

---

## 5. Runtime Security Smoke Tests

### Crypto-worker (`http://crypto-worker:8084`)
```text
=== CRYPTO-WORKER /health ===
  HTTP/1.1 200 OK
{"status":"healthy","service":"crypto-worker","implementation":"byos-crypto-core-native"}
=== CRYPTO-WORKER missing X-Internal-Key ===
  HTTP/1.1 401 Unauthorized
=== CRYPTO-WORKER wrong X-Internal-Key ===
  HTTP/1.1 401 Unauthorized
```
- Valid `X-Internal-Key` positive call on `crypto-worker`: **PASS** (`C6.9.7.9I` — `POST /v1/encrypt` from `byos-api` with synthetic X25519 key returned `HTTP/1.1 200 OK`, `HPKE-X25519-AES256GCM-v1`; missing/wrong `X-Internal-Key` returned `401 Unauthorized`). See [c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md](file:///f:/Codex/byos-email/docs/c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md).

### Storage-worker (`http://127.0.0.1:8083` inside `byos-storage-worker`)
Basic rejections:
```text
--- missing capability ---
HTTP/1.1 401 Unauthorized
missing X-Storage-Capability
--- malformed capability ---
HTTP/1.1 401 Unauthorized
malformed storage capability token
--- wrong issuer ---
HTTP/1.1 403 Forbidden
unauthorized capability issuer
--- invalid signature (iss=api) ---
HTTP/1.1 401 Unauthorized
invalid capability signature
```

Signed Ed25519 capability tests (synthetic `mailbox_id=smoke-mbx`, zero DB/MinIO mutations):
```text
expired_cap: HTTP/1.1 401 Unauthorized | body=expired capability
wrong_aud: HTTP/1.1 403 Forbidden | body=invalid capability audience
wrong_op: HTTP/1.1 403 Forbidden | body=capability operation mismatch
mismatched_mailbox: HTTP/1.1 403 Forbidden | body=capability mailbox_id mismatch
mismatched_prefix: HTTP/1.1 403 Forbidden | body=target outside capability prefix
mail_router_list_denied: HTTP/1.1 403 Forbidden | body=issuer not authorized for operation
api_valid_list_first: HTTP/1.1 500 Internal Server Error | body=Failed to list: context canceled
api_valid_list_replay: HTTP/1.1 401 Unauthorized | body=capability replay detected
mail_router_valid_store_first: HTTP/1.1 500 Internal Server Error | body=Failed to store object: Get "http://minio:9000/byos-mailbox/?location=": dial tcp: lookup minio on 127.0.0.11:53: no such host
mail_router_valid_store_replay: HTTP/1.1 401 Unauthorized | body=capability replay detected
```
- Both `api` (`list`) and `mail-router` (`store`) valid capabilities passed signature + claim verification and reached the storage adapter call (which cleanly failed on stopped MinIO without mutating any data), and immediate replay of each `jti` was rejected with `401 Unauthorized | capability replay detected`.

### API & Authorization Smoke Tests
- **PASS** (`C6.9.7.9G` unauthenticated `401` checks on live `byos-api` + `C6.9.7.9I` authenticated Alice/Bob mailbox isolation, org-role enforcement, logout invalidation, and storage-capability matrix on isolated disposable `byos_test`). See [c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md](file:///f:/Codex/byos-email/docs/c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md).

---

## 6. Post-Deployment Constraints, Ports, DB & Logs

```text
=== RUNNING CONTAINERS ===
CONTAINER ID   NAMES                 IMAGE                                     STATUS                     PORTS
d2a8466d6ddd   byos-crypto-worker    byos-email-crypto-worker                  Up 2 minutes (healthy)     8084/tcp
711f14e1f301   byos-storage-worker   byos-email-storage-worker                 Up 3 minutes (unhealthy)   8083/tcp
3c60bcfa0419   amazing_euler         ghcr.io/github/github-mcp-server:latest   Up 52 minutes              8082/tcp

=== STORAGE-WORKER INSTANCE COUNT ===
storage_worker_running_count=1
```
- **Single-worker constraint:** `storage_worker_running_count=1` (replay cache is process-local; horizontal scaling remains unsupported without shared replay storage).
- **Ports:** No SMTP (`25/465/587/1025/2525`), DB (`5432`), Redis (`6379`), MinIO (`9000/9001`), API (`18080`), or Admin API (`8087`) ports exposed or listening.
- **Inbound/outbound mail processors & remote backups:** Stopped (`outbound-worker`, `inbound-bridge`, `postfix`, `mailpit`, `rspamd` all `Exited (255)`).
- **Database invariance:** `byos-postgres` remained stopped throughout Gate B; zero migrations or data changes occurred (live SQL row-count query **UNTESTED** while `byos-postgres` is stopped).
- **Logs:** Inspected `byos-storage-worker` and `byos-crypto-worker` logs; zero credentials, tokens, cookies, or private keys logged.
