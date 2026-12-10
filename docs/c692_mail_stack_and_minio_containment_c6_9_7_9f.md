# C6.9.7.9F Mail Stack and MinIO Containment Report

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9F (`APPROVE STOP MAIL STACK AND MINIO C6.9.7.9F`)  
**Verdict:** **PASS** (see pasted raw evidence below)

---

## 1. Exact Target Containers & Graceful Stop Results

All 7 approved targets resolved uniquely to 1 existing container each and were stopped in order via `docker stop --time 60 <verified-container-ID>` (all `docker stop` commands exited `0`, no `docker kill` issued, no replacement containers created, container IDs and image IDs preserved):

| Order | Name | Container ID | Image ID | Pre-Stop State | `docker stop` Exit | Post-Stop State / Container Exit |
|---|---|---|---|---|---|---|
| 1 | `byos-inbound-bridge` | `f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb` | `sha256:557b296beccd8c8f0f28f8675ea515e411a438da25fe8c8a910eba54d20aff34` | `running` (`25`, `8085`) | `0` | `exited` (`ExitCode=0`) |
| 2 | `byos-outbound-worker` | `1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a` | `sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075` | `running` (`8086/tcp`) | `0` | `exited` (`ExitCode=137` after 60s SIGTERM wait; 0 pending queue rows) |
| 3 | `byos-mail-router` | `a14bce40a487a468944d8c52511b4d4f198dba8991c82925ee8fd9a845a5a890` | `sha256:3569c82e3ac5b3dbec033ba89e19df1941d8a54b290c666c6d968fc8ef64d1a2` | `running` (`8081-8082/tcp`) | `0` | `exited` (`ExitCode=2`) |
| 4 | `byos-postfix` | `aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7` | `sha256:aafc772384232497bed875e1eb66b4d3e54ba1ebc86e2e185a6dc1dbc48182ef` | `running` (`127.0.0.1:2525`) | `0` | `exited` (`ExitCode=143`) |
| 5 | `byos-mailpit` | `1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc` | `sha256:74d609a42ec279aa63c6b4622a6fa9b5408d1ad5b1d76a1c4be40a265ce0863d` | `running` (`127.0.0.1:1025,8025`) | `0` | `exited` (`ExitCode=0`) |
| 6 | `byos-rspamd` | `2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245` | `sha256:d906df0e19616642dfb704d4e346b33c23e18f4bec3510be41600f5f18e4570e` | `running` (`11332-11334/tcp`) | `0` | `exited` (`ExitCode=0`) |
| 7 | `byos-minio` | `227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0` | `sha256:14cea493d9a34af32f524e538b8346cf79f3321eff8e708c1e2960462bd8936e` | `running` (`127.0.0.1:9000-9001`) | `0` | `exited` (`ExitCode=0`) |

*(Note on `byos-outbound-worker`: pre-stop `psql` showed `outbound_queue` has `1 delivered` / `0 pending` and `outbound_reservations` has `12 consumed` / `0 active`. Its process did not exit on SIGTERM within the 60s grace window, so Docker completed the `docker stop --time 60` timeout with container `ExitCode=137` and `docker stop` exit code `0`.)*

---

## 2. Raw Evidence

### Stop Execution Output
```text
=== GRACEFUL STOP IN ORDER ===
STOP byos-inbound-bridge (f399ff5592be) exit=0
STOP byos-outbound-worker (1702eb9f77e0) exit=0
STOP byos-mail-router (a14bce40a487) exit=0
STOP byos-postfix (aeb6297be7fb) exit=0
STOP byos-mailpit (1e033ca556e8) exit=0
STOP byos-rspamd (2db15b1d6278) exit=0
STOP byos-minio (227c39d14808) exit=0
```

### Post-Stop Target, API, Postgres & Redis Verification
```text
=== POST-STOP TARGET VERIFICATION ===
Name=/byos-inbound-bridge Id=f399ff5592be65069b5ed60f0c1e1c31e65b11f780706e78ef375707a33978bb Image=sha256:557b296beccd8c8f0f28f8675ea515e411a438da25fe8c8a910eba54d20aff34 Status=exited Running=false ExitCode=0 FinishedAt=2026-12-07T07:46:09.20854617Z
Name=/byos-outbound-worker Id=1702eb9f77e073402dc17f4a0b2e2b9e15a93f40dc8238a926bad9ee509a107a Image=sha256:74d5aa07a62f23770cf7aed05ea9bb42db875563b11fe10c42275d6c236d9075 Status=exited Running=false ExitCode=137 FinishedAt=2026-12-07T07:47:09.739918138Z
Name=/byos-mail-router Id=a14bce40a487a468944d8c52511b4d4f198dba8991c82925ee8fd9a845a5a890 Image=sha256:3569c82e3ac5b3dbec033ba89e19df1941d8a54b290c666c6d968fc8ef64d1a2 Status=exited Running=false ExitCode=2 FinishedAt=2026-12-07T07:47:10.072042895Z
Name=/byos-postfix Id=aeb6297be7fba64add9e9fb8c6db2911d5e8bd155703700cb27f4be3afacf1a7 Image=sha256:aafc772384232497bed875e1eb66b4d3e54ba1ebc86e2e185a6dc1dbc48182ef Status=exited Running=false ExitCode=143 FinishedAt=2026-12-07T07:47:10.380329358Z
Name=/byos-mailpit Id=1e033ca556e8f36c12ef8d3c13b17146c3e7792e2ccbb06f2a75ff44f9cc8bcc Image=sha256:74d609a42ec279aa63c6b4622a6fa9b5408d1ad5b1d76a1c4be40a265ce0863d Status=exited Running=false ExitCode=0 FinishedAt=2026-12-07T07:47:11.115080246Z
Name=/byos-rspamd Id=2db15b1d62786cad5ba0a808f0c94b43fd9a50691a7e6dd1b2beaa68d5fd4245 Image=sha256:d906df0e19616642dfb704d4e346b33c23e18f4bec3510be41600f5f18e4570e Status=exited Running=false ExitCode=0 FinishedAt=2026-12-07T07:47:11.972988517Z
Name=/byos-minio Id=227c39d14808b7eb4a9d48b19546c36fdca6bc955acabded10c8becf8601cff0 Image=sha256:14cea493d9a34af32f524e538b8346cf79f3321eff8e708c1e2960462bd8936e Status=exited Running=false ExitCode=0 FinishedAt=2026-12-07T07:47:12.290700599Z

=== API & DEPENDENCIES ===
Name=/byos-api Id=f26a08833aa72660b7175ba432026f20a629157d372bef9865d7a1d9e09f5a5c Status=exited Running=false
Name=/byos-postgres Id=72e2b4cee994633b528f6efddaa5678a1c6db5ae5068e70727408f10aa83774e Status=running Health=healthy
127.0.0.1:5432 - accepting connections
Name=/byos-redis Id=7199c4dceb5f75d419c1ba6d68dab0f1b93b50a4f3048b09a6feda36fff0c646 Status=running Health=healthy
PONG
```

### Post-Stop Host Port & Unrelated Containers/Volumes Verification
- **Stopped ports:** `25`, `1025`, `2525`, `8025`, `8085`, `9000`, `9001` are all **no longer listening**.
- **Unchanged unrelated ports:** `3000` (`byos-control-plane`), `3001` (`byos-webmail`), `5432` (`byos-postgres`), `6379` (`byos-redis`), `8087` (`byos-admin-api`).
- **Unchanged running containers:** `byos-crypto-worker`, `byos-storage-worker`, `byos-admin-api`, `byos-webmail`, `byos-postgres`, `byos-control-plane`, `byos-redis` (plus non-BYOS `boring_williamson`).
- **Preserved volumes:** `byos-email_minio-data`, `byos-email_postgres-archive`, `byos-email_postgres-data`, `byos-email_redis-data`, `byos-cargo-cache`, `byos-rust-target`, `byos-worker-target`, `byos_cargo_cache`.

```text
=== HOST PORTS POST-STOP (25,2525,1025,8025,8085,5432,6379,9000,9001,18080,8087,3000,3001) ===

LocalAddress LocalPort OwningProcess
------------ --------- -------------
127.0.0.1         3000         15560
127.0.0.1         3001         15560
127.0.0.1         5432         15560
127.0.0.1         6379         15560
127.0.0.1         8087         15560
```

**Containment complete.** `byos-api`, `byos-minio`, and `byos-mail-router` remain stopped. Requesting separate authorization for **API Stage C** (noting `JANITOR_INTERVAL` remains unmapped in `infra/docker-compose.yml` per `C6.9.7.9E`).
