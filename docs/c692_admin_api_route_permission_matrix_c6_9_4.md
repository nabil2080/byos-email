# BYOS C6.9.4: Admin API Route & Permission Matrix

**Service:** `services/admin-api` (`127.0.0.1:8087`)  
**Middleware:** `agentAuthMiddleware` (`services/admin-api/main.go:125-263`) + `RequireAdminCapability` (`services/admin-api/handlers/identity.go`) + `checkQueuePermission` (`services/admin-api/handlers/queue_operations.go`)

---

## 1. Role Definitions

| Role | Description |
|---|---|
| **Anonymous** | Unauthenticated caller (no valid `byos_admin_session` cookie or `Authorization: Bearer` token) -> `401 Unauthorized` |
| **Ordinary User / Org Admin** | Customer-plane identities (`ordinary_user`, `org_admin`) -> `403 Forbidden` on all Admin API routes |
| **Read-Only Operator** | `read_only_operator`, `support_read_only` -> `"read"` capability only; `403 Forbidden` on all mutations |
| **Support Agent** | `support_agent`, `senior_agent`, `agent` -> `"read"` + `"support_ticket_write"` + queue `outcome_unknown` reconciliation (1 manual retry cap) |
| **Platform Admin** | `platform_admin`, `admin` -> `"read"` + `"support_ticket_write"` + `"platform_admin_write"` + queue reconciliation (2 manual retries cap) |

---

## 2. Complete Route Inventory & Permission Matrix

| Method | Route Path | Handler | Capability | Anon | User / OrgAdmin | ReadOnly | Support | PlatformAdmin |
|---|---|---|---|---|---|---|---|---|
| `POST` | `/admin/v1/auth/mock-login` | `mockLoginHandler` (dev-only; `404` in prod) | Dev-only mock | Dev only | Dev only | Dev only | Dev only | Dev only |
| `POST` | `/admin/v1/auth/logout` | `adminLogoutHandler` | Public cookie clear | `204` | `204` | `204` | `204` | `204` |
| `GET` | `/admin/v1/organizations` | `handleGetOrganizations` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/organizations/{uuid}` | `handleGetSingleOrganization` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/organizations/{uuid}/capacity` | `HandleGetCapacity` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/audit-logs` | `handleGetAuditLogs` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/tickets` | `handleAdminListTickets` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/tickets/stats` | `handleAdminSupportStats` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/support/stats` | `handleAdminSupportStats` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/tickets/{uuid}` | `handleAdminGetTicketDetail` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/tickets/{uuid}/messages` | `handleAdminGetTicketMessages` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/support-agents` | `handleAdminListAgents` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/mailboxes/{uuid}/health` | `healthHandler` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/queue/overview` (+ `/v1/admin/...`) | `handleQueueOverview` | `read` (`checkQueuePermission`) | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/queue/messages` (+ `/v1/admin/...`) | `handleListQueueMessages` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/queue/messages/{uuid}` (+ `/v1/admin/...`) | `handleGetQueueMessageDetail` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/queue/messages/{uuid}/audit` (+ `/v1/admin/...`) | `handleGetQueueMessageAudit` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/queue/alerts` (+ `/v1/admin/...`) | `handleQueueAlerts` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `GET` | `/admin/v1/queue/metrics` (+ `/v1/admin/...`) | `handleQueueMetrics` | `read` | `401` | `403` | `Allow` | `Allow` | `Allow` |
| `PATCH/PUT/POST` | `/admin/v1/tickets/{uuid}` | `handleAdminUpdateTicket` | `support_ticket_write` | `401` | `403` | `403` | `Allow` | `Allow` |
| `POST` | `/admin/v1/tickets/{uuid}/messages` | `handleAdminAddMessage` | `support_ticket_write` | `401` | `403` | `403` | `Allow` | `Allow` |
| `POST` | `/admin/v1/tickets/{uuid}/typing` | `handleAdminRecordTyping` | `support_ticket_write` | `401` | `403` | `403` | `Allow` | `Allow` |
| `POST` | `/admin/v1/queue/messages/{uuid}/reconcile` (+ `/v1/admin/...`) | `handleReconcileQueueMessage` | `mutate` (`checkQueuePermission`) | `401` | `403` | `403` | `Allow` (1 retry) | `Allow` (2 retries) |
| `POST` | `/admin/v1/organizations/{uuid}/suspend` | `handleSuspendOrganization` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
| `POST/PATCH` | `/admin/v1/organizations/{uuid}/seats` | `HandleUpdateSeatCount` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
| `POST` | `/admin/v1/organizations/{uuid}/plan` | `handleUpdatePlan` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
| `POST` | `/admin/v1/organizations/{uuid}/capacity` | `handleAdjustCapacity` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
| `POST` | `/admin/v1/organizations/{uuid}/state-reset`, `/recovery` | `handleStateReset` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
| `POST` | `/admin/v1/domains` | `handleAdminCreateDomain` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
| `POST` | `/admin/v1/customers/{uuid}/suspend` | `handleSuspendCustomer` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
| `POST` | `/admin/v1/interventions/execute` | `interventionHandler` | `platform_admin_write` | `401` | `403` | `403` | `403` | `Allow` |
