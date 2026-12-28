# Algorithms and Protocols

This inventory records purpose and observed reachability. It does not equate dependency presence with production use.

| Primitive | Purpose and implementation | Observed use / status | Compatibility note |
|---|---|---|---|
| X25519 | Classical Diffie-Hellman KEM input. Rust: `packages/crypto-core/src/lib.rs`, `crypto/hpke/x25519.go`. | Active for stored-message key wrapping fallback and attachment v2 owner CEK wrapping; also used by outbound delivery and other key-wrap paths. | Envelope identifiers include `HPKE-X25519-AES256GCM-v1`; exact AAD/version is caller-specific. |
| ML-KEM-768 | Post-quantum KEM, Rust `ml-kem` implementation and `crypto/core/combiner.go`. | Active as a component of X-Wing paths where those callers select X-Wing; not a symmetric cipher or general mailbox key. | Encapsulation/decapsulation key and ciphertext sizes are protocol-format constraints. |
| X-Wing | Hybrid KEM combining ML-KEM-768 and X25519 (`packages/crypto-core/src/xwing.rs`, `xwing_hpke.rs`, `crypto/core/combiner.go`). | Reachable from native crypto worker message encryption when an X-Wing public key is supplied and from Path A envelope helpers. | Message X-Wing and attachment owner wrap are separate protocol decisions. Attachment v2 owner wrap remains X25519 in `docs/attachment_encryption_protocol_v2.md`. |
| HPKE | RFC 9180 style key encapsulation plus key derivation and AEAD, implemented in Rust core and Go `crypto/hpke`. | Active in X25519 content-key, outbound-delivery, and attachment-wrap flows. X-Wing HPKE-like envelopes use separate implementation/code paths. | Algorithm label, envelope version, AAD, recipient key type, and nonce/ciphertext framing must match. Do not call every BYOS wrap “HPKE” without its exact suite. |
| HKDF-SHA-256 | Derives context-separated keys/seeds in `packages/crypto-core/src/lib.rs`; used inside HPKE suites and for root/search/recovery/signing/X-Wing derivation. | Active in crypto-core functions; specific outputs are caller/flow dependent. | Labels, salt, info, mailbox ID, and epoch are compatibility inputs. |
| AES-256-GCM | AEAD for message bodies, attachment blobs, wrapped secret envelopes, and other crypto-core payloads. | Active in message/attachment paths and key-wrap helpers. | AAD, version byte, nonce, and tag formats vary by protocol. |
| Ed25519 | Sign/verify recovery-auth messages and mailbox Path A envelope signatures; Go storage worker verifies signed storage capabilities. | Active in those separate flows (`packages/crypto-core/src/lib.rs`; `services/storage-worker/storage_capability.go`). | Recovery signatures, mailbox-message signatures, and storage-capability signatures have different keys/claims and must not be conflated. |
| Argon2id | Server password verifier in `services/api/auth.go`; passphrase/KDF functions in crypto-core for wrapped-key operations. | Active in password hashing and client key unwrap/wrap paths. | Server password parameters are m=65536 KiB, t=3, p=2, 32-byte output, 16-byte random salt. Crypto-core passphrase derivation has its own frozen parameter set; see `packages/crypto-core/src/lib.rs:285-320`. |
| SHA-256 / SHA3-256 | Hashes session tokens, object/metadata digests, and X-Wing combiner inputs in separate flows. | Active where called. | Hashing is not encryption or origin authentication. |

## Explicitly not inferred

- Ed25519 presence does not mean every stored email is signed or sender-authenticated.
- X-Wing dependency/source presence does not mean every mailbox/message uses X-Wing.
- Argon2id authentication password hashing is distinct from client-side passphrase wrapping of mailbox keys.
- The legacy Go `crypto/hpke` package's existence does not establish that its routines are the active app call path.
- No cryptographic experiment or test suite was run for this documentation task.

