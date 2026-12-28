# Deployment and Business Readiness

## Purpose

Separate local developer infrastructure from production deployment, commercial integrations and operational readiness.

## Responsibilities

Production hosting and networking, customer/domain onboarding, DNS and mail deliverability, secrets, deployment/rollback, monitoring, incident response, backups, billing and provider operations.

## Features and subcomponents

- Local compose startup scripts and environment examples.
- Domain registration/verification and mail DNS configuration.
- Billing UI/API and payment provider boundary.
- Google Drive OAuth setup and storage credentials.
- Production secrets, TLS/networking, managed database/object storage.
- Build/deploy and rollback procedures, health/monitoring/logging, backup and DR.
- Customer support/admin, abuse and delivery operations.

## Relevant repository paths

`infra/docker-compose.yml`, `scripts`, `.env.example` and app environment examples (values excluded), `services/api/billing.go`, `services/api/storage.go`, `services/admin-api`, `tools/byos-backup`, `docs/05-local-dev-start.md`, deployment/release and backup reports.

## Related applications and services

Public site, control plane, admin API, support CRM, core API, mail/storage/crypto workers and external DNS, SMTP, OAuth, payment and cloud services.

## Dependencies and connections

Production readiness depends on selected cloud, threat/availability objectives, real provider registrations, domain/DNS control, secure secret service, deliverability configuration, operational ownership and tested backup/restore. These do not all block a mock-backed local environment.

## Existing implementation

Local Compose and developer scripts are present. Domain/verification and billing endpoints exist. The current billing checkout is simulated and API states production gateway verification is required. Google Drive OAuth handlers exist but need client configuration; mock provider supports local exercises. Backup/WAL tools and reports exist. No production deployment target or current production evidence was established.

## Existing design and architectural decisions

Local-versus-production distinction is reflected in Compose development credentials and local SMTP/MinIO. `docs/00-system-architecture.md` expects customer DNS and storage credentials. Backup/recovery reports document operational design, including prior restore and role concerns. Production requirements must not be folded into local completion unless local architecture actually requires them.

## Available testing evidence

Historical backup, rollback, mail containment and deployment reports exist. No production deployment or service test was conducted for this map. Compose was inspected read-only; it was not started.

## Known limitations and issues

Real billing and live Drive OAuth are not established. DNS, production SMTP, cloud infrastructure, monitoring/alerting, incident response, production secrets and operational security are not established by local source presence. No target cloud or SLO/RPO/RTO is identified here.

## Unverified assumptions

Provider approval timelines, actual deployment topology, delivery reputation, expected capacity, legal/retention policy and operational team ownership are unknown.

## Future improvement ideas

Keep a production readiness checklist after local acceptance; pick providers and SLOs deliberately; rehearse restore/failover and secret rotation; add telemetry with privacy-safe retention and documented incident ownership.

## Related diagrams

[Service architecture](../diagrams/02-service-architecture.mmd), [email processing](../diagrams/03-email-processing.mmd), [storage](../diagrams/05-storage.mmd), [status map](../diagrams/07-status-map.mmd).

## Related documentation

[Infrastructure](../infrastructure/infrastructure.md), [Storage](../storage/storage.md), [Product](../product/product.md), `docs/05-local-dev-start.md`, backup/restore reports, C6.9.7 deployment reports and prior master status report.

## Diagram: Local and production components

The embedded block is a snapshot. Canonical editable source: [02-service-architecture.mmd](../diagrams/02-service-architecture.mmd). Keep both synchronized under the implementation update rules.

```mermaid
flowchart LR
  subgraph Browser[Browser applications]
    WM[Webmail · SolidJS]
    CP[Control Plane · SolidJS]
    PS[Public Site · Astro + SolidJS]
    CRM[Support CRM · SolidJS]
  end
  subgraph Backend[Application services]
    API[API · Go]
    Admin[Admin API · Go]
    Router[Mail Router · Go]
    Inbound[Inbound Bridge · Go]
    Storage[Storage Worker · Go]
    Crypto[Crypto Worker · Rust crypto core]
    Outbound[Outbound Worker · Rust]
  end
  subgraph State[Local state and providers]
    PG[(PostgreSQL)]
    Redis[(Redis)]
    MinIO[(MinIO / S3-compatible)]
    Drive[Google Drive / mock]
  end
  subgraph Mail[Optional local mail profile]
    Postfix[Postfix]
    Rspamd[Rspamd]
    Mailpit[Mailpit]
  end
  WM --> API
  CP --> API
  CRM --> Admin
  API --> PG
  API --> Redis
  API --> Crypto
  API --> Storage
  Router --> PG
  Router --> Redis
  Router --> Crypto
  Router --> Storage
  Storage --> PG
  Storage --> MinIO
  Storage --> Drive
  Inbound --> Rspamd --> Router
  Postfix --> Mailpit
  Outbound --> PG
  Outbound --> Postfix
  Migrate[Migration service] --> PG
```


