# Security Architecture and Trust Boundaries

## Implemented shape

The browser authenticates to `services/api` and receives mailbox metadata including wrapped key material. Webmail runs crypto through the generated Rust/WASM package and browser worker helpers. The API and mail services persist metadata and coordinate worker requests. PostgreSQL stores policy, routing, message metadata, wrapped keys, and queue state. Object providers store encrypted message/attachment objects. This is not one uniform zero-knowledge boundary: different mail paths send plaintext to backend services.

The editable overview is [04-security-crypto.mmd](../diagrams/04-security-crypto.mmd). Its labels distinguish source-visible paths from trust assumptions; it does not claim every process is running or that deployment networking is private.

## Trust zones and observations

| Boundary | Source evidence | What crosses it | Limit |
|---|---|---|---|
| Browser ↔ API | `services/api/auth.go`, `cors.go`, `apps/webmail/src/message_crypto.ts`, `crypto_worker_ops.ts` | Session cookie/API data, wrapped private-key material, encrypted message metadata, and client decrypt requests | API returns wrapped key fields; repository source alone does not establish browser memory or device compromise resistance. |
| Inbound SMTP → mail processing | `services/inbound-bridge`, `services/mail-router/main.go:547-575,732-755` | Raw MIME plaintext is accepted and sent to crypto-worker with recipient public key; router stores returned ciphertext | Inbound SMTP is a plaintext boundary; crypto-worker sees raw MIME plaintext. |
| API/mail-router → crypto-worker | `packages/crypto-core/src/bin/native-crypto-worker.rs`, `services/mail-router/main.go:732-755` | Encrypt request plaintext and public key; response ciphertext/wrapped content key | Worker has an internal-key startup requirement in source. Effective deployed key distribution and transport are not established here. |
| API/mail-router → storage-worker | `services/storage-worker/main.go`, `storage_capability.go`; C6.9.7 reports | Object bytes, object keys, mailbox identifiers, short-lived signed capabilities, internal service key | Storage worker can read/write provider objects and routing metadata; source intent is ciphertext persistence. No claim is made that it cannot access all data from every alternate endpoint. |
| PostgreSQL / Redis | migrations, API/worker queries, Compose declaration | Mailbox/user policy, wrapped key bytes, message metadata, object pointers, queue records, session hashes | Runtime roles and ACLs can differ from migration declarations; storage-worker identity setup is separately blocked in the map. |
| Outbound worker → SMTP | `services/outbound-worker/src/main.rs:3505,3769-3863` | Decrypted MIME and fetched/decrypted attachment bytes are assembled and sent through SMTP | Plaintext is required at the SMTP delivery boundary. This is not external-recipient end-to-end encryption. |
| Admin API / Support CRM | `services/admin-api/main.go`, `services/admin-api/handlers` | Privileged operational requests and audit records | Development mock auth branches exist behind dev-mode checks; current runtime mode and credentials were not inspected. |

## Source-level compatibility question

The native crypto worker's `encrypt_payload` dispatch uses X-Wing when `mailbox_xwing_public_key` is supplied (`packages/crypto-core/src/lib.rs:812-829`). Mail-router passes this key when present (`services/mail-router/main.go:732-743`). The ordinary stored-message Webmail branch calls `decryptMessageEnvelope`, which calls `wasm_hpke_open` (`apps/webmail/src/App.tsx:4547-4553`, `apps/webmail/src/message_crypto.ts:230-255`); that WASM export opens the X25519 HPKE format (`packages/crypto-core/src/lib.rs:2488-2496`). A distinct `xwing_envelope_json` branch uses `decryptPathAEnvelope` (`App.tsx:4529-4533`).

This call-path difference is an observed source fact and an unresolved compatibility question. Repository inspection did not establish whether the inbound X-Wing route is enabled for the deployed mailbox population, whether an adapter converts that format, or what current runtime behavior is. Do not treat the presence of the X-Wing primitive as evidence that stored inbound X-Wing messages are readable end to end.

## Intended versus observed boundaries

`docs/02-crypto-spec.md` and older architecture reports contain protocol and threat-model intent. The statements here use current source call sites where possible. No active database, container network, secret file value, customer mailbox, browser session, cloud account, or production deployment was inspected. See [open findings](historical-and-open-findings.md).

