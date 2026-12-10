# C6.9.7.9 Compose Capability Enforcement Verification

**Date:** 2026-12-06  
**Scope:** `infra/docker-compose.yml` capability secret declarations, service grants, and `STORAGE_CAPABILITY_REQUIRED` enforcement (no containers built, started, restarted, or deployed).

## 1. Per-Service Configuration Summary

| Service | `BYOS_ENV` | `STORAGE_CAPABILITY_REQUIRED` | Key File Env Var | Secret Mounted |
|---|---|---|---|---|
| `api` | `development` | `"true"` | `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/api_storage_cap_sk` | `api_storage_cap_sk` **only** (`./secrets/api_storage_cap_sk.b64`) |
| `mail-router` | unset (fail-closed) | `"true"` | `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/mail_router_storage_cap_sk` | `mail_router_storage_cap_sk` **only** (`./secrets/mail_router_storage_cap_sk.b64`) |
| `storage-worker` | `development` | `"true"` | `STORAGE_CAPABILITY_PUBLIC_KEYS_FILE: /run/secrets/storage_capability_public_keys` | `storage_capability_public_keys` **only** (`./secrets/storage_capability_public_keys.json`; zero private keys) |

## 2. Rendered Compose Verification
```text
compose_quiet_exit=0
>   api:
>       STORAGE_CAPABILITY_REQUIRED: "true"
>       STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/api_storage_cap_sk
>       - source: api_storage_cap_sk
          target: /run/secrets/api_storage_cap_sk
>   mail-router:
>       STORAGE_CAPABILITY_REQUIRED: "true"
>       STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/mail_router_storage_cap_sk
>       - source: mail_router_storage_cap_sk
          target: /run/secrets/mail_router_storage_cap_sk
>   storage-worker:
>       STORAGE_CAPABILITY_PUBLIC_KEYS_FILE: /run/secrets/storage_capability_public_keys
>       STORAGE_CAPABILITY_REQUIRED: "true"
>       - source: storage_capability_public_keys
          target: /run/secrets/storage_capability_public_keys
> secrets:
>   api_storage_cap_sk:
      name: byos-email_api_storage_cap_sk
      file: F:\Codex\byos-email\infra\secrets\api_storage_cap_sk.b64
>   mail_router_storage_cap_sk:
      name: byos-email_mail_router_storage_cap_sk
      file: F:\Codex\byos-email\infra\secrets\mail_router_storage_cap_sk.b64
>   storage_capability_public_keys:
      name: byos-email_storage_capability_public_keys
      file: F:\Codex\byos-email\infra\secrets\storage_capability_public_keys.json
```

## 3. Remaining Gate B Prerequisite
- **C6.9.7.8 host ACL hardening** on `infra\secrets\crypto_worker_internal_key.txt` and `infra\secrets\outbound_delivery_sk.b64` remains pending operator execution in an elevated Administrator PowerShell window (`IsAdmin=False` in agent terminal).
- All source, key provisioning, loader verification, and Compose configuration prerequisites for **Gate B** are now complete.
