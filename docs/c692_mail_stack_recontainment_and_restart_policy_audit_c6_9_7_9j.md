# C6.9.7.9J Mail-Stack Recontainment & Restart Policy Audit

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9J  
**Result:** **PASS** (All five mail-processing containers stopped cleanly within Docker's 60s stop operation, SMTP ports `25/1025/2525/8025/8085` closed, `storage-worker` single-instance & `api` worker guards preserved, and restart root cause audited without editing Compose, policies, DB, ACLs, or Git state).

---

## 1. Stopped Target Containers, States & Shutdown Behavior

| Container | Container ID | Image ID | Pre-Stop (`StartedAt`) | `docker stop --time 60` Exit | Post-Stop State / ExitCode |
|---|---|---|---|---|---|
| `byos-inbound-bridge` | `f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb` | `sha256:557b296beccd8c8f0f28f8675ea515e411a438da25fe8c8a910eba54d20aff34` | `running` (`2026-12-07T14:15:53Z`) | `0` | `exited` (`ExitCode=0`) |
| `byos-outbound-worker` | `1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a` | `sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075` | `running` (`2026-12-07T14:15:52Z`) | `0` | `exited` (`ExitCode=137` after 60s SIGTERM grace timeout) |
| `byos-postfix` | `aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7` | `sha256:aafc772384232497bed875e1eb66b4d3e54ba1ebc86e2e185a6dc1dbc48182ef` | `running` (`2026-12-07T14:15:45Z`) | `0` | `exited` (`ExitCode=143`) |
| `byos-mailpit` | `1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc` | `sha256:74d609a42ec279aa63c6b4622a6fa9b5408d1ad5b1d76a1c4be40a265ce0863d` | `running` (`2026-12-07T14:15:46Z`) | `0` | `exited` (`ExitCode=0`) |
| `byos-rspamd` | `2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245` | `sha256:d906df0e19616642dfb704d4e346b33c23e18f4bec3510be41600f5f18e4570e` | `running` (`2026-12-07T14:15:47Z`) | `0` | `exited` (`ExitCode=0`) |

*(Shutdown note: `byos-outbound-worker` did not exit on SIGTERM within 60s because its 5000ms poller loop lacks a graceful SIGTERM handler, so Docker ended it at the 60s grace timeout (`ExitCode=137`, `docker stop` exit `0`). No force-kill outside `docker stop --time 60` was used.)*

---

## 2. Read-Only Queue & In-Flight Findings

```text
      tbl       |  status   | count 
----------------+-----------+-------
 outbound_queue | delivered |     1
          tbl          |  status  | count 
-----------------------+----------+-------
 outbound_reservations | consumed |    12
 tbl | status | count 
-----+--------+-------
(0 rows) [scheduled_messages]
```
- `byos-outbound-worker` logs confirmed `found 0 pending completed rows` on all ticks (`14:15:52`, `14:20:52`, `14:25:53`). Zero pending outbound, scheduled, or inbound mail work existed during the 15-minute active window.

---

## 3. Restart Policy Audit & Root Cause Analysis

- **Docker Container Restart Policies (`docker inspect`):** Every `byos-*` container (all 19 containers, including the 5 targets) has `RestartPolicy = {"MaximumRetryCount":0,"Name":"no"}` (`restart=no:0`).
- **`infra/docker-compose.yml` `restart:` settings:** Only `migrate` (line 46) and `minio-init` (line 141) specify `restart: "no"`; all other services omit `restart:` (defaulting to `"no"`).
- **Windows Scheduled Tasks:** `Get-ScheduledTask` matching `byos|docker|mail` returned zero tasks.
- **Why all 18 Compose services started at `2026-12-07T14:15:42Z–14:15:53Z`:**
  - Notice that even previously `Exited` one-shot/stopped containers (`byos-migrate`, `byos-minio-init`, `byos-public-site`, `byos-outbound-worker`, `byos-inbound-bridge`, `byos-postfix`, `byos-mailpit`, `byos-rspamd`, plus `byos_relb_pg` and `byos_relb_redis`) started in `depends_on` order over an 11-second window. Docker's own `no:0` restart policy **never** starts stopped/one-shot containers.
  - This behavior occurs when a project-wide `docker compose up -d` (such as Docker Desktop Compose stack start/restore on restart or `start_dev.ps1:124,131` / `start_dev.bat`) runs across the whole `byos-email` Compose file.
- **Recommended Persistent Containment Strategy (Pending Separate Approval):**
  1. Assign `profiles: ["mail"]` to `inbound-bridge`, `outbound-worker`, `postfix`, `mailpit`, and `rspamd` in `infra/docker-compose.yml` so default `docker compose up -d` or Docker Desktop Compose stack launches never activate SMTP/MTA listeners without explicit `--profile mail`.
  2. Update `start_dev.ps1` / `start_dev.bat` to exclude mail-stack services unless an explicit opt-in switch (e.g. `-WithMailStack`) is passed.
  3. Add graceful `SIGTERM` handling to `byos-outbound-worker` in a future code change so `docker stop` exits cleanly (`0` instead of `137`).

---

## 4. Post-Stop Port Verification & Preserved Services

```text
=== POST-STOP HOST PORTS ===
LocalAddress LocalPort OwningProcess
------------ --------- -------------
127.0.0.1         3000         10152
127.0.0.1         3001         10152
127.0.0.1         5432         10152
127.0.0.1         6379         10152
127.0.0.1         8087         10152
127.0.0.1         9000         10152
127.0.0.1         9001         10152
127.0.0.1        18080         10152
```
- **Closed mail/SMTP ports:** `25`, `465`, `587`, `1025`, `2525`, `8025`, `8085` all closed.
- **Preserved running services:** `byos-api` (`394ecb348219`, `127.0.0.1:18080`, `API_JANITOR=0`, `API_STORAGE_HEALTH=0`), `byos-mail-router` (`5885b1201a0e`, `healthy`), `byos-crypto-worker` (`d2a8466d6ddd`, `healthy`), `byos-storage-worker` (`711f14e1f301`, `healthy`, `storage_worker_count=1`), `byos-minio` (`227c39d14808`, `healthy`), `byos-postgres` (`72e2b4cee994`, `healthy`), `byos-redis` (`7199c4dceb5f`, `healthy`).

Stopped after containment and reporting.
