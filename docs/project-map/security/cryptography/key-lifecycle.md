# Key Lifecycle

## Generation and wrapping

- Mailbox/account setup accepts client-produced mailbox public and wrapped-private-key representations. Claiming an invitation activates the mailbox and stores `mailbox_pk`, `mailbox_sk_wrapped`, `wrapped_sk_user`, and optionally `mailbox_xwing_pk` (`services/api/invitations.go:381-406,475-495,550-561`).
- Crypto core derives a root secret from entropy with HKDF-SHA-256 and has separate derivation/wrap helpers for mailbox, search, recovery-auth, signing, and X-Wing material (`packages/crypto-core/src/lib.rs:123-151,186-218,252-320,867-930`). These routines are not one universal key path; their active callers vary.
- User-wrapped private-key fields are returned in authenticated account/mailbox responses. Webmail's Worker/WASM unwrap path takes a password/passphrase and returns key bytes to the client process.

## Unlock and session lifetime

The browser maintains mailbox key state in application memory and a session vault. `apps/webmail/src/session_isolation.ts` includes clearing/legacy-key purge and helper paths; `crypto_worker_ops.ts` transfers key buffers to worker operations. This reduces some persistence exposure but does not protect against a compromised browser process, malicious extension, active XSS, or a user device compromise. Exact browser-memory zeroization guarantees across all call sites were not established.

## Rotation, prior keys, and recovery

- `previous_wrapped_sk_user` is carried by API response types and Webmail keeps historical locked-key/unlock paths. It is not evidence that every prior key can be recovered or that rotation is atomic.
- `mailbox_sk_version`, candidate mailbox keys, and `mailbox_key_reactivations` support versioned/recovery transitions in schema and `services/api/recovery_flow.go`.
- Account recovery uses a user `recovery_auth_pk` verifier and client-derived signing material (`services/api/recovery.go`, `packages/crypto-core/src/lib.rs:146-184,2354-2360`). The API stores/verifies public proof; it is not organization escrow of a mailbox private key.
- The attachment v2 spec records a source inspection finding that some recovery/password-reset key-publication paths may change `mailbox_pk` without incrementing `mailbox_sk_version`. The report's exact lines and proposed follow-up are in `docs/attachment_encryption_protocol_v2.md`. This map did not re-audit or change that code; treat rotation binding as unresolved until the call paths and current tests are reconciled.

## Credential change and recovery limits

Changing a login password, resetting credentials, and reactivating a mailbox key are distinct operations in the source. A password hash update does not by itself prove mailbox key rewrapping. Historical key recovery/reactivation reports describe additional compatibility paths, including old wrapped keys. The source does not establish a simple “forgot password means mailbox data is recoverable” guarantee. Recovery availability, loss semantics, and multi-device behavior require explicit owner-facing product language.

## Evidence boundary

These are source/schema observations. No key was generated, rotated, recovered, or inspected as part of this work. The running migration level, mailbox values, and production keyring contents are unknown.

