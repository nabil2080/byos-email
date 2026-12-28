# Message and Attachment Encryption Flows

## Incoming external message

1. The inbound bridge accepts SMTP bytes and forwards a message through filtering/routing services. External SMTP input may be plaintext.
2. Mail-router allocates a mailbox sequence, removes Bcc from stored raw MIME, resolves a mailbox route, and submits the MIME plaintext plus mailbox public key(s) to crypto-worker (`services/mail-router/main.go:536-575,732-755`).
3. Native crypto-worker makes a random 32-byte CEK, AES-256-GCM encrypts the message with canonical mailbox/sequence/version AAD, and wraps the CEK using X-Wing if `mailbox_xwing_public_key` is supplied or X25519 HPKE otherwise (`packages/crypto-core/src/lib.rs:644-716,803-830`).
4. Mail-router writes ciphertext through storage-worker and stores wrapped CEK, algorithm, sequence, version, IV, and metadata in PostgreSQL (`main.go:556-650`).
5. Webmail fetches the object and metadata; its ordinary stored-message decrypt helper opens an X25519 HPKE content-key wrap and AES-GCM body. A separate `xwing_envelope_json` branch opens a Path A X-Wing envelope.

The source-level difference between crypto-worker X-Wing selection and the ordinary stored-message X25519 opener is an unresolved compatibility question in [architecture](../security-architecture.md). No user data or runtime flow was exercised.

## Message metadata and plaintext

Message metadata such as sender, recipients, routing IDs, sequence, folder/thread fields, timestamps, and object references is stored separately from encrypted MIME. Bcc is stripped from the stored raw MIME path before encryption; visible recipient metadata is built per mailbox in mail-router. This is metadata minimization, not metadata encryption. Rules, routing, filtering, threading, and SMTP delivery operate on some message headers/content before or after encryption.

## Drafts

Webmail encrypts draft payloads client-side with AES-GCM and mailbox-specific AAD (`apps/webmail/src/message_crypto.ts:267-293`) before the drafts API stores them. Draft retrieval returns encrypted payload for browser decryption. The precise coverage of each metadata field varies by endpoint; do not assume the draft row hides all recipients, timestamps, IDs, or status.

## Attachments

- Legacy attachment v1 stores an AES-GCM encrypted blob using a mailbox key path; client retrieval decrypts in Webmail.
- Attachment v2 uses a random CEK for the attachment blob, then wraps the CEK to the mailbox owner's X25519 public key under `HPKE-X25519-AES256GCM-v1`. The API validates mailbox/key-version binding and stores encrypted object bytes plus wrap/digests (`apps/webmail/src/attachment_crypto.ts`, `services/api/attachments.go:411-498`, migration 070).
- For outbound delivery, the client creates a separate delivery-scoped CEK wrap for the outbound worker. That worker fetches and decrypts attachment bytes, assembles MIME, and sends through SMTP. The attachment protocol document says X-Wing owner wrapping is deferred.

Attachment details and canonical AAD/version constraints live in `docs/attachment_encryption_protocol_v2.md`; that document includes a source finding about mailbox key-version increments that remains an open item here.

## Outbound external message

Webmail's Path B obtains a public delivery key and reservation, encrypts MIME using the outbound delivery key path, and submits ciphertext plus wrapped send token to API (`apps/webmail/src/App.tsx:619-653`). The API/DB/Redis queue holds encrypted payload and routing metadata. Outbound worker opens the send-token/message and attachment grants, builds MIME, and submits it to Postfix/relay. Plaintext exists in the browser before encryption and in the outbound worker for final SMTP construction; external SMTP itself does not provide BYOS message-level end-to-end encryption.

## What is not claimed

- No general sender-to-recipient E2EE guarantee for ordinary inbound or outbound SMTP mail.
- No universal encryption of addresses, routing, timestamps, or message metadata.
- No guarantee that every message selects the same public-key algorithm.
- No guarantee that stored ciphertext remains unreadable after compromise of a browser, worker with relevant secret, or service that handles plaintext.

