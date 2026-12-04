# C6.9.7.2 Gate B Deployment & Rollback Plan

**Date:** 2026-12-04  
**Status:** Ready for Review / Pending Explicit Gate B Approval (DO NOT EXECUTE WITHOUT APPROVAL)

## 1. Pre-Gate B Source Prerequisite (1-Line Fix)
Before building `storage-worker`:
- Update `services/storage-worker/Dockerfile` line 6 from `COPY main.go ./` to `COPY *.go ./` so `storage_capability.go` is included in the container build.
- Optional recommended hardening: add startup key-presence checks in `storage-worker`, `api`, and `mail-router` when `STORAGE_CAPABILITY_REQUIRED=true`, and add `infra/secrets` to `.dockerignore`.

## 2. Host Secret ACL Remediation (Windows)
Follow `docs/c692_windows_secret_acl_remediation_plan_c6_9_7_1.md`:
```powershell
icacls infra\secrets\crypto_worker_internal_key.txt /save scratch\acl_backup_crypto_internal.txt
icacls infra\secrets\outbound_delivery_sk.b64 /save scratch\acl_backup_outbound_sk.txt
icacls infra\secrets\crypto_worker_internal_key.txt /inheritance:r /grant:r "${env:USERNAME}:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
icacls infra\secrets\outbound_delivery_sk.b64 /inheritance:r /grant:r "${env:USERNAME}:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
```
Rollback: `icacls infra\secrets /restore scratch\acl_backup_crypto_internal.txt` and `scratch\acl_backup_outbound_sk.txt`.

## 3. Ed25519 Capability Secret Provisioning (Gate B)
1. Generate two distinct Ed25519 keypairs (never committed, stored in `infra/secrets/` with restricted NTFS ACLs):
   - `infra/secrets/api_storage_cap_sk.b64` (private seed for `api` only)
   - `infra/secrets/mail_router_storage_cap_sk.b64` (private seed for `mail-router` only)
   - `infra/secrets/storage_capability_public_keys.json` (`{"api":"<base64_pub>","mail-router":"<base64_pub>"}` for `storage-worker` only)
2. Wire in `infra/docker-compose.yml`:
   - `api`: `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/api_storage_cap_sk` + secret `api_storage_cap_sk`
   - `mail-router`: `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/mail_router_storage_cap_sk` + secret `mail_router_storage_cap_sk`
   - `storage-worker`: `STORAGE_CAPABILITY_PUBLIC_KEYS_FILE: /run/secrets/storage_capability_public_keys` + secret `storage_capability_public_keys`
3. Verify `docker compose -f infra/docker-compose.yml config --quiet`.

## 4. Coordinated Rollout Sequence

Verified caller dependency: active `byos-outbound-worker` builds `services/outbound-worker/Dockerfile.rust` and decrypts in-process via `byos_crypto_core::decrypt_outbound` (does **not** call `crypto-worker` HTTP).

1. **Tag pre-Gate B images** for instant rollback (`byos-email-api`, `byos-email-mail-router`, `byos-email-crypto-worker`, `byos-email-storage-worker`).
2. **Deploy callers first (`api`, `mail-router`):**
   `docker compose -f infra/docker-compose.yml up -d --build api mail-router`
   (Both now send `X-Internal-Key` to `crypto-worker` AND `X-Storage-Capability` + `MailboxID` to `storage-worker`, which are backwards-compatible with pre-Gate B workers.)
3. **Deploy `crypto-worker`:**
   `docker compose -f infra/docker-compose.yml up -d --build crypto-worker`
   Verify `/health` = `200`, unauthenticated `/v1/encrypt` & `/v1/encrypt-outbound` = `401`, and `api`/`mail-router` encryption succeeds.
4. **Deploy `storage-worker`:**
   `docker compose -f infra/docker-compose.yml up -d --build storage-worker`
   Verify `/health` = `200`, missing/replayed/cross-mailbox `X-Storage-Capability` = `401`/`403`, and legitimate `api` & `mail-router` storage operations = `200`.

## 5. Rollback Sequence
If any worker rejects legitimate traffic:
1. Roll back `storage-worker` and/or `crypto-worker` to their pre-Gate B image tags (`docker compose up -d --no-build ...`). `api` and `mail-router` remain backwards-compatible.
2. If needed, roll back `api` and `mail-router` to pre-Gate B tags.
