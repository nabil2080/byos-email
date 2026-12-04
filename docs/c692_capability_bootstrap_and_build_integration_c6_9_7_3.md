# C6.9.7.3 Capability Bootstrap & Build Integration

**Date:** 2026-12-04  
**Scope:** `services/storage-worker/{Dockerfile,main.go,storage_capability.go}`, `services/api/{main.go,storage_capability.go}`, `services/mail-router/{main.go,storage_capability.go}`, `.dockerignore`

## 1. Storage-Worker Dockerfile Correction
- **Previous defect:** `services/storage-worker/Dockerfile` had `COPY main.go ./`, which omitted `storage_capability.go`.
- **Correction applied:** Updated `services/storage-worker/Dockerfile` line 6 to explicit production source list:
  `COPY main.go storage_capability.go ./`
  (excludes `*_test.go`, `storage-worker.exe`, `README.md`).
- **Build-context secret protection:** Added `infra/secrets` to root `.dockerignore`.
- **Isolated build & symbol verification (no container image built):**
```text
go build -o $out main.go storage_capability.go -> sw_explicit_build_exit=0
go tool nm $out | Select-String "ValidateStorageCapabilityStartup|requireStorageCapability":
1405538e0 T main.ValidateStorageCapabilityStartup
1405542a0 T main.requireStorageCapability
```

## 2. Fail-Closed Capability Initialization (`STORAGE_CAPABILITY_REQUIRED`)

| Service | Startup Check | Required Rule (`isStorageCapabilityRequired()`) | Startup Validation Enforced | Runtime Failure Behavior |
|---|---|---|---|---|
| `storage-worker` | `ValidateStorageCapabilityStartup()` in `main.go` | Always `true` when `BYOS_ENV != "development"`; in `development`, `true` if `STORAGE_CAPABILITY_REQUIRED=true` | Missing, empty, malformed, all-zero, duplicate JSON issuer keys, or unsupported issuers fail `main()` (`log.Fatalf`) | `requireStorageCapability` ALWAYS fails closed (`503` if keys unconfigured, `401`/`403` on invalid/missing token) |
| `api` | `ValidateStorageCapabilityStartup()` in `main.go` (after `ValidateStartupEnv()`) | Always `true` when `!IsDevelopment()`; in `development`, `true` if `ParseBoolEnv(STORAGE_CAPABILITY_REQUIRED)` | Missing, empty, malformed, all-zero seed, or failed Ed25519 self-sign/verify check fail `main()` (`log.Fatalf`) | `setStorageCapabilityAuth` clears any header and logs error on signing failure (no unauthenticated fallback) |
| `mail-router` | `ValidateStorageCapabilityStartup()` in `main.go` | Always `true` when `BYOS_ENV != "development"`; in `development`, `true` if `STORAGE_CAPABILITY_REQUIRED=true` | Missing, empty, malformed, all-zero seed, or failed Ed25519 self-sign/verify check fail `main()` (`log.Fatalf`) | `storeCiphertext` returns error immediately and never calls `storage-worker` without capability |

## 3. Issuer & Key Separation Verification
- `api` signs only with `api_storage_cap_sk` (`iss: "api"`).
- `mail-router` signs only with `mail_router_storage_cap_sk` (`iss: "mail-router"`).
- `storage-worker` holds only `storage_capability_public_keys.json` (no private keys).
- `issuerAllowedOps` restricts `mail-router` to `store` only; `mail-router` attempting to mint `retrieve`/`delete`/`list`/`head`/`system:migrate` is rejected `403`.
