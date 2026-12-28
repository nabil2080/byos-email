# Key Hierarchy and Ownership

## Current private mailbox shape

The current mailbox creation API rejects `org_managed`, permits only `private`, requires a mailbox public key and wrapped private-key payload, and rejects a root-secret-wrap field in that request (`services/api/mailboxes.go:210-276`). Invitation claiming accepts user-wrapped mailbox key material and sets mailbox public-key fields (`services/api/invitations.go:381-406,550-561`). These paths make the user/client responsible for submitting the key material; the API stores it and enforces identity/authorization but does not perform the client unwrap in those handlers.

Mailbox rows have fields including `user_id`, `mode`, `mailbox_pk`, `mailbox_sk_wrapped`, `wrapped_sk_user`, `previous_wrapped_sk_user`, `mailbox_sk_version`, `mailbox_xwing_pk`, `key_epoch`, and signing-key fields across migration history. Organization membership is still present for billing, domain, and policy; that does not itself mean the organization owns the private mailbox secret.

## Material and access

| Material | Stored or derived where | Who uses it in observed code | What is not established |
|---|---|---|---|
| X25519 mailbox private key | Wrapped representations in mailbox/user records; client WASM unwrap helpers | Webmail message, draft, and attachment operations | No live database schema or secret values were inspected. |
| X25519 mailbox public key | `mailboxes.mailbox_pk`, returned/published through API paths | Crypto worker message encryption fallback and attachment owner wrapping | Public-key provenance/pinning beyond authenticated API transport is not established for each flow. |
| X-Wing mailbox seed/private key | Derived from root secret in crypto-core; wrapped seed helpers and browser worker operations | Path A envelope open/sign operations and X-Wing message encrypt selection | Whether all mailbox types provision or unlock the X-Wing seed consistently is unclear. |
| X-Wing and Ed25519 public keys | Mailbox columns and authenticated key-directory response | X-Wing recipient encapsulation and Path A sender verification | Key-directory compromise and user-facing trust confirmation policy need separate design evidence. |
| Root secret | Crypto-core derives/uses it to wrap mailbox and derived keys; database has `root_secrets` relation | Client-side recovery/key hierarchy operations | Current creation semantics contain both legacy/root-secret fields and user-wrapped fields; device/recovery linkage is not a single obvious model. |
| Outbound delivery secret | File/configuration read by crypto worker/outbound worker | Outbound worker decrypts send-token/message and delivery attachment wraps | Runtime secret provisioning and rotation state were not inspected. |
| Storage capability signing keys | API/mail-router signing side; storage worker loads configured Ed25519 public keys | Authorize mailbox/object operation tuples | Migration-077 DB login provisioning and secret delivery remain a separate blocked local setup. |

## Password and mailbox key relationship

`crypto_worker_ops.ts:134-176` parses `wrapped_sk_user`, calls `wasm_passphrase_unwrap_key(payload.password, salt, envelope)`, checks for a 32-byte mailbox key, and derives a search key. `message_crypto.ts:210-220` creates a fresh salt and calls `wasm_passphrase_wrap_key`. This demonstrates a password/passphrase-based client unwrap path; the API also has a `mailbox_sk_wrapped` field with different encoding/usage. The exact canonical production representation across new account creation, mailbox creation, invitation claim, legacy recovery, and every client is not consolidated in one type-level contract.

The API login/session credential and the mailbox private key are related by user workflow but are not the same key: API password verification stores a password hash, while browser crypto code separately unwraps mailbox key bytes. Password change/reset behavior can nevertheless affect wrapped-key continuity, so it must be reviewed with the recovery flows.

## Multiple devices

The source returns wrapped key material to authenticated clients and keeps in-memory/session vault state in `apps/webmail/src/session_isolation.ts`. No distinct per-device mailbox-key wrapping registry or full device enrollment/key-delivery protocol was established in the inspected paths. Do not infer hardware-backed or device-bound private keys from passkeys: passkeys are authentication factors in the inspected API, not the mailbox-key wrap itself.

See [key lifecycle](key-lifecycle.md), [mailbox ownership](../identity-and-access/mailbox-ownership.md), and [open questions](../historical-and-open-findings.md).

