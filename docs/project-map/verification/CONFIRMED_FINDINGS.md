# Findings Register

## F-001 — Ordinary inbound X-Wing wrapper is sent to the X25519 opener

- **Area:** Email processing / Storage / Cryptography
- **Affected components:** `mail-router`, `message-api`, `storage-encryption`
- **Classification:** Static source trace shows an incompatible decryption boundary when a mailbox has a non-empty X-Wing public key.
- **Expected:** A stored message encrypted by the selected mailbox wrapping algorithm is opened by a matching client path.
- **Observed:** The router supplies the X-Wing public key to the crypto worker. The worker creates a non-empty binary X-Wing wrapped content key and labels the record `HPKE-XWing-AES256GCM-v1`. The body API only returns the separate `xwing_envelope_json` field when that algorithm's wrapped-key column is empty. Otherwise Webmail's ordinary message path calls `wasm_hpke_open`, which uses the X25519 HPKE implementation.
- **Evidence:** [Crypto compatibility investigation](crypto-compatibility-investigation.md), including source excerpts and exact line references.
- **Runtime reproduction:** UNTESTED. No existing database or service was queried; the host has no Cargo tool on PATH. The next safe reproduction steps are listed in the dedicated report.
- **Impact/severity:** Compatibility failure for the affected inbound message path; no vulnerability classification is made by this audit.
- **Owner decision:** Decide whether ordinary inbound storage should use the X-Wing JSON-envelope path or whether the application needs an algorithm-aware binary-envelope opener. This audit does not choose or implement a repair.

## F-002 — Source inspection emitted development fallback credential values

- **Area:** Local development configuration
- **Affected files:** `infra/docker-compose.yml`, `services/api/domains.go`
- **Observed:** Two source-inspection command outputs included existing local development fallback values. They are deliberately omitted here and from all other audit artifacts. No production credentials, customer data, existing service state, or external provider was accessed.
- **Handling:** Continue only with command output that suppresses any line matching key, secret, token, password, credential, or database-connection terms. Do not copy the values into reports or evidence artifacts.
- **Impact/severity:** Audit output handling incident; the underlying source defaults require an owner security review under a separate authorized change. This audit does not edit configuration or rotate values.
- **Owner decision:** Review whether the development defaults should remain in source and whether the exposed values need replacement in any local environment. No live rotation was performed.
