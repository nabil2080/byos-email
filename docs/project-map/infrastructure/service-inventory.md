# Infrastructure Service Inventory

## Service groups

| Component | Repository implementation/configuration | Configured role and dependencies | Status/evidence boundary |
|---|---|---|---|
| Customer API | `services/api`, `services/api/Dockerfile` | HTTP API; PostgreSQL, Redis, mail/storage/crypto service endpoints and file-backed keys/configuration. Compose publishes loopback host port `18080`. | `IMPLEMENTED_VERIFICATION_STALE`; source and historical API tests/reports exist. Current stack was not queried. |
| Admin API | `services/admin-api`, Dockerfile | Privileged support/customer operations; PostgreSQL support role config; Support CRM client. | `IMPLEMENTED_VERIFICATION_STALE` for admin API scope; current auth-to-operator journeys not exercised here. |
| Mail router | `services/mail-router` | Internal HTTP routing/persistence; PostgreSQL, Redis, crypto-worker, storage-worker. Health endpoint is on a separate configured listener. | `IMPLEMENTED_VERIFICATION_STALE`; source and integration reports exist, no current run. |
| Inbound bridge | `services/inbound-bridge` | SMTP listener; calls Rspamd and mail-router; returns SMTP permanent/temporary outcomes based on source conditions. | `IMPLEMENTED_VERIFICATION_STALE`; SMTP retry integration test and historical reports exist, not rerun. |
| Crypto worker | `services/native-crypto-worker`, `packages/crypto-core` | Rust Axum worker boundary built from native crypto package; internal key material; container exposes worker port to Compose. | `IMPLEMENTED_VERIFICATION_STALE`; historical crypto evidence exists, no current runtime query. |
| Storage worker | `services/storage-worker` | Go object operations; PostgreSQL routing lookup, MinIO/provider access, storage key and capability configuration. | Worker source is present. Worker DB identity in current local DB is separately `BLOCKED` in status because provisioning/secret prerequisite is absent/unknown; no current database access. |
| Outbound worker | `services/outbound-worker`, Rust Dockerfile | Polls outbound work; PostgreSQL, Redis, crypto boundary, Postfix/SMTP relay; graceful SIGTERM settings in Compose. | `IMPLEMENTED_VERIFICATION_STALE`; C6.9.7.11 records historical shutdown drills; no current runtime run. |
| PostgreSQL/migration tool | `infra/postgres`, `tools/byos-migrate` | Persistent metadata DB, schema migrations, archive volume. | Migration code/config is present; current persistent schema and ACL state are unknown. |
| Redis | Compose and `infra/redis` | Rate limit, queue/event, and short-lived operational state. | Config present; current process/data not inspected. |
| MinIO | Compose and `infra/minio` | Local object provider; one-shot bucket initialization. | Config present; current bucket/volume state not inspected. |
| Postfix, Rspamd, Mailpit | Compose `mail` profile; `infra/postfix`, `infra/rspamd` | Local SMTP relay/submission, spam checks, and development sink. | Development profile configuration exists; no current delivery flow was run. |
| Product app containers | app Dockerfiles | Control Panel, Webmail, public site, and Support CRM; call API/Admin API endpoints via Compose service names. | Separate frontend product docs; Compose presence does not prove app/API compatibility. |

## Native crypto and crypto-worker distinction

`services/native-crypto-worker/Dockerfile` builds the Rust crypto-worker binary from `packages/crypto-core`; `services/outbound-worker/Dockerfile.rust` builds the outbound worker separately. `packages/crypto` and `packages/storage` are shared code packages, not independent Compose services. Do not count a library or test helper as an additional running container.

## Background and scheduled work

The repository contains a dedicated outbound polling worker and service-level queue/scheduled-message logic. Other maintenance/scheduled actions are in API handlers/jobs (for example janitor and scheduled-message code) and are not separate Compose services in the inspected canonical file. No independent scheduler container was established by the Compose inventory.

## Historical evidence links

- `docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md` — historical mail-profile/MinIO containment review.
- `docs/c692_gate_b_deployment_runtime_verification_c6_9_7_9.md` — historical scoped runtime deployment exercise.
- `docs/c692_postgres_controlled_startup_recovery_report.md` and `docs/c692_redis_controlled_startup_recovery_report.md` — historical service recovery evidence.
- `docs/c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md` — historical outbound worker shutdown exercise.
- C6.9.7.13–15 docs — storage routing and worker DB identity source/runtime evidence with stated limits.
