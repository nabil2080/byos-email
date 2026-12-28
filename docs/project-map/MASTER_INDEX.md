# BYOS Project Map

Permanent organizational reference for the current repository, based on source and configuration inspection on 2026-12-28. This map describes observed implementation and separately labels historical evidence, uncertainty, and suggestions. It is not an implementation roadmap or a release certification.

## Navigation

- [Project overview](PROJECT_OVERVIEW.md) — system boundaries and how to use this map.
- [Status and evidence classification](STATUS_AND_CLASSIFICATION.md) — component-by-component evidence distinction.
- [Implementation update rules](IMPLEMENTATION_UPDATE_RULES.md) — required documentation/diagram maintenance contract.
- Area references: [Product](product/product.md), [Infrastructure](infrastructure/infrastructure.md), [Security](security/security.md), [Email](email/email.md), [Storage and data](storage/storage.md), [Testing](testing/testing.md), [Deployment and business readiness](deployment/deployment.md).
- [Complete project map](diagrams/01-project-map.mmd) · [Service architecture](diagrams/02-service-architecture.mmd) · [Email paths](diagrams/03-email-processing.mmd) · [Security and crypto](diagrams/04-security-crypto.mmd) · [Storage](diagrams/05-storage.mmd) · [Product functionality](diagrams/06-product-functionality.mmd) · [Status map](diagrams/07-status-map.mmd).

## Current baseline

Repository `F:\Codex\byos-email`, branch `main`, HEAD `863b246f7d343a6afcfded39295d48759884491d`, tracking `origin/main` at 0 ahead/behind. The worktree has pre-existing modifications and untracked C6.9.7.13–15 artifacts plus the prior master status report. This project map adds new files only and must not be used to overwrite or clean those artifacts.

**Current known blocker:** the storage-worker database URL secret is not present, and the existing persistent database's migration/ACL state is unknown. See [status](STATUS_AND_CLASSIFICATION.md) and [storage](storage/storage.md).

The map contains **7 major areas**, **49 grouped subarea entries** (documentation grouping), and **58 canonical Project Explorer component records** in `explorer/data/components.json`. Product & UI contributes 8 grouped subareas (10 Explorer records), Infrastructure contributes 8 (12 records), and Security contributes 8 (10 records). The baseline records **11 non-overlapping baseline/current test runs** (**992** passed, **103** subtests, **1** skipped, **0** failed), including `rust-tests` as `CURRENTLY_VERIFIED` (224 passed / 222 unique @ HEAD `863b246f`), plus **6 separately indexed historical runs** (`countedInCurrentTotals: false`). See [FINAL_PROJECT_BASELINE.md](FINAL_PROJECT_BASELINE.md) and [SECOND_AUDIT_RECONCILIATION.md](verification/SECOND_AUDIT_RECONCILIATION.md).

## Major area index

| Area | Scope | Current map status | Known blocker / uncertainty |
|---|---|---|---|
| Product and user experience | Webmail, control plane, public site, support CRM, onboarding, account/domain/mailbox surfaces | IMPLEMENTED_VERIFICATION_STALE | Full connected journeys and browser acceptance are not current evidence. |
| Infrastructure and platform | Compose, databases, queues/cache, SMTP, service communication, scripts | IMPLEMENTED_VERIFICATION_STALE | Existing persistent service state is unknown; storage-worker setup is manual. |
| Security and cryptography | Identity, authorization, key lifecycle, crypto, browser/API controls | IMPLEMENTED_VERIFICATION_STALE | Historical evidence is scoped; plaintext SMTP boundary, legacy key modes and attachment PQ scope need clear statements. |
| Email functionality | Compose, inbound/outbound, MIME, message data, attachments, search, organization | IMPLEMENTED_VERIFICATION_STALE | Current end-to-end email journey not established by the master audit. |
| Storage and data | Mailbox assignment, providers, encryption, database, backup/restore | PARTIALLY_IMPLEMENTED | Worker DB identity isn't reproducibly provisioned; existing DB unknown. |
| Testing and quality | Go/Rust/TS tests, browser acceptance, security/failure/release tests | IMPLEMENTED_VERIFICATION_STALE | Test files exist; execution evidence is historical and uneven. |
| Deployment and business readiness | Billing, DNS, cloud deployment, operations, monitoring | PARTIALLY_IMPLEMENTED | Local development and production readiness are separate; production integrations/operations remain. |

Status meanings are defined in [STATUS_AND_CLASSIFICATION.md](STATUS_AND_CLASSIFICATION.md). Status never means “source file exists, therefore works.”

## Diagrams

Open the Mermaid source links above in GitHub or a Markdown editor/viewer with Mermaid support. The diagrams are split by concern for readability. Mermaid source is canonical. No renderer was found in the existing repository/local PATH during this inspection, so no SVG exports were created and no dependency was added.

## Areas needing later review

The repository has a large historical report corpus with inconsistent dates and claims. Particularly useful references, to review against current source when relevant: `docs/00-system-architecture.md`, `docs/02-crypto-spec.md`, `docs/09-imap-bridge-architecture.md`, `docs/c692_architecture_and_trust_boundaries_c6_9_3.md`, `docs/c69_storage_architecture_decision.md`, `docs/web_app_architecture_and_tooling_audit_report.md`, `TEST_READY.md`, and C6.9.7.13–15 reports. The 00 system architecture document contains intended/proposed boundaries as well as architecture; it must not be read as proof every line is deployed.



