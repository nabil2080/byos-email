# C6.9.7.1 Crypto Worker & Storage Capability Deployment Dependency Matrix

**Date:** 2026-12-04  
**Scope:** Production Compose Services & Secret Dependencies

## 1. Crypto-Worker & Outbound-Worker Caller Verification

| Service | Dockerfile / Runtime | Calls `crypto-worker` HTTP? | Routes Called | Auth Sent | Uses `outbound_delivery_sk`? |
|---|---|---|---|---|---|
| `crypto-worker` (`byos-crypto-worker`) | `services/native-crypto-worker/Dockerfile` (`byos-native-crypto-worker`, Rust) | Server | Serves `/health`, `/v1/encrypt`, `/v1/encrypt-outbound`, `/v1/outbound/decrypt` | Enforces `x-internal-key` on all `/v1/*` | Yes (`/run/secrets/outbound_delivery_sk`) |
| `api` (`byos-api`) | `services/api/Dockerfile` (Go) | **Yes** (`bridge.go`, `messages.go`) | `/v1/encrypt`, `/v1/encrypt-outbound` | `X-Internal-Key` (`CRYPTO_WORKER_INTERNAL_KEY_FILE`) | No (`outbound_delivery_pk` only) |
| `mail-router` (`byos-mail-router`) | `services/mail-router/Dockerfile` (Go) | **Yes** (`main.go`) | `/v1/encrypt` | `X-Internal-Key` (`CRYPTO_WORKER_INTERNAL_KEY_FILE`) | No |
| `outbound-worker` (`byos-outbound-worker`) | `services/outbound-worker/Dockerfile.rust` (Rust `src/main.rs`) | **No** (active Rust binary decrypts in-process via `byos_crypto_core::decrypt_outbound`) | N/A (`legacy/main.go` is NOT used in production `Dockerfile.rust`) | Mounts `crypto_worker_internal_key` (unused by Rust binary) | Yes (`/run/secrets/outbound_delivery_sk`) |

**Key verification:** Active production `outbound-worker` builds `services/outbound-worker/Dockerfile.rust` (`infra/docker-compose.yml:359`), **not** `services/outbound-worker/legacy/main.go`.

## 2. Minimal Independently Deployable Service Groups (Gate B)

Because `crypto-worker` enforces `x-internal-key` on `/v1/encrypt` and `/v1/encrypt-outbound`, and `storage-worker` enforces `X-Storage-Capability` on all mailbox-scoped routes + `/internal/migrate-encrypted`, they must be deployed in coordinated groups:

1. **Group A — `crypto-worker` + callers (`api`, `mail-router`):**
   - **Order:** Deploy `api` and `mail-router` with `CRYPTO_WORKER_INTERNAL_KEY_FILE` mounted first (or together with `crypto-worker`) so they send `X-Internal-Key` before `crypto-worker` rejects unauthenticated `/v1/encrypt` requests.
   - **Rollback:** Roll back `crypto-worker` to previous image tag if any caller fails auth; `api`/`mail-router` sending `X-Internal-Key` is backwards-compatible with the old `crypto-worker`.
2. **Group B — `storage-worker` + callers (`api`, `mail-router`):**
   - **Prerequisite secrets (Gate B):** Generate two distinct Ed25519 keypairs (`api_storage_cap_sk` for `api`, `mail_router_storage_cap_sk` for `mail-router`) and `storage_capability_public_keys.json` (`{"api":"...","mail-router":"..."}`) for `storage-worker`, and set `STORAGE_CAPABILITY_REQUIRED: "true"` in `infra/docker-compose.yml`.
   - **Order:** Deploy `api` and `mail-router` with signing keys first (they attach `X-Storage-Capability` + `MailboxID`), then recreate **strictly 1 instance** of `storage-worker` (`--force-recreate`, no overlapping instances due to process-local `capabilityReplayCache`).
   - **Rollback:** Roll back `storage-worker` image to pre-C6.9.7.1 if capability verification rejects legitimate traffic; `api`/`mail-router` sending `X-Storage-Capability` is backwards-compatible with pre-C6.9.7.1 `storage-worker`.
