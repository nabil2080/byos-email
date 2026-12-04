# C6.9.7.1 Mailbox Storage Capability Architecture (`C697-ARCH-01`)

**Date:** 2026-12-04  
**Status:** Source Implemented & Unit-Tested (Gate A); Pending Gate B Secret Provisioning & Deployment

## 1. End-to-End Authorization Trace & Where Trust Was Previously Lost

| Stage | Component | Authorization / Identity Established | Previous Gap (`C697-ARCH-01`) | C6.9.7.1 Remediation |
|---|---|---|---|---|
| 1. User session auth | `services/api` (`getAuthenticatedUserID`, `verifyUserMailboxSession`, `verifyMailboxSession`) | Authenticates `userID` and verifies mailbox ownership in PostgreSQL (`mailboxes.user_id = $1`, org admin does not get private mailbox access) | Authorization stayed in `api` memory | `api` mints Ed25519 capability **only after** session/ownership or internal lease verification |
| 2. Outbound lease auth | `services/api/outbound_attachments_v2.go` (`verifyInternalServiceAuth` + `verifyInternalOutboundLease`) | Authenticates `outbound-worker` and resolves `mailboxID` from active DB lease | Authorization stayed in `api` memory | `api` mints `retrieve_stream` capability bound to lease `mailboxID` |
| 3. Inbound routing | `services/mail-router/main.go` | Resolves `mailboxID` from verified recipient/alias PostgreSQL route | `mail-router` sent only `X-Internal-Key` + `mailbox_id` | `mail-router` mints `store`-only Ed25519 capability bound to resolved `mailboxID` |
| 4. Transport to `storage-worker` | `services/api` -> `storage-worker`, `services/mail-router` -> `storage-worker` | Shared `X-Internal-Key` (service auth) | `X-Internal-Key` did not bind `mailbox_id`, `op`, or `prefix` | Both `X-Internal-Key` AND `X-Storage-Capability` (`<b64url_payload>.<b64url_sig>`) are sent |
| 5. Storage boundary | `services/storage-worker/main.go` + `storage_capability.go` | Verifies `X-Internal-Key`, validates `mailbox_id` & `mailboxes/<id>/` prefix, rejects `bucket` overrides | Could not distinguish a substituted valid `mailbox_id` + matching prefix | `requireStorageCapability` verifies Ed25519 signature, `iss`, `aud`, `op`, `mailbox_id`, `prefix`, `iat`/`exp`, and `jti` replay **before** calling `getStorageForMailbox` or `Storage` |

## 2. Asymmetric Capability Design (Ed25519)

- **Why Ed25519 instead of shared HMAC:**
  - `api` holds its own Ed25519 private key (`STORAGE_CAPABILITY_SIGNING_KEY(_FILE)`, default `/run/secrets/api_storage_cap_sk`, `iss: "api"`).
  - `mail-router` holds a **separate** Ed25519 private key (`STORAGE_CAPABILITY_SIGNING_KEY(_FILE)`, default `/run/secrets/mail_router_storage_cap_sk`, `iss: "mail-router"`).
  - `storage-worker` holds **only** the public key map (`STORAGE_CAPABILITY_PUBLIC_KEYS(_FILE)`, default `/run/secrets/storage_capability_public_keys.json`) and therefore **cannot mint** capabilities.
  - **Issuer operation scoping:** `mail-router` is permitted to mint **only** `store`; `api` is permitted to mint `store`, `retrieve`, `retrieve_stream`, `delete`, `list`, `head`, and `system:migrate`.

- **Token Wire Format (`X-Storage-Capability`):** `<base64url(claims_json)>.<base64url(ed25519_sig)>`
  - `v`: `1`
  - `jti`: UUID v4 (single-use replay-checked in `storage-worker` until `exp + 10s`)
  - `iss`: `"api"` or `"mail-router"`
  - `aud`: `"storage-worker"`
  - `sub`: authenticated user ID or internal actor label
  - `mailbox_id`: target mailbox UUID (or `""` exclusively for `system:migrate`)
  - `op`: `"store" | "retrieve" | "retrieve_stream" | "delete" | "list" | "head" | "system:migrate"`
  - `prefix`: `"mailboxes/<mailbox_id>/"` (or exact migration prefix for `system:migrate`)
  - `iat`, `exp`: Unix seconds, max TTL `300s` (default minted TTL `60s`, clock skew tolerance `10s`)

## 3. System-Level Operations
- `/internal/migrate-encrypted` is an explicit system-level operation (no single `mailbox_id`). It **never** silently falls back to unrestricted access: `storage-worker` requires `X-Internal-Key` **plus** `X-Storage-Capability` with `iss: "api"`, `op: "system:migrate"`, `mailbox_id: ""`, and exact `prefix` matching `r.Prefix`.
- `/health` remains unauthenticated liveness.

## 4. Database Schema Impact
- **None.** No PostgreSQL tables, columns, or migrations are required for Ed25519 capability minting, verification, or replay protection.
