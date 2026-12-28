# Project Overview

## Purpose

BYOS combines business email, organization and mailbox administration, message routing, cryptographic processing, and customer-directed object storage. The observed repository includes user-facing web applications, Go APIs and workers, Rust cryptographic/outbound components, PostgreSQL and Redis, MinIO/local mail infrastructure, and support/marketing surfaces.

## How to read this map

The map separates three kinds of statement:

- **Observed:** source/config/doc structure currently present, named with repository paths.
- **Historical evidence:** prior reports record a test or runtime event; scope and date remain attached to that evidence.
- **Needs review / suggestion:** unknown facts or recommended future decisions. These are not implementation claims.

The current status codes appear in [STATUS_AND_CLASSIFICATION.md](STATUS_AND_CLASSIFICATION.md). Source presence, test presence, test execution, integration, browser E2E, and runtime checks are tracked separately.

## Product and platform boundary

Observed product surfaces are `apps/webmail`, `apps/control-plane`, `apps/public-site`, and `apps/support-crm`. Main backend services are `services/api`, `services/admin-api`, `services/mail-router`, `services/inbound-bridge`, `services/outbound-worker`, `services/storage-worker`, and crypto-worker binaries built from `packages/crypto-core` (see `services/native-crypto-worker/Dockerfile`). Shared packages include `packages/crypto`, `packages/crypto-core`, `packages/shared`, and `packages/storage`.

Local dependencies are defined in `infra/docker-compose.yml`: PostgreSQL, Redis and MinIO are core; mail services are under the `mail` profile. Docker configuration presence is not evidence that a working stack is running. The project also has direct scripts, backup tools, and migrations under `scripts`, `tools`, and `infra/postgres`.

## Main connections

- Webmail and control plane use the API for account, organization, mailbox, message and storage operations.
- API and workers use PostgreSQL for application metadata and Redis for selected queue/cache work.
- Mail router, crypto worker and storage worker form the application processing path for inbound content.
- Outbound work is persisted/queued and later decrypted for SMTP delivery.
- Storage worker resolves mailbox-to-provider assignments and stores/retrieves encrypted objects through provider adapters.
- Browser-side crypto code uses the shared crypto core/WASM integration for supported client operations.

These are source- and configuration-backed relationships at a high level. Exact data flow and trust details are split into [email](email/email.md), [security](security/security.md), and [storage](storage/storage.md); avoid inferring an unshown protocol from this overview.

## Architecture and design references

The repository's `docs/00-system-architecture.md` and `docs/02-crypto-spec.md` are foundational design/spec documents but include aspirational/approved-before-build language. Storage decisions are in `docs/c69_storage_architecture_decision.md` and C6.9.7 reports. UI decisions are spread across `docs/webmail_design_consistency_report.md`, `docs/webmail_design_refinements_report.md`, `docs/webmail_production_refinement_report.md`, `docs/control_panel_ui_report.md`, `docs/calendar_architecture_report.md`, and product-specific reports. Treat these as historical/design evidence until reconciled with source.

## Navigating diagrams

Start with `diagrams/01-project-map.mmd` for boundaries, then use service, email, crypto, storage, product, or status diagrams. Mermaid files are editable source. A Markdown host that supports Mermaid renders the diagrams directly; otherwise install no project dependency just to view them—open in a compatible editor or use its built-in Mermaid preview.

## Diagram: Whole project

The embedded block is a snapshot. Canonical editable source: [01-project-map.mmd](diagrams/01-project-map.mmd). Keep both synchronized under the implementation update rules.

```mermaid
flowchart TB
  BYOS[BYOS project]
  BYOS --> Product[Product and user experience]
  BYOS --> Platform[Infrastructure and platform]
  BYOS --> Email[Email functionality]
  BYOS --> Security[Security and cryptography]
  BYOS --> Data[Storage and data management]
  BYOS --> Quality[Testing and quality]
  BYOS --> Ops[Deployment and business readiness]
  Product --> Apps[Webmail · Control Plane · Public Site · Support CRM]
  Platform --> Services[APIs · workers · databases · SMTP]
  Email --> MailPath[Inbound · routing · stored message · outbound]
  Security --> Keys[Identity · authorization · key ownership · browser boundary]
  Data --> Assign[Mailbox assignment · providers · migration · recovery]
  Quality --> Evidence[Unit · integration · browser · security · release evidence]
  Ops --> Local[Local development]
  Ops --> Production[Production prerequisites]
  Apps --> Services
  Services --> MailPath
  MailPath --> Assign
  Keys -. constrains access and crypto boundaries .-> MailPath
  Evidence -. evaluates .-> Apps
  Evidence -. evaluates .-> Services
```


