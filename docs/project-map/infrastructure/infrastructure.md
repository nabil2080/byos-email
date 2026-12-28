# Infrastructure and Platform

## Purpose and evidence boundary

This area describes repository-defined infrastructure and service relationships. Compose files, Dockerfiles, scripts, migrations, and reports are inspected as source; no containers, databases, networks, deployment targets, or runtime services were queried or changed for this documentation task. The area remains `IMPLEMENTED_VERIFICATION_STALE` in [status and classification](../STATUS_AND_CLASSIFICATION.md).

## Navigation

- [Architecture and service relationships](architecture.md) — configured topology, data paths, startup dependencies, and trust boundaries.
- [Local development and Compose](local-development.md) — project Compose profiles, builds, host ports, and local launch files.
- [Data, migrations, and persistence](data-and-migrations.md) — PostgreSQL, Redis, MinIO, named volumes, initialization, and backup tools.
- [Service inventory](service-inventory.md) — APIs, workers, SMTP/filtering, and app containers with scoped status.
- [Configuration, health, and diagnostics](configuration-and-operations.md) — safe configuration sources, health checks, logs, and local operational caveats.
- [Deployment boundaries](deployment-boundaries.md) — repository deployment descriptors and what they do not establish.

## Configured infrastructure at a glance

`infra/docker-compose.yml` declares PostgreSQL, a one-shot `migrate` service, Redis, MinIO and bucket initialization, API and admin API, mail router, storage worker, crypto worker, Webmail, Control Panel, public site, and Support CRM. Services including Postfix, Rspamd, inbound bridge, outbound worker, and Mailpit are under the `mail` profile. Compose configuration is not evidence that these services are currently running or interoperable.

The current worktree also contains `infra/docker-compose.disposable-test.yml`, a separate named/port-remapped test override. Its documented presence is not a recommendation or authorization to launch it. `infra/docker-compose.yml.bak` is a historical backup, not the canonical definition.

## Data and service boundaries

- PostgreSQL stores application metadata, mail/message records, queues, organization data, and routing configuration; migrations are source files under `infra/postgres/migrations`.
- Redis is configured for rate limits, queue/coordination, and short-lived operational state; it is not the persistent mailbox object store.
- MinIO is the local S3-compatible object service. The Compose one-shot initializer creates the configured local mailbox bucket; storage worker adapters handle objects.
- Inbound SMTP enters the inbound bridge, which calls Rspamd and the mail router. The router coordinates recipient policy, crypto, and object persistence.
- Outbound work is handled by a separate worker and delivered via Postfix/configured relay. Data encrypted at rest is decrypted at the controlled outbound boundary to form SMTP MIME; SMTP delivery is not end-to-end encrypted storage.
- Internal service endpoints use Compose DNS/service names and shared Compose networking. Host-published ports are separately scoped in [local development](local-development.md).

## Existing evidence and uncertainty

Historical architecture, startup, mail-stack, storage, migration, and backup reports are linked from the relevant detail pages. Their test outputs remain evidence for their dated scope and environment. No current stack startup, health endpoint, mail round trip, persistent-database query, backup, restore, or deployment was performed for this documentation update.

Unknown: exact runtime service state, actual local Docker volume contents, host-specific port occupancy, secret-file availability beyond the documented storage-worker blocker, and production deployment topology. See the project [status register](../STATUS_AND_CLASSIFICATION.md) and [deployment map](../deployment/deployment.md).
