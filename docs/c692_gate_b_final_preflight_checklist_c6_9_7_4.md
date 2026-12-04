# C6.9.7.4 Final Gate B Deployment Preflight Checklist & Proposal

**Date:** 2026-12-04  
**Status:** Preflight Complete — **Awaiting Explicit Gate B Approval** (No keys generated, no ACLs changed, no containers built/restarted/deployed, no active DB writes)

---

## 1. Rendered Compose Configuration & `STORAGE_CAPABILITY_REQUIRED` Check
Inspected `docker compose -f infra/docker-compose.yml config`:
- `api`: currently has `BYOS_ENV: development` and `CRYPTO_WORKER_INTERNAL_KEY_FILE: /run/secrets/crypto_worker_internal_key` (secret `crypto_worker_internal_key` mounted). **Gate B delta required:** add `STORAGE_CAPABILITY_REQUIRED: "true"` and `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/api_storage_cap_sk` + secret `api_storage_cap_sk`.
- `mail-router`: currently has no `BYOS_ENV` (so `isStorageCapabilityRequired()` already evaluates to `true`), and `CRYPTO_WORKER_INTERNAL_KEY_FILE: /run/secrets/crypto_worker_internal_key`. **Gate B delta required:** add `STORAGE_CAPABILITY_REQUIRED: "true"` and `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/mail_router_storage_cap_sk` + secret `mail_router_storage_cap_sk`.
- `storage-worker`: currently has `BYOS_ENV: development`, `container_name: byos-storage-worker`, and single-instance definition (no `replicas` / `deploy.replicas`). **Gate B delta required:** add `STORAGE_CAPABILITY_REQUIRED: "true"` and `STORAGE_CAPABILITY_PUBLIC_KEYS_FILE: /run/secrets/storage_capability_public_keys` + secret `storage_capability_public_keys`.

> [!IMPORTANT]
> Because `api` and `storage-worker` run with `BYOS_ENV: development` in `infra/docker-compose.yml`, setting `STORAGE_CAPABILITY_REQUIRED: "true"` on `api`, `mail-router`, and `storage-worker` is **mandatory** in Gate B so `ValidateStorageCapabilityStartup()` enforces capability startup checks in the Compose stack.

---

## 2. Mandatory Capability Startup Validation
Verified in source:
- `services/api/main.go:293`: `if err := ValidateStorageCapabilityStartup(); err != nil { log.Fatalf("[FATAL] Storage capability configuration error: %v", err) }`
- `services/mail-router/main.go:193`: `if err := ValidateStorageCapabilityStartup(); err != nil { log.Fatalf("[FATAL] storage capability configuration error: %v", err) }`
- `services/storage-worker/main.go:824`: `if err := ValidateStorageCapabilityStartup(); err != nil { log.Fatalf("[FATAL] storage capability configuration error: %v", err) }`

---

## 3. Ed25519 Signing Keypairs & Public-Key Configuration (Preparation Only — Not Generated)
Two distinct Ed25519 keypairs to be generated **only upon Gate B approval**:

| Secret File (`infra/secrets/`) | Format | Granted Services | Purpose |
|---|---|---|---|
| `api_storage_cap_sk.b64` | Base64 32-byte Ed25519 private seed | `api` **only** | Sign capabilities with `iss: "api"` |
| `mail_router_storage_cap_sk.b64` | Base64 32-byte Ed25519 private seed | `mail-router` **only** | Sign `store`-only capabilities with `iss: "mail-router"` |
| `storage_capability_public_keys.json` | `{"api":"<b64_pub>","mail-router":"<b64_pub>"}` | `storage-worker` **only** | Verify signatures without signing authority |

**Existing secrets isolation verified:**
- `crypto_worker_internal_key.txt` -> `crypto-worker`, `api`, `mail-router`, `outbound-worker` (no unrelated services).
- `outbound_delivery_sk.b64` -> `crypto-worker`, `outbound-worker` (no unrelated services).
- `storage-worker` receives **zero** signing private keys.

---

## 4. Windows NTFS Secret ACL Remediation Plan (Not Executed)
Apply to `crypto_worker_internal_key.txt`, `outbound_delivery_sk.b64`, and the new Gate B capability secret files:
```powershell
# Backup
icacls infra\secrets\crypto_worker_internal_key.txt /save scratch\acl_backup_crypto_internal.txt
icacls infra\secrets\outbound_delivery_sk.b64 /save scratch\acl_backup_outbound_sk.txt

# Restrict (remove Authenticated Users & BUILTIN\Users; preserve owner, Administrators, SYSTEM for Docker Desktop)
icacls infra\secrets\crypto_worker_internal_key.txt /inheritance:r /grant:r "${env:USERNAME}:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
icacls infra\secrets\outbound_delivery_sk.b64 /inheritance:r /grant:r "${env:USERNAME}:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"

# Verify host ACL & container readability
icacls infra\secrets\crypto_worker_internal_key.txt
icacls infra\secrets\outbound_delivery_sk.b64
docker exec byos-crypto-worker sh -c 'test -r /run/secrets/crypto_worker_internal_key && test -r /run/secrets/outbound_delivery_sk && echo OK'
```
Rollback: `icacls infra\secrets /restore scratch\acl_backup_crypto_internal.txt` and `scratch\acl_backup_outbound_sk.txt` (or `icacls <file> /reset`).

---

## 5. Single-Instance `storage-worker` Constraint & Replay-Cache Limitation
- **Constraint:** `storage-worker` MUST run as **strictly 1 instance** (`--force-recreate` in place, no overlapping replicas).
- **Limitation:** `capabilityReplayCache` is process-local (`sync.Mutex` + `map[string]int64`). A `storage-worker` restart clears the cache, creating a replay window up to the remaining `<= 60s` token TTL for tokens issued immediately before restart. Shared Redis `SET NX EX` is required before any horizontal scaling.

---

## 6. Production Caller Verification & Deployment Order
- `byos-outbound-worker` builds `services/outbound-worker/Dockerfile.rust` and decrypts in-process via `byos_crypto_core::decrypt_outbound` (no HTTP dependency on `crypto-worker`).
- `api` and `mail-router` are the production HTTP callers of `crypto-worker` (`/v1/encrypt`, `/v1/encrypt-outbound`) and `storage-worker` (`/api/*`, `/internal/migrate-encrypted`).

### Exact Gate B Deployment, Smoke-Test & Rollback Commands

1. **Tag pre-Gate B images (rollback safety):**
   ```powershell
   foreach ($img in @("byos-email-api","byos-email-mail-router","byos-email-crypto-worker","byos-email-storage-worker")) {
     docker tag "${img}:latest" "${img}:pre-c697"
   }
   ```
2. **Group A1 — Deploy callers (`api`, `mail-router`):**
   ```powershell
   docker compose -f infra/docker-compose.yml up -d --build api mail-router
   ```
   - Smoke check: `docker compose -f infra/docker-compose.yml ps api mail-router` (healthy/running) and logs show zero `[FATAL] Storage capability configuration error`.
   - Rollback: `docker tag byos-email-api:pre-c697 byos-email-api:latest; docker tag byos-email-mail-router:pre-c697 byos-email-mail-router:latest; docker compose -f infra/docker-compose.yml up -d --no-build api mail-router`.
3. **Group A2 — Deploy `crypto-worker`:**
   ```powershell
   docker compose -f infra/docker-compose.yml up -d --build crypto-worker
   ```
   - Smoke check (in-network): unauthenticated `POST http://crypto-worker:8084/v1/encrypt` -> `401`; `POST http://crypto-worker:8084/v1/encrypt-outbound` -> `401`; authenticated `api`/`mail-router` encrypt succeeds.
   - Rollback: `docker tag byos-email-crypto-worker:pre-c697 byos-email-crypto-worker:latest; docker compose -f infra/docker-compose.yml up -d --no-build crypto-worker`.
4. **Group B — Deploy single-instance `storage-worker`:**
   ```powershell
   docker compose -f infra/docker-compose.yml up -d --build --force-recreate storage-worker
   ```
   - Smoke check (in-network): `GET http://storage-worker:8083/health` -> `200`; `POST http://storage-worker:8083/api/retrieve` without `X-Storage-Capability` -> `401`; cross-mailbox capability -> `403`; replayed capability -> `401`; legitimate `api` & `mail-router` storage operations -> `200`.
   - Rollback: `docker tag byos-email-storage-worker:pre-c697 byos-email-storage-worker:latest; docker compose -f infra/docker-compose.yml up -d --no-build --force-recreate storage-worker`.

---

## 7. Explicit Deployment Limitations (Out of C6.9.7 Gate B Scope)
Deploying C6.9.7 Gate B remediates `C693-CRIT-03`, `C693-HIGH-01`, and `C697-ARCH-01`, while the following remain **OPEN** and scheduled for subsequent milestones:
- **`C693-CRIT-04` (Critical):** `tools/byos-backup` (`ExecuteLiveBaseBackup` PGDATA archival, manifest SHA256 ordering, AWS KMS `GetKeyVersion` rotation lookup) — scheduled for **C6.9.8/C6.9.9**.
- **Remaining High Findings:**
  - `C693-HIGH-04` (partial): `services/api/onboarding.go` org-mutating role checks.
  - `C693-HIGH-06`: legacy `'passkey'`/`'totp'` step-up fallback & `totpDisableHandler`/`recoveryEnrollHandler` MFA step-up.
  - `C693-HIGH-07`: `recovery_flow.go` rate limits & enumeration/token timing.
  - `C693-HIGH-08`: `apps/webmail/src/session_isolation.ts` `sessionStorage` key handling.
  - `C693-HIGH-10`: `services/mail-router/main.go` masked-alias/X-Wing/support-routing hardening.
  - `C693-HIGH-11` (partial): non-superuser DB roles for `mail-router`/`storage-worker` and Redis auth (`requirepass`/ACL).
