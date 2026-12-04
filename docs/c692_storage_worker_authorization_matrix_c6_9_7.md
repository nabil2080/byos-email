# C6.9.7 Storage Worker Authorization Matrix (`C693-CRIT-03`)

**Date:** 2026-12-04  
**Scope:** `services/storage-worker/main.go`, `services/mail-router/main.go`

## 1. Endpoint Authorization & Tenant Isolation Matrix

| Endpoint | Auth Requirement | `mailbox_id` Required | Key / Prefix Constraint | Caller `Bucket` Override | Unreachable / Missing Backend Behavior |
|---|---|---|---|---|---|
| `GET /health` | None (liveness) | No | N/A | N/A | Returns `200` healthy JSON |
| `POST /api/store` (JSON & `application/octet-stream`) | `X-Internal-Key` (`requireInternalKey`, constant-time) | **Yes** (`validateMailboxID`, `^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$`) | `mailboxes/<mailbox_id>/<non-empty-key>`; rejects `..`, `\`, leading `/`, NUL, `%`-encoded traversal | **Rejected (`400`)** (`bucket override is not allowed`) | `500` / `503 storage_disconnected` (no `/tmp` fallback) |
| `POST /api/retrieve` | `X-Internal-Key` | **Yes** (`validateMailboxID`) | `mailboxes/<mailbox_id>/<non-empty-key>` + traversal rejection | **Rejected (`400`)** | `500` / `503 storage_disconnected` |
| `POST /api/retrieve-stream` | `X-Internal-Key` | **Yes** (`validateMailboxID`) | `mailboxes/<mailbox_id>/<non-empty-key>` + traversal rejection | **Rejected (`400`)** | `502` / `503 storage_disconnected` / `404` |
| `POST /api/delete` | `X-Internal-Key` | **Yes** (`validateMailboxID`) | `mailboxes/<mailbox_id>/<non-empty-key>` + traversal rejection | **Rejected (`400`)** | `500` / `503 storage_disconnected` |
| `GET/POST /api/list` | `X-Internal-Key` | **Yes** (`validateMailboxID`) | Defaults empty `prefix` to `mailboxes/<mailbox_id>/`; rejects any prefix outside `mailboxes/<mailbox_id>/` or with traversal | **Rejected (`400`)** | `500` / `503 storage_disconnected` |
| `POST /api/head` | `X-Internal-Key` | **Yes** (`validateMailboxID`) | `mailboxes/<mailbox_id>/<non-empty-key>` + traversal rejection | **Rejected (`400`)** | `404` / `500` / `503 storage_disconnected` |
| `POST /internal/migrate-encrypted` | `X-Internal-Key` | System migration (DEK-encrypted source/target configs) | Explicitly separated `/internal/*` route | Uses DEK-decrypted connection configs only | `400` / `500` / `502` |
| `POST /internal/encrypt`, `/internal/decrypt`, `/internal/test`, `/internal/test-encrypted`, `/internal/google-drive-refresh` | `X-Internal-Key` | System config/crypto ops | Explicitly separated `/internal/*` routes | N/A | Fail closed on missing DEK |

## 2. S3 Transport Security Policy (`resolveS3EndpointAndTLS` / `NewS3StorageWithConfig`)

| Environment (`BYOS_ENV`) | Endpoint / Config | Resulting `Secure` Flag | Outcome |
|---|---|---|---|
| `production` / unset | `s3.example.com:443` | `true` (TLS + cert verify) | Allowed |
| `production` / unset | `https://s3.example.com` | `true` (TLS + cert verify) | Allowed |
| `production` / unset | `http://minio:9000` or `http://s3.example.com` | N/A | **Rejected (fail closed)** |
| `production` / unset | `secure: false` or `use_ssl: false` in config | N/A | **Rejected (fail closed)** |
| `development` | `minio:9000` / `http://minio:9000` / `http://localhost:9000` | `false` (local dev MinIO only) | Allowed |
| `development` | `http://s3.amazonaws.com` (non-local host) | N/A | **Rejected (fail closed)** |
| `development` | `https://s3.example.com` | `true` (TLS + cert verify) | Allowed |
