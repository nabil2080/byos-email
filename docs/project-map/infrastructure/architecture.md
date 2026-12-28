# Infrastructure Architecture

## Runtime topology in source

The canonical local service declaration is `infra/docker-compose.yml`. It creates one Compose project network plus an explicitly named `byos-net`; most services use the project default network, while Mailpit explicitly joins both. No Compose setting declares `byos-net` as `internal: true`, so repository configuration alone does not establish that it is an isolated, egress-blocked network.

```mermaid
flowchart LR
  subgraph Browser[Local browser clients]
    WM[Webmail]
    CP[Control Panel]
    PS[Public site]
    CRM[Support CRM]
  end

  subgraph App[Application services]
    API[Customer API]
    Admin[Admin API]
    Router[Mail router]
    Inbound[Inbound bridge]
    Crypto[Crypto worker]
    Storage[Storage worker]
    Outbound[Outbound worker]
    Migrate[One-shot migration service]
  end

  subgraph Data[Persistent and operational services]
    PG[(PostgreSQL)]
    Redis[(Redis)]
    MinIO[(MinIO)]
    Providers[(Configured storage providers)]
  end

  subgraph Mail[Optional Compose mail profile]
    Postfix[Postfix / configured relay]
    Rspamd[Rspamd]
    Mailpit[Mailpit development sink]
  end

  WM --> API
  CP --> API
  PS -. configured API/account links .-> API
  CRM --> Admin
  API --> PG
  API --> Redis
  API --> Crypto
  API --> Storage
  Admin --> PG
  Router --> PG
  Router --> Redis
  Router --> Crypto
  Router --> Storage
  Storage --> PG
  Storage --> MinIO
  Storage --> Providers
  Inbound --> Rspamd
  Inbound --> Router
  Outbound --> PG
  Outbound --> Redis
  Outbound --> Crypto
  Outbound --> Postfix
  Postfix -. default local relay target .-> Mailpit
  Migrate --> PG
```

The relationships above come from configured service endpoints and source references. The dashed Postfix-to-Mailpit edge reflects the Compose default relay setting; an environment override can change the relay target. The diagram is not a claim that every service was started or that every dependency is healthy.

## Inbound mail path

The mail-profile ingress is `inbound-bridge` on SMTP port 25. In `services/inbound-bridge/main.go`, message acceptance calls Rspamd `/check` and the mail-router HTTP API; unavailable filtering/router conditions return temporary SMTP failures in the code. `mail-router` uses PostgreSQL and optional Redis, and calls crypto-worker and storage-worker. Object bodies are stored via the selected provider path. See [email processing](../diagrams/03-email-processing.mmd) and [storage](../storage/storage.md).

## Outbound mail path

The API creates or accepts outbound work, and `outbound-worker` polls persistent work and performs delivery. Compose points it at PostgreSQL, Redis, crypto-worker and Postfix. The worker forms MIME and uses SMTP; it has a configured graceful stop signal/grace period. This boundary necessarily handles plaintext message data for external SMTP delivery. See `docs/outbound_smtp_transport_security_report.md` and `docs/c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md` for historical scoped evidence.

## Startup dependencies

Compose expresses health/completion dependencies rather than a single global readiness guarantee:

1. PostgreSQL health gates the migration job and multiple APIs/workers.
2. `migrate` must complete successfully before the API, mail router, storage worker, outbound worker, and admin API dependencies that declare it.
3. MinIO health gates the one-shot bucket initializer; storage worker also waits for that initialization job and PostgreSQL/migrations.
4. Mail router declares PostgreSQL, migration, and Redis health dependencies and waits for crypto/storage services to start.
5. Inbound bridge waits for mail router to start and Rspamd health; its own SMTP and health listeners are separate.
6. Frontends depend on their APIs being started, not on authenticated business operations being ready.

The exact edge list is in Compose and is reproduced in [local development](local-development.md). A `service_started` condition does not assert application readiness.

## Network and trust boundaries

Internal service ports are exposed to Compose networking; several browser-facing services publish loopback host ports. The inbound bridge’s SMTP mapping is configured as `25:25`, without an explicit loopback host address, while its health mapping is loopback-only. This is an observed exposure in configuration, not a statement about the host firewall or current reachability.

Secrets are declared as Compose file-backed secrets under `infra/secrets/`. No value is included here. The local source also contains development environment defaults; they are not production secret provisioning. The storage-worker URL/role is documented as a manual prerequisite and missing in the current project-map baseline. See [configuration and operations](configuration-and-operations.md).
