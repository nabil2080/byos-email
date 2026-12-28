# Cryptographic Overview

## Distinct jobs

BYOS contains multiple cryptographic jobs, not a single universal envelope:

1. User-password authentication is server-side Argon2id password hashing in `services/api/auth.go`.
2. Mailbox private-key material has password/passphrase-wrapped and root-secret-wrapped representations handled by the Rust crypto core and browser WASM. API/database paths store wrapped bytes and public keys; Webmail unwraps key material client-side for supported operations.
3. Stored message content uses a fresh content-encryption key (CEK), AES-256-GCM for the message body, and a public-key wrapped CEK. The crypto worker can select X25519 HPKE or X-Wing based on request fields.
4. Path A envelope helpers use X-Wing KEM, AES-GCM, and Ed25519 signatures in the browser/WASM and crypto core.
5. Attachment v2 uses a random CEK, AES-GCM object encryption, and an X25519 HPKE owner wrap. Its separate outbound delivery wrap grants the SMTP worker access for one delivery. The v2 spec explicitly defers X-Wing for the owner wrap.
6. Outbound message delivery uses a delivery-specific encrypted message and a wrapped send token; the outbound worker has private delivery key material so it can decrypt before SMTP.
7. Other uses include HKDF-derived search/recovery/signing/X-Wing seeds, Argon2id passphrase derivation, and Ed25519-signed storage capabilities.

## What the design does not establish

The repository does not support describing all email as sender-to-recipient end-to-end encrypted. Inbound external mail arrives as SMTP plaintext and is passed through backend processing; outbound external delivery is opened by the outbound worker for MIME/SMTP. Stored object encryption protects persisted payloads at rest within that design, but it is not the same property as end-to-end encryption against the BYOS service operators.

## Reachability distinctions

- Active inbound processing reaches the native crypto worker through mail-router `/v1/encrypt` (`services/mail-router/main.go:551,732-755`; `packages/crypto-core/src/bin/native-crypto-worker.rs`). It supplies mailbox public keys, not mailbox private keys.
- Webmail stored-message open reaches `wasm_hpke_open` through `decryptMessageEnvelope` (`apps/webmail/src/App.tsx:4547-4553`; `message_crypto.ts:230-255`). Path A X-Wing reads use another helper.
- Go `crypto/hpke` contains X25519/X-Wing envelope implementations and tests. Production source call sites for these package functions were not found in the inspected application path; do not infer they are the active Webmail route solely from the package name.
- `packages/crypto-core` exports message, attachment, key wrapping, recovery, outbound, X-Wing, and WASM APIs. Some exports are called from browser/worker code; others have CLI or test-only reachability. The source files named below identify the active caller where established.

## Versioning

Envelope identifiers distinguish X25519 and X-Wing formats (`crypto/hpke/dispatch.go`, `crypto/envelope`), while message records carry encryption/AAD version and wrapped-key algorithm fields. Attachment rows carry crypto and AAD versions (`infra/postgres/migrations/070_attachment_encryption_v2_and_delivery.sql`). Version fields are part of compatibility behavior and must not be treated as interchangeable.

See [algorithms and protocols](algorithms-and-protocols.md), [key hierarchy](key-hierarchy-and-ownership.md), and [message/attachment flows](message-and-attachment-encryption.md).

