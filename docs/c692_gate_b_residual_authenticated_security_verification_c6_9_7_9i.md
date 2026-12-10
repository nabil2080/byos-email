# C6.9.7.9I Residual Authenticated Security Verification Report

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9I  
**Result:** **PASS (Verification Objectives)** — with **Operational Environment Notice** (a system/Docker restart ~7 minutes before C6.9.7.9I began auto-started `byos-inbound-bridge`, `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, and `byos-rspamd`; Antigravity did not start, stop, or recreate any container during C6.9.7.9I, and active `byos` DB + `api`/`storage-worker` safeguards remained completely intact).

---

## 1. Positive `crypto-worker` Authentication (Live Container)

- **Route & Schema Inspected:** `packages/crypto-core/src/bin/native-crypto-worker.rs:133-168, 205-223` (`POST /v1/encrypt` protected by `require_internal_key` middleware) and `packages/crypto-core/src/lib.rs:754-851` (`EncryptRequest`). Purely stateless in-memory encryption — sends, receives, and queues zero email.
- **Live Execution from `byos-api` -> `http://crypto-worker:8084/v1/encrypt`** (synthetic UUID `00000000-0000-4000-8000-000000c6979d`, synthetic X25519 key, synthetic plaintext; internal key and response ciphertexts redacted):
```text
=== 1. MISSING X-Internal-Key ===
Connecting to crypto-worker:8084 (172.18.0.10:8084)
  HTTP/1.1 401 Unauthorized
=== 2. WRONG X-Internal-Key ===
Connecting to crypto-worker:8084 (172.18.0.10:8084)
  HTTP/1.1 401 Unauthorized
=== 3. VALID X-Internal-Key ===
Connecting to crypto-worker:8084 (172.18.0.10:8084)
  HTTP/1.1 200 OK
{"ciphertext":"REDACTED","content_key_hpke_wrapped":"REDACTED","encryption_iv":"REDACTED","bundle_hash":"REDACTED","encryption_version":1,"aad_version":1,"wrapped_key_algorithm":"HPKE-X25519-AES256GCM-v1"}
```

---

## 2. Authenticated Mailbox Isolation (Isolated Disposable DB `byos_test`)

- **Fixture:** Existing isolated disposable PostgreSQL container `byos_relb_pg` (`2f8732ec21f3`, `127.0.0.1:55432`, database `byos_test`, 54 tables pre-existing; zero migrations applied; active `byos` DB untouched and refused by `validateTestDSNString` in `services/api/api_test.go:26-57`).

### Raw `go test` Output (`services/api`)
Run 1 (`TestC5_*`, `TestLogoutCookieClearing`, `TestC692AB_*`, `TestC695_*`, `TestC697_*`, `TestUserMailboxesIsolation_PrivatePolicy`, `TestOrgMailboxesRoleEnforcement`):
```text
=== RUN   TestC5_CrossMailboxIsolation
    authorization_c5_test.go:83: [test-db] Using test database 'byos_test' on host '127.0.0.1'
--- PASS: TestC5_CrossMailboxIsolation (1.58s)
=== RUN   TestC5_ActiveMailboxHeaderProtection
--- PASS: TestC5_ActiveMailboxHeaderProtection (0.49s)
=== RUN   TestC5_MailboxProbeElimination
--- PASS: TestC5_MailboxProbeElimination (0.48s)
=== RUN   TestLogoutCookieClearing
--- PASS: TestLogoutCookieClearing (0.00s)
=== RUN   TestC692AB_LogoutInvalidatesStepUpChallenges
--- PASS: TestC692AB_LogoutInvalidatesStepUpChallenges (0.25s)
=== RUN   TestC695_ImportPrivateMailboxAuthorization
--- PASS: TestC695_ImportPrivateMailboxAuthorization (0.49s)
=== RUN   TestC695_StorageAdminAuthorization
--- PASS: TestC695_StorageAdminAuthorization (0.37s)
=== RUN   TestC695_CalDavPrivateMailboxAuthorization
--- PASS: TestC695_CalDavPrivateMailboxAuthorization (0.62s)
=== RUN   TestC697_CryptoWorkerInternalKeyLoading
--- PASS: TestC697_CryptoWorkerInternalKeyLoading (0.02s)
=== RUN   TestC697_1_StorageCapabilityMinting
--- PASS: TestC697_1_StorageCapabilityMinting (0.00s)
=== RUN   TestC697_3_APIStartupValidationAndFailClosedSigning
--- PASS: TestC697_3_APIStartupValidationAndFailClosedSigning (0.00s)
=== RUN   TestUserMailboxesIsolation_PrivatePolicy
--- PASS: TestUserMailboxesIsolation_PrivatePolicy (0.44s)
=== RUN   TestOrgMailboxesRoleEnforcement
--- PASS: TestOrgMailboxesRoleEnforcement (0.46s)
PASS
ok  	byos.email/services/api	5.591s
```

Run 2 (`TestC692AD_FactorMixesAndSessionInvalidation`, `TestC692AE_OperationAndSessionBinding`, `TestSessionsListingAndRevokeOthers`):
```text
=== RUN   TestC692AD_FactorMixesAndSessionInvalidation
    security_c692ad_test.go:205: [test-db] Using test database 'byos_test' on host '127.0.0.1'
--- PASS: TestC692AD_FactorMixesAndSessionInvalidation (1.23s)
=== RUN   TestC692AE_OperationAndSessionBinding
    security_c692ae_test.go:17: [test-db] Using test database 'byos_test' on host '127.0.0.1'
--- PASS: TestC692AE_OperationAndSessionBinding (1.23s)
=== RUN   TestSessionsListingAndRevokeOthers
    sessions_test.go:19: [test-db] Using test database 'byos_test' on host '127.0.0.1'
--- PASS: TestSessionsListingAndRevokeOthers (0.30s)
PASS
ok  	byos.email/services/api	3.072s
```

### Isolation Checklist Summary
- **Alice owns/reads own mailbox:** `TestC5_CrossMailboxIsolation/Alice_OwnMailbox_Succeeds` + `TestUserMailboxesIsolation_PrivatePolicy` (**PASS**).
- **Bob owns/reads own mailbox:** `TestUserMailboxesIsolation_PrivatePolicy` (**PASS**).
- **Alice cannot enumerate or read Bob's mailbox:** `TestUserMailboxesIsolation_PrivatePolicy` + `TestC5_CrossMailboxIsolation/*_Bob_SameOrg_Rejected` (**PASS**).
- **Bob cannot enumerate or read Alice's mailbox:** `TestUserMailboxesIsolation_PrivatePolicy` (**PASS** on `/v1/users/me/mailboxes`; note: `TestC5_CrossMailboxIsolation` tests the Alice->Bob/Charlie direction directly on `/v1/mailboxes/{id}/*`, while Bob->Alice uses the identical `verifyMailboxScopedAccess` -> `verifyUserMailboxSession` -> `isMailboxAuthorizedForSession` enforcement path in `services/api/auth.go:1121-1184`).
- **Cross-mailbox message & storage operations rejected:** `TestC5_CrossMailboxIsolation` (`Messages List`, `Delete Message`, `Message Body`, `Storage List`) + `TestC695_ImportPrivateMailboxAuthorization` + `TestC695_CalDavPrivateMailboxAuthorization` (**PASS**).
- **Owner/admin privileges do not grant automatic private-mailbox access:** `TestUserMailboxesIsolation_PrivatePolicy` (Owner Alice sees only Alice; Admin Carol sees `0` mailboxes) + `TestOrgMailboxesRoleEnforcement` + `TestC695_StorageAdminAuthorization` (**PASS**).
- **Logout session invalidation:** `TestLogoutCookieClearing`, `TestC692AB_LogoutInvalidatesStepUpChallenges`, `TestC692AD_FactorMixesAndSessionInvalidation`, `TestSessionsListingAndRevokeOthers` (**PASS**), corroborated by `logoutHandler` (`services/api/auth.go:891-921`: `UPDATE sessions SET revoked_at=now()`, `revokeAllMailboxesForSession(tokenHash)`, step-up challenge deletion).

---

## 3. API Capability Authorization Review

- **Handler Call-Site Ordering (`services/api/import.go`):**
  - `mailboxStorageStoreHandler` (`962-1056`): UUID parse (`967`) -> `getAuthenticatedUserID` (`972`) -> `mailboxes/<id>/` prefix & namespace validation (`978-998`) -> `verifyMailboxScopedAccess` (`1013`) -> envelope check -> `setStorageCapabilityAuth(storeReq, "store", userID, mailboxID, "mailboxes/"+mailboxID+"/")` (`1055`).
  - `mailboxStorageRetrieveHandler` (`1082-1135`): UUID parse (`1087`) -> auth (`1092`) -> prefix check (`1098-1103`) -> `verifyMailboxScopedAccess` (`1118`) -> `setStorageCapabilityAuth(retReq, "retrieve", userID, mailboxID, "mailboxes/"+mailboxID+"/")` (`1134`).
  - `mailboxStorageListHandler` (`1162-1226`): UUID parse (`1167`) -> auth (`1172`) -> prefix/notes check (`1178-1192`) -> `verifyMailboxScopedAccess` (`1206`) -> `setStorageCapabilityAuth(listReq, "list", userID, mailboxID, "mailboxes/"+mailboxID+"/")` (`1225`).
  - `mailboxStorageDeleteHandler` (`1249-1323`): UUID parse (`1254`) -> auth (`1259`) -> prefix/notes check (`1279-1292`) -> `verifyMailboxScopedAccess` (`1306`) -> `setStorageCapabilityAuth(delReq, "delete", userID, mailboxID, "mailboxes/"+mailboxID+"/")` (`1322`).
  - `services/api/storage.go:261-298, 415`: `admin`/`owner` org authorization (`u.role IN ('admin','owner')`) occurs before `setStorageCapabilityAuth(req, "system:migrate", userID, "", prefix)`.
- **Storage-Worker Enforcement Matrix (`services/storage-worker`):**
```text
=== RUN   TestC697_MailboxPrefixAndBucketOverrideRejectedAcrossAllHandlers
--- PASS: TestC697_MailboxPrefixAndBucketOverrideRejectedAcrossAllHandlers (0.02s)
=== RUN   TestC697_1_MailboxCapabilityAuthorizationMatrix
--- PASS: TestC697_1_MailboxCapabilityAuthorizationMatrix (0.05s)
=== RUN   TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope
--- PASS: TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope (0.01s)
=== RUN   TestC697_3_StorageWorkerStartupValidation
--- PASS: TestC697_3_StorageWorkerStartupValidation (0.00s)
PASS
ok  	byos.email/services/storage-worker	0.397s
```

---

## 4. Active Runtime & Database Invariance

```text
=== ACTIVE BYOS DB INVARIANCE ===
        t         | count 
------------------+-------
 users            |     2
 mailboxes        |     2
 sessions         |  1104
 message_metadata |    88
(4 rows)

storage_worker_count=1
API_JANITOR=0 API_STORAGE_HEALTH=0
```
- **Operational Notice:** No containers were modified by Antigravity during C6.9.7.9I. However, an external host/Docker restart ~7 minutes prior to C6.9.7.9I auto-started `byos-inbound-bridge` (`0.0.0.0:25->25`), `byos-outbound-worker`, `byos-postfix`, `byos-mailpit`, and `byos-rspamd`; these remain running and should be stopped separately if mail containment must be re-applied.
