# C6.9.7.9H Stage D Deployment & Synthetic Storage Verification Report

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9H (`APPROVE STAGE D MINIO AND MAIL-ROUTER C6.9.7.9H`)  
**Verdict:** **PASS** (MinIO and newly built `mail-router` deployed safely, `storage-worker` & `crypto-worker` healthy, valid `mail-router`-issued synthetic storage succeeded, replay was rejected with `401`, `mail-router` delete was rejected with `403`, exact-object `api` delete cleanup succeeded with final `HEAD` `404`, and 100% DB/port/mail-containment boundaries were preserved)

---

## 1. Pre-Deployment Snapshot

- Running prior to Stage D: `byos-postgres` (`72e2b4cee994`, `healthy`), `byos-redis` (`7199c4dceb5f`, `healthy`), `byos-api` (`394ecb348219`, `API_JANITOR=0`, `API_STORAGE_HEALTH=0`), `byos-crypto-worker` (`d2a8466d6ddd`, `healthy`), `byos-storage-worker` (`711f14e1f301`, `count=1`, `unhealthy` only because MinIO was stopped).
- Stopped prior to Stage D: `byos-minio` (`227c39d14808`), `byos-mail-router` (`a14bce40a487`, old image `3569c82e3ac5`), `byos-minio-init`, `byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`.
- Pre-built replacement `byos-email-mail-router` image: `sha256:d0a56c0b08602edc0436ea6d3b8acdb178f1e848b1d394dcda51e98d9e556a8d`.

---

## 2. MinIO Startup, Volume & Pre-Write Synthetic Object HEAD

- Command: `docker start 227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0` (`MINIO_START_EXIT=0`)
```text
Name=/byos-minio Id=227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0 Image=sha256:14cea493d9a34af32f524e538b8346cf79f3321eff8e708c1e2960462bd8936e Status=running Health=healthy Ports={"9000/tcp":[{"HostIp":"127.0.0.1","HostPort":"9000"}],"9001/tcp":[{"HostIp":"127.0.0.1","HostPort":"9001"}]} Mounts=[{"Destination":"/data","Driver":"local","Mode":"rw","Name":"byos-email_minio-data","Propagation":"","RW":true,"Source":"/var/lib/docker/volumes/byos-email_minio-data/_data","Type":"volume"}]
```
- Existing volume `byos-email_minio-data` preserved; `byos-minio-init` remained stopped (`Exited (0)`).
- Pre-write metadata `HEAD` on `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc` in bucket `byos-mailbox`:
```text
preflight_head: code=404 | HTTP/1.1 404 Not Found | body=Head failed: The specified key does not exist.
```
  *(Note: An initial `nc` call without keep-open closed stdin early and logged `context canceled` in `storage-worker`; adding keep-open `sleep 2` confirmed MinIO's exact `404 Not Found | The specified key does not exist.` response, verifying that `byos-mailbox` exists and the synthetic object was absent.)*

---

## 3. Existing `storage-worker` & `crypto-worker` Health and Secrets

```text
=== STORAGE-WORKER HEALTH & SECRETS ===
storage_worker_count=1
Name=/byos-storage-worker Id=711f14e1f30178cebfe8e15e0029f4793ee38e17e842bb9935f41aca3fc96933 Status=running Health=healthy
uid=65534(nobody) gid=65534(nobody) groups=65534(nobody)
PUBKEY_READABLE=true
PUBKEY_READONLY=true
NO_CAP_PRIVKEYS=true
{  "api": "UqB05tbIhgH0JEZrV1UgLesz4gmyB5QEhE5Phhy/gOU=",  "mail-router": "YjJzQTNusAq0/5AuIJPkX/J7HRrIDsfxHBSHxfCvcYk="}
{"service":"storage-worker","status":"healthy"}

=== CRYPTO-WORKER HEALTH & SECRETS ===
Name=/byos-crypto-worker Id=d2a8466d6ddd80e12839e818e833f4cb4eb9bf075d12b17d31f4456c064a93ba Status=running Health=healthy
uid=65534(nobody) gid=65534(nogroup) groups=65534(nogroup)
INTERNAL_KEY_READABLE=true
INTERNAL_KEY_READONLY=true
NO_CAP_PRIVKEYS=true
{"status":"healthy","service":"crypto-worker","implementation":"byos-crypto-core-native"}
missing X-Internal-Key -> HTTP/1.1 401 Unauthorized
wrong X-Internal-Key   -> HTTP/1.1 401 Unauthorized
```

---

## 4. `mail-router` Deployment, Identity & Secret Mounts

Command: `docker compose -f infra/docker-compose.yml up -d --no-deps --no-build --pull never --force-recreate mail-router`

```text
MR_UP_EXIT=0
Name=/byos-mail-router Id=5885b1201a0edc832b82b6a92c972bb0f9ac104886f5c2f9780b5ec4037d983d Image=sha256:d0a56c0b08602edc0436ea6d3b8acdb178f1e848b1d394dcda51e98d9e556a8d Status=running Health=healthy Ports={}
uid=65534(nobody) gid=65534(nobody) groups=65534(nobody)
MR_CAP_SK_READABLE=true
MR_CAP_SK_READONLY=true
CRYPTO_IK_READABLE=true
CRYPTO_IK_READONLY=true
API_CAP_SK_ABSENT=true
ENV STORAGE_CAPABILITY_REQUIRED=true
ENV STORAGE_CAPABILITY_SIGNING_KEY_FILE=/run/secrets/mail_router_storage_cap_sk
{"service":"mail-router","status":"healthy"} (both :8081 and :8082)
```
Logs (`docker logs byos-mail-router`):
```text
2026/12/07 08:16:10 mail-router listening on :8081
2026/12/07 08:16:10 mail-router health on :8082
```
Zero SMTP ports published, zero queue consumers, zero background workers, zero emails processed.

---

## 5. Synthetic Encrypted Store, Replay Rejection & Scoped Cleanup

Synthetic ephemeral AES-256-GCM encrypted payload (32-byte random in-memory key zeroed immediately; payload never printed; mailbox ID `00000000-0000-4000-8000-000000c6979d`; prefix and object key scoped identically to `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc`):

```text
1_pre_head: code=404 | HTTP/1.1 404 Not Found | body=Head failed: The specified key does not exist.
2_mr_store: code=200 | HTTP/1.1 200 OK | body={"object_key":"mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc","status":"stored"}
3_post_store_head: code=200 | HTTP/1.1 200 OK | body={"key":"mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc","size":64,"lastModified":"2026-12-07T08:16:31Z"}
4_mr_store_replay: code=401 | HTTP/1.1 401 Unauthorized | body=capability replay detected
4b_mr_delete_denied: code=403 | HTTP/1.1 403 Forbidden | body=issuer not authorized for operation
5_api_scoped_delete: code=200 | HTTP/1.1 200 OK | body={"object_key":"mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc","status":"deleted"}
6_final_head_absent: code=404 | HTTP/1.1 404 Not Found | body=Head failed: The specified key does not exist.
```

Disposable `scratch` harnesses (`scratch/stage_d_smoke.go` and `scratch/gate_b_cap_smoke.go`) were deleted after verification; all 4 ACL backup `.acl` files remain intact.

---

## 6. Database & Queue Invariance, Ports & Containment Status

| Metric | Before Stage D | After Stage D | Change |
|---|---:|---:|---|
| `users_total` | `2` | `2` | `0` |
| `mailboxes_total` | `2` | `2` | `0` |
| `message_metadata_total` | `88` | `88` | `0` |
| `sessions_total` (`janitor_purgeable`) | `1104` (`286`) | `1104` (`286`) | `0` |
| `recovery_challenges_total` | `0` | `0` | `0` |
| `scheduled_messages_total` (`path_a_pending_all`) | `0` (`0`) | `0` (`0`) | `0` |
| `calendar_event_migrations` (`finalized` / `staged`) | `3` / `0` | `3` / `0` | `0` |
| `schema_migrations_count` | `75` | `75` | `0` |
| Redis `ping` / `dbsize` | `PONG` / `0` | `PONG` / `0` | `0` |
| API `JANITOR_INTERVAL` / `STORAGE_HEALTH_INTERVAL` | `0` / `0` | `0` / `0` | `0` |

### Post-Deployment Host Ports & Services
```text
LocalAddress LocalPort OwningProcess
------------ --------- -------------
127.0.0.1         3000         15560
127.0.0.1         3001         15560
127.0.0.1         5432         15560
127.0.0.1         6379         15560
127.0.0.1         8087         15560
127.0.0.1         9000         15560
127.0.0.1         9001         15560
127.0.0.1        18080         15560
```
- `storage_worker_count=1` (`byos-storage-worker` healthy).
- `byos-minio` (`9000`, `9001`) and `byos-api` (`18080`) bound to `127.0.0.1` loopback only.
- `byos-mail-router` has zero host-published ports.
- `byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`, and `byos-minio-init` remain stopped; SMTP ports remain closed.

### Unverified / Out-of-Scope Checks
- End-to-end `mail-router` `/v1/inbound` delivery pipeline & positive `crypto-worker` `X-Internal-Key` payload call (intentionally excluded to preserve zero real/test email processing and zero DB mutations).
