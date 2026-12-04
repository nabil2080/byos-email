# C6.9.7.3 Capability Replay Protection Assessment

**Date:** 2026-12-04  
**Scope:** `services/storage-worker/storage_capability.go`

## 1. Current Process-Local Cache (`capabilityReplayCache`)
- **Mechanism:** In-memory `map[string]int64` guarded by `sync.Mutex`, keyed by `iss + ":" + jti`, bounded sweep at `> 10000` entries, entry TTL `exp + 10s`.
- **Single-instance concurrency:** Atomic under `c.mu.Lock()`. Verified by `TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope` (10 concurrent goroutines submitting the same `jti` -> `1` `200`, `9` `401`, `spy.calls == 1`).

## 2. Operational Failure Modes & Limitations

| Scenario | Current Behavior (`capabilityReplayCache`) | Risk / Constraint |
|---|---|---|
| Concurrent duplicate requests (single worker) | Strictly 1 succeeds, duplicates fail `401` | Protected |
| `storage-worker` restart / container recreation | **In-memory map is cleared**; an unexpired token (`<= 60s` TTL) can be accepted again | **Does NOT survive restart** (verified in `TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope`) |
| Multiple `storage-worker` instances / rolling overlap | Each instance maintains its own map and can independently accept the same `jti` once | **Unsupported:** Gate B MUST run **strictly 1** `storage-worker` instance (`recreate` / stop-then-start, not overlapping blue/green) |
| Worker crash after token consumption | Token was in-memory only; if restarted within `60s`, replay window exists for `exp - now` | Mitigated by short `60s` TTL and single-instance deployment |

## 3. Shared Redis Replay Cache Design (Post-Gate B / Multi-Replica Prerequisite)
- **Command:** `SET cap:jti:<iss>:<jti> 1 NX EX <ttl_seconds>` (`ttl_seconds = (exp - now) + 10`).
- **Requirements before adoption:**
  - Fail closed (`503 Service Unavailable`) if Redis is unreachable when `DURABLE_REPLAY_REQUIRED=true`.
  - Use dedicated `cap:jti:` key namespace, Redis ACL/AUTH, and private-network-only Redis (`expose: 6379`).
  - Keep `storage-worker`, `api`, `mail-router` NTP-synchronized (skew bounded to `10s`).
- **Status:** Not implemented in C6.9.7.3 because `storage-worker` has no Redis dependency today and runs as a single container in Gate B (`byos-storage-worker`).
