# C6.9.7 Final Three-Item Security Closeout Report

## What was built
Completed the three targeted C6.9.7 Gate A closeout investigations and narrowly scoped test additions (no deployment, no container restarts, no active database writes, no credential rotation, and no active secret modifications):
1. **Secret isolation audit:** Verified host NTFS ACLs (`icacls`), container mount read-only state (`RW: false`, `9p ro`), container process identity (`65534:65534`, `ReadonlyRootfs: true`), and service secret distribution for `crypto_worker_internal_key.txt` and `outbound_delivery_sk.b64`. Documented why Docker Desktop on Windows projects `drvfs` bind mounts as `0777 root:root` and proposed a minimal host NTFS ACL + production orchestrator-secret correction.
2. **Rust test coverage & formatting:** Added 2 route/fail-closed tests to `packages/crypto-core/src/bin/crypto-worker.rs` (`byos-crypto-worker`) matching `byos-native-crypto-worker`, and ran `cargo fmt --check`, `cargo check --locked`, and `cargo test --locked --bins` in an isolated `rustlang/rust:nightly-slim` container with `rustfmt` installed.
3. **Valid cross-mailbox authorization & storage-boundary architecture:** Added `spyStorage` + `TestC697_ValidTwoUsersCrossMailboxRejectionBeforeStorageAdapter` in `services/storage-worker/storage_c697_test.go` using two valid UUID mailbox IDs belonging to different users, proving rejection (`400`) occurs with `0` storage adapter invocations when `mailbox_id` and `object_key`/`prefix` disagree. Traced the full upstream authorization chain and documented the unresolved storage-boundary architectural gap (shared `X-Internal-Key` + caller-supplied `mailbox_id` without a signed mailbox capability token) with a proposed correction for review.

## Files edited
| File | Reason |
|---|---|
| `services/storage-worker/main.go` | Enforce `mailbox_id` + `mailboxes/<id>/` prefix, reject bucket overrides, enforce S3 TLS outside dev, remove `main.go:494` unreachable code |
| `services/storage-worker/roundtrip_test.go` | Update legacy empty-mailbox test helpers to supply valid `mailbox_id` and `mailboxes/<id>/` keys required by C693-CRIT-03 fix |
| `services/storage-worker/storage_c697_test.go` | Add C693-CRIT-03 tests including `spyStorage` + `TestC697_ValidTwoUsersCrossMailboxRejectionBeforeStorageAdapter` (`0` adapter calls on foreign prefix) |
| `services/mail-router/main.go` | Include `MailboxID` in `storageStoreRequest` and send `X-Internal-Key` on `/v1/encrypt` calls to `crypto-worker` |
| `services/mail-router/auth_c697_test.go` | Add regression test verifying `mail-router` sends `X-Internal-Key` to crypto/storage workers and `MailboxID` on store |
| `services/api/storage.go` | Add `cryptoWorkerInternalKey()` and `setCryptoInternalAuth()` secret-file/env helpers |
| `services/api/bridge.go` | Attach `X-Internal-Key` on `/v1/encrypt-outbound` requests |
| `services/api/messages.go` | Attach `X-Internal-Key` on `/v1/encrypt` requests |
| `services/api/security_c697_test.go` | Add regression test for `cryptoWorkerInternalKey()` and `setCryptoInternalAuth()` |
| `packages/crypto-core/src/bin/native-crypto-worker.rs` | Enforce `require_internal_key` middleware on all `/v1/*` routes, fail closed on missing keys, add 2 Rust tests |
| `packages/crypto-core/src/bin/crypto-worker.rs` | Align `crypto-worker` binary with `require_internal_key` middleware, fail-closed startup, and add 2 Rust tests |
| `infra/docker-compose.yml` | Add `BYOS_ENV: "development"` on `storage-worker` and mount `crypto_worker_internal_key` secret on `api` and `mail-router` |
| `docs/c692_storage_worker_authorization_matrix_c6_9_7.md` | Document `storage-worker` route authorization and S3 TLS policy matrix |
| `docs/c692_crypto_worker_internal_auth_matrix_c6_9_7.md` | Document `crypto-worker` internal auth matrix and caller propagation |
| `docs/c692_security_remediation_roadmap_c6_9_7.md` | Update remediation roadmap through C6.9.7 Gate A / Gate B / C6.9.8 |
| `docs/c692_security_findings_register_c6_9_3.md` | Update `C693-CRIT-03` and `C693-HIGH-01` and record residual storage-boundary capability finding |

---

## Raw evidence

### 1. Secret isolation (`crypto_worker_internal_key.txt` & `outbound_delivery_sk.b64`)
- **Host NTFS ACLs (`icacls`):** Both files inherit overly permissive host ACEs (`NT AUTHORITY\Authenticated Users:(I)(M)` and `BUILTIN\Users:(I)(RX)`):
```text
infra\secrets\crypto_worker_internal_key.txt S-1-5-21-1967371656-4150619253-980975202-1005:(I)(M)
                                             S-1-5-21-1129600231-1945447773-202506759-389639489:(I)(M)
                                             BUILTIN\Administrators:(I)(F)
                                             NT AUTHORITY\SYSTEM:(I)(F)
                                             NT AUTHORITY\Authenticated Users:(I)(M)
                                             BUILTIN\Users:(I)(RX)

infra\secrets\outbound_delivery_sk.b64 S-1-5-21-1967371656-4150619253-980975202-1005:(I)(M)
                                       S-1-5-21-1129600231-1945447773-202506759-389639489:(I)(M)
                                       BUILTIN\Administrators:(I)(F)
                                       NT AUTHORITY\SYSTEM:(I)(F)
                                       NT AUTHORITY\Authenticated Users:(I)(M)
                                       BUILTIN\Users:(I)(RX)
```
- **Container mounts, read-only state, and process identity (`docker inspect` & `/proc/mounts`):**
```text
--- byos-crypto-worker ---
User=65534:65534 ReadonlyRootfs=true Mounts=[{"Type":"bind","Source":"F:\\Codex\\byos-email\\infra\\secrets\\crypto_worker_internal_key.txt","Destination":"/run/secrets/crypto_worker_internal_key","Mode":"","RW":false,"Propagation":"rprivate"},{"Type":"bind","Source":"F:\\Codex\\byos-email\\infra\\secrets\\outbound_delivery_sk.b64","Destination":"/run/secrets/outbound_delivery_sk","Mode":"","RW":false,"Propagation":"rprivate"}]
--- byos-api ---
User=65534:65534 ReadonlyRootfs=true ...
--- byos-mail-router ---
User=65534:65534 ReadonlyRootfs=true ...
--- byos-outbound-worker ---
User=65534:65534 ReadonlyRootfs=true ... ("crypto_worker_internal_key" RW:false, "outbound_delivery_sk" RW:false)

=== Container /proc/mounts secrets ===
F:\134 /run/secrets/crypto_worker_internal_key 9p ro,noatime,aname=drvfs;path=F:\;uid=0;gid=0;metadata;symlinkroot=/mnt/host/,cache=0x5,access=client,msize=65536,trans=fd,rfd=5,wfd=5 0 0
F:\134 /run/secrets/outbound_delivery_sk 9p ro,noatime,aname=drvfs;path=F:\;uid=0;gid=0;metadata;symlinkroot=/mnt/host/,cache=0x5,access=client,msize=65536,trans=fd,rfd=5,wfd=5 0 0
```
- **Analysis & minimal proposed correction:**
  - Inside Windows Docker Desktop, file-backed Compose secrets are `9p`/`drvfs` bind mounts (`ro`), which synthesize `0777 root:root` POSIX mode bits regardless of Compose `uid`/`gid`/`mode`. All secret-receiving containers run a single unprivileged service process (`65534:65534`) with `ReadonlyRootfs=true`.
  - No unnecessary service receives these secrets: `crypto_worker_internal_key` is scoped to `crypto-worker`, `api`, `mail-router`, and `outbound-worker`; `outbound_delivery_sk` is scoped to `crypto-worker` and `outbound-worker`.
  - **Minimal correction:** (1) On Windows host, strip inherited `Authenticated Users` and `BUILTIN\Users` ACEs from `infra\secrets\*` via `icacls <file> /inheritance:r /grant:r "$($env:USERNAME):(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"` (verifying Docker Desktop still mounts them); (2) in Linux production/Swarm/K8s, use orchestrator-native secret mounts with `mode: 0440`, `uid: 65534`, `gid: 65534`.

### 2. Rust test coverage and formatting (`rustlang/rust:nightly-slim` + `rustfmt`)
- `cargo fmt --check`: exited `1` (`fmt_exit=1`) due to pre-existing formatting drift across `packages/crypto-core/src/bin/crypto-client.rs`, `packages/crypto-core/src/lib.rs`, and the binary files.
- `cargo check --locked`: exited `0` (`check_exit=0`).
- `cargo test --locked --bins`: exited `0` (`bins_test_exit=0`), individual binary counts:
```text
Running unittests src/bin/crypto-client.rs -> 0 passed; 0 failed
Running unittests src/bin/crypto-worker.rs -> 2 passed; 0 failed
  - imp::tests::c697_crypto_worker_missing_keys_fail_closed ... ok
  - imp::tests::c697_crypto_worker_internal_auth_enforced_on_all_sensitive_routes ... ok
Running unittests src/bin/native-crypto-worker.rs (byos-native-crypto-worker) -> 2 passed; 0 failed
  - imp::tests::c697_missing_internal_key_and_outbound_sk_fail_closed ... ok
  - imp::tests::c697_internal_auth_enforced_on_all_sensitive_routes ... ok
Running unittests src/bin/native-crypto-worker.rs (native-crypto-worker) -> 2 passed; 0 failed
  - imp::tests::c697_missing_internal_key_and_outbound_sk_fail_closed ... ok
  - imp::tests::c697_internal_auth_enforced_on_all_sensitive_routes ... ok
Running unittests src/bin/seed_test_mailboxes.rs -> 1 passed; 0 failed
  - tests::hash_format_matches_server_expectation ... ok
```

### 3. Valid cross-mailbox authorization & storage-boundary architecture
- **Spy adapter verification (`TestC697_ValidTwoUsersCrossMailboxRejectionBeforeStorageAdapter`):** Using two valid UUID mailbox IDs (`11111111-...` for User A and `22222222-...` for User B), an authenticated internal caller (`X-Internal-Key` valid) sending `mailbox_id = User A` with User B's `object_key` or `prefix` was rejected (`400 Bad Request`) across all 6 operations (`store`, `retrieve`, `retrieve-stream`, `delete`, `head`, `list` GET/POST) with `spy.calls == 0` (zero calls to the underlying `Storage` adapter).
- **Upstream authorization chain:**
  - `services/api` user routes (`attachments.go`, `messages.go`, `message_attachments.go`, `import.go`, `tracking.go`) verify session + mailbox ownership via `verifyUserMailboxSession` / `verifyMailboxSession`; `profile_photo.go` queries `mailboxes WHERE user_id=$1`; `outbound_attachments_v2.go` verifies `outbound-worker` auth + `verifyInternalOutboundLease`; `services/mail-router` resolves `mailboxID` from the inbound recipient DB route.
- **Unresolved architectural finding at the storage boundary (`C697-ARCH-01`):**
  - `storage-worker` receives **only** a shared service-wide `X-Internal-Key` and a caller-supplied `mailbox_id`. It does **not** receive a cryptographic mailbox authorization token or user-session proof.
  - Consequently, `storage-worker` cannot distinguish an authorized upstream request for `mailbox B` from a compromised internal service (`api` or `mail-router`) substituting *both* `mailbox_id = B` and `object_key = mailboxes/B/...`.
  - **Proposed correction for review:** Mint short-lived HMAC-SHA256 or Ed25519 **Mailbox Storage Capability Tokens** in `api` (after `verifyUserMailboxSession`) and `mail-router` (after recipient lookup), bound to `(mailbox_id, actor_id, allowed_ops, object_prefix, exp)`, and verify the capability token in `storage-worker` before calling any storage adapter.

### 4. Full Go & Compose regression results
```text
=== services/storage-worker ===
ok  	byos.email/services/storage-worker	6.370s
sw_test_exit=0
sw_vet_exit=0
(Skipped: TestRetrieveStreamLiveMinIOOptIn — BYOS_TEST_MINIO_ENDPOINT not set)

=== services/mail-router ===
ok  	byos.email/services/mail-router	0.873s
mr_test_exit=0
mr_vet_exit=0
(Skipped: 6 DB-backed tests — TEST_DATABASE_URL not set)

=== services/api (disposable DBs: byos_disposable_c692z + byos_unmigrated) ===
ok  	byos.email/services/api	107.140s
api_full_exit=0
api_vet_exit=0

=== infra/docker-compose.yml ===
compose_exit=0
```

## Separate Verdicts
- **`C693-CRIT-03`:** **REMEDIATED IN SOURCE (Gate A COMPLETE; pending Gate B deployment).** Prefix isolation, `mailbox_id` requirement, bucket-override rejection, S3 TLS enforcement, `mail-router` `MailboxID`, and `spyStorage` pre-adapter rejection (`spy.calls == 0`) are implemented and verified.
- **`C697-ARCH-01`:** **REMEDIATED IN SOURCE (Gate A COMPLETE; pending Gate B secret provisioning, `services/storage-worker/Dockerfile` `COPY *.go ./` fix, and deployment).** Asymmetric Ed25519 Mailbox Storage Capabilities (`X-Storage-Capability`, separate `api` and `mail-router` keys, `storage-worker` public-key-only verification + `jti` atomic replay protection + `system:migrate` isolation) are implemented and verified, including concurrent replay (`1/10` accepted, `9/10` rejected `401`) and `system:migrate` scope tests (`TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope`). Process-local replay cache restart/multi-replica limitations and Redis `SET NX EX` proposal are documented in `docs/c692_storage_capability_replay_and_rotation_plan_c6_9_7_2.md`.
- **`C693-HIGH-01`:** **REMEDIATED IN SOURCE (Gate A COMPLETE; pending Gate B deployment).** Both `byos-native-crypto-worker` and `byos-crypto-worker` enforce `require_internal_key` across `/v1/encrypt`, `/v1/encrypt-outbound`, and `/v1/outbound/decrypt`, fail closed on missing keys, and pass `cargo check --locked` and `cargo test --locked --bins` (`2/2` tests each). Host NTFS secret ACL tightening (plan in `docs/c692_windows_secret_acl_remediation_plan_c6_9_7_1.md`) and `cargo fmt` cleanup remain noted.

## C6.9.7.3 Build Integration & Fail-Closed Capability Bootstrap Addendum
- **Deliverables created:**
  - `docs/c692_capability_bootstrap_and_build_integration_c6_9_7_3.md`
  - `docs/c692_capability_replay_enforcement_assessment_c6_9_7_3.md`
  - `docs/c692_gate_b_final_readiness_c6_9_7_3.md`
- **Source & build corrections applied:**
  - `services/storage-worker/Dockerfile`: changed `COPY main.go ./` to `COPY main.go storage_capability.go ./` (explicit production file list).
  - `.dockerignore`: added `infra/secrets`.
  - Added `ValidateStorageCapabilityStartup()` + `isStorageCapabilityRequired()` in `services/storage-worker`, `services/api`, and `services/mail-router` (always required when `BYOS_ENV != "development"`, or in `development` when `STORAGE_CAPABILITY_REQUIRED=true`), rejecting missing/empty/malformed/all-zero keys, duplicate JSON issuer keys, and unsupported issuers at startup.
- **Final C6.9.7.3 Verification Output:**
```text
sw_explicit_build_exit=0 (main.go storage_capability.go -> main.ValidateStorageCapabilityStartup, main.requireStorageCapability)
services/storage-worker: ok 5.185s (sw_test_exit=0, sw_vet_exit=0; skipped: TestRetrieveStreamLiveMinIOOptIn)
services/mail-router: ok 0.834s (mr_test_exit=0, mr_vet_exit=0; skipped: 6 DB-backed tests, TEST_DATABASE_URL unset)
services/api (disposable DBs byos_disposable_c692z + byos_unmigrated): ok 225.150s (api_full_exit=0, api_vet_exit=0)
packages/crypto-core (rustlang/rust:nightly-slim): check_exit=0, bins_test_exit=0 (byos-crypto-worker: 2/2, byos-native-crypto-worker: 2/2, native-crypto-worker: 2/2, seed-test-mailboxes: 1/1, byos-crypto-client: 0/0)
docker compose -f infra/docker-compose.yml config --quiet: compose_exit=0
```
- **Independent Classifications:**
  - `C693-CRIT-03`: **REMEDIATED IN SOURCE (Gate A COMPLETE; pending Gate B deployment).**
  - `C693-HIGH-01`: **REMEDIATED IN SOURCE (Gate A COMPLETE; pending Gate B deployment).**
  - `C697-ARCH-01`: **REMEDIATED IN SOURCE (Gate A COMPLETE; pending Gate B secret provisioning, single-instance `storage-worker` deployment, and Windows secret ACL hardening).** Process-local `capabilityReplayCache` requires single-instance `storage-worker` for Gate B; shared Redis `SET NX EX` plan is documented for multi-replica scaling.

## C6.9.7.1 Addendum: Mailbox Storage Capability Verification
- **Deliverables created:**
  - `docs/c692_mailbox_storage_capability_architecture_c6_9_7_1.md`
  - `docs/c692_mailbox_storage_capability_authorization_matrix_c6_9_7_1.md`
  - `docs/c692_windows_secret_acl_remediation_plan_c6_9_7_1.md`
  - `docs/c692_crypto_worker_deployment_dependency_matrix_c6_9_7_1.md`
- **Source files added/updated:** `services/storage-worker/storage_capability.go`, `services/api/storage_capability.go`, `services/mail-router/storage_capability.go`, `services/storage-worker/main.go`, `services/mail-router/main.go`, `services/api/{attachments,import,internal_delivery,messages,message_attachments,outbound,outbound_attachments_v2,profile_photo,storage}.go`, `services/storage-worker/{roundtrip_test,retrieve_stream_test,storage_c697_test}.go`, `services/mail-router/auth_c697_test.go`, `services/api/security_c697_test.go`.
- **Latest Go test & vet output (post-C6.9.7.1):**
```text
services/storage-worker: ok 5.433s (sw_test_exit=0, sw_vet_exit=0)
services/mail-router: ok 0.821s (mr_test_exit=0, mr_vet_exit=0)
services/api (disposable DBs byos_disposable_c692z + byos_unmigrated): ok 169.552s (api_full_exit=0, api_vet_exit=0)
docker compose -f infra/docker-compose.yml config --quiet: compose_exit=0
```
