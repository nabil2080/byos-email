# BYOS Rust Test Suite Completion Report

**Date / Time:** `2026-12-28T18:23:53+06:00` – `2026-12-28T18:39:23+06:00`
**Repository:** `F:\Codex\byos-email`
**Branch / HEAD Tested:** `main` / `863b246f7d343a6afcfded39295d48759884491d`
**Working-Tree Rust Changes:** **None** (`git status --short -- crypto-core packages/crypto-core services/outbound-worker Cargo.toml Cargo.lock` = empty before and after)
**Docker Compose / Persistent DB / Secrets:** **None used**

---

## 1. Full Rust Crate Inventory (3 Crates Discovered)

| Crate Name | Manifest Path | Workspace Member? | Lockfile | Bin Targets | Integration Tests | Historical Status |
|---|---|---|---|---|---|---|
| `crypto-core` | `crypto-core/Cargo.toml` | Yes (root `Cargo.toml`) | Root `Cargo.lock` | None (`cdylib`, `rlib`) | 5 (`cross_language`, `envelope_parity`, `rfc9180_a11`, `wasm_smoke`, `xwing_draft10`) | Not previously tracked separately in Explorer |
| `byos-crypto-core` | `packages/crypto-core/Cargo.toml` | Yes (root `Cargo.toml`) | Root `Cargo.lock` | 5 (`byos-crypto-worker`, `byos-crypto-client`, `byos-native-crypto-worker`, `native-crypto-worker` [alias], `seed-test-mailboxes`) | 7 (`ed25519_signing`, `seed_tool_roundtrip`, `signing_seed`, `worker_dispatch`, `xwing_envelope`, `xwing_seed`, `xwing_storage`) | Stale (`2026-10-31` `--lib`/integration; `2026-12-04` `--bins` without commit SHA) |
| `byos-outbound-worker` | `services/outbound-worker/Cargo.toml` | Excluded | `services/outbound-worker/Cargo.lock` | 1 (`byos-outbound-worker`) | None (unit + `pg_tests` inside `src/main.rs` and `src/attachments.rs`) | `2026-12-27` (98/98 @ `adf11b3`, zero diff to `HEAD`) |

*No other `Cargo.toml` / `Cargo.lock` / `.rs` files exist outside `node_modules/` and `target/`.*

---

## 2. Test Coverage Map

- **`crypto-core` (`16` tests):** `src/lib.rs`/`hpke.rs` labeled-expand & AEAD error propagation (`6`), `cross_language.rs` 14 cross-language vectors (`1`), `envelope_parity.rs` canonical JSON/validation/AAD (`5`), `rfc9180_a11.rs` RFC 9180 vectors (`2`), `wasm_smoke.rs` public API envelope decrypt (`1`), `xwing_draft10.rs` X-Wing draft-10 vectors (`1`), doc-tests (`0`).
- **`packages/crypto-core` (`110` tests / `108` unique):** `src/lib.rs` AES-GCM, HPKE, X25519, BIP39, DKIM RFC 6376 canonicalization/signing/blinding, Attachment v2 golden vectors & tamper rejection, canonical AAD & bundle hash, recovery principal KDF (`51`); `crypto-worker.rs` fail-closed & internal-key auth (`2`); `native-crypto-worker.rs` fail-closed & internal-key auth (`2` × 2 aliased targets); `seed_test_mailboxes.rs` hash format (`1`); `crypto-client.rs` (**`0`** tests — non-blocking coverage gap noted); integration tests: `ed25519_signing` (`9`), `seed_tool_roundtrip` (`1`), `signing_seed` (`8`), `worker_dispatch` (`4`), `xwing_envelope` (`20`), `xwing_seed` (`8`), `xwing_storage` (`2`); doc-tests (`0`).
- **`services/outbound-worker` (`98` tests):** `src/main.rs` non-PG unit tests (`47`, incl. RFC 5322, BCC stripping, DKIM, SMTP wire/timeout/dot-stuffing, shutdown controller, duplicate signals, and `test_c69710_i_unix_sigterm_subprocess_graceful_exit` spawning `sigterm_child_harness` with real `SIGTERM`); `src/attachments.rs` unit tests (`13`); `src/main.rs` `pg_tests::` integration tests (`38`, least-privilege `outbound_worker_login` against isolated `byos_test_isolation`).

---

## 3. Tests Added or Corrected

**Zero Rust source or test files were modified or added.** All existing test targets compiled cleanly under `--locked --offline` and passed against current `HEAD` (`863b246f7d343a6afcfded39295d48759884491d`) with zero weakened assertions, zero removed tests, and zero newly ignored tests.

---

## 4. Toolchain & Execution Environment

- **Container image:** `rustlang/rust:nightly-slim` (`54b027e6a9fd`)
- **Compiler / Cargo:**
```text
rustc 1.101.0-nightly (92b5b8c87 2026-10-29)
cargo 1.101.0-nightly (31d3246e0 2026-10-27)
error: 'cargo-fmt' is not installed for the toolchain 'nightly-2026-10-31-x86_64-unknown-linux-gnu'.
NO_RUSTFMT
```
- **Isolation:** `--rm`, `--network none` (unit suites) / `--internal` ephemeral Docker network (PG suite), read-only repo mount (`:ro`), read-only Cargo home mount (`byos-cargo-cache:/usr/local/cargo:ro`), separate temporary target volumes (`byos_rust_test_tmp`, `byos_ow_test_tmp` — deleted after completion). Zero secrets mounted; zero persistent BYOS containers, networks, or volumes touched.
- **Ephemeral PostgreSQL (`RUST-OUTBOUND-PG-01`):** Brand-new `postgres:16-alpine` (`cf78e76683b9`) with `--tmpfs /var/lib/postgresql/data`, `--internal` network, zero published host ports, random synthetic GUID passwords, destroyed immediately in `finally` block (`EPHEM_CLEANUP_DONE=true`).
- **Host Cargo:** Unavailable on Windows PATH — not a blocker because the documented Dockerized runner succeeded completely offline.

---

## 5. Exact Commands & Full Results by Crate

### A. `packages/crypto-core` (`byos-crypto-core`) — `RUST-CRYPTO-PKG-01`
- Commands:
  - `cargo check --locked --offline --all-targets --manifest-path packages/crypto-core/Cargo.toml`
  - `cargo test --locked --offline --manifest-path packages/crypto-core/Cargo.toml`
- Raw summary:
```text
CHECK_PKG_CRYPTO_CORE_EXIT=0
     Running unittests src/lib.rs 
running 51 tests
test result: ok. 51 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 52.75s
     Running unittests src/bin/crypto-client.rs 
running 0 tests
test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
     Running unittests src/bin/crypto-worker.rs 
running 2 tests
test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.03s
     Running unittests src/bin/native-crypto-worker.rs 
running 2 tests
test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.01s
     Running unittests src/bin/native-crypto-worker.rs 
running 2 tests
test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.01s
     Running unittests src/bin/seed_test_mailboxes.rs 
running 1 test
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 4.08s
     Running tests/ed25519_signing.rs 
running 9 tests
test result: ok. 9 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.13s
     Running tests/seed_tool_roundtrip.rs 
running 1 test
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 23.08s
     Running tests/signing_seed.rs 
running 8 tests
test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.03s
     Running tests/worker_dispatch.rs 
running 4 tests
test result: ok. 4 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.04s
     Running tests/xwing_envelope.rs 
running 20 tests
test result: ok. 20 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 1.62s
     Running tests/xwing_seed.rs 
running 8 tests
test result: ok. 8 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.01s
     Running tests/xwing_storage.rs 
running 2 tests
test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.22s
   Doc-tests byos_crypto_core
running 0 tests
test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
TEST_PKG_CRYPTO_CORE_EXIT=0
```
- Total: **`110` passed (`108` unique; duplicate aliased `native-crypto-worker` bin target), `0` failed, `0` ignored, `0` skipped.**

### B. `crypto-core` (root workspace member) — `RUST-CRYPTO-ROOT-01`
- Commands:
  - `cargo check --locked --offline --all-targets --manifest-path crypto-core/Cargo.toml`
  - `cargo test --locked --offline --manifest-path crypto-core/Cargo.toml`
- Raw summary:
```text
CHECK_ROOT_CRYPTO_CORE_EXIT=0
     Running unittests src/lib.rs (/target/debug/build/crypto-core/e33ec87952935115/out/crypto_core-e33ec87952935115)
running 6 tests
test result: ok. 6 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
     Running tests/cross_language.rs 
running 1 test
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 3.34s
     Running tests/envelope_parity.rs 
running 5 tests
test result: ok. 5 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
     Running tests/rfc9180_a11.rs (/target/debug/build/crypto-core/2a73a19bbe03e4da/out/rfc9180_a11-2a73a19bbe03e4da)
running 2 tests
test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
     Running tests/wasm_smoke.rs (/target/debug/build/crypto-core/db949b820527cd88/out/wasm_smoke-db949b820527cd88)
running 1 test
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
     Running tests/xwing_draft10.rs 
running 1 test
test result: ok. 1 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.11s
   Doc-tests crypto_core
running 0 tests
test result: ok. 0 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 0.00s
TEST_ROOT_CRYPTO_CORE_EXIT=0
```
- Total: **`16` passed, `0` failed, `0` ignored, `0` skipped.**

### C. `services/outbound-worker` (`byos-outbound-worker`) — `RUST-OUTBOUND-UNIT-01` & `RUST-OUTBOUND-PG-01`
- Commands:
  - `cargo check --locked --offline --all-targets --manifest-path services/outbound-worker/Cargo.toml`
  - `cargo test --locked --offline --manifest-path services/outbound-worker/Cargo.toml -- --skip pg_tests::`
  - `cargo test --locked --offline --manifest-path services/outbound-worker/Cargo.toml -- pg_tests:: --test-threads=1` *(ephemeral `postgres:16-alpine` `byos_test_isolation`)*
- Raw summary:
```text
CHECK_OW_EXIT=0
     Running unittests src/main.rs 
running 60 tests
test result: ok. 60 passed; 0 failed; 0 ignored; 0 measured; 38 filtered out; finished in 16.36s
TEST_OW_UNIT_EXIT=0
```
```text
EPHEM_PG_READY=true
MIGRATIONS_OK_COUNT=76
OW_PG_DOCKER_EXIT=0
     Running unittests src/main.rs 
running 38 tests
test result: ok. 38 passed; 0 failed; 0 ignored; 0 measured; 60 filtered out; finished in 92.44s
TEST_OW_PG_EXIT=0
EPHEM_CLEANUP_DONE=true
```
- Total: **`98` passed (`60` unit + `38` ephemeral PG16 integration), `0` failed, `0` ignored, `0` skipped.**

### Grand Total Across All 3 Crates
- **224 passed** (**222 unique** executions counting aliased `native-crypto-worker` bin once), **0 failed**, **0 ignored**, **0 skipped**.

---

## 6. Skipped, Ignored, & Environment-Gated Tests

- **`#[ignore]` tests:** **0** across all 3 crates.
- **Environment-gated unit helper:** `tests::sigterm_child_harness` returns early when `BYOS_RUN_SIGTERM_HARNESS != "1"`, and is genuinely invoked with `BYOS_RUN_SIGTERM_HARNESS=1` + real `kill -TERM` inside `tests::test_c69710_i_unix_sigterm_subprocess_graceful_exit` (which passed).
- **Database-gated integration tests:** All **38** `pg_tests::` in `services/outbound-worker` were **executed and passed** against a brand-new disposable ephemeral `postgres:16-alpine` container.
- **Formatting check (`cargo fmt --check`):** Not executed — `rustfmt` is not installed in cached `rustlang/rust:nightly-slim` (reported separately from test execution).

---

## 7. Discovered Issues & Historical Discrepancies (No Production Code Edited)

1. **Historical report discrepancy (`docs/missing_test_tooling_installation_report.md`, `2026-10-31`):** Listed 64 `packages/crypto-core/src/lib.rs` tests, including 35 test names (`test_aes_gcm_empty_plaintext`, `test_envelope_canonical_wire_format`, etc.) that **never existed** in `packages/crypto-core/src/lib.rs` in Git history (only introduced inside the report markdown in commit `d8fe61b`).
2. **Duplicate binary target in `packages/crypto-core/Cargo.toml`:** Both `byos-native-crypto-worker` and `native-crypto-worker` point at `src/bin/native-crypto-worker.rs`, running the same 2 tests twice.
3. **Blank-DB migration hygiene (`infra/postgres/migrations/049_masked_domain_dkim.sql`):** Fails on a completely blank database because org `00000000-0000-0000-0000-000000000aaa` does not exist yet (and `organizations.org_recovery_pk` is still `NOT NULL` before migration `058`). Worked around strictly inside the ephemeral tmpfs init script (`scratch/init_ephem_pg.sh`); migration file untouched.
4. **Zero-test CLI binary:** `packages/crypto-core/src/bin/crypto-client.rs` (`240` LOC) has `0` unit tests (non-blocking).
5. **Pre-existing compiler warnings:** `byos-crypto-core` (1 manifest warning), `crypto-core` (2 manifest warnings), `byos-outbound-worker` (3 bin / 4 test warnings).
6. **Note on `byos-cargo-cache` mount path:** `byos-cargo-cache` holds the full `CARGO_HOME` (`/usr/local/cargo`), whereas `byos_cargo_cache` only holds `/usr/local/cargo/registry` and lacks `aes-0.9.2` / `wasm-bindgen-test-0.3.77`.
7. **Does NOT prove production readiness or `F-001` resolution:** Passing Rust tests verify crate-level behavior and cross-language vectors; they do **not** resolve the cross-service `F-001` mismatch (`mail-router` X-Wing wrapper vs Webmail X25519 opener) or verify persistent BYOS DB state.

---

## 8. Final Classifications & Explorer Updates

- **`rust-tests`:** `implementationStatus`: **`IMPLEMENTED`**, `verificationStatus`: **`CURRENTLY_VERIFIED`** *(satisfies Section 8's current-source verification threshold across all 3 crates @ `HEAD` `863b246f`)*.
- **Project Map files updated (unrelated classifications preserved unchanged):**
  - `docs/project-map/explorer/data/components.json` (`rust-tests` updated; run IDs attached to `crypto-core`, `crypto-worker`, `outbound-worker` without altering their statuses).
  - `docs/project-map/verification/data/verification-results.json` (added `RUST-CRYPTO-ROOT-01`, `RUST-CRYPTO-PKG-01`, `RUST-OUTBOUND-UNIT-01`, `RUST-OUTBOUND-PG-01`; total **11** non-overlapping runs, **992** passed, **103** subtests, **1** skipped, **0** failed).
  - `docs/project-map/diagrams/07-status-map.mmd` (updated live summary counts).
  - `docs/project-map/verification/CLASSIFICATION_ADJUDICATION_AND_RECONCILIATION.md` (Section 8 addendum).
  - `docs/project-map/FINAL_PROJECT_BASELINE.md` (regenerated from JSON).

---

## 9. Remaining Non-Blocking Items & Git Preservation

- **Non-blocking follow-ups:** Install/run `rustfmt` (`cargo fmt --check`), consider unit tests for `crypto-client.rs`, consider removing duplicate `native-crypto-worker` alias in `Cargo.toml`, review `049_masked_domain_dkim.sql` blank-DB seed dependency.
- **Docker cleanup:** `byos_rust_test_tmp`, `byos_ow_test_tmp`, `byos_rust_ephem_pg_20261228`, and `byos_rust_ephem_net_20261228` all removed (`EPHEM_CLEANUP_DONE=true`, zero leftover ephemeral resources).
- **Git preservation:** `HEAD=863b246f7d343a6afcfded39295d48759884491d`, zero staged files, zero Rust/Go/infra/migration/Compose edits.

---

**Final Outcome:** `RUST_TEST_SUITE_COMPLETE`
