# Local Development and Compose

## Canonical local project

`infra/docker-compose.yml` is the main local infrastructure declaration. It includes core data services and application services; `mail` is an optional profile for SMTP/filtering, inbound and outbound mail services, and Mailpit. Service names provide internal DNS names on Compose networks. Image tags and build contexts are defined in that file and the relevant Dockerfiles; several third-party image tags are floating `latest` tags, so the file is not a fully digest-pinned build bill of materials.

`infra/docker-compose.disposable-test.yml` is an alternate override with explicit test container names, remapped host ports, and an externally named volume. It must be treated as a separate test configuration; it does not define safe resource identities for every historical test task. `infra/docker-compose.yml.bak` is retained historical configuration and is not canonical.

## Services and host-published ports

Ports below are read from Compose, not checked against a running host:

| Service | Published host mapping | Notes |
|---|---|---|
| PostgreSQL | `127.0.0.1:5432` → `5432` | Named data volume. |
| Redis | `127.0.0.1:6379` → `6379` | Append-only persistence enabled in source. |
| MinIO | loopback `9000` and `9001` | S3 API and console. |
| API | loopback `18080` → `8080` | Container service URL is `api:8080`. |
| Admin API | loopback `8087` | Support-facing API. |
| Control Panel | loopback `3000` | Vite application container. |
| Webmail | loopback `3001` | Vite application container. |
| Public site | loopback `3002` | Astro development container configuration. |
| Support CRM | loopback `3003` | Vite application container. |
| Postfix | mail profile: loopback `2525` → `587` | Submission listener. Internal outbound worker target uses service port 25. |
| Inbound bridge | mail profile: `25:25`; health loopback `8085` | SMTP mapping is not explicitly host-loopback-bound. |
| Mailpit | mail profile: loopback `8025` and `1025` | Web UI and SMTP sink. |
| Router, storage worker, crypto worker, outbound worker, Rspamd | no host mapping in canonical Compose | Exposed/published only as specified for service networking; inspect Compose before relying on reachability. |

## Local run instructions and cautions

`docs/05-local-dev-start.md` contains the repository’s documented PowerShell start commands and local endpoints. Starting Compose changes the local machine and was deliberately not done here. The guide’s prerequisite section documents Docker Desktop, Git, Go, and Node tooling. Some application tasks may also require Rust or package-manager dependencies.

Before any future local start, inspect Compose secrets and required files. The source declares file-backed secrets including API/storage-worker database URLs, worker internal keys, storage key material, outbound key material, SMTP credentials, and storage-capability signing/verification material. The current map notes the storage-worker DB URL is missing and requires manual database role provisioning. This task did not inspect secret contents.

`infra/postgres/init/000_run_migrations.sh` is a PostgreSQL init hook and `migrate` is the Compose migration job. Do not assume restarting an already-initialized PostgreSQL data volume reruns initialization hooks.

## Startup and shutdown behavior

Compose health/completion dependency conditions are listed in [architecture](architecture.md). Only named dependencies are gated. `outbound-worker` has `SIGTERM` and a 30-second Compose grace period; its source also reads a shutdown timeout configuration. This is configuration/source evidence, while `docs/c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md` is historical runtime evidence.

No current startup, shutdown, port, host firewall, or browser access check was run. A local service URL in a README is a documented expectation, not current runtime state.
