# C6.9.7.9B Gate B Readiness Review

**Date:** 2026-12-06  
**Milestone:** C6.9.7.8F / C6.9.7.9B  
**Scope:** Read-only pre-Gate B audit of secret ACLs, ACL backups, and effective Docker Compose secret mappings. No containers built, started, stopped, restarted, or deployed; no secrets, ACLs, DBs, or Git state modified.

## 1. Readiness Summary

| Check | Status | Notes |
|---|---|---|
| Existing secret ACL hardening (`crypto_worker_internal_key.txt`, `outbound_delivery_sk.b64`) | **PASS** | Inheritance disabled (`PROTECTED=True`), 3 explicit `FullControl` Allow ACEs (`SYSTEM`, `Administrators`, `DESKTOP-F533K6I\USER`), original owner `O:S-1-5-21-1967371656-4150619253-980975202-1004` preserved, `icacls /verify` exit `0`. |
| Capability-secret ACLs (`api_storage_cap_sk.b64`, `mail_router_storage_cap_sk.b64`, `storage_capability_public_keys.json`) | **PASS** | Restricted 3-principal `FullControl` ACLs unchanged (`SYSTEM`, `Administrators`, `DESKTOP-F533K6I\USER`), `icacls /verify` exit `0`. |
| Original & fresh ACL backups in `scratch\` | **PASS** | All 4 `.acl` backup files present and preserved. |
| Effective Docker Compose secret & capability mapping | **PASS** | `docker compose -f infra/docker-compose.yml config --format json` exit `0`; least-privilege secret grants preserved. |
| Disposable Alpine `:ro` mount probe (prior C6.9.7.8 check) | **PASS** (prior probe only) | Prior disposable Alpine probe (`65534:65534`) observed `READ_OK` and `WRITE_DENIED` on `:ro` bind mount (`docker_exit=0`). |
| Actual service-container secret-mount readability & runtime startup | **CONDITIONAL PASS** (Gate B) | `storage-worker` (`byos-storage-worker`) & `crypto-worker` (`byos-crypto-worker`) deployed and verified (`65534:65534`, `:ro` secret mounts, live capability negative/positive/replay tests, `X-Internal-Key` auth); `api` & `mail-router` images built (`exit=0`) but runtime startup remains **UNTESTED** while `byos-postgres` is stopped. See [c692_gate_b_deployment_runtime_verification_c6_9_7_9.md](file:///f:/Codex/byos-email/docs/c692_gate_b_deployment_runtime_verification_c6_9_7_9.md). |

## 2. Capability-Secret ACL Evidence (`C6.9.7.8F`)
```text
=== FILE: F:\Codex\byos-email\infra\secrets\api_storage_cap_sk.b64 ===
OWNER=DESKTOP-F533K6I\USER | PROTECTED=False
SDDL=D:AI(A;ID;FA;;;SY)(A;ID;FA;;;BA)(A;ID;FA;;;S-1-5-21-3558881326-1351579959-197193836-1001)
  ACE: id=NT AUTHORITY\SYSTEM | type=Allow | rights=FullControl | inherited=True
  ACE: id=BUILTIN\Administrators | type=Allow | rights=FullControl | inherited=True
  ACE: id=DESKTOP-F533K6I\USER | type=Allow | rights=FullControl | inherited=True
F:\Codex\byos-email\infra\secrets\api_storage_cap_sk.b64 NT AUTHORITY\SYSTEM:(I)(F)
                                                         BUILTIN\Administrators:(I)(F)
                                                         DESKTOP-F533K6I\USER:(I)(F)

Successfully processed 1 files; Failed processing 0 files
icacls_show_exit=0
processed file: F:\Codex\byos-email\infra\secrets\api_storage_cap_sk.b64
Successfully processed 1 files; Failed processing 0 files
icacls_verify_exit=0
=== FILE: F:\Codex\byos-email\infra\secrets\mail_router_storage_cap_sk.b64 ===
OWNER=DESKTOP-F533K6I\USER | PROTECTED=False
SDDL=D:AI(A;ID;FA;;;SY)(A;ID;FA;;;BA)(A;ID;FA;;;S-1-5-21-3558881326-1351579959-197193836-1001)
  ACE: id=NT AUTHORITY\SYSTEM | type=Allow | rights=FullControl | inherited=True
  ACE: id=BUILTIN\Administrators | type=Allow | rights=FullControl | inherited=True
  ACE: id=DESKTOP-F533K6I\USER | type=Allow | rights=FullControl | inherited=True
F:\Codex\byos-email\infra\secrets\mail_router_storage_cap_sk.b64 NT AUTHORITY\SYSTEM:(I)(F)
                                                                 BUILTIN\Administrators:(I)(F)
                                                                 DESKTOP-F533K6I\USER:(I)(F)

Successfully processed 1 files; Failed processing 0 files
icacls_show_exit=0
processed file: F:\Codex\byos-email\infra\secrets\mail_router_storage_cap_sk.b64
Successfully processed 1 files; Failed processing 0 files
icacls_verify_exit=0
=== FILE: F:\Codex\byos-email\infra\secrets\storage_capability_public_keys.json ===
OWNER=DESKTOP-F533K6I\USER | PROTECTED=False
SDDL=D:AI(A;ID;FA;;;SY)(A;ID;FA;;;BA)(A;ID;FA;;;S-1-5-21-3558881326-1351579959-197193836-1001)
  ACE: id=NT AUTHORITY\SYSTEM | type=Allow | rights=FullControl | inherited=True
  ACE: id=BUILTIN\Administrators | type=Allow | rights=FullControl | inherited=True
  ACE: id=DESKTOP-F533K6I\USER | type=Allow | rights=FullControl | inherited=True
F:\Codex\byos-email\infra\secrets\storage_capability_public_keys.json NT AUTHORITY\SYSTEM:(I)(F)
                                                                      BUILTIN\Administrators:(I)(F)
                                                                      DESKTOP-F533K6I\USER:(I)(F)

Successfully processed 1 files; Failed processing 0 files
icacls_show_exit=0
processed file: F:\Codex\byos-email\infra\secrets\storage_capability_public_keys.json
Successfully processed 1 files; Failed processing 0 files
icacls_verify_exit=0
```

(Hardened ACL evidence for `crypto_worker_internal_key.txt` and `outbound_delivery_sk.b64` and backup listings are recorded in `docs/c692_existing_secret_acl_hardening_c6_9_7_8_report.md`.)

## 3. Effective Docker Compose Secret Mapping (`C6.9.7.8F`)
Command: `docker compose -f infra/docker-compose.yml config --format json 2>$null` (exit `0`):
```text
=== TOP-LEVEL SECRETS ===
api_database_url: name=byos-email_api_database_url file=F:\Codex\byos-email\infra\secrets\api_database_url.txt
api_storage_cap_sk: name=byos-email_api_storage_cap_sk file=F:\Codex\byos-email\infra\secrets\api_storage_cap_sk.b64
byos_dkim_dek: name=byos-email_byos_dkim_dek file=F:\Codex\byos-email\infra\secrets\byos_dkim_dek.b64
crypto_worker_internal_key: name=byos-email_crypto_worker_internal_key file=F:\Codex\byos-email\infra\secrets\crypto_worker_internal_key.txt
internal_api_key: name=byos-email_internal_api_key file=F:\Codex\byos-email\infra\secrets\internal_api_key.txt
mail_router_internal_key: name=byos-email_mail_router_internal_key file=F:\Codex\byos-email\infra\secrets\mail_router_internal_key.txt
mail_router_storage_cap_sk: name=byos-email_mail_router_storage_cap_sk file=F:\Codex\byos-email\infra\secrets\mail_router_storage_cap_sk.b64
outbound_delivery_pk: name=byos-email_outbound_delivery_pk file=F:\Codex\byos-email\infra\secrets\outbound_delivery_pk.b64
outbound_delivery_sk: name=byos-email_outbound_delivery_sk file=F:\Codex\byos-email\infra\secrets\outbound_delivery_sk.b64
outbound_worker_db_password: name=byos-email_outbound_worker_db_password file=F:\Codex\byos-email\infra\secrets\outbound_worker_db_password.txt
ses_smtp_credentials: name=byos-email_ses_smtp_credentials file=F:\Codex\byos-email\infra\secrets\ses_smtp_credentials.txt
storage_capability_public_keys: name=byos-email_storage_capability_public_keys file=F:\Codex\byos-email\infra\secrets\storage_capability_public_keys.json
storage_dek: name=byos-email_storage_dek file=F:\Codex\byos-email\infra\secrets\storage_dek.b64
storage_worker_internal_key: name=byos-email_storage_worker_internal_key file=F:\Codex\byos-email\infra\secrets\storage_worker_internal_key.txt

=== SERVICE SECRET & CAPABILITY CONFIG ===
[api] secrets=[outbound_delivery_pk->/run/secrets/outbound_delivery_pk, storage_worker_internal_key->/run/secrets/storage_worker_internal_key, crypto_worker_internal_key->/run/secrets/crypto_worker_internal_key, api_storage_cap_sk->/run/secrets/api_storage_cap_sk, internal_api_key->/run/secrets/internal_api_key, api_database_url->/run/secrets/api_database_url] env=[BYOS_ENV=development; CRYPTO_WORKER_INTERNAL_KEY_FILE=/run/secrets/crypto_worker_internal_key; STORAGE_CAPABILITY_REQUIRED=true; STORAGE_CAPABILITY_SIGNING_KEY_FILE=/run/secrets/api_storage_cap_sk]
[mail-router] secrets=[storage_worker_internal_key->/run/secrets/storage_worker_internal_key, crypto_worker_internal_key->/run/secrets/crypto_worker_internal_key, mail_router_storage_cap_sk->/run/secrets/mail_router_storage_cap_sk, mail_router_internal_key->/run/secrets/mail_router_internal_key] env=[CRYPTO_WORKER_INTERNAL_KEY_FILE=/run/secrets/crypto_worker_internal_key; STORAGE_CAPABILITY_REQUIRED=true; STORAGE_CAPABILITY_SIGNING_KEY_FILE=/run/secrets/mail_router_storage_cap_sk]
[storage-worker] secrets=[storage_dek->/run/secrets/storage_dek, storage_worker_internal_key->/run/secrets/storage_worker_internal_key, storage_capability_public_keys->/run/secrets/storage_capability_public_keys] env=[BYOS_ENV=development; STORAGE_CAPABILITY_PUBLIC_KEYS_FILE=/run/secrets/storage_capability_public_keys; STORAGE_CAPABILITY_REQUIRED=true]
[crypto-worker] secrets=[outbound_delivery_sk->/run/secrets/outbound_delivery_sk, crypto_worker_internal_key->/run/secrets/crypto_worker_internal_key] env=[CRYPTO_WORKER_INTERNAL_KEY_FILE=/run/secrets/crypto_worker_internal_key; OUTBOUND_DELIVERY_SK_FILE=/run/secrets/outbound_delivery_sk]
[outbound-worker] secrets=[outbound_delivery_sk->/run/secrets/outbound_delivery_sk, outbound_worker_db_password->/run/secrets/outbound_worker_db_password, byos_dkim_dek->/run/secrets/byos_dkim_dek, crypto_worker_internal_key->/run/secrets/crypto_worker_internal_key, internal_api_key->/run/secrets/internal_api_key] env=[CRYPTO_WORKER_INTERNAL_KEY_FILE=/run/secrets/crypto_worker_internal_key; OUTBOUND_DELIVERY_SK_FILE=/run/secrets/outbound_delivery_sk]
```

- `api` receives `api_storage_cap_sk` and `crypto_worker_internal_key` (plus its existing grants; no `mail_router_storage_cap_sk` or `outbound_delivery_sk`).
- `mail-router` receives `mail_router_storage_cap_sk` and `crypto_worker_internal_key` (plus its existing grants; no `api_storage_cap_sk` or `outbound_delivery_sk`).
- `storage-worker` receives `storage_capability_public_keys` only (plus its existing `storage_dek` and `storage_worker_internal_key`); zero capability private keys are granted.
- `crypto-worker` and `outbound-worker` retain only their intended existing secret grants.

## 4. Container Readability Distinction & Outstanding Gate B Checks
- **Prior disposable Alpine probe (C6.9.7.8):** Verified only that Docker Desktop on Windows can `:ro`-mount a restricted-ACL file into an Alpine container running as UID/GID `65534:65534` (`READ_OK`, `WRITE_DENIED`, `docker_exit=0`).
- **Actual service-container verification (`UNTESTED`):** Live `api`, `mail-router`, `storage-worker`, `crypto-worker`, and `outbound-worker` containers have **not** been rebuilt, started, or tested against these hardened host secret files and Compose mounts yet.
- **Outstanding Gate B checks (require explicit operator approval before execution):**
  1. Rebuild/deploy `api`, `mail-router`, `storage-worker` (and `crypto-worker` / `outbound-worker` as applicable).
  2. Verify non-root service containers start cleanly with `STORAGE_CAPABILITY_REQUIRED=true`, load their respective `/run/secrets/*` files without permission errors, and pass healthchecks.
  3. Run live capability-enforcement and end-to-end smoke checks (forged/missing/wrong-mailbox capability rejection on `storage-worker`, valid capability acceptance from `api` and `mail-router`).

## 5. Deployment Restrictions (Active Until Gate B Approval)
- Do **not** build, start, stop, restart, or deploy containers.
- Do **not** modify secrets, ACLs, source code, `infra/docker-compose.yml`, databases, or Git state.
