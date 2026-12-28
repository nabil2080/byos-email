# C6.9.7.11 Outbound Worker Container Rebuild and Graceful Shutdown Runtime Verification — Phase A Preflight & Plan

> **Phase:** Phase A ONLY (Read-Only Preflight and Approval Request). No containers were built, started, stopped, restarted, or removed; no databases, schemas, roles, or source files were modified.

---

## 1. Baseline Environment Snapshot (Observed)

### 1.1 Git branch, modified files, and untracked files

```text
git branch --show-current; git status --short; git diff --stat
main
 M infra/docker-compose.yml
 M services/outbound-worker/src/main.rs
 M start_dev.ps1
?? docs/c692_capability_key_provisioning_c6_9_7_6.md
?? docs/c692_capability_loader_verification_c6_9_7_7.md
?? docs/c692_compose_capability_enforcement_c6_9_7_5.md
?? docs/c692_compose_capability_enforcement_c6_9_7_9_verification.md
?? docs/c692_existing_secret_acl_hardening_c6_9_7_8_report.md
?? docs/c692_existing_secret_acl_preflight_c6_9_7_8a.md
?? docs/c692_existing_secret_acl_verification_c6_9_7_8b.md
?? docs/c692_gate_b_api_background_worker_safety_c6_9_7_9d.md
?? docs/c692_gate_b_api_stage_c_runtime_verification_c6_9_7_9g.md
?? docs/c692_gate_b_dependency_startup_safety_c6_9_7_9c.md
?? docs/c692_gate_b_deployment_runtime_verification_c6_9_7_9.md
?? docs/c692_gate_b_infrastructure_startup_preflight_c6_9_7_9e.md
?? docs/c692_gate_b_readiness_c6_9_7_9b.md
?? docs/c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md
?? docs/c692_gate_b_stage_d_final_safety_check_c6_9_7_9h1.md
?? docs/c692_gate_b_stage_d_runtime_verification_c6_9_7_9h.md
?? docs/c692_gate_b_stage_d_safety_preflight_c6_9_7_9h.md
?? docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md
?? docs/c692_mail_stack_recontainment_and_restart_policy_audit_c6_9_7_9j.md
?? docs/c692_outbound_worker_graceful_shutdown_c6_9_7_10.md
?? docs/c692_persistent_mail_containment_architecture_c6_9_7_9k.md
?? docs/c692_persistent_mail_containment_implementation_c6_9_7_9l.md
 infra/docker-compose.yml             |   20 +
 services/outbound-worker/src/main.rs | 1918 ++++++++++++++++++++++++++++++++--
 start_dev.ps1                        |  131 ++-
 3 files changed, 1965 insertions(+), 104 deletions(-)
```

### 1.2 Current container states, networks, API runtime flags, and SMTP port status

```text
docker ps -a --format "table {{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}"; netstat -an -p TCP | Select-String ":(25|1025|2525|8025|8085)\s"

CONTAINER ID   NAMES                  IMAGE                                     STATUS                     PORTS
39c4a5e8be16   fervent_wu             ghcr.io/github/github-mcp-server:latest   Up 2 hours                 8082/tcp
5885b1201a0e   byos-mail-router       byos-email-mail-router                    Up 2 hours (healthy)       8081-8082/tcp
394ecb348219   byos-api               byos-email-api                            Up 2 hours                 127.0.0.1:18080->8080/tcp
d2a8466d6ddd   byos-crypto-worker     byos-email-crypto-worker                  Up 2 hours (healthy)       8084/tcp
711f14e1f301   byos-storage-worker    byos-email-storage-worker                 Up 2 hours (healthy)       8083/tcp
ad7670ac3e97   byos-admin-api         bb388a514fcb                              Up 2 hours                 127.0.0.1:8087->8087/tcp
d55706a2d60c   byos-webmail           byos-email-webmail                        Up 2 hours                 127.0.0.1:3001->3001/tcp
1702eb9f77e0   byos-outbound-worker   byos-email-outbound-worker                Exited (137) 2 hours ago   
72e2b4cee994   byos-postgres          postgres:16-alpine                        Up 2 hours (healthy)       127.0.0.1:5432->5432/tcp
da70e9e2b0f4   byos-support-crm       byos-email-support-crm:latest             Exited (143) 11 days ago   
41e62c251776   byos-migrate           byos-email-migrate                        Exited (0) 2 hours ago     
aeb62c251776   byos-postfix           boky/postfix:latest                       Exited (143) 2 hours ago   
07f89a01d218   byos_relb_redis        redis:7-alpine                            Up 2 hours                 127.0.0.1:56379->6379/tcp
2f8732ec21f3   byos_relb_pg           postgres:16-alpine                        Up 2 hours                 127.0.0.1:55432->5432/tcp
6ad4ea19667f   byos-control-plane     byos-email-control-plane                  Up 2 hours                 127.0.0.1:3000->3000/tcp
93ee134bcf9f   byos-public-site       byos-email-public-site                    Exited (1) 2 hours ago     
f399ff5592be   byos-inbound-bridge    byos-email-inbound-bridge                 Exited (0) 2 hours ago     
7199c4dceb5f   byos-redis             redis:7-alpine                            Up 2 hours (healthy)       127.0.0.1:6379->6379/tcp
4b0a180f2dc6   byos-minio-init        quay.io/minio/mc:latest                   Exited (0) 2 hours ago     
1e033ca556e8   byos-mailpit           axllent/mailpit:latest                    Exited (0) 2 hours ago     
2db15b1d6278   byos-rspamd            rspamd/rspamd:latest                      Exited (0) 2 hours ago     
227c39d14808   byos-minio             minio/minio:latest                        Up 2 hours (healthy)       127.0.0.1:9000-9001->9000-9001/tcp
f833023698ad   sweet_napier           6a6c9656a7a5                              Exited (2) 11 days ago     
```

```text
docker inspect byos-api --format "{{range .Config.Env}}{{println .}}{{end}}" | Select-String "JANITOR|STORAGE_HEALTH"; docker network ls --filter "name=byos" --format "{{.ID}} {{.Name}} {{.Driver}}"
JANITOR_INTERVAL=0
STORAGE_HEALTH_INTERVAL=0
d123ecf1ec81 byos-email_byos-net bridge
3cd72472d8a5 byos-email_default bridge
```

- Postgres (`byos-postgres`), Redis (`byos-redis`), and MinIO (`byos-minio`) are running and healthy; `byos-api` is running with `JANITOR_INTERVAL=0` and `STORAGE_HEALTH_INTERVAL=0`.
- All five mail-processing containers (`byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`) remain exited.
- Zero SMTP ports (`25`, `1025`, `2525`, `8025`, `8085`) are listening on host interfaces.

### 1.3 Existing `byos-outbound-worker` container, image, and Compose configuration

```text
docker inspect byos-outbound-worker --format "{{json .Id}} State={{.State.Status}} ExitCode={{.State.ExitCode}} Image={{.Image}} Restart={{.HostConfig.RestartPolicy.Name}} StopSignal={{.Config.StopSignal}} StopTimeout={{.Config.StopTimeout}} Entrypoint={{json .Config.Entrypoint}} Cmd={{json .Config.Cmd}}"
"1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a" State=exited ExitCode=137 Image=sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075 Restart=no StopSignal=SIGTERM StopTimeout=30 Entrypoint=null Cmd=["./byos-outbound-worker"]

docker inspect byos-outbound-worker --format "Networks={{json .NetworkSettings.Networks}} Mounts={{json .Mounts}}"
Networks={"byos-email_default":{"IPAMConfig":null,"Links":null,"Aliases":["byos-outbound-worker","outbound-worker"],"DriverOpts":null,"GwPriority":0,"NetworkID":"3cd72472d8a5c6abd3e5f239b57c3ba5cff4e8f256409cc75b181dd6c96e6f4b","EndpointID":"","Gateway":"","IPAddress":"","MacAddress":"","IPPrefixLen":0,"IPv6Gateway":"","GlobalIPv6Address":"","GlobalIPv6PrefixLen":0,"DNSNames":["byos-outbound-worker","outbound-worker","1702eb9f77e0"]}} Mounts=[{"Type":"bind","Source":"F:\\Codex\\byos-email\\infra\\secrets\\byos_dkim_dek.b64","Destination":"/run/secrets/byos_dkim_dek","Mode":"","RW":false,"Propagation":"rprivate"},{"Type":"bind","Source":"F:\\Codex\\byos-email\\infra\\secrets\\crypto_worker_internal_key.txt","Destination":"/run/secrets/crypto_worker_internal_key","Mode":"","RW":false,"Propagation":"rprivate"},{"Type":"bind","Source":"F:\\Codex\\byos-email\\infra\\secrets\\internal_api_key.txt","Destination":"/run/secrets/internal_api_key","Mode":"","RW":false,"Propagation":"rprivate"},{"Type":"bind","Source":"F:\\Codex\\byos-email\\infra\\secrets\\outbound_delivery_sk.b64","Destination":"/run/secrets/outbound_delivery_sk","Mode":"","RW":false,"Propagation":"rprivate"},{"Type":"bind","Source":"F:\\Codex\\byos-email\\infra\\secrets\\outbound_worker_db_password.txt","Destination":"/run/secrets/outbound_worker_db_password","Mode":"","RW":false,"Propagation":"rprivate"}]

docker inspect byos-outbound-worker --format "{{range .Config.Env}}{{println .}}{{end}}" | ForEach-Object { ($_ -split '=', 2)[0] }
DATABASE_URL
BYOS_API_ADDR
POLL_INTERVAL_MS
INTERNAL_API_KEY_FILE
SHUTDOWN_TIMEOUT_SECS
POSTFIX_ADDR
OUTBOUND_WORKER_ADDR
RUST_LOG
OUTBOUND_WORKER_DB_PASSWORD_FILE
REDIS_ADDR
BYOS_DKIM_DEK_FILE
OUTBOUND_DELIVERY_SK_FILE
CRYPTO_WORKER_INTERNAL_KEY_FILE
PATH

docker image inspect byos-email-outbound-worker:latest --format "Id={{.Id}} Created={{.Created}} Cmd={{json .Config.Cmd}} WorkingDir={{.Config.WorkingDir}} ExposedPorts={{json .Config.ExposedPorts}}"
Id=sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075 Created=2026-10-18T14:21:09.741306744Z Cmd=["./byos-outbound-worker"] WorkingDir=/app ExposedPorts={"8086/tcp":{}}
```

Resolved Compose definition (`docker compose -f infra/docker-compose.yml --profile mail config` around `outbound-worker`):

```text
  outbound-worker:
      profiles:
        - mail
      container_name: byos-outbound-worker
      cap_drop:
        - ALL
      environment:
        BYOS_API_ADDR: api:8080
        BYOS_DKIM_DEK_FILE: /run/secrets/byos_dkim_dek
        CRYPTO_WORKER_INTERNAL_KEY_FILE: /run/secrets/crypto_worker_internal_key
        DATABASE_URL: postgres://outbound_worker_login:byos_outbound_worker_dev@postgres:5432/byos
        INTERNAL_API_KEY_FILE: /run/secrets/internal_api_key
        OUTBOUND_DELIVERY_SK_FILE: /run/secrets/outbound_delivery_sk
        OUTBOUND_WORKER_ADDR: :8086
        OUTBOUND_WORKER_DB_PASSWORD_FILE: /run/secrets/outbound_worker_db_password
        POLL_INTERVAL_MS: "5000"
        POSTFIX_ADDR: postfix:25
        REDIS_ADDR: redis:6379
        RUST_LOG: info
        SHUTDOWN_TIMEOUT_SECS: "25"
      read_only: true
      stop_grace_period: 30s
      stop_signal: SIGTERM
      tmpfs:
        - /tmp
      user: 65534:65534
      build:
        context: F:\Codex\byos-email
        dockerfile: services/outbound-worker/Dockerfile.rust
      depends_on:
        crypto-worker: ...
        migrate: ...
        postgres: ...
```

---

## 2. Source Review & Comparison Against C6.9.7.10 Report

Inspected directly in `services/outbound-worker/src/main.rs`, `services/outbound-worker/Dockerfile.rust`, and `infra/docker-compose.yml`:

| Component | Exact location | Observed behavior vs. C6.9.7.10 report |
|-----------|---------------|-----------------------------------------|
| `ShutdownController` | `src/main.rs:712-826` | Matches report. `trigger()` sets `AtomicBool` (`SeqCst`), fixes `deadline = Instant::now() + timeout` once, and invokes `notify_waiters()`; `wait()` constructs `notified()` before checking `is_requested()`, preventing lost wakeups. |
| `spawn_shutdown_signal_listener` | `src/main.rs:848-902` | Matches report. Registers `SignalKind::terminate()` (`SIGTERM`) and `SignalKind::interrupt()` (`SIGINT`) synchronously on Unix before spawning the background task; handles repeated signals idempotently without extending `deadline`. |
| `run_outbound_worker_loop_with_cycle` | `src/main.rs:904-939` | Matches report. Used directly by `main()` (`lines 1036-1080`). Checks `shutdown.is_requested()` before/after cycle work and selects between `shutdown.wait()` and `sleep(poll_interval)`. |
| `poll_once_with_shutdown` | `src/main.rs:4468-4544` | Matches report. Checks shutdown before `reap_stale_and_expired`, before `claim_outbound_batch`, immediately after `claim_outbound_batch` (releasing entire batch if signaled during claim), and before each batch item (releasing `&items[idx..]`). |
| `poll_scheduled_with_shutdown_and_hook` | `src/main.rs:1235-1425` | Matches report. Checks shutdown before scanning, inside the promotion loop, and right before `tx.commit()` — explicitly calling `tx.rollback()`. |
| `release_unstarted_claim_leased` & `release_pre_terminator_on_shutdown_leased` | `src/main.rs:2877-2952` | Matches report. Lease-fenced on `id = $1 AND lease_token = $2 AND status = 'processing'` with `smtp_phase` guard (`= 'claimed'` vs `IN ('claimed', 'pre_data', 'data_streaming')`); preserves `attempts` on unstarted releases and refuses to downgrade `terminator_in_flight` or `accepted_by_mta`. |
| `reconcile_delivered_scheduled_with_shutdown` | `src/main.rs:4697-4739` | Matches report. Checks `shutdown.is_requested()` before querying and before each scheduled notification. |
| Attachment fetch cancellation | `src/main.rs:3763-3812` | Matches report. `select!` breaks on `shutdown.wait()`, dropping `fetch_fut` and releasing the row via `release_unstarted_claim_leased` before SMTP opens. |
| SMTP timeout & terminator handling | `src/main.rs:4041-4278` | Matches report. Aborts cleanly in `on_before_mail` / `on_before_terminator` before sending wire `MAIL FROM` or `.\r\n`; enforces `deadline_sleep` from `shutdown.remaining_budget()`; pre-terminator expiration drops socket cleanly and releases to `pending`, while post-terminator expiration marks `outcome_unknown`. |
| Shutdown logging & PII protections | `src/main.rs` | Shutdown-specific log events emit `queue_id`, `delivery_id`, `lease_owner`, `smtp_phase`, counts, `remaining_ms`, and `signal` without logging recipient addresses, keys, credentials, or `lease_token`. (Note: pre-existing non-shutdown log lines in `process_claimed_outbound_item_with_shutdown`, e.g., line 4292 `delivered {} to {}`, are unchanged.) |

**Preflight operational nuances noted for Phase B:**
1. **`build_pg_url()` override (`src/main.rs:1137-1152`):** If `OUTBOUND_WORKER_DB_PASSWORD_FILE` points to a readable file, `build_pg_url()` rewrites `DATABASE_URL` to `postgres://outbound_worker_login:{pw}@postgres:5432/byos`. Therefore, the Phase B isolated container drill MUST NOT set `OUTBOUND_WORKER_DB_PASSWORD_FILE` or mount `infra/secrets/`; it will pass `DATABASE_URL` directly pointing to `byos_test_isolation`.
2. **`Dockerfile.rust` lockfile copy (`Dockerfile.rust:3` vs root `Cargo.lock`):** `Dockerfile.rust` copies root `Cargo.lock` (`47085` bytes, `11/14/2026`), not `services/outbound-worker/Cargo.lock` (`74763` bytes), and runs `cargo build --manifest-path services/outbound-worker/Cargo.toml --release` without `--locked`. No modification to `Dockerfile.rust` is planned in Phase B unless an offline resolution failure occurs, in which case we would stop and ask.

---

## 3. Container Signal Delivery Findings

- **PID 1 & Entrypoint:** `services/outbound-worker/Dockerfile.rust:16` uses exec form `CMD ["./byos-outbound-worker"]` with `Entrypoint: null` (`Entrypoint=null Cmd=["./byos-outbound-worker"]`). There is no intermediate `/bin/sh` wrapper, so Docker delivers stop signals directly to PID 1 (`byos-outbound-worker`).
- **Configured `STOPSIGNAL`:** The stale image `sha256:74d5aa07a62f...` does not set an image-level `STOPSIGNAL` key (`map has no entry for key "StopSignal"`), while Compose explicitly sets `stop_signal: SIGTERM`, resulting in container `StopSignal=SIGTERM`.
- **Timeout Alignment:** Compose sets `stop_grace_period: 30s` (`StopTimeout=30`) and `SHUTDOWN_TIMEOUT_SECS: "25"`, giving a 5-second safety buffer between the worker's internal shutdown deadline (`25s`) and Docker's `SIGKILL` escalation (`30s`). Under idle sleep (`POLL_INTERVAL_MS: "5000"`), `shutdown.wait()` wakes `run_outbound_worker_loop_with_cycle` immediately upon `SIGTERM` without waiting out the 5-second sleep.

---

## 4. Runtime Test Prerequisites & Isolation Strategy

Verified on disposable PG container `byos_relb_pg` (`127.0.0.1:55432` / `bridge` IP `172.17.0.3:5432`) and disposable Redis container `byos_relb_redis` (`bridge` IP `172.17.0.4:6379`):

```text
docker exec byos_relb_pg psql -U byos -d postgres -c "SELECT datname, pg_get_userbyid(datdba) AS owner FROM pg_database WHERE datname IN ('byos_test', 'byos_test_isolation');" -c "SELECT r.rolname, r.rolsuper, r.rolcanlogin FROM pg_roles r WHERE r.rolname IN ('byos', 'outbound_worker', 'outbound_worker_login', 'role_api_runtime', 'role_support_agent') ORDER BY 1;"; docker exec byos_relb_pg psql -U byos -d byos_test_isolation -c "SELECT count(*) AS oq_rows FROM outbound_queue;" -c "SELECT count(*) AS res_rows FROM outbound_reservations;" -c "SELECT count(*) AS log_rows FROM delivery_log;" -c "SELECT count(*) AS sched_rows FROM scheduled_messages;"
       datname       | owner 
---------------------+-------
 byos_test           | byos
 byos_test_isolation | byos
(2 rows)

        rolname        | rolsuper | rolcanlogin 
-----------------------+----------+-------------
 byos                  | t        | t
 outbound_worker       | f        | f
 outbound_worker_login | f        | t
 role_api_runtime      | f        | f
 role_support_agent    | f        | t
(5 rows)

 oq_rows | res_rows | log_rows | sched_rows
---------+----------+----------+-----------
       0 |        0 |        0 |         0
```

**Isolation architecture for Phase B:**
- **Database:** Exclusive use of `byos_test_isolation` in `byos_relb_pg` (`172.17.0.3:5432`) via least-privilege `outbound_worker_login` role (`rolsuper = f`).
- **Network separation:** The drill worker container (`byos-c69711-worker-drill`) and controlled mock SMTP container (`byos-c69711-smtp-mock`) attach **only** to Docker `bridge` (isolated from Compose `byos-email_default` and `byos-email_byos-net`), with zero published host ports (`-p`) on the mock SMTP server and `POSTFIX_ADDR` pointed directly to the mock container IP on `bridge` port `2525`.
- **Secrets & keys:** No production `/run/secrets/*` mounts and no `OUTBOUND_WORKER_DB_PASSWORD_FILE`. Synthetic ephemeral 32-byte test keys (`OUTBOUND_DELIVERY_SK_B64`, `BYOS_DKIM_DEK_B64`) generated solely for the drill and discarded after cleanup.
- **Test messages:** Synthetic RFC 2606 non-routable recipients (`*@drill.example.invalid`) seeded only into `byos_test_isolation`.

---

## 5. Proposed Phase B Runtime Verification Plan

### Target rebuild command
```powershell
docker compose -f infra/docker-compose.yml --profile mail build outbound-worker
```
*(Rebuilds only `byos-email-outbound-worker:latest`; does not start/recreate `byos-outbound-worker` or touch any other service.)*

### Planned isolated runtime tests (using `byos-c69711-worker-drill` from rebuilt `byos-email-outbound-worker:latest`)

1. **Test A — Idle worker shutdown (`POLL_INTERVAL_MS=10000`, `--stop-signal SIGTERM`, `docker stop -t 30`):**
   - Start `byos-c69711-worker-drill` on `bridge` connected to `byos_test_isolation` (`outbound_worker_login`), `byos_relb_redis`, and empty queue.
   - Wait until logs confirm polling loop entered idle sleep (`outbound-worker polling every 10000ms`), then issue `docker stop -t 30 byos-c69711-worker-drill`.
   - **Expected state transition:** PID 1 receives `SIGTERM`, logs clean idle wakeup + `"outbound-worker exited cleanly"`, exits in `< 2s` (interrupting 10s poll sleep well inside 30s stop grace), container `ExitCode = 0`, no `SIGKILL`.
2. **Test B — Shutdown with claimed-but-unstarted batch work (`OUTBOUND_BATCH_SIZE=2`, `SHUTDOWN_TIMEOUT_SECS=5`, `docker stop -t 15`):**
   - Seed 2 synthetic rows (`item-1`, `item-2`) into `byos_test_isolation`. Configure `byos-c69711-smtp-mock` to pause `2s` after receiving `.\r\n` on connection 1 before replying `250 OK`.
   - Wait until `outbound_queue` shows `item-1` in `terminator_in_flight` while `item-2` remains `status = 'processing', smtp_phase = 'claimed'`, then run `docker stop -t 15 byos-c69711-worker-drill`.
   - **Expected state transition:** `item-1` receives `250 OK` (`delivered`, `attempts = 1`, single `delivery_log` `'delivered'`); batch loop detects shutdown before `item-2` and releases `item-2` via `release_unstarted_claim_leased` back to `status = 'pending', attempts = 0, lease_token = NULL, lease_owner = NULL, claimed_at = NULL, lease_expires_at = NULL, smtp_phase = NULL`. Container `ExitCode = 0`.
3. **Test C — Shutdown during pre-terminator SMTP activity (`SHUTDOWN_TIMEOUT_SECS=2`, `docker stop -t 15`):**
   - Seed 1 synthetic row. Configure `byos-c69711-smtp-mock` in `hang-after-354` mode (replies `354` then holds open without receiving `.`).
   - Wait until `outbound_queue.smtp_phase` transitions to `data_streaming` (and mock confirms `354` sent), then run `docker stop -t 15 byos-c69711-worker-drill`.
   - **Expected state transition:** After `SHUTDOWN_TIMEOUT_SECS=2`, worker drops TCP cleanly without sending `\r\n.\r\n` (`mock` confirms `terminator_received = 0`), executes `release_pre_terminator_on_shutdown_leased` (`status = 'pending'`, `lease_token = NULL`, `smtp_phase = NULL`, `attempts = 0`, `last_error = 'worker_shutdown_before_terminator'`), and exits `ExitCode = 0` in `~2-3s` (`<< 15s`).
4. **Test D — Shutdown after terminator becomes in-flight (`SHUTDOWN_TIMEOUT_SECS=2`, `docker stop -t 15`):**
   - Seed 1 synthetic row. Configure `byos-c69711-smtp-mock` to pause `8s` after receiving `\r\n.\r\n`.
   - Wait until `outbound_queue.smtp_phase = 'terminator_in_flight'` and mock confirms `terminator_received = 1`, then run `docker stop -t 15 byos-c69711-worker-drill`.
   - **Expected state transition:** After `SHUTDOWN_TIMEOUT_SECS=2`, worker preserves uncertainty by calling `record_outcome_unknown_leased`: `status = 'outcome_unknown'`, `lease_token = NULL`, `outbound_reservations.status = 'consumed'`, single `'outcome_unknown'` row in `delivery_log`, container `ExitCode = 0`. Restarting a brief fresh drill pass verifies the `outcome_unknown` row is NOT automatically retried.
5. **Test E — Container exit, PID 1 signal delivery, and log hygiene:**
   - Verified across Tests A–D via `docker inspect` (`ExitCode = 0`, `OOMKilled = false`), wall-clock timing (`< stop_timeout`), and `docker logs` showing clean exit with no Rust panic or recipient PII in shutdown lines.
6. **Test F — Post-drill isolation & clean-up verification:**
   - Remove ephemeral `byos-c69711-worker-drill` / `byos-c69711-smtp-mock` containers, clean test rows from `byos_test_isolation` (verify `0` rows remain), inspect all BYOS containers (`byos-postgres`, `byos-redis`, `byos-minio`, `byos-api`, `byos-mail-router`, `byos-crypto-worker`, `byos-storage-worker`, and stopped mail-profile containers including `byos-outbound-worker`), check API flags (`JANITOR_INTERVAL=0`, `STORAGE_HEALTH_INTERVAL=0`), and verify SMTP host ports remain closed.
7. **Post-drill Rust checks:** Re-run `cargo check --locked`, the 10 C6.9.7.10 tests, and the 98-test suite against `byos_test_isolation`, and note `cargo fmt --check` status.

---

## 6. Risks and Rollback / Recovery Procedure

- **Risk 1 — Build failure in `Dockerfile.rust` due to root `Cargo.lock` vs `services/outbound-worker/Cargo.lock`:** Mitigation: Do not modify `Dockerfile.rust`; stop and report exact Docker build output if crate resolution fails cleanly.
- **Risk 2 — `build_pg_url()` accidentally routing to `postgres:5432/byos`:** Mitigation: Never mount `/run/secrets` or set `OUTBOUND_WORKER_DB_PASSWORD_FILE` on `byos-c69711-worker-drill`; attach only to `bridge` network where `postgres` DNS name does not resolve (fail-closed if misconfigured).
- **Risk 3 — Hung drill container exceeding stop timeout:** Mitigation: Every drill container uses bounded `--stop-timeout 15..30` and small `SHUTDOWN_TIMEOUT_SECS`; if `docker stop` ever returned non-zero or escalated to `SIGKILL` (`ExitCode=137`), record that exact failure as evidence (`FAIL`), remove only the ephemeral `byos-c69711-*` containers, clean `byos_test_isolation`, and stop without retrying blindly.
- **Rollback:** All live Compose containers remain untouched. Cleaning up ephemeral drill containers (`docker rm -f byos-c69711-*`), truncating synthetic test data in `byos_test_isolation`, and deleting any temporary script in gitignored `scratch/` restores pre-Phase-B runtime state completely.

---

## 7. Explicit Phase B Approval Request

**Operations awaiting your explicit authorization (Phase B will NOT start without it):**
1. Rebuild **only** `byos-email-outbound-worker:latest` via `docker compose -f infra/docker-compose.yml --profile mail build outbound-worker`.
2. Build/run an ephemeral controlled mock SMTP listener (`byos-c69711-smtp-mock`) and ephemeral worker drill container (`byos-c69711-worker-drill`) attached exclusively to the isolated Docker `bridge` network (`byos_relb_pg` / `byos_test_isolation` + `byos_relb_redis`), with zero host SMTP port bindings and synthetic test keys/recipients.
3. Execute Runtime Tests A–F (`docker stop -t 30` / `-t 15`), clean up ephemeral drill containers and `byos_test_isolation` synthetic rows, and re-run `cargo check` + `cargo test` verification, updating `docs/c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md`.

**STOPPED AT END OF PHASE A.**

---

## 8. Phase B Step 1 Revalidation — ABORTED (Environment Drift Detected)

After explicit Phase B authorization (`2026-12-08T15:00:51+06:00`), Step 1 read-only environment revalidation ran before any build or container operation and immediately aborted because the runtime environment differs materially from the approved baseline:

1. **All 5 mail-processing containers became active** (`Started` between `2026-12-08T09:00:46Z` and `2026-12-08T09:01:03Z` with `Restart=no` after the Docker/host restart):
   - `byos-outbound-worker`: `running` on stale image `sha256:74d5aa07a62f...` (`8086/tcp`)
   - `byos-postfix`: `running` (`healthy`, `127.0.0.1:2525->587/tcp`)
   - `byos-inbound-bridge`: `running` (`healthy`, `0.0.0.0:25->25/tcp`, `[::]:25->25/tcp`, `127.0.0.1:8085->8085/tcp`)
   - `byos-mailpit`: `running` (`healthy`, `127.0.0.1:1025->1025/tcp`, `127.0.0.1:8025->8025/tcp`)
   - `byos-rspamd`: `running` (`healthy`, `11332-11334/tcp`)
2. **SMTP ports are open and listening on the host:** `0.0.0.0:25`, `127.0.0.1:25`, `127.0.0.1:1025`, `127.0.0.1:2525`, `127.0.0.1:8025`, `127.0.0.1:8085`.
3. **Disposable isolation infrastructure (`byos_relb_pg`, `byos_relb_redis`) is stopped (`Exited (255)`):** `byos_test_isolation` is currently offline and unreachable for preflight verification.
4. **Core services degraded:** `byos-api` (`Exited (1)`) and `byos-mail-router` (`Exited (1)`) failed during startup against `postgres` (`SQLSTATE 57P03: the database system is starting up`).

### Captured Step 1 Raw Evidence

```text
docker ps -a --format "table {{.ID}}\t{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}"; netstat -an -p TCP | Select-String ":(25|1025|2525|8025|8085)\s"

CONTAINER ID   NAMES                  IMAGE                                     STATUS                       PORTS
f01866efdf89   great_sutherland       ghcr.io/github/github-mcp-server:latest   Up 4 minutes                 8082/tcp
5885b1201a0e   byos-mail-router       byos-email-mail-router                    Exited (1) 20 seconds ago    
394ecb348219   byos-api               byos-email-api                            Exited (1) 23 seconds ago    
d2a8466d6ddd   byos-crypto-worker     byos-email-crypto-worker                  Up 26 seconds (healthy)      8084/tcp
711f14e1f301   byos-storage-worker    byos-email-storage-worker                 Up 25 seconds (healthy)      8083/tcp
ad7670ac3e97   byos-admin-api         bb388a514fcb                              Up 26 seconds                127.0.0.1:8087->8087/tcp
d55706a2d60c   byos-webmail           byos-email-webmail                        Up 27 seconds                127.0.0.1:3001->3001/tcp
1702eb9f77e0   byos-outbound-worker   byos-email-outbound-worker                Up 11 seconds                8086/tcp
72e2b4cee994   byos-postgres          postgres:16-alpine                        Up 24 seconds (healthy)      127.0.0.1:5432->5432/tcp
da70e9e2b0f4   byos-support-crm       byos-email-support-crm:latest             Exited (143) 11 days ago     
41e62c251776   byos-migrate           byos-email-migrate                        Exited (0) 12 seconds ago    
aeb6297be7fb   byos-postfix           boky/postfix:latest                       Up 23 seconds (healthy)      127.0.0.1:2525->587/tcp
07f89a01d218   byos_relb_redis        redis:7-alpine                            Exited (255) 4 minutes ago   127.0.0.1:56379->6379/tcp
2f8732ec21f3   byos_relb_pg           postgres:16-alpine                        Exited (255) 4 minutes ago   127.0.0.1:55432->5432/tcp
6ad4ea19667f   byos-control-plane     byos-email-control-plane                  Up 23 seconds                127.0.0.1:3000->3000/tcp
93ee134bcf9f   byos-public-site       byos-email-public-site                    Exited (1) 19 seconds ago    
f399ff5592be   byos-inbound-bridge    byos-email-inbound-bridge                 Up 19 seconds (healthy)      0.0.0.0:25->25/tcp, [::]:25->25/tcp, 127.0.0.1:8085->8085/tcp
7199c4dceb5f   byos-redis             redis:7-alpine                            Up 26 seconds (healthy)      127.0.0.1:6379->6379/tcp
4b0a180f2dc6   byos-minio-init        quay.io/minio/mc:latest                   Exited (0) 21 seconds ago    
1e033ca556e8   byos-mailpit           axllent/mailpit:latest                    Up 28 seconds (healthy)      127.0.0.1:1025->1025/tcp, 127.0.0.1:8025->8025/tcp
2db15b1d6278   byos-rspamd            rspamd/rspamd:latest                      Up 25 seconds (healthy)      11332-11334/tcp
227c39d14808   byos-minio             minio/minio:latest                        Up 28 seconds (healthy)      127.0.0.1:9000-9001->9000-9001/tcp
f833023698ad   sweet_napier           6a6c9656a7a5                              Exited (2) 11 days ago       

  TCP    0.0.0.0:25             0.0.0.0:0              LISTENING
  TCP    127.0.0.1:25           0.0.0.0:0              LISTENING
  TCP    127.0.0.1:1025         0.0.0.0:0              LISTENING
  TCP    127.0.0.1:2525         0.0.0.0:0              LISTENING
  TCP    127.0.0.1:8025         0.0.0.0:0              LISTENING
  TCP    127.0.0.1:8085         0.0.0.0:0              LISTENING
```

```text
docker inspect byos-outbound-worker byos-inbound-bridge byos-postfix byos-mailpit byos-rspamd byos-api byos-mail-router byos_relb_pg --format "{{.Name}} State={{.State.Status}} ExitCode={{.State.ExitCode}} Restart={{.HostConfig.RestartPolicy.Name}} Started={{.State.StartedAt}}"
/byos-outbound-worker State=running ExitCode=0 Restart=no Started=2026-12-08T09:01:03.02127847Z
/byos-inbound-bridge State=running ExitCode=0 Restart=no Started=2026-12-08T09:00:55.279827166Z
/byos-postfix State=running ExitCode=0 Restart=no Started=2026-12-08T09:00:51.885247989Z
/byos-mailpit State=running ExitCode=0 Restart=no Started=2026-12-08T09:00:46.381481888Z
/byos-rspamd State=running ExitCode=0 Restart=no Started=2026-12-08T09:00:49.611831388Z
/byos-api State=exited ExitCode=1 Restart=no Started=2026-12-08T09:00:47.382149858Z
/byos-mail-router State=exited ExitCode=1 Restart=no Started=2026-12-08T09:00:50.347678344Z
/byos_relb_pg State=exited ExitCode=255 Restart=no Started=2026-12-07T14:15:48.197917059Z
```

**Action taken:** Stopped immediately during Step 1 without rebuilding, starting, or stopping any container. Awaiting separate operator authorization to restore mail-stack containment (stopping the 5 running mail containers, optionally removing stale mail-profile containers so Docker Desktop restores no longer auto-start them), recover `byos-api`/`byos-mail-router`, start disposable `byos_relb_pg`/`byos_relb_redis`, and then re-run Phase B.

---

## Recovery and Containment — Preflight

- **Timestamp:** `2026-12-08T15:14:21.7758561+06:00`
- **No-change attestation:** Read-only preflight only. No containers were started, stopped, restarted, or removed; no images were built; no database tables, schemas, roles, volumes, or working-tree source files were altered.

### A. Git and workspace state

```text
git branch --show-current; git rev-parse HEAD; git status --short
main
9c088431020e2ef7abcdb25c6cf514866cbd8c76
 M infra/docker-compose.yml
 M services/outbound-worker/src/main.rs
 M start_dev.ps1
?? docs/c692_capability_key_provisioning_c6_9_7_6.md
?? docs/c692_capability_loader_verification_c6_9_7_7.md
?? docs/c692_compose_capability_enforcement_c6_9_7_5.md
?? docs/c692_compose_capability_enforcement_c6_9_7_9_verification.md
?? docs/c692_existing_secret_acl_hardening_c6_9_7_8_report.md
?? docs/c692_existing_secret_acl_preflight_c6_9_7_8a.md
?? docs/c692_existing_secret_acl_verification_c6_9_7_8b.md
?? docs/c692_gate_b_api_background_worker_safety_c6_9_7_9d.md
?? docs/c692_gate_b_api_stage_c_runtime_verification_c6_9_7_9g.md
?? docs/c692_gate_b_dependency_startup_safety_c6_9_7_9c.md
?? docs/c692_gate_b_deployment_runtime_verification_c6_9_7_9.md
?? docs/c692_gate_b_infrastructure_startup_preflight_c6_9_7_9e.md
?? docs/c692_gate_b_readiness_c6_9_7_9b.md
?? docs/c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md
?? docs/c692_gate_b_stage_d_final_safety_check_c6_9_7_9h1.md
?? docs/c692_gate_b_stage_d_runtime_verification_c6_9_7_9h.md
?? docs/c692_gate_b_stage_d_safety_preflight_c6_9_7_9h.md
?? docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md
?? docs/c692_mail_stack_recontainment_and_restart_policy_audit_c6_9_7_9j.md
?? docs/c692_outbound_worker_graceful_shutdown_c6_9_7_10.md
?? docs/c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md
?? docs/c692_persistent_mail_containment_architecture_c6_9_7_9k.md
?? docs/c692_persistent_mail_containment_implementation_c6_9_7_9l.md
```

### B. Container inventory summary

**Five mail-profile containers proposed for stopping (all `Restart=no`):**

| Container | Full ID | Current state | Image & immutable ID | Published ports |
|-----------|---------|---------------|----------------------|-----------------|
| `byos-inbound-bridge` | `f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb` | `running` (`healthy`) | `byos-email-inbound-bridge` (`sha256:557b296beccd...`) | `0.0.0.0:25->25/tcp`, `[::]:25->25/tcp`, `127.0.0.1:8085->8085/tcp` |
| `byos-outbound-worker` | `1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a` | `running` (health: none) | `byos-email-outbound-worker` (`sha256:74d5aa07a62f...`) | None published (`8086/tcp` internal) |
| `byos-postfix` | `aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7` | `running` (`healthy`) | `boky/postfix:latest` (`sha256:aafc77238423...`) | `127.0.0.1:2525->587/tcp` |
| `byos-mailpit` | `1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc` | `running` (`healthy`) | `axllent/mailpit:latest` (`sha256:74d609a42ec2...`) | `127.0.0.1:1025->1025/tcp`, `127.0.0.1:8025->8025/tcp` |
| `byos-rspamd` | `2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245` | `running` (`healthy`) | `rspamd/rspamd:latest` (`sha256:d906df0e1961...`) | None published (`11332-11334/tcp` internal) |

**Related application & core containers inspected (untouched):**
- `byos-postgres` (`72e2b4cee994...`, `postgres:16-alpine` `sha256:cf78e76683b9...`): `running` (`healthy`), `Restart=no`, mounts `byos-email_postgres-data` & `byos-email_postgres-archive`.
- `byos-redis` (`7199c4dceb5f...`, `redis:7-alpine` `sha256:ff02b58f971e...`): `running` (`healthy`), `Restart=no`, mounts `byos-email_redis-data`.
- `byos-api` (`394ecb348219...`, `byos-email-api` `sha256:9f970036d5be...`): `exited (ExitCode=1)`, `Restart=no`.
- `byos-mail-router` (`5885b1201a0e...`, `byos-email-mail-router` `sha256:d0a56c0b0860...`): `exited (ExitCode=1, unhealthy)`, `Restart=no`.

### C. Outbound queue, lease, and worker activity safety findings

```text
docker logs --tail 20 byos-outbound-worker 2>&1
...
2026-12-08T09:01:03.442921Z  INFO byos_outbound_worker: outbound-worker polling every 5000ms, postfix=postfix:25, redis=redis://redis:6379, api=api:8080
2026-12-08T09:01:03.442928Z  INFO byos_outbound_worker: scheduled poller: filtering WHERE is_path_a = false
2026-12-08T09:01:03.450977Z  INFO byos_outbound_worker: scheduled reconciliation pass: checked (found 0 pending completed rows)
2026-12-08T09:06:03.340485Z  INFO byos_outbound_worker: rate cache loaded 6 plans
2026-12-08T09:06:03.793502Z  INFO byos_outbound_worker: scheduled reconciliation pass: checked (found 0 pending completed rows)
2026-12-08T09:11:03.323259Z  INFO byos_outbound_worker: rate cache loaded 6 plans
2026-12-08T09:11:04.116006Z  INFO byos_outbound_worker: scheduled reconciliation pass: checked (found 0 pending completed rows)

docker exec byos-postgres psql -U byos -d byos -c "SELECT status, smtp_phase, count(*), count(lease_token) AS active_leases FROM outbound_queue GROUP BY status, smtp_phase ORDER BY status, smtp_phase;" -c "SELECT status, count(*) FROM outbound_reservations GROUP BY status ORDER BY status;" -c "SELECT status, is_path_a, count(*) FROM scheduled_messages GROUP BY status, is_path_a ORDER BY status, is_path_a;"
  status   | smtp_phase | count | active_leases 
-----------+------------+-------+---------------
 delivered |            |     1 |             0
(1 row)

  status  | count 
----------+-------
 consumed |    12
(1 row)

 status | is_path_a | count 
--------+-----------+-------
(0 rows)

docker exec byos-postfix postqueue -p
Mail queue is empty
```

- Zero active leases, zero pending/processing/outcome_unknown queue items, zero scheduled messages, and empty Postfix queue.

### D. Host SMTP listener inventory

```text
Get-NetTCPConnection -State Listen -LocalPort 25,587,1025,2525,8025,8085 -ErrorAction SilentlyContinue | Select-Object LocalAddress, LocalPort, OwningProcess, @{Name='ProcessName';Expression={(Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue).ProcessName}} | Format-Table -AutoSize

LocalAddress LocalPort OwningProcess ProcessName       
------------ --------- ------------- -----------       
::1                 25         20312 wslrelay          
::                  25         16292 com.docker.backend
127.0.0.1         8085         16292 com.docker.backend
127.0.0.1         8025         16292 com.docker.backend
127.0.0.1         2525         16292 com.docker.backend
127.0.0.1         1025         16292 com.docker.backend
127.0.0.1           25         20312 wslrelay          
```

### E. Disposable test infrastructure verification & uncertainties

- **`byos_relb_pg` (`Id=2f8732ec21f3adfdf2d0150fdf85f7743947b3baf5c7478da30a11d3fea71e1b`):**
  - Image: `postgres:16-alpine` (`sha256:cf78e76683b9ca8c5733cbbdce6c9262b45b6767934dd0a95e671f9a0fc20685`), `Restart=no`, `State=exited (255)`
  - Network: Docker `bridge` (`e36298d2e133557fe7072740cdc246c1654d819e42cc8908858b87f4de5d5877`) only — NOT on `byos-email_default` or `byos-email_byos-net`.
  - Mount: anonymous local volume `cbfe3d5f65ca1e3f55300a85f80a2c8c36ccf964350d8ade2b86f73f3a23e8c6` -> `/var/lib/postgresql/data` (distinct from `byos-email_postgres-data`).
  - Compose identity: Standalone container (`Labels={}`, not defined in `infra/docker-compose.yml`).
  - Env keys (values withheld): `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `PATH`, `GOSU_VERSION`, `LANG`, `PG_MAJOR`, `PG_VERSION`, `PG_SHA256`, `DOCKER_PG_LLVM_DEPS`, `PGDATA`.
- **`byos_relb_redis` (`Id=07f89a01d218d99c048d6dc4c29c4706fd777a59a0619dcb3b87272d23a2e767`):**
  - Image: `redis:7-alpine` (`sha256:ff02b58f971e7d7d156a1267e283fcbbeee91773b6aa36c49dac28ecfe28eadf`), `Restart=no`, `State=exited (255)`
  - Network: Docker `bridge` (`e36298d2e133...`) only.
  - Mount: anonymous local volume `254cca5b1a92a935dbf46c9382c63e0498d4ceb1f135740de85da8a62003f7d7` -> `/data` (distinct from `byos-email_redis-data`).
  - Compose identity: Standalone container (`Labels={}`).
- **Uncertainties / operational flags before Step 2:**
  1. **Offline PostgreSQL catalog while `byos_relb_pg` is exited:** Because `byos_relb_pg` is currently `Exited (255)`, `byos_test_isolation`, `outbound_worker_login` (non-superuser), and table state cannot be queried live until Step 2 starts `byos_relb_pg` via `docker start byos_relb_pg` (pre-restart inspection on `2026-12-07` verified these on container `2f8732ec21f3...`).
  2. **Standalone vs. Compose start method:** `byos_relb_pg` and `byos_relb_redis` have `Labels={}` (standalone containers, not Compose services), so starting them without recreating containers or volumes uses `docker start byos_relb_pg byos_relb_redis`.
  3. **Expected `SIGKILL` risk on stale `byos-outbound-worker`:** `byos-outbound-worker` is running stale image `sha256:74d5aa07a62f...` (`2026-10-18`, pre-`wait_for_shutdown`), which previously timed out at 60s and exited with `ExitCode=137`. If `docker stop -t 60 byos-outbound-worker` escalates to `SIGKILL`, Step 2 will stop and report before starting disposable test infrastructure unless explicitly instructed otherwise.

### Proposed State Changes (Pending Explicit Approval)

1. Gracefully stop exactly these 5 containers:
   - `docker stop -t 30 byos-inbound-bridge byos-postfix byos-mailpit byos-rspamd`
   - `docker stop -t 60 byos-outbound-worker`
2. Verify all 5 are stopped and host SMTP ports `25`, `1025`, `2525`, `8025`, `8085` are closed (note: if `byos-outbound-worker` fails graceful shutdown / exits `137`, halt and report per Step 2A rules).
3. Start only the two existing standalone disposable containers using their existing volumes (`docker start byos_relb_pg byos_relb_redis`), then perform read-only verification of `byos_test_isolation`, `outbound_worker_login`, and Redis health.
4. Leave `byos-api`, `byos-mail-router`, `byos-postgres`, `byos-redis`, source files, and C6.9.7.11 Phase B untouched.

**STOPPED AFTER READ-ONLY PREFLIGHT — Awaiting explicit approval for C6.9.7.11 Recovery and Containment.**

---

## Recovery and Containment — Execution Results

- **Overall Step 2 Verdict:** **FAIL / HALTED AT STEP 2A** (`byos-outbound-worker` exited with `ExitCode=137` after exhausting the 60s stop grace period on stale image `sha256:74d5aa07a62f...`). Per Condition 3 of the Recovery and Containment authorization, execution halted immediately without proceeding to Step 2B, Step 2C, Step 2D, Step 2E, or C6.9.7.11 Phase B.
- **Step 2 Revalidation Timestamp:** `2026-12-08T15:20:30.3489995+06:00`
- **Halt / Report Timestamp:** `2026-12-08T15:22:12.2557099+06:00`

### 1. Pre-action Revalidation Output (Condition 1 — PASS)

```text
2026-12-08T15:20:30.3489995+06:00
9c088431020e2ef7abcdb25c6cf514866cbd8c76
 M infra/docker-compose.yml
 M services/outbound-worker/src/main.rs
 M start_dev.ps1
... (same 23 untracked docs/c692_*.md files)
/byos-inbound-bridge | Id=f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb | State=running | ExitCode=0 | Restart=no | ImageId=sha256:557b296beccd8c8f0f28f8675ea515e411a438da25fe8c8a910eba54d20aff34
/byos-outbound-worker | Id=1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a | State=running | ExitCode=0 | Restart=no | ImageId=sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075
/byos-postfix | Id=aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7 | State=running | ExitCode=0 | Restart=no | ImageId=sha256:aafc772384232497bed875e1eb66b4d3e54ba1ebc86e2e185a6dc1dbc48182ef
/byos-mailpit | Id=1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc | State=running | ExitCode=0 | Restart=no | ImageId=sha256:74d609a42ec279aa63c6b4622a6fa9b5408d1ad5b1d76a1c4be40a265ce0863d
/byos-rspamd | Id=2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245 | State=running | ExitCode=0 | Restart=no | ImageId=sha256:d906df0e19616642dfb704d4e346b33c23e18f4bec3510be41600f5f18e4570e
/byos_relb_pg | Id=2f8732ec21f3adfdf2d0150fdf85f7743947b3baf5c7478da30a11d3fea71e1b | State=exited | ExitCode=255 | Restart=no | ImageId=sha256:cf78e76683b9ca8c5733cbbdce6c9262b45b6767934dd0a95e671f9a0fc20685
/byos_relb_redis | Id=07f89a01d218d99c048d6dc4c29c4706fd777a59a0619dcb3b87272d23a2e767 | State=exited | ExitCode=255 | Restart=no | ImageId=sha256:ff02b58f971e7d7d156a1267e283fcbbeee91773b6aa36c49dac28ecfe28eadf
/byos-postgres | Id=72e2b4cee994633b528f6efddaa5678a1c6db5ae5068e70727408f10aa83774e | State=running | ExitCode=0 | Restart=no | ImageId=sha256:cf78e76683b9ca8c5733cbbdce6c9262b45b6767934dd0a95e671f9a0fc20685
/byos-redis | Id=7199c4dceb5f75d419c1ba6d68dab0f1b93b50a4f3048b09a6feda36fff0c646 | State=running | ExitCode=0 | Restart=no | ImageId=sha256:ff02b58f971e7d7d156a1267e283fcbbeee91773b6aa36c49dac28ecfe28eadf
/byos-api | Id=394ecb3482196574375e8f78ad6657cd7434b2efe81a46fce8c7f6ee547568a1 | State=exited | ExitCode=1 | Restart=no | ImageId=sha256:9f970036d5be41e20b423d48bf1fb7b10063ac29df1892a8111474cfd74dd6a3
/byos-mail-router | Id=5885b1201a0edc832b82b6a92c972bb0f9ac104886f5c2f9780b5ec4037d983d | State=exited | ExitCode=1 | Restart=no | ImageId=sha256:d0a56c0b08602edc0436ea6d3b8acdb178f1e848b1d394dcda51e98d9e556a8d
```

### 2. Step 2A Mail-Profile Container Stop Results

| Container | Container ID | Image ID | Stop signal & timeout | Elapsed (ms) | Final state & exit code | Graceful? | Outcome |
|-----------|--------------|----------|-----------------------|--------------|-------------------------|-----------|---------|
| `byos-inbound-bridge` | `f399ff5592be...` | `sha256:557b296beccd...` | `SIGTERM` (default), `-t 30` | `563` | `exited` (`ExitCode=0`) | Yes | **PASS** |
| `byos-postfix` | `aeb6297be7fb...` | `sha256:aafc77238423...` | `SIGTERM` (default), `-t 30` | `420` | `exited` (`ExitCode=143`) | Yes (standard Postfix `SIGTERM`) | **PASS** |
| `byos-mailpit` | `1e033ca556e8...` | `sha256:74d609a42ec2...` | `SIGTERM` (default), `-t 30` | `942` | `exited` (`ExitCode=0`) | Yes | **PASS** |
| `byos-rspamd` | `2db15b1d6278...` | `sha256:d906df0e1961...` | `SIGTERM` (default), `-t 30` | `578` | `exited` (`ExitCode=0`) | Yes | **PASS** |
| `byos-outbound-worker` | `1702eb9f77e0...` | `sha256:74d5aa07a62f...` | `SIGTERM` (`StopTimeout=30` overridden with `-t 60`) | `60362` | `exited` (`ExitCode=137`, `OOMKilled=false`) | **No (Docker SIGKILL after 60s timeout)** | **FAIL** |

```text
/byos-inbound-bridge StopSignal=SIGTERM(default) StopTimeout=<nil>
/byos-outbound-worker StopSignal=SIGTERM StopTimeout=30
/byos-postfix StopSignal=SIGTERM(default) StopTimeout=<nil>
/byos-mailpit StopSignal=SIGTERM(default) StopTimeout=<nil>
/byos-rspamd StopSignal=SIGTERM(default) StopTimeout=<nil>
byos-inbound-bridge stop_cmd_rc=0 elapsed_ms=563 State=exited ExitCode=0
byos-postfix stop_cmd_rc=0 elapsed_ms=420 State=exited ExitCode=143
byos-mailpit stop_cmd_rc=0 elapsed_ms=942 State=exited ExitCode=0
byos-rspamd stop_cmd_rc=0 elapsed_ms=578 State=exited ExitCode=0

byos-outbound-worker stop_cmd_rc=0 elapsed_ms=60362 State=exited ExitCode=137 Finished=2026-12-08T09:22:03.90789879Z OOMKilled=false

docker logs --tail 6 byos-outbound-worker 2>&1
2026-12-08T09:16:03.305982Z  INFO byos_outbound_worker: rate cache loaded 6 plans
2026-12-08T09:16:04.434785Z  INFO byos_outbound_worker: scheduled reconciliation pass: checked (found 0 pending completed rows)
2026-12-08T09:21:03.287280Z  INFO byos_outbound_worker: rate cache loaded 6 plans
2026-12-08T09:21:04.760359Z  INFO byos_outbound_worker: scheduled reconciliation pass: checked (found 0 pending completed rows)
```

### 3. Step-by-Step Verification Matrix

| Step | Check | Status | Notes |
|------|-------|--------|-------|
| Step 1A–E | Read-only preflight | **PASS** | Baseline documented; zero changes made before Step 2. |
| Condition 1 | Pre-action revalidation | **PASS** | All container IDs, image IDs, queue counts, and git HEAD matched preflight. |
| Step 2A | Stop 5 mail-profile containers gracefully | **FAIL** | Four stopped cleanly (`< 1s`); `byos-outbound-worker` (stale `2026-10-18` image `sha256:74d5aa07a62f...`) ignored `SIGTERM` and exited `137` after `60362ms`. |
| Step 2B | Post-stop containment & SMTP listener verification | **NOT RUN** | Halted per Condition 3 upon `ExitCode=137` from `byos-outbound-worker`. |
| Step 2C | Start disposable `byos_relb_pg` and `byos_relb_redis` | **NOT RUN** | Halted per Condition 3 (`byos_relb_pg` & `byos_relb_redis` remain `exited (255)`). |
| Step 2D | Read-only verification of `byos_test_isolation` & `outbound_worker_login` | **NOT RUN** | Halted per Condition 3 (`byos_relb_pg` not started). |
| Step 2E | Verification of disposable `byos_relb_redis` | **NOT RUN** | Halted per Condition 3 (`byos_relb_redis` not started). |
| C6.9.7.11 Phase B | Rebuild & runtime tests A–F | **NOT RUN** | Explicitly out of scope; still requires fresh explicit approval. |

### 4. Safety Invariants Confirmed

- **Restart policies:** Unchanged (`Restart=no` on all inspected containers; note from incident history that Docker Desktop/host restarts have previously restarted existing stopped containers created in the Compose stack).
- **Volumes & databases:** No volumes were deleted or recreated; no production database (`byos`) rows, roles, or schemas were modified; `byos-postgres`, `byos-redis`, `byos-api`, and `byos-mail-router` were not started, stopped, or modified.
- **Email & source integrity:** No real email was sent; only `docs/c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md` was updated; git HEAD remains `9c088431020e2ef7abcdb25c6cf514866cbd8c76`.

---

### Recovery and Containment — Step 2B Results

- **Step 0 & Step 2B Timestamp:** `2026-12-08T15:29:37.6236759+06:00`
- **No background tasks running:** `manage_task list` -> `No background tasks are currently running.`

#### 1. Five mail-profile containers (all stopped; no start/stop executed)

| Container | Full ID | Image ID | State & Exit Code | Restart | Published Ports (`Ports`) | Networks |
|-----------|---------|----------|-------------------|---------|---------------------------|----------|
| `byos-inbound-bridge` | `f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb` | `sha256:557b296beccd8c8f0f28f8675ea515e411a438da25fe8c8a910eba54d20aff34` | `exited` (`0`) | `no` | `{}` (host binding config `25`, `127.0.0.1:8085` inactive) | `byos-email_default` |
| `byos-outbound-worker` | `1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a` | `sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075` | `exited` (`137`) | `no` | `{}` (no host bindings) | `byos-email_default` |
| `byos-postfix` | `aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7` | `sha256:aafc772384232497bed875e1eb66b4d3e54ba1ebc86e2e185a6dc1dbc48182ef` | `exited` (`143`) | `no` | `{}` (host binding config `127.0.0.1:2525` inactive) | `byos-email_default` |
| `byos-mailpit` | `1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc` | `sha256:74d609a42ec279aa63c6b4622a6fa9b5408d1ad5b1d76a1c4be40a265ce0863d` | `exited` (`0`) | `no` | `{}` (host binding config `127.0.0.1:1025`, `127.0.0.1:8025` inactive) | `byos-email_byos-net`, `byos-email_default` |
| `byos-rspamd` | `2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245` | `sha256:d906df0e19616642dfb704d4e346b33c23e18f4bec3510be41600f5f18e4570e` | `exited` (`0`) | `no` | `{}` (no host bindings) | `byos-email_default` |

#### 2. Host SMTP listener verification (TCP `25`, `587`, `1025`, `2525`, `8025`, `8085`)

```text
Get-NetTCPConnection -State Listen -LocalPort 25,587,1025,2525,8025,8085 -ErrorAction SilentlyContinue | Select-Object LocalAddress, LocalPort, OwningProcess, @{Name='ProcessName';Expression={(Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue).ProcessName}} | Format-Table -AutoSize; netstat -an -p TCP | Select-String ":(25|587|1025|2525|8025|8085)\s"
(no output; exit code 0)
```

- Zero Docker-published mail ports active and zero host/`wslrelay`/`com.docker.backend` listeners on ports `25`, `587`, `1025`, `2525`, `8025`, or `8085`.

#### 3. Unrelated container comparison (all unchanged vs. preflight)

- `byos-postgres` (`72e2b4cee994...`): `Up 28 minutes (healthy)`, `127.0.0.1:5432->5432/tcp` (untouched).
- `byos-redis` (`7199c4dceb5f...`): `Up 28 minutes (healthy)`, `127.0.0.1:6379->6379/tcp` (untouched).
- `byos-api` (`394ecb348219...`): `Exited (1) 28 minutes ago` (untouched).
- `byos-mail-router` (`5885b1201a0e...`): `Exited (1) 28 minutes ago` (untouched).
- All other core/support containers (`byos-crypto-worker`, `byos-storage-worker`, `byos-minio`, `byos-admin-api`, `byos-webmail`, `byos-control-plane`, etc.) preserved unchanged states.

---

### Recovery and Containment — Steps 2C–2E Results

- **Step 2C Start Timestamp:** `2026-12-08T15:32:33.1555750+06:00`
- **Step 2C Completion Timestamp:** `2026-12-08T15:32:35.4636484+06:00`
- **Step 2D–2E Verification Completion Timestamp:** `2026-12-08T15:33:25.8914699+06:00`

#### 1. Step 2C: Disposable container startup (existing containers & volumes reused)

```text
docker start byos_relb_pg; pg_isready; docker start byos_relb_redis; redis-cli PING
byos_relb_pg
/var/run/postgresql:5432 - rejecting connections
/var/run/postgresql:5432 - accepting connections
byos_relb_redis
PONG
/byos_relb_pg | Id=2f8732ec21f3adfdf2d0150fdf85f7743947b3baf5c7478da30a11d3fea71e1b | State=running | Ports={"5432/tcp":[{"HostIp":"127.0.0.1","HostPort":"55432"}]} | Mounts=[{"Destination":"/var/lib/postgresql/data","Driver":"local","Mode":"","Name":"cbfe3d5f65ca1e3f55300a85f80a2c8c36ccf964350d8ade2b86f73f3a23e8c6",...}] | Nets={"bridge":{"NetworkID":"1fc783436441146a5cf08631e1d3e67b26add938e28d33d3cfcbe3ac76615e99","IPAddress":"172.17.0.3",...}}
/byos_relb_redis | Id=07f89a01d218d99c048d6dc4c29c4706fd777a59a0619dcb3b87272d23a2e767 | State=running | Ports={"6379/tcp":[{"HostIp":"127.0.0.1","HostPort":"56379"}]} | Mounts=[{"Destination":"/data","Driver":"local","Mode":"","Name":"254cca5b1a92a935dbf46c9382c63e0498d4ceb1f135740de85da8a62003f7d7",...}] | Nets={"bridge":{"NetworkID":"1fc783436441146a5cf08631e1d3e67b26add938e28d33d3cfcbe3ac76615e99","IPAddress":"172.17.0.4",...}}
```

- Confirmed existing containers and dedicated local volumes (`cbfe3d5f65ca...` and `254cca5b1a92...`) were reused without recreation and remain isolated on Docker `bridge` (`172.17.0.3` / `172.17.0.4`) with loopback-only host bindings (`127.0.0.1:55432` and `127.0.0.1:56379`).

#### 2. Step 2D: Read-only PostgreSQL & least-privilege role verification (`byos_relb_pg`)

```text
docker exec byos_relb_pg psql -U byos -d postgres -c "SELECT datname, pg_get_userbyid(datdba) AS owner FROM pg_database WHERE datname IN ('byos_test', 'byos_test_isolation') ORDER BY datname;" -c "SELECT rolname, rolsuper, rolinherit, rolcreaterole, rolcreatedb, rolcanlogin, rolreplication, rolbypassrls FROM pg_roles WHERE rolname IN ('outbound_worker', 'outbound_worker_login') ORDER BY rolname;"
       datname       | owner 
---------------------+-------
 byos_test           | byos
 byos_test_isolation | byos

        rolname        | rolsuper | rolinherit | rolcreaterole | rolcreatedb | rolcanlogin | rolreplication | rolbypassrls 
-----------------------+----------+------------+---------------+-------------+-------------+----------------+--------------
 outbound_worker       | f        | t          | f             | f           | f           | f              | f
 outbound_worker_login | f        | t          | f             | f           | t           | f              | f

SELECT 'outbound_queue' AS tbl, count(*) FROM outbound_queue UNION ALL SELECT 'outbound_reservations', count(*) FROM outbound_reservations UNION ALL SELECT 'delivery_log', count(*) FROM delivery_log UNION ALL SELECT 'scheduled_messages', count(*) FROM scheduled_messages;
          tbl          | count 
-----------------------+-------
 outbound_queue        |     0
 outbound_reservations |     0
 delivery_log          |     0
 scheduled_messages    |     0

SELECT grantee, table_name, string_agg(privilege_type, ', ' ORDER BY privilege_type) AS privileges FROM information_schema.role_table_grants WHERE table_schema='public' AND grantee IN ('outbound_worker', 'outbound_worker_login') GROUP BY grantee, table_name ORDER BY grantee, table_name;
     grantee     |      table_name       |           privileges           
-----------------+-----------------------+--------------------------------
 outbound_worker | delivery_log          | INSERT, SELECT
 outbound_worker | organizations         | SELECT
 outbound_worker | outbound_queue        | INSERT, SELECT, UPDATE
 outbound_worker | outbound_reservations | DELETE, INSERT, SELECT, UPDATE
 outbound_worker | rate_limits           | SELECT
 outbound_worker | scheduled_messages    | INSERT, SELECT, UPDATE

psql -U outbound_worker_login -d byos_test_isolation -c "SELECT 1 FROM outbound_queue LIMIT 0;" -c "SELECT 1 FROM root_secrets LIMIT 0;" -c "SELECT 1 FROM message_metadata LIMIT 0;"
?column? (0 rows)
ERROR: permission denied for table root_secrets
ERROR: permission denied for table message_metadata
```

- `has_table_privilege` checks confirmed `outbound_worker_login` has `f` (false) on full-table `SELECT` for `mailboxes`, `domains`, `device_mailbox_access`, and `storage_connections` (column-level `SELECT` is granted only on permitted operational columns of `mailboxes` and `domains`, excluding `mailbox_sk_wrapped`).
- Zero database writes, schema changes, role modifications, or touches to production `byos-postgres` occurred.

#### 3. Step 2E: Read-only Redis verification (`byos_relb_redis`)

```text
docker exec byos_relb_redis redis-cli PING; docker exec byos_relb_redis redis-cli DBSIZE; docker exec byos_relb_redis redis-cli INFO server | Select-String "redis_version|tcp_port|process_id"
PONG
0
redis_version:7.4.11
process_id:1
tcp_port:6379
```

- `byos_relb_redis` is running on isolated `bridge` (`172.17.0.4`), bound only to `127.0.0.1:56379->6379/tcp`, using dedicated volume `254cca5b1a92...`, with `DBSIZE = 0` and zero mutations. (Note: `redis:7-alpine` / `postgres:16-alpine` standalone containers do not define a Docker container `HEALTHCHECK`; readiness was verified directly via `pg_isready` and `redis-cli PING`.)

---

### Final Recovery Verdict

- **Recovery Steps 2B–2E Verdict:** **PASS** *(containment and isolated test infrastructure restored; earlier Step 2A `byos-outbound-worker` termination remains recorded as `ExitCode=137` on stale `2026-10-18` image `sha256:74d5aa07a62f...`)*.

| Check | Status |
|---|---|
| Step 2B: mail-container containment | **PASS** |
| Step 2B: SMTP listener verification | **PASS** |
| Step 2B: unrelated container verification | **PASS** |
| Step 2C: disposable PostgreSQL startup | **PASS** |
| Step 2C: disposable Redis startup | **PASS** |
| Step 2D: isolated database verification | **PASS** |
| Step 2D: least-privilege role verification | **PASS** |
| Step 2E: Redis verification | **PASS** |

- **Start Timestamp (Steps 0 / 2B–2E):** `2026-12-08T15:29:37.6236759+06:00`
- **Completion Timestamp:** `2026-12-08T15:33:25.8914699+06:00`
- **Failed / Incomplete Commands:** Negative RBAC verification commands (`SELECT 1 FROM root_secrets LIMIT 0;` and `SELECT 1 FROM message_metadata LIMIT 0;`) exited non-zero as expected due to `ERROR: permission denied`. Neither `byos_relb_pg` nor `byos_relb_redis` has a container-level Docker `HEALTHCHECK`; runtime readiness was verified via `pg_isready` (`accepting connections`) and `redis-cli PING` (`PONG`).
- **Preservation Confirmations:** `byos-outbound-worker` (`1702eb9f77e0...`) remains `exited` with `ExitCode=137`; production `byos-postgres`/`byos-redis` and stopped `byos-api`/`byos-mail-router` were not modified; no volumes or containers were deleted or recreated; no real email was sent; git `HEAD` (`9c088431020e2ef7abcdb25c6cf514866cbd8c76`) and `git status --short` match Step 0 identically (except appending to this report).
- **Phase B Boundary:** **C6.9.7.11 Phase B has NOT started** (image rebuild, ephemeral mock SMTP, drill worker, and Tests A–F remain unstarted pending fresh explicit Phase B approval).

---

## Phase B: Rebuild and Runtime Verification Results

- **Execution Date:** `2026-12-27` (`21:58`–`22:11 +06:00`)
- **Commit Verified:** `adf11b3b1ea3e31b1fa270b9c1593b4e16c6a032` (`main`)

### 1. Executive Verdict: **PASS**

The rebuilt `byos-email-outbound-worker:latest` image (`sha256:dd2f13c75178ea23ffc7c72a519dffdcd01d281cc2b75307c404b12089ef3783`) handled Docker `SIGTERM` directly on PID 1 (`./byos-outbound-worker` as non-root `nobody`), passed all isolated runtime shutdown drills (**Tests A–F**) cleanly (`ExitCode = 0`, `OOMKilled = false`, zero `SIGKILL` escalation), passed `cargo check --locked` and all `98/98` tests (`10/10` C6.9.7.10 shutdown tests) against `byos_test_isolation` with `outbound_worker_login`, and preserved container/database/port isolation. *(Does not assert production deployment readiness; production `byos-outbound-worker` container remains stopped and untouched.)*

### 2. Revalidation & Re-containment Before Rebuild

- After Docker Desktop started on `2026-12-27T22:00+06:00`, all 5 previously created mail-profile containers became active (`byos-inbound-bridge`, `byos-outbound-worker` on stale `sha256:74d5aa07a62f...`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`) while `byos-postgres` (`1 delivered`, `0` active leases, `0` scheduled rows), `byos-redis`, `byos_relb_pg` (`172.17.0.3`, `0` rows), and `byos_relb_redis` (`172.17.0.2`, `PONG`, `DBSIZE=0`) were online.
- All 5 mail containers were stopped prior to Phase B rebuild (`byos-inbound-bridge` `0`, `byos-postfix` `143`, `byos-mailpit` `0`, `byos-rspamd` `0`, stale `byos-outbound-worker` `137`), and `Get-NetTCPConnection` verified zero listeners on TCP `25`, `587`, `1025`, `2525`, `8025`, `8085`.

### 3. Exact Image Build Evidence

```text
docker compose -f infra/docker-compose.yml --profile mail build outbound-worker
...
#16 142.7 warning: `byos-outbound-worker` (bin "byos-outbound-worker") generated 3 warnings
#16 142.7     Finished `release` profile [optimized] target(s) in 2m 22s
...
#21 naming to docker.io/library/byos-email-outbound-worker:latest done
 Image byos-email-outbound-worker Built
BUILD_EXIT_CODE=0
2026-12-27T22:04:30.2386500+06:00
Id=sha256:dd2f13c75178ea23ffc7c72a519dffdcd01d281cc2b75307c404b12089ef3783 Created=2026-12-27T16:04:26.36392839Z Cmd=["./byos-outbound-worker"] WorkingDir=/app
```

- Image `.Config`: `{"ExposedPorts":{"8086/tcp":{}},"Env":["PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"],"Cmd":["./byos-outbound-worker"],"WorkingDir":"/app",...}` (`Entrypoint` and `StopSignal` unset at image level; `CMD` runs directly in exec form as PID 1).

### 4. Exact Docker Signal, Security & Runtime Configuration

- Ephemeral drill container `byos-c69711-worker-drill`: `--network bridge --user 65534:65534 --read-only --tmpfs /tmp --cap-drop ALL --stop-signal SIGTERM --stop-timeout 30` (Test A) / `15` (Tests B–D).
- `docker top` confirmed PID 1 (`./byos-outbound-worker`, `UID=nobody`, `lease_owner=<cid>:1:...`).
- Isolated env keys: `DATABASE_URL` (`outbound_worker_login` on `172.17.0.3:5432/byos_test_isolation`), `REDIS_ADDR=172.17.0.2:6379`, `POSTFIX_ADDR` (Test A: `127.0.0.1:1`; Tests B–D: `172.17.0.5:2525` ephemeral `byos-c69711-smtp-mock` with zero `-p` host ports), `BYOS_API_ADDR=127.0.0.1:1`, synthetic random `OUTBOUND_DELIVERY_SK_B64` / `BYOS_DKIM_DEK_B64` (zero `/run/secrets` mounts, zero `OUTBOUND_WORKER_DB_PASSWORD_FILE`).

### 5. Runtime Test Results & Shutdown Timing Measurements

| Test | Setup | Signal & Stop Timeout | Elapsed (Signal -> Exit) | Exit Code / `OOMKilled` | Result |
|------|-------|-----------------------|--------------------------|-------------------------|--------|
| **Test A** (Idle shutdown) | Empty `byos_test_isolation`, `POLL_INTERVAL_MS=10000`, `SHUTDOWN_TIMEOUT_SECS=25` | `SIGTERM`, `-t 30` | `302 ms` | `0` / `false` | **PASS** |
| **Test B** (Claimed unstarted batch) | 2 seeded rows (`OUTBOUND_BATCH_SIZE=2`), mock `batch250` (`2.5s` delay after item-1 `.`), `SHUTDOWN_TIMEOUT_SECS=5` | `SIGTERM`, `-t 15` | `9460 ms` *(incl. ~7s 4x dummy `BYOS_API_ADDR=127.0.0.1:1` retry)* | `0` / `false` | **PASS** |
| **Test C** (Pre-terminator hang) | 1 seeded row, mock `hangdata` (pauses before `354`), `SHUTDOWN_TIMEOUT_SECS=2` | `SIGTERM`, `-t 15` | `2329 ms` | `0` / `false` | **PASS** |
| **Test D** (Post-terminator `outcome_unknown`) | 1 seeded row, mock `hangdot` (holds after `.\r\n`), `SHUTDOWN_TIMEOUT_SECS=2` + fresh recheck worker | `SIGTERM`, `-t 15` | `2365 ms` (recheck: `0`) | `0` / `false` | **PASS** |
| **Test E** (PID 1 exit & logs) | Inspected `docker top`, `ExitCode`, `OOMKilled`, clean exit logs across A–D | `SIGTERM` | `< stop_timeout` (0 SIGKILLs) | `0` / `false` | **PASS** |
| **Test F** (Post-drill isolation) | Drill containers/scratch removed, DB & Redis & ports & live Compose services inspected | N/A | N/A | N/A | **PASS** |

#### Raw Evidence — Test A
```text
UID                 PID                 PPID                CMD
nobody              20560               20534               ./byos-outbound-worker
TEST_A stop_cmd_rc=0 elapsed_ms=302 State=exited ExitCode=0 OOMKilled=false Started=2026-12-27T16:06:49.945459821Z Finished=2026-12-27T16:06:51.217038514Z
2026-12-27T16:06:51.213515Z  INFO byos_outbound_worker: shutdown signal received: initiating graceful shutdown signal=Sigterm shutdown_timeout_secs=25
2026-12-27T16:06:51.213525Z  INFO byos_outbound_worker: shutdown signal received while idle, terminating outbound-worker cleanly
2026-12-27T16:06:51.213594Z  INFO byos_outbound_worker: outbound-worker exited cleanly
```

#### Raw Evidence — Test B
```text
--- DB STATE BEFORE STOP ---
 outbox_seq |   status   | attempts |      smtp_phase      | leased 
------------+------------+----------+----------------------+--------
          1 | processing |        0 | terminator_in_flight | t
          2 | processing |        0 | claimed              | t

TEST_B stop_cmd_rc=0 elapsed_ms=9460 State=exited ExitCode=0 OOMKilled=false
2026-12-27T16:07:09.230477Z  INFO byos_outbound_worker: shutdown signal received: initiating graceful shutdown signal=Sigterm shutdown_timeout_secs=5
2026-12-27T16:07:09.230534Z  INFO byos_outbound_worker: shutdown requested while SMTP delivery active; enforcing bounded completion deadline queue_id=49989975-83e4-4e32-95a5-b09de4549756 delivery_id=3c46aab9-dfd2-4cd7-bbdc-5ad3a7480922 remaining_ms=4999 terminator_in_flight=true
...
2026-12-27T16:07:18.356327Z  INFO byos_outbound_worker: shutdown requested mid-batch; released remaining unstarted claims batch_total=2 processed=1 released=1 remaining=1 lease_owner=c5f2a7227dd0:1:b1f25861beb04d36abd7641ed8b82f41
2026-12-27T16:07:18.356427Z  INFO byos_outbound_worker: outbound-worker exited cleanly
--- MOCK SMTP LOGS ---
2026-12-27T16:07:08.832108841Z CONN_1_SAW_TERMINATOR
2026-12-27T16:07:11.334026844Z CONN_1_SENT_250
2026-12-27T16:07:11.334363185Z CONN_1_QUIT
--- DB STATE AFTER STOP ---
 outbox_seq |  status   | attempts |   smtp_phase    | lease_cleared | owner_cleared | claimed_cleared | exp_cleared 
------------+-----------+----------+-----------------+---------------+---------------+-----------------+-------------
          1 | delivered |        1 | accepted_by_mta | t             | f             | f               | t
          2 | pending   |        0 |                 | t             | t             | t               | t
```

#### Raw Evidence — Test C
```text
--- DB STATE BEFORE STOP ---
 outbox_seq |   status   | attempts | smtp_phase | leased 
------------+------------+----------+------------+--------
          1 | processing |        0 | pre_data   | t

TEST_C stop_cmd_rc=0 elapsed_ms=2329 State=exited ExitCode=0 OOMKilled=false
2026-12-27T16:07:35.183128Z  INFO byos_outbound_worker: shutdown requested while SMTP delivery active; enforcing bounded completion deadline queue_id=80cab73d-87ce-490f-93df-b9d28713166d delivery_id=97677e64-69d9-41d2-8da4-0c4fd400f1dc remaining_ms=1999 terminator_in_flight=false
2026-12-27T16:07:37.181955Z  WARN byos_outbound_worker: shutdown grace deadline reached while SMTP future active; aborting wait queue_id=80cab73d-87ce-490f-93df-b9d28713166d delivery_id=97677e64-69d9-41d2-8da4-0c4fd400f1dc terminator_in_flight=false
2026-12-27T16:07:37.182187Z  INFO byos_outbound_worker: shutdown deadline expired before DATA terminator; socket closed cleanly and releasing claim to pending queue_id=80cab73d-87ce-490f-93df-b9d28713166d delivery_id=97677e64-69d9-41d2-8da4-0c4fd400f1dc smtp_phase="pre_data"
2026-12-27T16:07:37.185948Z  INFO byos_outbound_worker: outbound-worker exited cleanly
--- MOCK SMTP LOGS ---
2026-12-27T16:07:34.706155961Z CONN_1_PAUSED_ON_DATA_BEFORE_354
2026-12-27T16:07:37.18227152Z CONN_1_EOF_BEFORE_TERMINATOR err=EOF
--- DB STATE AFTER STOP ---
 outbox_seq | status  | attempts | smtp_phase |        last_error        | lease_cleared 
------------+---------+----------+------------+--------------------------+---------------
          1 | pending |        0 |            | worker_shutdown_pre_data | t
 dl_cnt = 0
```

#### Raw Evidence — Test D
```text
--- DB STATE BEFORE STOP ---
 outbox_seq |   status   | attempts |      smtp_phase      | leased 
------------+------------+----------+----------------------+--------
          1 | processing |        0 | terminator_in_flight | t

TEST_D stop_cmd_rc=0 elapsed_ms=2365 State=exited ExitCode=0 OOMKilled=false
2026-12-27T16:07:57.057018Z  WARN byos_outbound_worker: shutdown deadline expired with terminator_in_flight; marking outcome_unknown to prevent duplicate send queue_id=8cfe7386-7a99-4676-989d-5991942229de delivery_id=1d5047a1-59f0-47cb-b5cf-a75ca3570e6f
2026-12-27T16:07:57.064635Z  INFO byos_outbound_worker: outbound-worker exited cleanly
--- DB STATE AFTER STOP ---
 outbox_seq |     status      | attempts |      smtp_phase      |                             last_error                              | lease_cleared 
------------+-----------------+----------+----------------------+---------------------------------------------------------------------+---------------
          1 | outcome_unknown |        1 | terminator_in_flight | shutdown deadline expired while awaiting post-terminator SMTP reply | t
delivery_log: outcome_unknown = 1 | outbound_reservations: consumed = 1
--- RECHECK WORKER EXIT ---
State=exited ExitCode=0 (MOCK SMTP LOGS show only CONN_1; 0 resend attempts)
```

### 6. Post-Drill Database & Container Containment Evidence (Test F)

- Temporary drill helpers (`scratch/c69711_mock_smtp*`, `scratch/c69711_seed/`) and all `byos-c69711-*` containers were removed.
- Post-drill DB & Redis verification:
  - `byos_test_isolation`: `outbound_queue = 0`, `outbound_reservations = 0`, `delivery_log = 0` (`4` pre-existing `Test Org` rows from prior C6.9.7.10 runs; `0` `C69711 Drill` rows).
  - `byos_relb_redis`: `DBSIZE = 16` (ephemeral `rate_limits` TTL counters from Tests B–D; zero production impact).
  - `byos-postgres` (`byos`): `outbound_queue` unchanged (`delivered = 1`).
- Container & port containment verification:
  - `byos-outbound-worker` (`1702eb9f77e0...`) remains `Exited (137)` on old image `74d5aa07a62f` (never restarted or replaced); `byos-inbound-bridge`, `byos-postfix`, `byos-mailpit`, and `byos-rspamd` remain `Exited`.
  - `Get-NetTCPConnection` on TCP `25`, `587`, `1025`, `2525`, `8025`, `8085` returned empty (all closed).
  - `byos-api` retains `JANITOR_INTERVAL=0` and `STORAGE_HEALTH_INTERVAL=0`.

### 7. Regression & Toolchain Verification

1. **Binary `cargo check --locked`:** Exited `0` in `1.08s` (`3` pre-existing warnings, `0` new warnings).
2. **Targeted C6.9.7.10 tests (`c69710`):** `10 passed; 0 failed` in `15.16s` (`byos_test_isolation`, `outbound_worker_login`).
3. **Complete 98-test suite (`cargo test --locked --manifest-path services/outbound-worker/Cargo.toml -- -q`):**
   ```text
   test result: ok. 98 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out; finished in 95.61s
   ```
   Matches C6.9.7.10 baseline (`98 passed; 0 failed`, zero regressions).

### 8. Failures, Deviations & Limitations

- **`cargo fmt --check` unavailable:** `rustlang/rust:nightly-slim` lacks `rustfmt` (`error: 'cargo-fmt' is not installed for the toolchain 'nightly-2026-10-31-x86_64-unknown-linux-gnu'`); toolchain not modified per instructions.
- **Pre-existing C6.4/A.2 log lines:** New C6.9.7.10 shutdown/release log lines omit recipient PII, keys, credentials, and `lease_token`, while pre-existing `record_delivered_leased` and `record_outcome_unknown_leased` log `recipient=` when settling delivered/ambiguous deliveries.
- **Test B duration (`9460ms`):** Included ~7s of 4x `notify_scheduled_complete` HTTP backoff retries to dummy `BYOS_API_ADDR=127.0.0.1:1` after `250 OK` (no effect on graceful shutdown or `-t 15` compliance).

### 9. Remaining Work

- Re-creating the Compose `byos-outbound-worker` container with the newly built `sha256:dd2f13c75178...` image (and staging `byos-api`/`byos-mail-router` or `--profile mail` runtime stack) remains outside Phase B and requires separate explicit deployment authorization.
- Running `cargo fmt --check --manifest-path services/outbound-worker/Cargo.toml` on a toolchain with `rustfmt` installed.





