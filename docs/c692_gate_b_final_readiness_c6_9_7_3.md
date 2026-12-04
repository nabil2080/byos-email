# C6.9.7.3 Final Gate B Readiness & Deployment Sequence

**Date:** 2026-12-04  
**Status:** Ready for Gate B Approval (No deployment executed in C6.9.7.3)

## 1. Windows Secret ACL Remediation Plan (Unchanged, Not Executed in Gate A)
- **Host accounts required:** Interactive owner (`$env:USERNAME`), `BUILTIN\Administrators`, `NT AUTHORITY\SYSTEM` (required for Windows Docker Desktop file-sharing/mount context).
- **Accounts to remove:** `NT AUTHORITY\Authenticated Users`, `BUILTIN\Users` (break inheritance via `/inheritance:r`).
- **Note:** Linux `0777` shown inside Docker Desktop containers is synthetic `9p`/`drvfs` projection and does **not** reflect host NTFS ACLs.
- **Commands (for Gate B):** See `docs/c692_windows_secret_acl_remediation_plan_c6_9_7_1.md` (includes `icacls /save` backup, `/inheritance:r /grant:r`, `icacls /reset` or `/restore` rollback, and `docker exec byos-crypto-worker` readability verification).

## 2. Gate B Deployment Sequence (Single `storage-worker` Instance Mandatory)
1. **Tag current images** (`byos-email-api`, `byos-email-mail-router`, `byos-email-crypto-worker`, `byos-email-storage-worker`) for rollback.
2. **Apply Windows secret ACL hardening** (`icacls`) on `crypto_worker_internal_key.txt` and `outbound_delivery_sk.b64` and verify `byos-crypto-worker` readability.
3. **Provision Ed25519 capability secrets** in `infra/secrets/` (with restricted NTFS ACLs) and wire them in `infra/docker-compose.yml`:
   - `api_storage_cap_sk.b64` -> `api` (`STORAGE_CAPABILITY_SIGNING_KEY_FILE`)
   - `mail_router_storage_cap_sk.b64` -> `mail-router` (`STORAGE_CAPABILITY_SIGNING_KEY_FILE`)
   - `storage_capability_public_keys.json` -> `storage-worker` (`STORAGE_CAPABILITY_PUBLIC_KEYS_FILE`)
   - Note: In `infra/docker-compose.yml` (`BYOS_ENV=development`), set `STORAGE_CAPABILITY_REQUIRED: "true"` on `api`, `mail-router`, and `storage-worker` so startup validation is enforced even in dev Compose!
4. **Deploy callers first (`api`, `mail-router`):**
   `docker compose -f infra/docker-compose.yml up -d --build api mail-router`
5. **Deploy `crypto-worker`:**
   `docker compose -f infra/docker-compose.yml up -d --build crypto-worker`
6. **Deploy `storage-worker` (strictly 1 instance, recreate in place):**
   `docker compose -f infra/docker-compose.yml up -d --build --force-recreate storage-worker`
7. **Live smoke tests:** Verify `401`/`403` on missing/replayed/cross-mailbox capabilities, `401` on unauthenticated `crypto-worker`, and `200` on legitimate API & inbound `mail-router` flows.
