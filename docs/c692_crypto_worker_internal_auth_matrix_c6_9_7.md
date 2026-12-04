# C6.9.7 Crypto Worker Internal Authentication Matrix (`C693-HIGH-01`)

**Date:** 2026-12-04  
**Scope:** `packages/crypto-core/src/bin/native-crypto-worker.rs`, `packages/crypto-core/src/bin/crypto-worker.rs`, `services/api/`, `services/mail-router/`, `services/outbound-worker/`, `infra/docker-compose.yml`

## 1. Crypto Worker Route Authentication Matrix

| Route | Method | Auth Middleware | Key Source | Missing / Invalid Key Response | Startup Fail-Closed Behavior |
|---|---|---|---|---|---|
| `/health` | `GET` | None (non-sensitive liveness) | N/A | `200 OK` | Worker fails startup if secrets missing |
| `/v1/encrypt` | `POST` | `require_internal_key` (`subtle::ConstantTimeEq` on `x-internal-key`) | `CRYPTO_WORKER_INTERNAL_KEY` or `CRYPTO_WORKER_INTERNAL_KEY_FILE` (default `/run/secrets/crypto_worker_internal_key`) | `401 Unauthorized` | Refuses startup (`panic!`) if key missing/empty |
| `/v1/encrypt-outbound` | `POST` | `require_internal_key` (`subtle::ConstantTimeEq` on `x-internal-key`) | Same as above | `401 Unauthorized` | Refuses startup (`panic!`) if key missing/empty |
| `/v1/outbound/decrypt` | `POST` | `require_internal_key` (`subtle::ConstantTimeEq` on `x-internal-key`) | Same as above + `OUTBOUND_DELIVERY_SK_FILE` / `OUTBOUND_DELIVERY_SK` | `401 Unauthorized` | Refuses startup (`panic!`) if key missing/empty or `OUTBOUND_DELIVERY_SK` missing/all-zero |

## 2. Internal Caller Credential Propagation

| Caller Service | Target Endpoint(s) | Header Sent | Secret Configuration | Compose Secret Mounted |
|---|---|---|---|---|
| `services/api` (`messages.go:1368`) | `/v1/encrypt` | `X-Internal-Key` via `setCryptoInternalAuth` | `CRYPTO_WORKER_INTERNAL_KEY` / `CRYPTO_WORKER_INTERNAL_KEY_FILE` (`/run/secrets/crypto_worker_internal_key`) | `crypto_worker_internal_key` (added in C6.9.7) |
| `services/api` (`bridge.go:556`) | `/v1/encrypt-outbound` | `X-Internal-Key` via `setCryptoInternalAuth` | Same as above | `crypto_worker_internal_key` (added in C6.9.7) |
| `services/mail-router` (`main.go:711`) | `/v1/encrypt` | `X-Internal-Key` via `a.cfg.CryptoInternalKey` | `CRYPTO_WORKER_INTERNAL_KEY` / `CRYPTO_WORKER_INTERNAL_KEY_FILE` (`/run/secrets/crypto_worker_internal_key`) | `crypto_worker_internal_key` (added in C6.9.7) |
| `services/outbound-worker` (`legacy/main.go`, `src/main.rs`) | `/v1/outbound/decrypt` | `X-Internal-Key` | `CRYPTO_WORKER_INTERNAL_KEY_FILE` (`/run/secrets/crypto_worker_internal_key`) | `crypto_worker_internal_key` (already mounted) |
