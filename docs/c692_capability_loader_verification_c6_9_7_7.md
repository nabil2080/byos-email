# C6.9.7.7 Final Storage Capability Loader Verification Report

**Date:** 2026-12-04  
**Scope:** Read-only in-place verification of `infra/secrets/api_storage_cap_sk.b64`, `infra/secrets/mail_router_storage_cap_sk.b64`, and `infra/secrets/storage_capability_public_keys.json` against the actual Go loaders.

## 1. Per-Component Results

| Component | Result | Functions Verified |
|---|---|---|
| `services/api` (`api_storage_cap_sk.b64`) | **PASS** | `ValidateStorageCapabilityStartup`, `loadStorageCapabilitySigningKey`, `mintStorageCapability` |
| `services/mail-router` (`mail_router_storage_cap_sk.b64`) | **PASS** | `ValidateStorageCapabilityStartup`, `loadStorageCapabilitySigningKey`, `mintMailRouterStorageCapability` |
| `services/storage-worker` (`storage_capability_public_keys.json`) | **PASS** | `ValidateStorageCapabilityStartup`, `loadStorageCapabilityPublicKeys`, `decodeStrictJSONStringMap`, `verifyStorageCapabilityAt` |
| Key Correspondence & Distinctness | **PASS** | `api` & `mail-router` seeds reconstruct their exact public keys; keys are distinct; cross-op (`mail-router` minting `retrieve`) rejected `403` |
| Negative Validation Suite | **PASS** | Missing, empty, malformed Base64, wrong length, zero-valued key, malformed JSON, unsupported issuer, duplicate issuer |

## 2. Loader Specifications Inspected
- **`services/api/storage_capability.go`:** Reads `STORAGE_CAPABILITY_SIGNING_KEY` or `STORAGE_CAPABILITY_SIGNING_KEY_FILE` (default `/run/secrets/api_storage_cap_sk`); accepts Base64 (`StdEncoding` or `RawURLEncoding`) of 32-byte seed or 64-byte private key; rejects empty/all-zero keys; runs Ed25519 sign/verify self-check.
- **`services/mail-router/storage_capability.go`:** Reads `STORAGE_CAPABILITY_SIGNING_KEY` or `STORAGE_CAPABILITY_SIGNING_KEY_FILE` (default `/run/secrets/mail_router_storage_cap_sk`); identical format & self-check; mints `iss: "mail-router"`, `op: "store"` only.
- **`services/storage-worker/storage_capability.go`:** Reads `STORAGE_CAPABILITY_PUBLIC_KEYS` or `STORAGE_CAPABILITY_PUBLIC_KEYS_FILE` (default `/run/secrets/storage_capability_public_keys.json`); `decodeStrictJSONStringMap` rejects non-objects, empty keys, and duplicate issuer keys; rejects unsupported issuers (only `"api"` and `"mail-router"` allowed), invalid Base64, non-32-byte keys, and all-zero keys.

## 3. Commands Executed & Raw Output
Executed temporary `c6977_verify_test.go` in each service (immediately deleted in `finally` block; confirmed `False` on all three paths):
```text
=== RUN   TestC6977_APILoaderInPlace
    c6977_verify_test.go:69: API_LOADER_PASS seed_len=32 priv_len=64
--- PASS: TestC6977_APILoaderInPlace (0.04s)
    --- PASS: TestC6977_APILoaderInPlace/missing (0.00s)
    --- PASS: TestC6977_APILoaderInPlace/empty (0.00s)
    --- PASS: TestC6977_APILoaderInPlace/malformed_base64 (0.01s)
    --- PASS: TestC6977_APILoaderInPlace/wrong_length (0.01s)
    --- PASS: TestC6977_APILoaderInPlace/zero_key (0.01s)
PASS
ok  	byos.email/services/api	0.288s
api_c6977_exit=0

=== RUN   TestC6977_MailRouterLoaderInPlace
    c6977_verify_test.go:68: MR_LOADER_PASS seed_len=32 priv_len=64
--- PASS: TestC6977_MailRouterLoaderInPlace (0.02s)
    --- PASS: TestC6977_MailRouterLoaderInPlace/missing (0.00s)
    --- PASS: TestC6977_MailRouterLoaderInPlace/empty (0.00s)
    --- PASS: TestC6977_MailRouterLoaderInPlace/malformed_base64 (0.01s)
    --- PASS: TestC6977_MailRouterLoaderInPlace/wrong_length (0.00s)
    --- PASS: TestC6977_MailRouterLoaderInPlace/zero_key (0.00s)
PASS
ok  	byos.email/services/mail-router	0.256s
mr_c6977_exit=0

=== RUN   TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace
    c6977_verify_test.go:131: SW_LOADER_PASS issuers=api,mail-router api_pub_len=32 mr_pub_len=32
--- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace (0.08s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/missing (0.00s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/empty (0.00s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/malformed_json (0.01s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/malformed_base64 (0.01s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/wrong_length (0.01s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/zero_key (0.01s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/unsupported_issuer (0.01s)
    --- PASS: TestC6977_StorageWorkerLoaderAndCorrespondenceInPlace/duplicate_issuer (0.01s)
PASS
ok  	byos.email/services/storage-worker	0.319s
sw_c6977_exit=0
```

## 4. Issuer Separation, Limitations & Secret Hygiene
- **Issuer separation:** In `infra/docker-compose.yml` (to be wired on Compose approval), `api` receives only `api_storage_cap_sk.b64`, `mail-router` receives only `mail_router_storage_cap_sk.b64`, and `storage-worker` receives only `storage_capability_public_keys.json` (no private keys).
- **Limitations:** `infra/docker-compose.yml` does not yet mount these three files or set `STORAGE_CAPABILITY_REQUIRED: "true"` (awaiting Compose integration approval); live container startup with these mounts is untested until Gate B.
- **Secret hygiene:** No private keys, seeds, Base64 values, hashes, or fingerprints were printed or included in any output or report, and all disposable test files were removed.
