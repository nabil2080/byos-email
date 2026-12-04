# C6.9.7.2 Replay Cache & Key Rotation Plan

**Date:** 2026-12-04  
**Scope:** `services/storage-worker/storage_capability.go`, `services/api/storage_capability.go`, `services/mail-router/storage_capability.go`

## 1. Current Replay Cache Assessment (`capabilityReplayCache`)

- **Implementation:** Process-local in-memory `map[string]int64` guarded by `sync.Mutex` (`globalCapabilityReplayCache`), keyed by `iss + ":" + jti`.
- **Atomicity & Concurrency:** `checkAndRecord` holds `c.mu.Lock()` across lookup and insertion, so concurrent duplicate submissions to the same `storage-worker` process are serialized atomically (verified by `TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope`: 10 concurrent goroutines with the same `jti` yield strictly `1` success `200`, `9` rejections `401`, and `spy.calls == 1`).
- **Memory Bound:** Entries expire at `exp + 10s` (`ClockSkewSeconds`) and are swept when `len(c.seen) > 10000`.
- **Restart & Horizontal Scaling Limitations (Confirmed):**
  - **Process-local:** A `storage-worker` restart clears `globalCapabilityReplayCache`, allowing an unexpired token (within its `60s` TTL) to be replayed once after restart (demonstrated in `TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope`).
  - **Multi-replica:** Running `>1` `storage-worker` replicas allows each replica's local map to accept the same `jti` once.

## 2. Shared Replay Cache Proposal (Redis `SET NX EX`)

- **Design:** `SET cap:jti:<iss>:<jti> 1 NX EX <ttl_seconds>` on the existing `byos-redis` instance (`ttl_seconds = (exp - now) + ClockSkewSeconds`).
- **Operational Consequences (Documented Before Adoption):**
  - Introduces a runtime dependency from `storage-worker` to `redis` (currently `storage-worker` only depends on `postgres`, `minio`, and secrets).
  - **Failure mode choice:** Must be **fail-closed** (`503`) if Redis is unreachable (failing open would defeat replay protection); therefore Redis availability becomes a hard availability dependency for all storage reads/writes.
  - Because `storage-worker` currently runs as a single container (`byos-storage-worker`) with `60s` token TTLs, the process-local atomic cache is acceptable for Gate B single-instance deployment, and Redis `SET NX EX` is recommended before scaling `storage-worker` to multiple replicas.

## 3. Ed25519 Signing Key Rotation Overlap Strategy

1. **Dual-key verification window:** `storage_capability_public_keys.json` supports issuer keys by name (`"api"`, `"mail-router"`), or can be extended to `"api-v1"` / `"api-v2"` (`iss` + `kid`). During rotation:
   - Step 1: Add the new public key (`api-v2` / rotated key) to `storage_capability_public_keys.json` while keeping the old public key active; reload/redeploy `storage-worker`.
   - Step 2: Update `api_storage_cap_sk` (or `mail_router_storage_cap_sk`) and redeploy `api` (or `mail-router`). Wait `> 300s` (max capability TTL) for all in-flight tokens signed by the old key to expire.
   - Step 3: Remove the old public key from `storage_capability_public_keys.json` and redeploy `storage-worker`.
