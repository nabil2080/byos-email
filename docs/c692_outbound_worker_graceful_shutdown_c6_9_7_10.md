# C6.9.7.10 Outbound Worker Graceful Shutdown Hardening Report

## What was built

`services/outbound-worker/src/main.rs` was hardened to handle `SIGTERM`/`SIGINT` cleanly without waiting for idle polling timers or exceeding the Docker container stop grace period, while preserving PostgreSQL lease, queue, and reservation invariants without activating real email processing:

1. **Root-cause confirmation of prior `ExitCode=137`:** Inspected the existing `byos-outbound-worker` container and `byos-email-outbound-worker:latest` image (`sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075`), which was built on `2026-10-18T14:21:09.741306744Z` before the current source's `wait_for_shutdown()` handler existed. `services/outbound-worker/Dockerfile.rust` already uses exec form (`CMD ["./byos-outbound-worker"]`), delivering `SIGTERM` directly to PID 1.
2. **Idempotent `ShutdownController`, signal listener, and shared main loop (`lines 712-940`):** Added `ShutdownController` (`for_process`, `new_isolated`, `global_view`, `trigger`, `is_requested`, `trigger_count`, `deadline`, `remaining_budget`, `wait`), `spawn_shutdown_signal_listener` (registers Unix `SIGTERM`/`SIGINT` listeners synchronously before returning and forwards repeated signals idempotently without extending the original shutdown deadline), and `run_outbound_worker_loop_with_cycle` shared by `main()` and automated tests. The background 300s rate-limit refresh task in `main()` also selects on `rate_shutdown.wait()`.
3. **Pre-claim & scheduled transaction shutdown checks (`poll_scheduled_with_shutdown_and_hook`, `poll_once_with_shutdown`, `reconcile_delivered_scheduled_with_shutdown`):**
   - `poll_scheduled_with_shutdown_and_hook` (`lines 1235-1425`) checks `shutdown.is_requested()` before scanning, inside the row promotion loop, and right before `tx.commit()` — explicitly executing `tx.rollback()` on shutdown so partial scheduled promotions never commit.
   - `poll_once_with_shutdown` (`lines 4468-4539`) checks `shutdown.is_requested()` before `reap_stale_and_expired`, before `claim_outbound_batch`, immediately after `claim_outbound_batch`, and before every item in the batch loop, safely releasing unstarted remaining items back to `pending`.
   - `reconcile_delivered_scheduled_with_shutdown` (`lines 4697-4745`) checks `shutdown.is_requested()` before querying and before each scheduled completion notification.
4. **Lease-fenced pre-SMTP & pre-terminator release helpers (`lines 2877-2986`):**
   - `release_unstarted_claim_leased`: resets unstarted `'claimed'` rows back to `status = 'pending', lease_token = NULL, lease_owner = NULL, claimed_at = NULL, lease_expires_at = NULL, smtp_phase = NULL` without touching `attempts`, fenced on `id = $1 AND lease_token = $2 AND status = 'processing' AND COALESCE(smtp_phase, 'claimed') = 'claimed'`.
   - `release_pre_terminator_on_shutdown_leased`: releases interrupted pre-terminator SMTP rows (`claimed`, `pre_data`, `data_streaming`) back to `pending` with short backoff (`next_attempt_at = now() + interval '5 seconds'`, `last_error = 'worker_shutdown_before_terminator'`) and refuses to touch `terminator_in_flight` or `accepted_by_mta`.
5. **Phase-aware attachment & SMTP shutdown fencing (`process_claimed_outbound_item_with_shutdown`, `lines 3410-4278`):**
   - Attachment retrieval `tokio::select!` breaks on `shutdown.wait()`, dropping the HTTP fetch and releasing the row cleanly via `release_unstarted_claim_leased` before opening SMTP.
   - Before opening SMTP, and inside `on_before_mail` / `on_before_terminator` callbacks prior to sending `MAIL FROM` or `.\r\n`, shutdown aborts cleanly before wire commitment and releases the row to `pending`.
   - During active SMTP delivery, `deadline_sleep` enforces `shutdown.remaining_budget()` (`LeaseConfig::shutdown_timeout`, default 25s < Docker `stop_grace_period: 30s`). If deadline expires before `terminator_in_flight`, the TCP stream is dropped cleanly without `\r\n.\r\n` and `release_pre_terminator_on_shutdown_leased` returns the row to `pending`. Once `terminator_in_flight` begins, timely `250 OK` responses persist `delivered`, temporary/permanent rejections preserve retry/bounce semantics, and post-terminator deadline expiration records `outcome_unknown` via `record_outcome_unknown_leased` without automatic resend.
   - All newly added shutdown log lines omit recipient email addresses, SMTP credentials, private keys, lease tokens, and database URLs.

## Files edited

| File | Reason |
|------|--------|
| `services/outbound-worker/src/main.rs` | Implemented `ShutdownController`, signal-safe polling loop, scheduled tx rollback on shutdown, lease-fenced unstarted/pre-terminator release helpers, bounded in-flight SMTP/attachment shutdown handling, and Tests A–I (`10` unit/Unix-`SIGTERM`/isolated-PG tests). |
| `docs/c692_outbound_worker_graceful_shutdown_c6_9_7_10.md` | Recorded implementation details, raw test/containment evidence, untested container runtime items, and approval boundary for C6.9.7.10. |

*Note: Existing uncommitted modifications in `infra/docker-compose.yml` and `start_dev.ps1` belong to prior completed milestone C6.9.7.9L and were not modified during C6.9.7.10. Isolated disposable test database `byos_test_isolation` (and role `role_api_runtime` + password on disposable `byos_relb_pg` container at `172.17.0.3:5432`) were initialized purely inside `byos_relb_pg` using read-only schema dump from `byos-postgres` without altering active `byos` data.*

## Raw evidence

### 1. Stale container provenance and preserved mail-stack containment state

```text
docker inspect byos-api --format "{{range .Config.Env}}{{println .}}{{end}}" | Select-String "JANITOR|STORAGE_HEALTH"; docker inspect byos-outbound-worker --format "Container={{.Name}} State={{.State.Status}} ExitCode={{.State.ExitCode}} Image={{.Image}}"; docker image inspect byos-email-outbound-worker:latest --format "ImageId={{.Id}} Created={{.Created}}"; docker exec byos_relb_pg psql -U byos -d byos_test_isolation -c "SELECT count(*) AS reservations_remaining FROM outbound_reservations;" -c "SELECT count(*) AS logs_remaining FROM delivery_log;"

JANITOR_INTERVAL=0
STORAGE_HEALTH_INTERVAL=0
Container=/byos-outbound-worker State=exited ExitCode=137 Image=sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075
ImageId=sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075 Created=2026-10-18T14:21:09.741306744Z
 reservations_remaining 
------------------------
                      0
(1 row)

 logs_remaining 
----------------
              0
(1 row)
```

```text
docker ps -a --filter "name=byos" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"; docker exec byos_relb_pg psql -U byos -d byos_test_isolation -c "SELECT count(*) AS test_rows_remaining FROM outbound_queue;"; netstat -an -p TCP | Select-String ":(25|1025|2525|8025|8085)\s"

NAMES                  STATUS                           PORTS
byos-mail-router       Up About an hour (healthy)       8081-8082/tcp
byos-api               Up About an hour                 127.0.0.1:18080->8080/tcp
byos-crypto-worker     Up About an hour (healthy)       8084/tcp
byos-storage-worker    Up About an hour (healthy)       8083/tcp
byos-admin-api         Up About an hour                 127.0.0.1:8087->8087/tcp
byos-webmail           Up About an hour                 127.0.0.1:3001->3001/tcp
byos-outbound-worker   Exited (137) About an hour ago   
byos-postgres          Up About an hour (healthy)       127.0.0.1:5432->5432/tcp
byos-support-crm       Exited (143) 10 days ago         
byos-migrate           Exited (0) About an hour ago     
byos-postfix           Exited (143) About an hour ago   
byos_relb_redis        Up About an hour                 127.0.0.1:56379->6379/tcp
byos_relb_pg           Up About an hour                 127.0.0.1:55432->5432/tcp
byos-control-plane     Up About an hour                 127.0.0.1:3000->3000/tcp
byos-public-site       Exited (1) About an hour ago     
byos-inbound-bridge    Exited (0) About an hour ago     
byos-redis             Up About an hour (healthy)       127.0.0.1:6379->6379/tcp
byos-minio-init        Exited (0) About an hour ago     
byos-mailpit           Exited (0) About an hour ago     
byos-rspamd            Exited (0) About an hour ago     
byos-minio             Up About an hour (healthy)       127.0.0.1:9000-9001->9000-9001/tcp
 test_rows_remaining 
---------------------
                   0
(1 row)
```

### 2. Diff scope & binary compilation check

```text
git diff --stat services/outbound-worker/src/main.rs
 services/outbound-worker/src/main.rs | 1918 ++++++++++++++++++++++++++++++++--
 1 file changed, 1841 insertions(+), 77 deletions(-)
```

```text
docker run --rm -v f:/Codex/byos-email:/app:ro -v byos_cargo_cache:/usr/local/cargo/registry -v relb_rust_target:/target -e CARGO_TARGET_DIR=/target -w /app rustlang/rust:nightly-slim cargo check --locked --manifest-path services/outbound-worker/Cargo.toml

    Checking byos-outbound-worker v0.1.0 (/app/services/outbound-worker)
warning: use of deprecated method `redis::Client::get_async_connection`: aio::Connection is deprecated. Use client::get_multiplexed_async_connection instead.
   --> src/main.rs:131:29
...
warning: use of deprecated method `redis::Client::get_async_connection`: aio::Connection is deprecated. Use client::get_multiplexed_async_connection instead.
   --> src/main.rs:959:21
...
warning: function `fetch_and_decrypt_attachments` is never used
   --> src/attachments.rs:272:14
...
warning: `byos-outbound-worker` (bin "byos-outbound-worker") generated 3 warnings
    Finished `dev` profile [unoptimized + debuginfo] target(s) in 5.19s
```

### 3. New test symbols (`services/outbound-worker/src/main.rs`)

```text
LineNumber Line
---------- ----
      7580     async fn test_c69710_a_idle_shutdown_interrupts_5s_sleep_immediately() {
      7618     async fn test_c69710_g_duplicate_shutdown_signals_are_idempotent() {
      7658     async fn sigterm_child_harness() {
      7688     fn test_c69710_i_unix_sigterm_subprocess_graceful_exit() {
     10917     async fn test_pg_c69710_b_shutdown_before_claim_leaves_rows_untouched() {
     10977     async fn test_pg_c69710_c_batch_shutdown_releases_unstarted_claims_idempotently_and_resumes() {
     11137     async fn test_pg_c69710_d1_d2_pre_terminator_smtp_hang_aborts_cleanly_within_deadline() {
     11245     async fn test_pg_c69710_d3_d4_d5_in_flight_terminator_and_rejection_outcomes() {
     11421     async fn test_pg_c69710_e_attachment_fetch_shutdown_aborts_before_smtp() {
     11480     async fn test_pg_c69710_f_poll_scheduled_tx_rolls_back_atomically_on_shutdown() {
     11537     async fn test_pg_c69710_h_large_batch_no_pii_or_reservation_drift() {
```

## Manual browser verification

Not applicable (no frontend, UI, or webmail source files were modified in C6.9.7.10). Production container rebuild and runtime `docker stop byos-outbound-worker` smoke verification are **UNTESTED** in this milestone by design, as mail-processing container builds/starts/deployments are prohibited under C6.9.7.10 operational boundaries.

## What did not work or is untested

1. **`cargo fmt --check`** could not execute inside `rustlang/rust:nightly-slim` because the cached image does not include `rustfmt` (`error: 'cargo-fmt' is not installed for the toolchain 'nightly-2026-10-31-x86_64-unknown-linux-gnu'`). **UNTESTED** — operator can run `rustup component add rustfmt && cargo fmt --check --manifest-path services/outbound-worker/Cargo.toml` on a full Rust toolchain if desired.
2. **Deployed `byos-outbound-worker` container rebuild and runtime `docker stop` verification (`ExitCode=0`):** Intentionally **UNTESTED** under C6.9.7.10. Live container `byos-outbound-worker` remains stopped with stale image `sha256:74d5aa07a62f...` (`2026-10-18`). Manual steps when separately approved: rebuild `byos-outbound-worker` image cleanly without activating real external mail, start isolated test instance, run `docker stop -t 60 byos-outbound-worker`, inspect `docker inspect byos-outbound-worker --format "{{.State.ExitCode}}"` == `0`, and verify logs show clean exit without SIGKILL.

## Test suite output

### Targeted Graceful Shutdown Tests A–I (`10 passed; 0 failed`)

```text
docker run --rm -v f:/Codex/byos-email:/app:ro -v byos_cargo_cache:/usr/local/cargo/registry -v relb_rust_target:/target -e CARGO_TARGET_DIR=/target -e OUTBOUND_TEST_ADMIN_PG_URL="postgres://byos:byos_dev_password@172.17.0.3:5432/byos_test_isolation" -e OUTBOUND_TEST_PG_URL="postgres://byos:byos_dev_password@172.17.0.3:5432/byos_test_isolation" -w /app rustlang/rust:nightly-slim timeout 60s cargo test --locked --manifest-path services/outbound-worker/Cargo.toml c69710 -- --nocapture

running 10 tests
test tests::test_c69710_a_idle_shutdown_interrupts_5s_sleep_immediately ... ok
test tests::test_c69710_i_unix_sigterm_subprocess_graceful_exit ... ok
test tests::test_c69710_g_duplicate_shutdown_signals_are_idempotent ... ok
test pg_tests::test_pg_c69710_b_shutdown_before_claim_leaves_rows_untouched ... ok
test pg_tests::test_pg_c69710_c_batch_shutdown_releases_unstarted_claims_idempotently_and_resumes ... ok
test pg_tests::test_pg_c69710_d1_d2_pre_terminator_smtp_hang_aborts_cleanly_within_deadline ... ok
test pg_tests::test_pg_c69710_d3_d4_d5_in_flight_terminator_and_rejection_outcomes ... ok
test pg_tests::test_pg_c69710_e_attachment_fetch_shutdown_aborts_before_smtp ... ok
test pg_tests::test_pg_c69710_f_poll_scheduled_tx_rolls_back_atomically_on_shutdown ... ok
test pg_tests::test_pg_c69710_h_large_batch_no_pii_or_reservation_drift ... ok

test result: ok. 10 passed; 0 failed; 0 ignored; 0 measured; 88 filtered out; finished in 14.51s
```

### Full Regression Suite (`98 passed; 0 failed`, least-privilege `outbound_worker_login` role against `byos_test_isolation`)

```text
docker run --rm -v f:/Codex/byos-email:/app:ro -v byos_cargo_cache:/usr/local/cargo/registry -v relb_rust_target:/target -e CARGO_TARGET_DIR=/target -e OUTBOUND_TEST_ADMIN_PG_URL="postgres://byos:byos_dev_password@172.17.0.3:5432/byos_test_isolation" -e OUTBOUND_TEST_PG_URL="postgres://outbound_worker_login:byos_test_worker_pw@172.17.0.3:5432/byos_test_isolation" -w /app rustlang/rust:nightly-slim timeout 300s cargo test --locked --manifest-path services/outbound-worker/Cargo.toml -- -q

    Finished `test` profile [unoptimized + debuginfo] target(s) in 0.50s
warning: the following packages contain code that will be rejected by a future version of Rust: rand_core v0.4.2
note: to see what the problems were, use the option `--future-incompat-report`, or run `cargo report future-incompatibilities --id 2`
     Running unittests src/main.rs (/target/debug/build/byos-outbound-worker/4447ec4a37598133/out/byos_outbound_worker-4447ec4a37598133)

running 98 tests
....................................................................................... 87/98
..test pg_tests::test_pg_release_b_least_privilege_rbac_and_e2e_attachments_25mib_and_failures has been running for over 60 seconds
test pg_tests::test_pg_scenario_a_checkpoint_fails_recovers_as_outcome_unknown_never_resent has been running for over 60 seconds
test pg_tests::test_pg_scenario_b_ambiguous_checkpoint_commit_rechecked_on_fresh_connection has been running for over 60 seconds
test pg_tests::test_pg_scenario_c_checkpoint_committed_crash_recovers_as_delivered has been running for over 60 seconds
test pg_tests::test_pg_scenario_d_stale_lease_cannot_overwrite_newer_worker has been running for over 60 seconds
test pg_tests::test_pg_scheduled_promotion_concurrency_is_idempotent has been running for over 60 seconds
test pg_tests::test_pg_stale_lease_token_rejected_across_all_fenced_mutations_and_idempotent_completion has been running for over 60 seconds
test pg_tests::test_pg_temp_450_perm_550_max_attempts_and_decrypt_retry_log_accuracy has been running for over 60 seconds
..test pg_tests::test_pg_worker_crash_after_250_ok_recovers_as_delivered_never_outcome_unknown has been running for over 60 seconds
.......
test result: ok. 98 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 93.01s
```

## Ready for operator review

Source implementation and automated tests (A–I + full regression J) completed under `byos_test_isolation`. Rebuilding the `byos-outbound-worker` container image and performing a live `docker stop` shutdown drill were NOT performed and require explicit separate operator approval.
