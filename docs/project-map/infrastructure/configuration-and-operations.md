# Configuration, Health, and Diagnostics

## Configuration sources

- Root `.env.example` documents environment-variable names for app/database, Redis, MinIO, local SMTP, OTP, external SMTP/SMS, and backup options. Values are deliberately not copied here.
- Compose declares service-specific environment names and maps sensitive inputs through file-backed `secrets` under `infra/secrets/`. The declared filenames include API/database URLs, worker internal keys, storage key material, outbound signing keys, SMTP relay credentials, and storage-capability key material. This document does not read or reproduce file contents.
- App-specific templates include `apps/public-site/.env.example`; `apps/public-site/wrangler.toml` is a deployment descriptor. Some frontend service URLs are set directly by local Compose.
- `infra/secrets/` is a configuration directory and filename references are not evidence that all referenced files exist.

`infra/docker-compose.yml` also contains inline development defaults for some services. Treat them as local configuration, not production credentials. Do not copy them into reports or use them as evidence of production secret management. The project status register specifically notes the storage-worker DB URL file is absent and its database role requires manual provisioning; ordinary Compose startup does not create that role/secret.

## Health checks and startup gates

Compose defines checks for PostgreSQL (`pg_isready`), Redis (`redis-cli ping`), MinIO HTTP liveness, Postfix process status, Rspamd TCP listener, API/service HTTP or TCP listeners, and Mailpit `/readyz`. One-shot `migrate` and `minio-init` use successful completion dependencies. `mail-router`, `storage-worker`, and `inbound-bridge` expose `/health` handlers in source. Crypto worker and Rspamd health checks use TCP probes. Admin API and frontend containers do not have explicit Compose healthchecks in the inspected file.

These checks establish only their probe condition. A listening port or `/health` response does not prove successful message delivery, authenticated browser paths, provider access, or full dependency correctness. No health check was executed for this audit.

## Logging and diagnostics

Services use process stdout/stderr and Go `log` / Rust tracing/logging configuration. Compose does not define a centralized log aggregation or metrics stack. Useful diagnostics present in source include API/service health endpoints, storage health adapter, startup guards, mail routing errors, and `docker compose logs` in runbooks. No current logs were read and no observability service was found in canonical Compose.

## Local operations and validation

`scripts/smoke.ps1`, `scripts/verify_complete_local_stack.ps1`, migration and bootstrap scripts, and service-specific test code exist. Their presence does not establish a current successful full-stack run. `docs/05-local-dev-start.md` documents local setup prerequisites and storage-worker manual provisioning. Security-sensitive file permissions and host port exposure must be assessed for a specific machine; no host file values or permission metadata were inspected here.
