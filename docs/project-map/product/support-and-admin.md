# Support and Administration

## Product surface

`apps/support-crm/src/App.tsx` implements a separate support-facing console. The source declares tickets, organizations, queue operations, and audit-log tabs. Ticket UI state includes search/status/priority/organization filtering, ticket detail, public/internal reply choice, agent assignment, status/priority actions, capacity adjustment, customer suspension, and audit inspection. `components/queue/DeliveryOperationsConsole.tsx` provides queue operations UI.

## Backend boundary

The app calls `apps/support-crm/src/lib/api.ts`, while privileged handlers are in `services/admin-api/handlers` (`tickets.go`, `organizations.go`, `queue_operations.go`, `identity.go`, `notifications.go`, and `pricing.go`). This surface has a different trust boundary from the customer Control Panel. Authentication, authorization, audit, and operator privileges should be verified at the handler as well as the UI.

## Evidence and status

Existing support reports and `tests/browser/artifacts/c4_support_crm_session_lifecycle.png` provide historical scoped evidence. The current project map classifies the support surface as `IMPLEMENTED_VERIFICATION_STALE`. This task did not launch the CRM or exercise a privileged action. It is UNKNOWN whether every UI action currently maps to a healthy configured backend in the local setup.

## Screenshots and reports

See `docs/support_platform_phase_01_completion_report.md`, `docs/support_crm_error_resolution_report.md`, and related support reports. Existing named artifacts include [`c4_support_crm_session_lifecycle.png`](../../../tests/browser/artifacts/c4_support_crm_session_lifecycle.png), [`support_crm_tickets_initial.png`](../../../tests/browser/artifacts/support_crm_tickets_initial.png), and [`support_crm_ticket_detail.png`](../../../tests/browser/artifacts/support_crm_ticket_detail.png). Use each report’s dates and commands to understand what was exercised; do not promote an isolated historical run to whole-product acceptance.
