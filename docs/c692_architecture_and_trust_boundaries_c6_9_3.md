# BYOS C6.9.3: Architecture & Trust Boundaries

**Audit Date:** `2026-11-28`  
**Scope:** Read-only architectural and trust-boundary mapping across Frontend, Backend, Workers, Infrastructure, and Backup/DR.

---

## 1. Component Inventory

| Layer | Component | Technology / Entrypoint | Purpose |
|---|---|---|---|
| **Frontend** | `apps/public-site` | Astro + SolidJS (`:3002`) | Marketing, docs, legal, SEO |
| **Frontend** | `apps/webmail` | SolidJS + Vite + WASM (`:3001`) | Authenticated zero-knowledge mailbox, calendar, notes, security settings |
| **Frontend** | `apps/control-plane` | SolidJS + Vite (`:3000`) | Org admin/owner onboarding, domains, members, billing/seats |
| **Frontend** | `apps/support-crm` | SolidJS + Vite (`:3003`) | Internal support/operator UI backed by `admin-api` |
| **Backend** | `services/api` | Go (`:8080`) | Primary user/org auth, mailbox/message/attachment APIs, CalDAV, recovery, key directory |
| **Backend** | `services/admin-api` | Go (`:8087`) | Support CRM, org/customer suspension, outbound `outcome_unknown` queue operations |
| **Mail / Workers** | `services/inbound-bridge` | Go SMTP (`:25` / `:8085`) | Inbound SMTP listener -> Rspamd -> `mail-router` |
| **Mail / Workers** | `services/mail-router` | Go (`:8081` / `:8082`) | Recipient lookup, MIME/attachment handling, calls `crypto-worker` + `storage-worker` |
| **Mail / Workers** | `services/native-crypto-worker` | Rust Axum (`packages/crypto-core`, `:8084`) | Server-side X-Wing/X25519 inbound encryption & outbound delivery decryption |
| **Mail / Workers** | `services/storage-worker` | Go (`:8083`) | Object storage abstraction (MinIO / S3 / Drive) for encrypted blobs |
| **Mail / Workers** | `services/outbound-worker` | Rust (`:8086`) | Leased `outbound_queue` processor, DKIM signing, SMTP delivery |
| **Infra** | `byos-postgres`, `byos-migrate` | PostgreSQL 16 (`:5432`) | Relational state, `audit_log`, `auth_challenges`, `outbound_queue`, `archive_command` |
| **Infra** | `byos-redis`, `byos-minio` | Redis 7 (`:6379`), MinIO (`:9000/:9001`) | Rate limits, session/linked-account caches, encrypted blob storage |
| **Infra** | `byos-postfix`, `byos-rspamd`, `byos-mailpit` | Postfix (`:2525->587`), Rspamd (`:11333/:11334`), Mailpit (`:1025/:8025`) | Outbound SMTP relay (to Mailpit in dev) & inbound spam scoring |
| **Backup/DR** | `tools/byos-backup` | Go CLI (`byos-backup-linux`) | `BYOSENC1` WAL archiving, S3/KMS adapters, manifest/PITR tooling |

---

## 2. Architecture & Trust-Boundary Diagram

```mermaid
flowchart TB
  subgraph Untrusted["Untrusted External Zone"]
    ExtSMTP["External SMTP Senders"]
    Browser["Browser Clients (Webmail :3001 / Control Plane :3000 / Public :3002)"]
    SupportUI["Support CRM Browser (:3003)"]
  end

  subgraph EdgeAPI["Application API & Auth Boundary"]
    WebAPI["Core API (services/api :8080)"]
    AdminAPI["Admin API (services/admin-api :8087)"]
  end

  subgraph MailPlane["Mail Ingestion & Delivery Plane"]
    Inbound["inbound-bridge (:25/:8085)"]
    Rspamd["rspamd (:11333/:11334)"]
    Router["mail-router (:8081)"]
    CryptoW["native-crypto-worker (:8084)"]
    Outbound["outbound-worker (:8086)"]
    Postfix["postfix (:587)"]
    Mailpit["mailpit (:1025/:8025)"]
  end

  subgraph DataPlane["Data, Storage & Backup Plane"]
    StorageW["storage-worker (:8083)"]
    MinIO["MinIO / S3 (:9000)"]
    PG["PostgreSQL 16 (:5432)"]
    Redis["Redis 7 (:6379)"]
    BackupCLI["byos-backup WAL Archive"]
  end

  Browser -->|"Authenticated (Session Cookie / WebAuthn / CORS)"| WebAPI
  SupportUI -->|"Administrative access (Agent Token)"| AdminAPI
  ExtSMTP -->|"Untrusted input (SMTP :25)"| Inbound
  Inbound -->|"Plaintext processing (HTTP /check)"| Rspamd
  Inbound -->|"Internal service communication (HTTP)"| Router
  Router -->|"Plaintext processing -> Encrypted (no x-internal-key on /v1/encrypt)"| CryptoW
  Router -->|"Encrypted storage (X-Internal-Key)"| StorageW
  WebAPI -->|"Internal service communication (Postgres superuser byos)"| PG
  WebAPI -->|"Internal service communication (no Redis auth)"| Redis
  WebAPI -->|"Encrypted storage (X-Internal-Key)"| StorageW
  StorageW -->|"Encrypted storage (S3 Secure:false)"| MinIO
  AdminAPI -->|"Administrative access (role_support_agent)"| PG
  Outbound -->|"Internal service communication (outbound_worker_login NoTls)"| PG
  Outbound -->|"Plaintext processing (x-internal-key /v1/outbound/decrypt)"| CryptoW
  Outbound -->|"Plaintext processing (SMTP)"| Postfix
  Postfix -->|"Plaintext processing (Dev Relay)"| Mailpit
  PG -->|"Encrypted storage (BYOSENC1 archive_command)"| BackupCLI
```

---

## 3. Plaintext Exposure & Key Custody Boundaries

1. **Browser Client (`apps/webmail`):**
   - **Expected:** Client-side WASM (`byos-crypto-core`) holds unwrapped private keys in memory only; ciphertext leaves browser.
   - **Actual Gaps Observed:**
     - `apps/webmail/src/session_isolation.ts:174` writes plaintext hex `mailboxSkHex`, `signingSeedHex`, `xwingSeedHex`, and `searchKeyHex` into `sessionStorage["byos_session_vault"]`.
     - `apps/webmail/src/persistent_session.ts:187` stores `byos_persistent_token_<userId>` in `localStorage`.
     - `apps/webmail/src/App.tsx:4374, 4583, 7507, 7551` writes decrypted message subjects, 80–100 char body snippets, pending sends, and offline drafts (plaintext `subject`, `body`, `bodyHtml`) into `sessionStorage` / IndexedDB (`byos-offline`).
     - `packages/crypto-core/src/lib.rs:2107-2816` passes seeds, passphrases, and decrypted plaintexts across the WASM boundary as immutable JS strings.
2. **Inbound Mail (`inbound-bridge` -> `mail-router` -> `native-crypto-worker` -> `storage-worker`):**
   - Plaintext exists in memory across `inbound-bridge`, `rspamd`, `mail-router`, and `native-crypto-worker` until `native-crypto-worker` seals the message under the recipient's X-Wing/X25519 public key.
3. **Outbound Mail (`outbound-worker` -> `native-crypto-worker` -> `postfix`):**
   - Outbound message bodies/attachments are decrypted server-side at send time by `outbound-worker` using `OUTBOUND_DELIVERY_SK` / `native-crypto-worker` for DKIM signing and SMTP transmission.
4. **Database & Support Boundary:**
   - `role_support_agent` is excluded from key/body ciphertext columns (`030`, `067`, `075` trigger), **except** `drafts.subject` (`030:41`, if unencrypted) and `storage_connections.*` (`030:45-46` broken column-level `REVOKE`).

---

## 4. Role Data-Access Matrix

| Resource | Mailbox Owner | Org Owner | Org Admin | Support Agent (`role_support_agent`) | Platform / System Admin (`byos` DB) |
|---|---|---|---|---|---|
| **Private Mailbox Ciphertexts & Blobs** | Read/Write (own + linked) | Denied | Denied | Denied | Raw ciphertext only |
| **Wrapped User/Mailbox Keys** | Read/Rotate (own) | Denied | Denied | Denied | Raw wrapped bytes only |
| **Message Open Tracking (`tracking.go`)** | Read/Write | **Bypass (`tracking.go:158`)** | **Bypass (`tracking.go:158`)** | Denied | Full |
| **Masked & Mailbox Aliases** | Read/Write | **Reads/Modifies Others'** | **Reads/Modifies Others'** | Denied | Full |
| **Email Import (`import.go`)** | Read/Write | **BOLA (`import.go:131`)** | **BOLA (`import.go:131`)** | Denied | Full |
| **Org Storage Connections (`storage.go`)** | **Missing Admin Check (any member)** | Read/Write/Delete | Read/Write/Delete | **DB `SELECT *` (`030:45-46`)** | Full |
| **Support Tickets & Outbound `outcome_unknown`** | Own tickets only | Own tickets only | Own tickets only | All tickets + 1 retry (`075`) | All tickets + 2 retries |
