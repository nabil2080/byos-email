# C6.9.7.6 Ed25519 Storage Capability Key Provisioning Report

**Date:** 2026-12-04  
**Provisioning Result:** **PASS**

## 1. Files Created
- `infra/secrets/api_storage_cap_sk.b64` (Base64-encoded 32-byte Ed25519 private seed for `api`, `iss: "api"`)
- `infra/secrets/mail_router_storage_cap_sk.b64` (Base64-encoded 32-byte Ed25519 private seed for `mail-router`, `iss: "mail-router"`)
- `infra/secrets/storage_capability_public_keys.json` (JSON map containing only the `api` and `mail-router` Base64-encoded 32-byte Ed25519 public keys)

## 2. Cryptographic Verification (Performed in Staging Before Move)
```text
KEYGEN_AND_VERIFY_PASS api_seed_bytes=32 mr_seed_bytes=32 api_pub_bytes=32 mr_pub_bytes=32 distinct=true issuers=api,mail-router sign_verify=PASS
```
- **Distinctness:** Confirmed API and mail-router seeds and public keys are distinct, and cross-key verification fails.
- **Lengths:** Both private seeds decode to `32` bytes (`ed25519.SeedSize`); both public keys decode to `32` bytes (`ed25519.PublicKeySize`).
- **Correspondence & Sign/Verify:** Both seeds reconstruct their respective public keys and pass independent Ed25519 sign/verify checks.
- **Format Compatibility:** Matches `services/api/storage_capability.go`, `services/mail-router/storage_capability.go`, and `services/storage-worker/storage_capability.go` loaders.

## 3. Destination ACL Verification (After Same-Volume Move)
```text
infra\secrets\api_storage_cap_sk.b64 NT AUTHORITY\SYSTEM:(I)(F)
                                     BUILTIN\Administrators:(I)(F)
                                     DESKTOP-F533K6I\USER:(I)(F)

infra\secrets\mail_router_storage_cap_sk.b64 NT AUTHORITY\SYSTEM:(I)(F)
                                             BUILTIN\Administrators:(I)(F)
                                             DESKTOP-F533K6I\USER:(I)(F)

infra\secrets\storage_capability_public_keys.json NT AUTHORITY\SYSTEM:(I)(F)
                                                  BUILTIN\Administrators:(I)(F)
                                                  DESKTOP-F533K6I\USER:(I)(F)
```
All three files retained the restricted ACLs; neither `NT AUTHORITY\Authenticated Users` nor `BUILTIN\Users` has access.

## 4. Cleanup & Scope Compliance
- `scratch\cap_stage` removed (`cap_stage_exists=False`).
- `api_sk_exists=True`, `mr_sk_exists=True`, `pub_json_exists=True`.
- `git status --short infra/secrets` is clean (excluded by `.gitignore`).
- No existing secrets (`crypto_worker_internal_key.txt`, `outbound_delivery_sk.b64`), `infra/docker-compose.yml`, containers, databases, or Git state were modified.
