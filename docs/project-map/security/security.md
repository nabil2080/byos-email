# Security and Cryptography

## Purpose and evidence boundary

This area explains security behavior that is present in the current checkout and separates it from older reports, intended designs, and runtime facts that have not been checked. The area status remains `IMPLEMENTED_VERIFICATION_STALE`: source and historical evidence exist, while this documentation update did not run applications, tests, databases, or deployment infrastructure.

## Security map and evidence status

| Topic | Status | Current source | Historical evidence | Current checkout / runtime | Remaining uncertainty |
|---|---|---|---|---|---|
| User identity and sessions | IMPLEMENTED_VERIFICATION_STALE | Password, MFA/passkey, recovery routes, hashed session tokens, app-specific HttpOnly cookies; source inspected for this map | C4, C6.9.2W–X reports | No auth tests or login journey run; live session state not inspected | Deployment cookie, proxy, MFA and recovery configuration |
| Authorization and ownership | IMPLEMENTED_VERIFICATION_STALE | API mailbox/object checks, admin capability checks, storage capabilities; source inspected for this map | C5 and C6.9.4/5 reports | No tests, route-wide audit, or live ACL query run | Unreviewed routes and effective deployed roles/ACLs |
| Private mailbox keys and ownership | PARTIALLY_IMPLEMENTED | Client-provided public/wrapped private key fields and browser unwrap paths exist | Private-mailbox migration and recovery reports | Source inspected; key/recovery tests and runtime rows not inspected | Canonical wrap model, multi-device, loss and recovery policy |
| Key rotation/reactivation | PARTIALLY_IMPLEMENTED | Version and reactivation fields/handlers exist; report flags possible version increment gaps | Recovery and attachment-v2 reports | No rotation/recovery test run | Atomic key/public-key version behavior across all flows |
| Message cryptography | PARTIALLY_IMPLEMENTED | X25519 HPKE and X-Wing paths exist with a source-level caller/open-path difference | C2 crypto/attachment report and message reports | Source inspected; tests and runtime mail path not run | Whether stored inbound X-Wing is enabled/readable in deployed population |
| Attachment cryptography | IMPLEMENTED_VERIFICATION_STALE | Browser v1/v2 paths, API metadata checks, X25519 owner wrap | C2 and attachment protocol/acceptance reports | Source inspected; no current test or object round trip | X-Wing owner wrapping remains deferred; key-version binding concern |
| Browser/API protections | IMPLEMENTED_VERIFICATION_STALE | CORS/CSRF, headers, app cookies, HTML isolation code exists | C1.2 browser report and session reports | Source inspected; no current BYOS browser security run | Current production CSP, cookies, proxy and frontend path behavior |
| Internal service and storage boundary | IMPLEMENTED_VERIFICATION_STALE | Native crypto-worker internal auth and storage-worker internal/capability checks exist | C6.9.3 and C6.9.7 reports | Source inspected; no live service or DB identity inspected | Secret delivery, effective worker grants, replicas and network policy |
| Organization recovery removal | IMPLEMENTED_VERIFICATION_STALE | Migration 058 removes escrow fields/table in its target schema; residual API/schema/code references remain | Private-mailbox migration reports | Migration source inspected; current DB schema not queried | Applied migration level and any legacy deployed rows |

## Read in this order

1. [Architecture and trust boundaries](security-architecture.md)
2. [Cryptographic overview](cryptography/overview.md), [algorithms and protocols](cryptography/algorithms-and-protocols.md), [key hierarchy and ownership](cryptography/key-hierarchy-and-ownership.md), and [key lifecycle](cryptography/key-lifecycle.md)
3. [Message and attachment flows](cryptography/message-and-attachment-encryption.md)
4. [Authentication and sessions](identity-and-access/authentication-and-sessions.md), [authorization](identity-and-access/authorization-and-access-control.md), and [mailbox ownership](identity-and-access/mailbox-ownership.md)
5. [Service boundaries](service-boundaries/trust-boundaries.md)
6. [Security operations and evidence](security-operations/configuration-and-evidence.md)
7. [Historical work and open findings](historical-and-open-findings.md)

## Key limits to keep in view

- These flows do not establish sender-to-recipient end-to-end encryption for ordinary external email. The inbound bridge and crypto worker receive inbound message plaintext; the outbound worker opens delivery envelopes to construct SMTP MIME.
- Encrypted-at-rest object storage does not mean every BYOS service is unable to see plaintext. The exact trust boundary depends on the path, worker, and keys involved.
- A primitive or test in the repository is not, by itself, evidence that a user-facing path reaches it.
- Migration source describes a schema transition. It does not establish the schema of a running database.
- Owner policy is still needed for legacy key compatibility, multi-device enrollment expectations, and the intended supported inbound X-Wing decryption path.

## Related maps

[Security and crypto diagram](../diagrams/04-security-crypto.mmd) · [service architecture](../diagrams/02-service-architecture.mmd) · [email paths](../diagrams/03-email-processing.mmd) · [storage](../storage/storage.md) · [infrastructure](../infrastructure/infrastructure.md) · [Product & UI](../product/product.md)

