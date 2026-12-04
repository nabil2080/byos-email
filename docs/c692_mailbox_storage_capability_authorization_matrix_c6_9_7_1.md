# C6.9.7.1 Mailbox Storage Capability Authorization Matrix

**Date:** 2026-12-04  
**Scope:** `services/storage-worker`, `services/api`, `services/mail-router`

## 1. Endpoint Verification & Rejection Matrix

| Endpoint | `X-Internal-Key` | `op` Claim | `mailbox_id` & `prefix` Binding | Allowed Issuers | Failure Status & Adapter Calls |
|---|---|---|---|---|---|
| `POST /api/store` (JSON & octet-stream) | Required (`403`/`503`) | `store` | `claims.MailboxID == req.MailboxID`, `claims.Prefix` within `mailboxes/<id>/`, `object_key` under `claims.Prefix` | `api`, `mail-router` | `400`/`401`/`403`/`503`, `0` adapter calls |
| `POST /api/retrieve` | Required | `retrieve` | Same as above | `api` only (`mail-router` rejected `403`) | `400`/`401`/`403`/`503`, `0` adapter calls |
| `POST /api/retrieve-stream` | Required | `retrieve_stream` | Same as above | `api` only | `400`/`401`/`403`/`503`, `0` adapter calls |
| `POST /api/delete` | Required | `delete` | Same as above | `api` only | `400`/`401`/`403`/`503`, `0` adapter calls |
| `GET/POST /api/list` | Required | `list` | `claims.MailboxID == req.MailboxID`, `prefix` under `claims.Prefix` | `api` only | `400`/`401`/`403`/`503`, `0` adapter calls |
| `POST /api/head` | Required | `head` | Same as above | `api` only | `400`/`401`/`403`/`503`, `0` adapter calls |
| `POST /internal/migrate-encrypted` | Required | `system:migrate` | `claims.MailboxID == ""`, `claims.Prefix == r.Prefix` | `api` only | `400`/`401`/`403`/`503`, `0` adapter calls |

## 2. Capability Rejection Conditions Tested (`TestC697_1_MailboxCapabilityAuthorizationMatrix`)

| Scenario | Expected Result | Storage Adapter Calls |
|---|---|---|
| Missing `X-Storage-Capability` (all 6 ops) | `401 Unauthorized` | `0` |
| Malformed token / tampered signature | `401 Unauthorized` | `0` |
| Expired capability (`exp < now`) | `401 Unauthorized` | `0` |
| Replayed `jti` | `401 Unauthorized` | `0` |
| Incorrect `aud` (`!= "storage-worker"`) | `403 Forbidden` | `0` |
| Unauthorized `iss` (unknown key) | `403 Forbidden` | `0` |
| Unauthorized `op` (`retrieve` cap on `delete`, or `mail-router` minting `retrieve`) | `403 Forbidden` | `0` |
| Alice's capability with Bob's `object_key` | `400 Bad Request` | `0` |
| Alice's capability with Bob's `mailbox_id` & Bob's `object_key` (all 6 ops) | `403 Forbidden` | `0` |
| Alice's capability with Bob's `prefix` claim | `403 Forbidden` | `0` |
| Alice's valid capabilities for Alice's objects (all 6 ops) | `200 OK` | Invoked normally |
| `mail-router` valid `store` capability for resolved recipient | `200 OK` | Invoked normally |
