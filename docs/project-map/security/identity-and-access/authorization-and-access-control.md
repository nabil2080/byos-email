# Authorization and Access Control

## Customer API

Authentication establishes a session user; route handlers then check authorization. Shared helpers in `services/api/auth.go` include `isMailboxAuthorizedForSession`, `verifyUserMailboxSession`, `verifyMailboxScopedAccess`, and `verifyMailboxSession`. The direct ownership query requires an active user and permits direct ownership; the legacy organization-admin branch applies only where `m.mode = 'org_managed'`. Session-linked mailbox access is separately checked against active database records. This is server-side logic, not a UI-only restriction.

Individual handlers also perform organization membership, ownership, permission, mailbox active-state, and object binding checks. Historical C5 and C6.9.2W–5 work covered cross-mailbox/BOLA/BFLA, private mailbox routing, session isolation, and selected database grants. Those records do not replace a current route-by-route audit.

## Admin API and support operations

`services/admin-api/main.go` has a separate admin session and middleware, and privileged handlers call capability checks such as `RequireAdminCapability`. It also contains dev-mode mock auth identities/tokens and logs a warning when `BYOS_DEV_MODE` is enabled. Source `services/api/env.go` restricts its own development conveniences outside development; the effective environment and guard behavior for the separate admin process must be checked in its own startup/config path. No running admin service or identity provider was inspected.

Support database roles have column-level grants in migration history intended to exclude cryptographic key columns. C6.9.4/5 reports record route matrices and scoped role checks; migration definitions are not evidence of current database ACLs.

## Storage authorization

Storage worker request handlers require an internal key and, for object operations, an Ed25519-signed capability bound to operation, mailbox, object key/prefix, audience, issuer, expiry, and replay identifier. The worker verifies with configured public keys (`services/storage-worker/main.go`, `storage_capability.go`). The API/mail-router signing secret distribution, worker DB login, and live grants are separate operational requirements; current persistent DB identity is unknown and C6.9.7.14/15 records the local setup as blocked.

## Internal service authentication

The native crypto worker reads required internal and outbound-delivery key configuration at startup and authenticates internal routes (`packages/crypto-core/src/bin/native-crypto-worker.rs`). Mail-router sends an internal key when configured (`services/mail-router/main.go:744-750`). Storage worker separately requires `X-Internal-Key`. The source references secret files in Compose, but secret contents and effective deployment configuration were not read.

## Enforcement limits

The map did not enumerate every route, test every wrong-tenant/object scenario, query effective grants, or inspect current service identity. Existing reports have varying scope and age. Treat unreviewed endpoints and the deployed authorization state as `UNKNOWN`, not as absent or established.

