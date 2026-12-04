# BYOS C6.9.4: Authentication, Recovery & Admin API RBAC Hardening Report

**Verdict:** **PASS** (All C6.9.4 source-code fixes, `go vet ./...`, complete `services/api` test suite with PostgreSQL + Redis, `TestC694_*`, `TestC692AB_*`–`TestC692AE_*`, `services/admin-api` complete test suite, Webmail/Control-Plane tests/builds, host-port `18080` migration, and Gate B runtime deployment of `api` (`127.0.0.1:18080:8080`) + `admin-api` (`127.0.0.1:8087:8087`) passed with `byos` untouched and SMTP ports closed.)

---

## 1. Executive Summary

Remediated the two critical authentication/authorization findings from C6.9.3:
1. **`C693-CRIT-01` (`services/api/two_factor.go`, `passkeys.go`):** Hardened `POST /v1/auth/2fa/recovery-methods` and `POST /v1/auth/recovery-contacts/confirm` inside `pgx.Tx FOR UPDATE` to enforce fresh password verification, single-use MFA/step-up proof (`recovery_methods_update:<sess>`), mandatory `VerifyChallengeOTP` destination verification bound to `userID` and the proposed email/phone, atomic audit logging, and preservation of existing recovery contacts on failure.
2. **`C693-CRIT-02` (`services/admin-api/`):** Implemented fail-closed capability-based RBAC (`RequireAdminCapability`) across all Admin API routes, removed the dev-mode missing-identity fallback in `checkQueuePermission`, and replaced all hardcoded `"Sarah Chen (Tier 2)"` / `11111111-...` and random `uuid.New()` actor UUIDs in `support_audit_logs` with deterministic server-derived `ResolveActorUUID(identity)` and `EnrichAuditMetadata(identity, ...)`.

---

## 2. Recovery-Method Vulnerability Root Cause (`C693-CRIT-01`)

- `POST /v1/auth/2fa/recovery-methods` (`two_factor.go:598-652`) previously made `ChallengeToken`/`VerificationCode` optional (`if req.VerificationCode != "" && req.ChallengeToken != ""`), queried plaintext `verification_code` instead of HMAC, and required neither `current_password` nor `mfa_code` (TOTP/step-up).
- `POST /v1/auth/recovery-contacts/confirm` (`two_factor.go:730-803`) discarded the `challengeUserID` returned by `VerifyChallengeOTP`, lacked `current_password`/`mfa_code`, and omitted audit logging.

---

## 3. Initial Setup vs. Replacement & Destination Verification Flow

- Both initial setup and replacement/removal of `recovery_email`/`recovery_phone` now require `current_password` (and `mfa_code` when TOTP or passkeys are enrolled).
- Adding or replacing any non-empty `recovery_email` or `recovery_phone` requires a valid `verify_recovery_contact` OTP (`VerifyChallengeOTP` via `conn` so failed attempt limits persist) bound to `userID` and the exact proposed destination.
- Simultaneous non-empty changes to both email and phone in a single `POST` are rejected (`400`) so each destination is independently verified.
- All updates occur inside `pgx.Tx FOR UPDATE`; any failed check rolls back without altering the existing recovery contact.

---

## 4. OTP & Step-Up Replay Protections

- `passkeyStepUpVerifyHandler` (`passkeys.go:874`) now accepts `purpose: "recovery_methods_update"`, binding `step_up_mfa` to `recovery_methods_update:<sessHashPrefix>`.
- `recoveryMethodsHandler` and `recoveryContactConfirmHandler` consume `step_up_mfa` via atomic `DELETE ... RETURNING` and TOTP codes via `verifyAndConsumeTOTP` inside `pgx.Tx`.
- `recoveryContactSendCodeHandler` validates `type` (`email`/`phone`) and enforces `allowPerUser(userID)`.

---

## 5. Complete Admin API Route Inventory & Permission Matrix

See [c692_admin_api_route_permission_matrix_c6_9_4.md](file:///f:/Codex/byos-email/docs/c692_admin_api_route_permission_matrix_c6_9_4.md) for the complete 31-route inventory across `read`, `support_ticket_write`, `mutate`, and `platform_admin_write`.

---

## 6. Authorization Middleware & Resource/Tenant Scope

- `RequireAdminCapability` (`services/admin-api/handlers/identity.go`) fails closed (`401` on missing/empty `AgentIdentity`, `403` on insufficient role or unknown role) and ignores client-supplied role/actor headers.
- `checkQueuePermission` (`queue_operations.go:249`) no longer falls back to `mock-support-agent` when `AgentIdentity` is absent.
- Every `/admin/v1/organizations/{uuid}/*`, `/admin/v1/customers/{uuid}/*`, `/admin/v1/tickets/{uuid}/*`, `/admin/v1/mailboxes/{uuid}/*`, and `/admin/v1/queue/messages/{uuid}/*` route validates UUID parameters before DB queries.

---

## 7. Support Audit Actor-Attribution Root Cause & Policy

- **Root Cause:** `organizations.go` hardcoded `11111111-2222-3333-4444-555555555501` (`Sarah Chen (Tier 2)`) on org/customer suspension and used `uuid.New()` on plan/capacity/state-reset/domain creation; `tickets.go` trusted `req.AuthorID` / `req.AuthorName` or used `uuid.New()`; `main.go` (`interventionHandler`) used `uuid.New()`.
- **Fix:** `ResolveActorUUID(identity)` parses UUID `ActorID`s directly and deterministically derives UUID v5 (`uuid.NewSHA1(uuid.NameSpaceOID, "byos-admin-actor:"+ActorID)`) for non-UUID system/token principals (`platform-admin-system`, `support-agent-system`, etc.), recording `actor_id`, `actor_email`, `actor_role`, and `auth_type` in `metadata`.

---

## 8. Files Changed

| File | Reason |
|---|---|
| `services/api/passkeys.go` | Added `"recovery_methods_update"` to `passkeyStepUpVerifyHandler` allowed `purpose` list. |
| `services/api/two_factor.go` | Hardened `recoveryMethodsHandler`, `recoveryContactSendCodeHandler`, and `recoveryContactConfirmHandler` with `pgx.Tx FOR UPDATE`, password + MFA step-up, `VerifyChallengeOTP` user/destination binding, per-user rate limit, and `auditLog`. |
| `services/api/security_c694_test.go` | Added `TestC694_RecoveryMethodsReauthAndDestinationVerification`. |
| `services/admin-api/handlers/identity.go` | Added `RequireAdminCapability`, `ResolveActorUUID`, `ResolveActorDisplayName`, and `EnrichAuditMetadata`. |
| `services/admin-api/handlers/queue_operations.go` | Removed dev-mode missing-identity fallback in `checkQueuePermission` and `extractOperatorIdentity`. |
| `services/admin-api/handlers/organizations.go` | Enforced `RequireAdminCapability` on all org/domain/audit/customer routes and replaced hardcoded/random actor UUIDs with `ResolveActorUUID` + `EnrichAuditMetadata`. |
| `services/admin-api/handlers/tickets.go` | Enforced `RequireAdminCapability` on all ticket/agent/stats routes and replaced `req.AuthorID`/`uuid.New()` with `ResolveActorUUID`. |
| `services/admin-api/main.go` | Enforced `RequireAdminCapability` on `healthHandler` & `interventionHandler` and replaced `uuid.New()` actor UUID with `ResolveActorUUID`. |
| `services/admin-api/rbac_c694_test.go` | Added `TestC694_AdminAPIRBACMatrix` and `TestC694_TruthfulActorAttribution`. |
| `docs/c692_admin_api_route_permission_matrix_c6_9_4.md` | Created complete Admin API route & permission matrix. |
| `docs/c692_auth_recovery_admin_rbac_hardening_c6_9_4_report.md` | Created C6.9.4 report with DB & deployment approval gates. |
| `docs/c692_security_findings_register_c6_9_3.md` | Updated `C693-CRIT-01` and `C693-CRIT-02` remediation status. |
| `docs/c692_account_owner_provisioning_handoff.md` | Recorded C6.9.4 summary and pending PostgreSQL/deployment gates. |

---

## 9. Tests & Verification Results (Non-DB & Frontend)

- `services/api` `go vet ./...`: exit `0`
- `services/admin-api` `go vet ./...`: exit `0`
- `services/admin-api` `go test -v -count=1 -run "TestC694_" .` & `go test -count=1 .`:
  ```text
  === RUN   TestC694_AdminAPIRBACMatrix
  --- PASS: TestC694_AdminAPIRBACMatrix (0.00s)
  === RUN   TestC694_TruthfulActorAttribution
  --- PASS: TestC694_TruthfulActorAttribution (0.00s)
  PASS
  ok  	admin-api	2.160s
  ok  	admin-api	2.132s
  ```
- `apps/webmail` `npm.cmd test` + `npm.cmd run build`: exit `0`, `✓ built in 20.66s`
- `apps/control-plane` `npm.cmd test`: exit `0`
- **Gate A Database-Backed Verification (`byos-postgres` started via `docker compose -f infra/docker-compose.yml start postgres`, volumes `byos-email_postgres-data` & `byos-email_postgres-archive` preserved, no other containers started):**
  - `services/api` `TestC692AB_*|TestC692AC_*|TestC692AD_*|TestC692AE_*|TestC694_*` (on `byos_disposable_c692z`):
    ```text
    PASS
    ok  	byos.email/services/api	11.660s
    ```
  - `services/admin-api/handlers` `TestQueueOperations_*` (on `byos_test_isolation`):
    ```text
    PASS
    ok  	admin-api/handlers	5.792s
    ```
  - `services/admin-api/handlers` `TestUpdateSeatCount*`, `TestCapacityCaps*`, `TestPriceComputationMatches`, `TestAdminTicketLifecycleIntegration` (on `byos_disposable_c692z`): all `PASS`.
  - **Gate A2 Redis + Full-Suite Verification (`byos-redis` started via `docker compose -f infra/docker-compose.yml start redis`, volume `byos-email_redis-data` preserved, `byos-postgres` + `byos-redis` only):**
    - `services/api` `go vet ./...` & `services/admin-api` `go vet ./...`: exit `0`
    - Complete `services/api` `go test -count=1 ./...` (on `byos_disposable_c692z` & `byos_unmigrated_c692aa` with Redis `127.0.0.1:6379` healthy):
      ```text
      ok  	byos.email/services/api	179.941s
      ```
    - `services/api` verbose `TestC694_*` + Redis-dependent tests (`TestSessionsListingAndRevokeOthers`, `TestCustomerSupportTicketLifecycleIntegration`, `TestTOTP_ReplayPrevention_Unit`, `TestTOTP_ReplayPrevention_Concurrency`, `TestTOTP_ReplayPrevention_FullLifecycle_9Properties`): all `PASS` (`TestTOTP_ReplayPrevention_FullLifecycle_9Properties` passed `1.37s` on isolated re-run after initial rate-limit cooldown from the full-suite run).
    - `services/admin-api` complete test suite `go test -count=1 ./...` (on verified `current_database() = byos_test_isolation`):
      ```text
      ok  	admin-api	1.921s
      ok  	admin-api/handlers	6.142s
      ```
    - `services/admin-api` `go test -v -count=1 .` (`TestC694_AdminAPIRBACMatrix`, `TestC694_TruthfulActorAttribution`, etc.):
      ```text
      PASS
      ok  	admin-api	1.873s
      ```
    - `services/admin-api/handlers` `TestQueueOperations_*` (on `byos_test_isolation`):
      ```text
      PASS
      ok  	admin-api/handlers	5.884s
      ```
    - `services/admin-api/handlers` `TestUpdateSeatCount*`, `TestCapacityCaps*`, `TestPriceComputationMatches`, `TestAdminTicketLifecycleIntegration` (on `byos_disposable_c692z`):
      ```text
      PASS
      ok  	admin-api/handlers	0.709s
      ```
    - Static RBAC & actor-attribution audit across `services/admin-api`:
      - All 31 administrative routes enforce `RequireAdminCapability` (`read`, `support_ticket_write`, `platform_admin_write`) or `checkQueuePermission` (`read`, `mutate`); `support_agent` is denied (`403`) on all `platform_admin_write` routes.
      - Zero non-test occurrences of `"11111111-"` or `"Sarah Chen"`; `ResolveActorUUID` (`uuid.NewSHA1`) + `EnrichAuditMetadata` derive actor attribution deterministically from `AgentIdentity`.
  - Active `byos` DB remained untouched:
    ```text
     current_database | users_cnt | mb_cnt 
    ------------------+-----------+--------
     byos             |         2 |      2
    (1 row)
    ```

---

## 10. Deployment Gate Status

### Gate A: Start `byos-postgres` — **COMPLETED**
- Executed `docker compose -f infra/docker-compose.yml start postgres` (`byos-postgres` `Up (healthy)`).

### Gate A2: Start `byos-redis` — **COMPLETED**
- Executed `docker compose -f infra/docker-compose.yml start redis` (`byos-redis` `Up (healthy)`, `redis-cli ping` -> `PONG`).

### Gate B: Runtime Deployment — **COMPLETED**
- **Executed Command:** `docker compose -f infra/docker-compose.yml up -d --build --no-deps api admin-api`
- **Container & Port State:**
  - `byos-api`: `Up` on `127.0.0.1:18080->8080/tcp`
  - `byos-admin-api`: `Up` on `127.0.0.1:8087->8087/tcp`
  - `byos-postgres`, `byos-redis`, `byos-minio`: untouched (`Up (healthy)`)
  - `byos-inbound-bridge`, `byos-postfix`, `byos-mailpit`: remained stopped (`Exited`)
  - Host SMTP ports `25`, `587`, `1025`, `2525`, `8025`: closed (only `8087` and `18080` listening)
  - `BYOS_BACKUP_REMOTE_ENABLED=false` (disabled); Steam (`PID 20488`) untouched on `127.0.0.1:8080`
- **Live Verification Results:**
  - `GET http://127.0.0.1:18080/health` -> `200 OK` (`{"status":"degraded","services":{"minio":"up","postfix":"down","postgres":"up","redis":"up","rspamd":"up"}}`; `postfix: down` expected while `byos-postfix` is stopped)
  - `GET http://127.0.0.1:8087/admin/v1/organizations` (unauthenticated) -> `401 Unauthorized: WebAuthn challenge required`
  - `GET http://127.0.0.1:8087/admin/v1/organizations` with spoofed `X-Operator-Role: platform_admin` -> `401 Unauthorized: WebAuthn challenge required`
  - `POST http://127.0.0.1:18080/v1/auth/2fa/recovery-methods` (unauthenticated) -> `401 unauthorized`
  - `GET http://127.0.0.1:8087/admin/v1/organizations` (`Bearer mock-support-agent`) -> `200 OK`
  - `POST http://127.0.0.1:8087/admin/v1/organizations/.../suspend` (`Bearer mock-support-agent`) -> `403 Forbidden` (`{"error":"forbidden: insufficient administrative privileges"}`)
  - `POST http://127.0.0.1:8087/admin/v1/tickets/.../messages` (`Bearer mock-readonly-operator`) -> `403 Forbidden`
  - `GET http://127.0.0.1:8087/admin/v1/audit-logs` (`Bearer mock-support-agent`) -> `200 OK` (no new DB mutations performed; historical pre-C6.9.4 rows preserved)
  - `GET http://127.0.0.1:18080/v1/mailboxes/c0000000-0000-0000-0000-000000000001/messages` & `...000000000002/messages` (unauthenticated) -> `401 unauthorized` (authenticated Alice/Bob cross-mailbox isolation verified in `services/api` disposable DB tests without mutating `byos`)
  - Active `byos` DB untouched: `byos | users_cnt=2 | mb_cnt=2`
