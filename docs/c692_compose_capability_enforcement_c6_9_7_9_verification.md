# C6.9.7.9A Compose Capability Integration Verification

**Date:** 2026-12-06  
**Scope:** Read-only verification of `infra/docker-compose.yml` after C6.9.7.9 integration (no containers built, started, stopped, restarted, or deployed; no secrets/ACLs/DB/Git modified).

## 1. Component Results

| Check | Status | Notes |
|---|---|---|
| Exit-code `1` diagnosis | **PASS** | `docker compose config --quiet` (`quiet_exit=0`) and `docker compose config` (`config_exit=0`) both succeed; exit `1` in the earlier command was PowerShell `$?=False` (`config_ok=False`) triggered by `docker compose` writing unset optional env-var warnings (`GREENWEB_TOKEN`, `SMTP_HOST`, etc.) to `stderr`. |
| `api` rendered config & secret grant | **PASS** | `STORAGE_CAPABILITY_REQUIRED: "true"`, `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/api_storage_cap_sk`, mounts `api_storage_cap_sk` only. |
| `mail-router` rendered config & secret grant | **PASS** | `STORAGE_CAPABILITY_REQUIRED: "true"`, `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/mail_router_storage_cap_sk`, mounts `mail_router_storage_cap_sk` only. |
| `storage-worker` rendered config & secret grant | **PASS** | `STORAGE_CAPABILITY_REQUIRED: "true"`, `STORAGE_CAPABILITY_PUBLIC_KEYS_FILE: /run/secrets/storage_capability_public_keys`, mounts `storage_capability_public_keys` only (zero private keys). |
| Top-level secret definitions & host readability | **PASS** | All three files exist and are readable by host user (`api_storage_cap_sk.b64`: 45B, `mail_router_storage_cap_sk.b64`: 45B, `storage_capability_public_keys.json`: 125B). |
| Configuration preservation (`git diff`) | **PASS** | `CRYPTO_WORKER_INTERNAL_KEY_FILE`, `BYOS_ENV`, single-instance `byos-storage-worker`, and all unrelated services are preserved intact. |

## 2. Root Cause of Earlier Exit Code `1`
- Command: `docker compose -f infra/docker-compose.yml config --quiet` -> `quiet_ok=True quiet_exit=0`.
- Command: `docker compose -f infra/docker-compose.yml config 2>&1` -> `config_ok=False config_exit=0`.
- `docker compose` emits `level=warning` messages on `stderr` for unset optional SMS/SMTP/dev variables (`GREENWEB_TOKEN`, `SMTP_HOST`, `SMTP_USERNAME`, `TWILIO_AUTH_TOKEN`, `SMS_GATEWAY_KEY`, `TWILIO_FROM_NUMBER`, `BYOS_DEV_MODE`, `OTP_HMAC_SECRET`, `SMTP_PASSWORD`, `TWILIO_ACCOUNT_SID`, `SMS_GATEWAY_URL`). In Windows PowerShell 5.1, `stderr` output from a native command in a pipeline sets `$?=False` even when `$LASTEXITCODE=0`, causing the outer shell invocation to exit `1` when `2>$null` or `2>&1` is the final pipeline.

## 3. Rendered Service & Secret Verification (Redacted to Relevant Fields)
```text
>   api:
>     container_name: byos-api
>       BYOS_ENV: development
>       CRYPTO_WORKER_INTERNAL_KEY_FILE: /run/secrets/crypto_worker_internal_key
>       STORAGE_CAPABILITY_REQUIRED: "true"
>       STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/api_storage_cap_sk
>       - source: api_storage_cap_sk
>         target: /run/secrets/api_storage_cap_sk
>   mail-router:
>     container_name: byos-mail-router
>       CRYPTO_WORKER_INTERNAL_KEY_FILE: /run/secrets/crypto_worker_internal_key
>       STORAGE_CAPABILITY_REQUIRED: "true"
>       STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/mail_router_storage_cap_sk
>       - source: mail_router_storage_cap_sk
>         target: /run/secrets/mail_router_storage_cap_sk
>   storage-worker:
>     container_name: byos-storage-worker
>       BYOS_ENV: development
>       STORAGE_CAPABILITY_PUBLIC_KEYS_FILE: /run/secrets/storage_capability_public_keys
>       STORAGE_CAPABILITY_REQUIRED: "true"
>       - source: storage_capability_public_keys
>         target: /run/secrets/storage_capability_public_keys
> secrets:
>   api_storage_cap_sk:
>     name: byos-email_api_storage_cap_sk
>     file: F:\Codex\byos-email\infra\secrets\api_storage_cap_sk.b64
>   mail_router_storage_cap_sk:
>     name: byos-email_mail_router_storage_cap_sk
>     file: F:\Codex\byos-email\infra\secrets\mail_router_storage_cap_sk.b64
>   storage_capability_public_keys:
>     name: byos-email_storage_capability_public_keys
>     file: F:\Codex\byos-email\infra\secrets\storage_capability_public_keys.json
```

## 4. Host Secret File Existence & Readability
```text
infra\secrets\api_storage_cap_sk.b64 exists=True readable=True bytes=45
infra\secrets\mail_router_storage_cap_sk.b64 exists=True readable=True bytes=45
infra\secrets\storage_capability_public_keys.json exists=True readable=True bytes=125
```

## 5. `git diff infra/docker-compose.yml`
Only the 3 service blocks (`api`, `mail-router`, `storage-worker`) and top-level `secrets:` block were modified (`+15/-0` lines in C6.9.7.9); all existing `CRYPTO_WORKER_INTERNAL_KEY_FILE`, `BYOS_ENV`, single-instance `storage-worker`, and unrelated service definitions remain unchanged.
