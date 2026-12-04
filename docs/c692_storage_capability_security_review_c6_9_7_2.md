# C6.9.7.2 Storage Capability Security Review

**Date:** 2026-12-04  
**Scope:** `services/storage-worker/{main.go,storage_capability.go,Dockerfile}`, `services/api/storage_capability.go`, `services/mail-router/storage_capability.go`, `infra/docker-compose.yml`

## 1. Capability Verification Review (Section 1)

| Check | Status | Implementation Evidence |
|---|---|---|
| Ed25519 fixed by implementation (not untrusted `alg` header) | **PASS** | `verifyStorageCapabilityAt` hardcodes `ed25519.Verify(...)` over raw `parts[0]`; no `alg` field exists in `StorageCapabilityClaims`. |
| Signature validation mandatory | **PASS** | Empty/malformed/invalid-signature tokens return `401` before any DB/storage call. |
| Issuer & audience checked against trusted config | **PASS** | `keys[claims.Iss]` checked against `STORAGE_CAPABILITY_PUBLIC_KEYS(_FILE)`; `claims.Aud == "storage-worker"`; `claims.V == 1`. |
| Operations checked against issuer-specific allowlists | **PASS** | `issuerAllowedOps`: `mail-router` restricted to `store` only; `api` allowed mailbox ops + `system:migrate`. |
| Mailbox ID bound to authorized prefix & traversal-safe | **PASS** | `validateMailboxObjectKey` / `validateMailboxListPrefix` + `claims.MailboxID == expectedMailboxID` + `strings.HasPrefix(claims.Prefix, "mailboxes/"+expectedMailboxID+"/")` + `strings.HasPrefix(targetKeyOrPrefix, claims.Prefix)`. |
| Expiration & issued-at validation + bounded skew | **PASS** | `Iat > 0`, `Exp > Iat`, `Exp - Iat <= 300s`, `now <= Exp`, `Iat <= now + 10s`. |
| Malformed tokens fail closed & errors do not leak token contents | **PASS** | Static error strings only (e.g., `"invalid capability signature"`, `"expired capability"`). |

## 2. System Migration Capability Review (`/internal/migrate-encrypted`, Section 3)
- **Caller restriction in `services/api/storage.go`:** Both `/internal/migrate-encrypted` call sites (`storage.go:290, 406`) sit inside admin/owner-only handlers (`u.role IN ('admin','owner')` checked in PostgreSQL, `request.Prefix` required non-empty, `validateStorageConfig` validated, `sourceConnectionID` scoped to `sc.org_id = u.org_id`). Ordinary user-facing mailbox handlers never call `system:migrate`.
- **Storage-worker enforcement:** `requireStorageCapability(resp, req, "system:migrate", "", r.Prefix)` requires `claims.MailboxID == ""` and exact `claims.Prefix == r.Prefix`. A `system:migrate` token is rejected (`403`) on all 6 mailbox-scoped endpoints, and `mail-router` is rejected (`403`) if it attempts to mint `system:migrate`.
- **Recommendation:** In a follow-up hardening pass, validate `r.Prefix` against `..`/`\` traversal in `migrateEncryptedHandler` and consider a dedicated `api-migration` issuer key if migration operations are further separated from runtime `api`.

## 3. Signing Key Isolation & Startup Check Findings (Section 4)

| Service | Key Access |
|---|---|
| `api` | `api` Ed25519 signing private key (`api_storage_cap_sk`) + `crypto_worker_internal_key` + `storage_worker_internal_key` |
| `mail-router` | `mail-router` Ed25519 signing private key (`mail_router_storage_cap_sk`) + `crypto_worker_internal_key` + `storage_worker_internal_key` |
| `storage-worker` | Ed25519 **public** verification keys only (`storage_capability_public_keys.json`) + `storage_worker_internal_key` + `storage_dek` |

- **Image & Secret Hygiene:** None of the Dockerfiles (`services/storage-worker/Dockerfile`, `services/mail-router/Dockerfile`, `services/api/Dockerfile`, `services/native-crypto-worker/Dockerfile`) copy `infra/secrets/` into images. Adding `infra/secrets` to `.dockerignore` is recommended as defense-in-depth.
- **Pre-Gate B Findings Discovered During Review (Source Corrections Required Before Gate B Build):**
  1. **`services/storage-worker/Dockerfile` line 6 (`BUILD BLOCKER`):** Currently `COPY main.go ./`, which omits `storage_capability.go`. Must be updated to `COPY *.go ./` before `docker compose build storage-worker`.
  2. **Startup fail-fast key checks:** `storage-worker` `main()` currently loads `STORAGE_CAPABILITY_PUBLIC_KEYS(_FILE)` lazily per request (`503` if missing), and `api`/`mail-router` treat missing `STORAGE_CAPABILITY_SIGNING_KEY(_FILE)` as a no-op (so offline unit tests pass without keys). For production/Gate B, add an explicit startup check (e.g. when `BYOS_ENV != "test"` or `STORAGE_CAPABILITY_REQUIRED=true`) so missing/malformed keys fail fast at container startup.

## 4. Internal Network & Token Exposure (Section 6)
- `infra/docker-compose.yml` uses `expose:` (internal Docker network only, no host `ports:`) for both `storage-worker` (`8083`) and `crypto-worker` (`8084`).
- Neither `X-Internal-Key` nor `X-Storage-Capability` is logged or echoed in HTTP error responses, and neither header is forwarded to `minio`, `postgres`, `redis`, or `webmail`.
- **Network boundary recommendation:** For multi-host production deployments, terminate mTLS (or WireGuard/mesh encryption) between `api`/`mail-router` and `storage-worker`/`crypto-worker` so bearer internal credentials (`X-Internal-Key`, `X-Storage-Capability`) are encrypted in transit on the internal network.
