# C6.9.7.9K Persistent Mail-Stack Containment Architecture Audit

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9K (Read-Only Architecture & Remediation Design)  
**Scope:** Complete read-only audit of `infra/docker-compose.yml`, `start_dev.ps1`, `start_dev.bat`, and `services/outbound-worker/src/main.rs` + `Dockerfile.rust`. Zero files modified; zero containers started/stopped.

---

## 1. Docker Compose Service Classification & Dependency Graph (`infra/docker-compose.yml`, 19 Services)

No `links:`, `network_mode:`, `volumes_from:`, or `profiles:` directives exist in `infra/docker-compose.yml`.

### Service Classification
- **Core Application & Infrastructure (9 services — unprofiled default):**
  - `postgres` (`byos-postgres`), `redis` (`byos-redis`), `minio` (`byos-minio`)
  - `storage-worker` (`byos-storage-worker`, single-instance constraint) -> `depends_on`: `minio` (healthy), `minio-init` (completed), `postgres` (healthy), `migrate` (completed)
  - `crypto-worker` (`byos-crypto-worker`) -> no `depends_on`
  - `api` (`byos-api`) -> `depends_on`: `postgres` (healthy), `migrate` (completed), `redis` (healthy), `minio` (healthy) *(env refs `POSTFIX_ADDR`/`RSPAMD_ADDR` are non-blocking at startup)*
  - `mail-router` (`byos-mail-router`) -> `depends_on`: `postgres` (healthy), `migrate` (completed), `redis` (healthy), `storage-worker` (started), `crypto-worker` (started) *(HTTP `:8081`/`:8082` only; zero SMTP listeners or queue consumers)*
  - `webmail` (`byos-webmail`) -> `depends_on`: `api` (started)
  - `control-plane` (`byos-control-plane`) -> `depends_on`: `api` (started)
- **One-Shot Initialization & Migration Jobs (2 services — unprofiled default, `restart: "no"`):**
  - `migrate` (`byos-migrate`) -> `depends_on`: `postgres` (healthy)
  - `minio-init` (`byos-minio-init`) -> `depends_on`: `minio` (healthy)
- **Optional Mail-Processing Services (5 services — proposed `profiles: ["mail"]`):**
  - `inbound-bridge` (`byos-inbound-bridge`, `0.0.0.0:25->25`, `127.0.0.1:8085`) -> `depends_on`: `mail-router` (started), `rspamd` (healthy)
  - `outbound-worker` (`byos-outbound-worker`) -> `depends_on`: `postgres` (healthy), `migrate` (completed), `crypto-worker` (started)
  - `postfix` (`byos-postfix`, `127.0.0.1:2525->587`) -> no `depends_on` (`POSTFIX_RELAYHOST` defaults to `[mailpit]:1025`)
  - `mailpit` (`byos-mailpit`, `127.0.0.1:1025`, `127.0.0.1:8025`) -> no `depends_on`
  - `rspamd` (`byos-rspamd`, `expose: 11333, 11334`) -> no `depends_on`
- **Administrative / Support / Public Site Services (3 services — unprofiled or optional `admin`/`full`):**
  - `admin-api` (`byos-admin-api`, `127.0.0.1:8087`) -> `depends_on`: `postgres` (healthy), `migrate` (completed)
  - `support-crm` (`byos-support-crm`, `127.0.0.1:3003`) -> `depends_on`: `admin-api` (started)
  - `public-site` (`byos-public-site`, `127.0.0.1:3002`) -> `depends_on`: `control-plane` (started)

### Dependency Graph & Cross-Profile Conflict Check
```mermaid
flowchart LR
  postgres --> migrate
  minio --> minio_init["minio-init"]
  postgres --> api
  redis --> api
  minio --> api
  migrate --> api
  postgres --> storage_worker["storage-worker"]
  minio --> storage_worker
  minio_init --> storage_worker
  migrate --> storage_worker
  postgres --> mail_router["mail-router (HTTP only)"]
  redis --> mail_router
  storage_worker --> mail_router
  crypto_worker["crypto-worker"] --> mail_router
  api --> webmail
  api --> control_plane["control-plane"]
  control_plane --> public_site["public-site"]
  postgres --> admin_api["admin-api"]
  admin_api --> support_crm["support-crm"]

  subgraph mail_profile["Proposed Profile: mail (Opt-In Only)"]
    inbound_bridge["inbound-bridge (:25)"]
    outbound_worker["outbound-worker"]
    postfix["postfix (:2525)"]
    mailpit["mailpit (:1025/:8025)"]
    rspamd["rspamd"]
  end

  mail_router --> inbound_bridge
  rspamd --> inbound_bridge
  postgres --> outbound_worker
  migrate --> outbound_worker
  crypto_worker --> outbound_worker
```
- **Zero cross-profile conflicts:** No Core, Init, or Admin/Support service `depends_on` any of the 5 mail-processing services. Moving the 5 mail-processing services to `profiles: ["mail"]` leaves Core completely self-contained, while `--profile mail` cleanly pulls in their Core upstream dependencies (`mail-router`, `crypto-worker`, `postgres`, `migrate`).

---

## 2. `start_dev.ps1` & `start_dev.bat` Audit

- **`start_dev.ps1:124` (`-DockerOnly`):** Executes `docker compose -f infra/docker-compose.yml up -d` — project-wide `up` that starts every unprofiled Compose service (currently all 19 services including all 5 mail processors).
- **`start_dev.ps1:131` (default dev flow):** Explicitly lists all 5 mail processors in `docker compose -f infra/docker-compose.yml up -d postgres redis minio api mail-router storage-worker crypto-worker outbound-worker inbound-bridge postfix rspamd minio-init mailpit`. Notably, explicitly naming a service on `docker compose up` bypasses profile exclusion and starts it anyway unless removed from that command.
- **`start_dev.ps1:166, 295`:** Unconditionally prints `Mailpit: http://127.0.0.1:8025`.
- **`start_dev.bat:3`:** Invokes `start_dev.ps1 %*`.
- **Previous full-stack activation correlation:** All 18 active Compose services (including `restart: "no"` jobs `byos-migrate` and `byos-minio-init`) started within `2026-12-07T14:15:42Z–14:15:53Z`. Because every container has `RestartPolicy=no`, Docker Engine alone does not auto-start stopped/`no` containers; only a project-wide `docker compose up -d` (such as `start_dev.ps1 -DockerOnly`, `start_dev.ps1`, or Docker Desktop Compose stack start) starts all services together.

---

## 3. Proposed Explicit Opt-In Startup Model & Implementation Targets

1. **`infra/docker-compose.yml` (mail isolation):**
   - Add `profiles: ["mail"]` to `inbound-bridge`, `outbound-worker`, `postfix`, `mailpit`, and `rspamd`.
   - Keep `postgres`, `redis`, `minio`, `minio-init`, `migrate`, `api`, `mail-router`, `storage-worker`, `crypto-worker`, `admin-api`, `control-plane`, `webmail`, `public-site`, `support-crm` in the default (unprofiled) set so MinIO and HTTP-only `mail-router` stay available with zero SMTP listeners.
2. **`start_dev.ps1` (opt-in `-WithMail`):**
   - Add `[switch]$WithMail` (default `$false`).
   - Require explicit `-WithMail` (plus visible `[WARNING] Mail stack enabled (SMTP port 25 active)` banner) before passing `--profile mail` or naming `inbound-bridge outbound-worker postfix rspamd mailpit`.
   - Default `-DockerOnly` (`docker compose -f infra/docker-compose.yml up -d`) and default dev service list (`postgres redis minio api mail-router storage-worker crypto-worker minio-init`) start Core only.
   - Gate the `Mailpit: http://127.0.0.1:8025` summary line on `$WithMail`.

---

## 4. `outbound-worker` Shutdown & Reservation Audit

- **Root Cause of Observed `ExitCode=137` (`C6.9.7.9F` & `C6.9.7.9J`):**
  - The stopped `byos-outbound-worker` container runs stale image `sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075`, built on **`2026-10-18T14:21:09Z`**, predating the current SIGTERM handler in `services/outbound-worker/src/main.rs:702-727, 811-849` (evidenced by missing `lease_owner=`, `lease_ttl=`, `renew_interval=`, and `"shutdown signal ... received"` in container logs).
- **Current Source Assessment (`services/outbound-worker/src/main.rs` & `Dockerfile.rust`):**
  - **PID 1 & idle polling:** `Dockerfile.rust:16` uses `CMD ["./byos-outbound-worker"]` (exec form delivers SIGTERM directly to PID 1). `tokio::select!` (`main.rs:840-846`) cancels the `5000ms` idle sleep immediately when `wait_for_shutdown()` (`711-727`) notifies `shutdown_notify`.
  - **Residual source gaps:** (a) `poll_scheduled()` (`line 834`) does not check `SHUTDOWN_REQUESTED` inside its loop; (b) `for item in items` inside `poll_once_with_config()` (`lines 3869-3872`) does not stop processing remaining claimed items on `SHUTDOWN_REQUESTED` or enforce `SHUTDOWN_TIMEOUT_SECS: "25"` (`stop_grace_period: 30s`); (c) `outbound_reservations` + lease-based `outbound_queue` (`lease_expires_at` / `reap_stale_and_expired`) prevent reservation balance corruption on `137`, though clean mid-batch yield prevents unnecessary `terminator_in_flight` timeouts.
- **Separate Remediation Proposal:** Rebuild `outbound-worker` only during an approved mail-profile verification milestone, and add `SHUTDOWN_REQUESTED` + timeout guards around `poll_scheduled` and `for item in items` in `services/outbound-worker/src/main.rs`.

---

## 5. Compatibility Risks & Test Plan (Future Implementation)

- **Compatibility Risks:** Operators expecting Mailpit on `:8025` or SMTP `:25` during `start_dev.ps1` must explicitly pass `-WithMail`; `scripts/smoke.ps1` / E2E mail scripts in `tests/` that require `mailpit`/`postfix` must pass `--profile mail`.

### Validation Matrix
| Scenario | Command / Trigger | Expected Result |
|---|---|---|
| Rendered default Compose | `docker compose -f infra/docker-compose.yml config --services` | Lists 14 Core/Admin/Init services; excludes `inbound-bridge`, `outbound-worker`, `postfix`, `mailpit`, `rspamd` |
| Rendered `--profile mail` Compose | `docker compose -f infra/docker-compose.yml --profile mail config --services` | Lists all 19 services including the 5 `mail` profile services |
| Default `start_dev.ps1` | `.\start_dev.ps1 -NoTunnel` (or `-DockerOnly`) | All 5 mail processors remain `exited`; ports `25/1025/2525/8025/8085` closed |
| Explicit `-WithMail` opt-in | `.\start_dev.ps1 -WithMail -NoTunnel` | Only the intended `mail` profile services activate |
| API-only startup | `docker compose up -d --no-deps api` | No mail processors activate; `/health` reports mail services down |
| Mail-router-only startup | `docker compose up -d --no-deps mail-router` | `:8081`/`:8082` HTTP healthy; no SMTP listener or queue consumers |
| Docker Desktop / Core restart | `docker compose up -d` | Mail processors excluded; exactly 1 `byos-storage-worker` instance |
| Explicit mail shutdown | Rebuilt `outbound-worker` + `docker stop --time 30` | Exits `0` cleanly (`shutdown signal Sigterm received`) instead of `137` |

**Exact Future Implementation Files:** `infra/docker-compose.yml`, `start_dev.ps1` (and separately `services/outbound-worker/src/main.rs` + rebuilt `outbound-worker` image).

Stopped after design report. Requesting explicit approval before modifying `infra/docker-compose.yml`, `start_dev.ps1`, or worker source code.
