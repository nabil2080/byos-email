# C6.9.7.9H Stage D Mail-Router & MinIO Runtime Safety Preflight

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9H (Read-Only Preflight Before Stage D Authorization)  
**Scope:** Strictly read-only inspection of MinIO, `mail-router`, `storage-worker`, and database baseline. Zero containers started/stopped/rebuilt; zero buckets, objects, DB records, secrets, ACLs, Compose files, or Git state modified.

---

## 1. Live Container State Snapshot (Reconciled)

```text
CONTAINER ID   NAMES                  IMAGE                           STATUS                        PORTS
394ecb348219   byos-api               byos-email-api                  Up 4 minutes                  127.0.0.1:18080->8080/tcp
d2a8466d6ddd   byos-crypto-worker     byos-email-crypto-worker        Up 30 minutes (healthy)       8084/tcp
711f14e1f301   byos-storage-worker    byos-email-storage-worker       Up 30 minutes (unhealthy)     8083/tcp
ad7670ac3e97   byos-admin-api         bb388a514fcb                    Up 30 minutes                 127.0.0.1:8087->8087/tcp
d55706a2d60c   byos-webmail           byos-email-webmail              Up 30 minutes                 127.0.0.1:3001->3001/tcp
1702eb9f77e0   byos-outbound-worker   byos-email-outbound-worker      Exited (137) 20 minutes ago   
72e2b4cee994   byos-postgres          postgres:16-alpine              Up 30 minutes (healthy)       127.0.0.1:5432->5432/tcp
da70e9e2b0f4   byos-support-crm       byos-email-support-crm:latest   Exited (143) 10 days ago      
41e62c251776   byos-migrate           byos-email-migrate              Exited (0) 30 minutes ago     
aeb6297be7fb   byos-postfix           boky/postfix:latest             Exited (143) 20 minutes ago   
6ad4ea19667f   byos-control-plane     byos-email-control-plane        Up 30 minutes                 127.0.0.1:3000->3000/tcp
93ee134bcf9f   byos-public-site       byos-email-public-site          Exited (1) 30 minutes ago     
f399ff5592be   byos-inbound-bridge    byos-email-inbound-bridge       Exited (0) 21 minutes ago     
a14bce40a487   byos-mail-router       3569c82e3ac5                    Exited (2) 20 minutes ago     
7199c4dceb5f   byos-redis             redis:7-alpine                  Up 30 minutes (healthy)       127.0.0.1:6379->6379/tcp
4b0a180f2dc6   byos-minio-init        quay.io/minio/mc:latest         Exited (0) 30 minutes ago     
1e033ca556e8   byos-mailpit           axllent/mailpit:latest          Exited (0) 20 minutes ago     
2db15b1d6278   byos-rspamd            rspamd/rspamd:latest            Exited (0) 20 minutes ago     
227c39d14808   byos-minio             minio/minio:latest              Exited (0) 20 minutes ago     
```

> **Reconciliation note:** Unlike the prompt's baseline assumption, `byos-crypto-worker` (`d2a8466d6ddd`, `healthy`) and `byos-storage-worker` (`711f14e1f301`, `unhealthy` only because `byos-minio` is stopped; single instance `count=1`) are already running from earlier Stage A/B operations. `byos-minio`, `byos-mail-router` (old image `3569c82e3ac5`), and all mail processors (`byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`) remain stopped.

---

## 2. MinIO Startup Behavior & Existing Data Baseline

- **Container ID:** `227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0`
- **Image ID:** `sha256:14cea493d9a34af32f524e538b8346cf79f3321eff8e708c1e2960462bd8936e` (`minio/minio:latest`)
- **Restart Policy:** `no`
- **Command / Entrypoint:** `/usr/bin/docker-entrypoint.sh server /data --console-address :9001`
- **Ports:** `127.0.0.1:9000->9000/tcp`, `127.0.0.1:9001->9001/tcp`
- **Healthcheck:** `curl -f http://localhost:9000/minio/health/live` (interval `5s`, timeout `5s`, retries `10`)
- **Persistent Volume:** `byos-email_minio-data` (`CreatedAt: 2026-09-30T08:40:52Z`, mounted `/data` `rw`)
- **Bucket Initialization & Side Effects:** Bucket creation (`mc mb --ignore-existing local/byos-mailbox`) resides solely in the separate one-shot `byos-minio-init` service (`infra/docker-compose.yml:128-141`). Starting existing `byos-minio` via `docker start byos-minio` triggers **zero** bucket creation, migrations, retention changes, or object cleanup.
- **Database Storage Baseline (`psql -U byos -d byos`):**
  - `mailboxes_count`: `2`
  - `message_metadata_count`: `88` (stored objects reside in existing `byos-mailbox` bucket; exact MinIO object count via `mc` is `UNTESTED` while `byos-minio` is stopped)
  - `storage_connections`: `1` (`a0000000-0000-0000-0000-000000000001 | s3 | active`)

---

## 3. `mail-router` Startup Behavior & Built Image Correspondence

- **Old Stopped Container (`byos-mail-router`):** `a14bce40a487a468944d8c52511b4d4f198dba8991c82925ee8fd9a845a5a890`, pointing to pre-C6.9.7.9 image `sha256:3569c82e3ac5b3dbec033ba89e19df1941d8a54b290c666c6d968fc8ef64d1a2`.
- **Newly Built C6.9.7.9 Image (`byos-email-mail-router`):** `sha256:d0a56c0b08602edc0436ea6d3b8acdb178f1e848b1d394dcda51e98d9e556a8d` (built `2026-12-06T13:36:40Z` from `services/mail-router/Dockerfile`, `COPY *.go ./`, binary `/app/mail-router`). **Stage D must recreate `mail-router` with `--no-deps --no-build --pull never --force-recreate` so the new image is activated.**
- **Source Verification (`services/mail-router/main.go` & `storage_capability.go`):**
  - **Listeners & Routes:** HTTP `:8081` (`/health`, `/v1/inbound`, `/v1/messages/latest`, `/v1/recipients/verify`) and HTTP health goroutine `:8082` (`/health`).
  - **Zero SMTP Listeners / Queue Consumers / Auto-Processing:** No SMTP listener, no Redis/DB queue poller, no background delivery worker. `/v1/inbound` is strictly HTTP-request-triggered and gated by `requireMailRouterInternalKey` (`X-Internal-Key`).
  - **Startup Checks:** Calls `ValidateStorageCapabilityStartup()` (`storage_capability.go:91-100`, verifies `/run/secrets/mail_router_storage_cap_sk` Ed25519 keypair self-sign), loads `CRYPTO_WORKER_INTERNAL_KEY_FILE` (`loadCryptoInternalKey()`), pings PostgreSQL (`pool.Ping(ctx)` at `main.go:203`, read-only), and initializes lazy Redis client (`main.go:207-214`, no startup ping).
  - **Capability Minting (`storage_capability.go:102-120`):** Mints `iss: "mail-router"`, `aud: "storage-worker"`, `op: "store"`, `exp: now + 60`.

---

## 4. Synthetic Storage-Test Isolation & Capability Constraints

### Synthetic Storage Isolation (`services/storage-worker/main.go`)
- **No new bucket required:** `storage-worker` defaults to `MINIO_BUCKET="byos-mailbox"` (`main.go:776-779`) and rejects request-level `bucket` overrides (`storeHandler:1038`, `deleteHandler:1259`).
- **No DB `mailboxes` row required:** `getStorageForMailbox` (`main.go:894-918`) validates `mailboxID` syntax (`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$`), queries `mailbox_storage WHERE mailbox_id=$1`, and on `ErrNoRows` falls back to `defaultStorage, defaultBucket` (`byos-mailbox` on `minio:9000`). Using a synthetic non-existent UUID (e.g., `00000000-0000-4000-8000-000000c6979d`) creates zero database rows and stays disjoint from the 2 real `mailboxes` UUIDs.
- **Prefix isolation & exact cleanup:** `validateMailboxObjectKey` (`main.go:856-873`) + `verifyStorageCapabilityAt` (`storage_capability.go:255-264`) force `object_key` under `mailboxes/00000000-0000-4000-8000-000000c6979d/` (e.g. `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc` with synthetic opaque bytes). Cleanup calls `POST /api/delete` (`deleteHandler:1242-1290`) using an `api`-issued `"delete"` capability scoped strictly to that exact synthetic `mailbox_id` and `object_key`.
- **MinIO IAM note:** `storage-worker` connects to MinIO with `MINIO_ACCESS_KEY=byosminio`; prefix isolation is enforced by `storage-worker` (`validateMailboxObjectKey` + `requireStorageCapability`) rather than MinIO per-prefix IAM policies.

### Replay & Capability Constraints (`services/storage-worker/storage_capability.go`)
- `MaxCapabilityTTLSeconds = 300`, `ClockSkewSeconds = 10` (`storage_capability.go:21-22`).
- `issuerAllowedOps` (`storage_capability.go:38-51`): `"api"` -> `{store, retrieve, retrieve_stream, delete, list, head, system:migrate}`; `"mail-router"` -> `{store}` only.
- `globalCapabilityReplayCache` (`storage_capability.go:53-78`): process-local in-memory `seen` map (`iss:jti -> exp`).
- **Single-worker constraint:** Exactly 1 `byos-storage-worker` instance is running (`711f14e1f301`) and must not be scaled or restarted overlappingly.
- **Secret isolation:** `byos-storage-worker` mounts only `storage_capability_public_keys`, `storage_dek`, and `storage_worker_internal_key` (zero capability private keys).

---

## 5. Exact Proposed Stage D Execution Plan (Pending Approval)

1. **Start existing MinIO container only:**
   ```powershell
   docker start byos-minio
   ```
2. **Verify MinIO health & bucket/data preservation** (`byos-minio` `healthy`, `byos-mailbox` intact with existing objects preserved; `byos-storage-worker` stays single-instance `count=1` and transitions to `healthy`; `byos-crypto-worker` already running `healthy`).
3. **Deploy newly built `mail-router` (no rebuild, no deps):**
   ```powershell
   docker compose -f infra/docker-compose.yml up -d --no-deps --no-build --pull never --force-recreate mail-router
   ```
4. **Verify `mail-router` startup & secret mounts:**
   - Runtime `uid=65534(nobody)`, `/run/secrets/mail_router_storage_cap_sk` & `/run/secrets/crypto_worker_internal_key` readable & `:ro`, `api_storage_cap_sk` absent.
   - `ValidateStorageCapabilityStartup()` passed, `STORAGE_CAPABILITY_REQUIRED=true`, `/health` returns `200 healthy`.
5. **Run bounded Stage D runtime security smoke tests (zero real mail / DB writes):**
   - Negative check: `mail-router` token on `list` rejected (`403`).
   - Isolated synthetic store check: `mail-router`-signed `"store"` capability stores `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc` via `POST /api/store` (`200`).
   - Replay check: Immediate reuse of exact same `jti` rejected (`401 capability replay detected`).
   - Cleanup check: `POST /api/delete` with synthetic-scoped `api` `"delete"` capability removes `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc` (`200`), leaving MinIO & DB unchanged (`mailboxes=2`, `message_metadata=88`).
   - Positive `crypto-worker` internal-auth check (if authorized/safe non-mutating payload).
6. **Confirm mail containment:** `byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd` remain stopped; SMTP ports remain closed; zero emails queued/sent/delivered.

### Remaining Blockers / Notes
- None blocking Stage D safety; only requires explicit operator approval to start `byos-minio` and recreate `byos-mail-router` from the newly built C6.9.7.9 image.

Stopped after read-only preflight. Requesting separate explicit approval for **Stage D (`byos-minio` + `byos-mail-router`)**.
