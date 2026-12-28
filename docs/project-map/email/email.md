# Email Functionality

## Purpose

Map email lifecycle behavior from account/mailbox setup through inbound/outbound processing and user-facing message operations.

## Responsibilities

Resolve recipients and aliases, process inbound SMTP input, produce encrypted/stored messages, support message access and organization, compose outbound content, deliver through SMTP, and report retries/errors.

## Features and subcomponents

- Recipient/domain/alias resolution: `services/mail-router` and API domain/alias paths.
- SMTP receive and filtering: optional Postfix/Rspamd/Mailpit plus `services/inbound-bridge`.
- Message routing/processing: `services/mail-router` and crypto boundary.
- Content/body and attachment APIs: `services/api` and webmail upload/retrieve components.
- Folders, labels, contacts, threads, search, drafts and scheduling: API + webmail.
- Outbound queue, decrypt, MIME and SMTP: `services/outbound-worker`.
- HTML message sanitization/render isolation: webmail reading surface.

## Relevant repository paths

`services/inbound-bridge`, `services/mail-router`, `services/outbound-worker`, `services/api`, `apps/webmail/src`, `infra/postfix`, `infra/rspamd`, `infra/docker-compose.yml`, `docs/09-imap-bridge-architecture.md`, C1/C6 pipeline reports.

## Related applications and services

Webmail -> API -> mailbox data/storage worker. Inbound path crosses SMTP/filter, bridge, router, crypto/storage services. Outbound path crosses API/queue, worker and SMTP relay. PostgreSQL, Redis and configured object storage are dependencies.

## Dependencies and connections

The pipeline depends on correctly provisioned domains/mailboxes/aliases, service credentials, mailbox keys, DB schemas, provider route, and SMTP configuration. A UI operation may stop before SMTP if a worker, route, key or provider is unavailable.

## Existing implementation

The API registers endpoints for message bodies, folders, labels, read/star/snooze, attachments, drafts, contacts, threads, outbound send/schedule, bridge, and mailbox storage (`services/api/main.go`, route registrations in the 350–460 range). Inbound bridge and mail-router services have Go code and tests. Outbound is Rust. Source decrypts outbound content before SMTP MIME creation (`services/outbound-worker/src/main.rs:3505`). Compose puts mail-only components behind the `mail` profile.

## Existing design and architectural decisions

The email pipeline and IMAP bridge have architecture documents; SMTP and crypto boundaries are constrained by C1/C6 docs. Local mail uses Postfix/Rspamd/Mailpit configuration. These are local simulation paths, not proof of external deliverability. HTML email should render in a constrained/sanitized browser context; inspect C1 report for historical evidence.

## Available testing evidence

Go service test files include inbound retry and router pipeline/threading cases; Rust worker tests are present; browser tests exist. C6.9.7.11 has historical worker shutdown drills. No integrated send/receive/retrieve test was run for this map. A test file's existence does not prove execution or full-path coverage.

## Known limitations and issues

No current local end-to-end email journey was established. SMTP workers see plaintext at protocol integration boundaries. Real DNS, SMTP reputation and external delivery are not local prerequisites but are production requirements. MIME edge cases, large attachments, retry/idempotency and abuse handling require broad acceptance.

## Unverified assumptions

Successful compose/send, inbound alias routing, attachment retrieval, threading, read-state persistence, retry safety, spam handling and error presentation across a fresh local stack are not established by this map.

## Future improvement ideas

Create one documented local synthetic round trip and failure matrix; test retry/idempotency and attachment limits; maintain a precise plaintext-processing statement; separate local SMTP acceptance from production deliverability evidence.

## Related diagrams

[Email processing](../diagrams/03-email-processing.mmd), [service architecture](../diagrams/02-service-architecture.mmd), [security and crypto](../diagrams/04-security-crypto.mmd).

## Related documentation

[Infrastructure](../infrastructure/infrastructure.md), [Security](../security/security.md), `docs/09-imap-bridge-architecture.md`, C1 and C6 reports, `TEST_READY.md`.

## Diagram: Email processing

The embedded block is a snapshot. Canonical editable source: [03-email-processing.mmd](../diagrams/03-email-processing.mmd). Keep both synchronized under the implementation update rules.

```mermaid
flowchart LR
  subgraph Inbound[Inbound: local or external SMTP]
    SMTPIn[SMTP receive / inbound bridge listener]
    Bridge[Inbound Bridge]
    Filter[Rspamd filtering called by bridge]
    Route[Mail Router: recipient, domain, alias]
    CryptoIn[Crypto processing boundary]
    Store[Storage Worker]
    Provider[(Assigned object provider)]
    SMTPIn --> Bridge --> Filter --> Route --> CryptoIn --> Store --> Provider
  end
  subgraph User[Mailbox use]
    Browser[Webmail]
    API[API: mailbox/message metadata and access]
    Decrypt[Supported browser/client decryption]
    Browser --> API
    API --> Store
    Store --> Decrypt
  end
  subgraph Outbound[Outbound: SMTP delivery]
    Compose[Webmail compose]
    Prepare[API prepare/send and queue]
    Worker[Outbound Worker]
    MIME[MIME creation and SMTP delivery]
    Relay[Postfix / configured SMTP relay]
    Compose --> Prepare --> Worker --> MIME --> Relay
  end
  Store --> Provider
```


