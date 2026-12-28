# Control Panel: Organization, Mailboxes, Storage, and Billing

## Onboarding

`src/routes/register.tsx`, `routes/onboarding/wizard.tsx`, `pricing.tsx`, and `checkout.tsx` implement entry/setup surfaces. Protected onboarding routes receive organization context and can resume a skipped/incomplete setup from the dashboard layout. `lib/api/onboarding.ts` and `services/api/onboarding.go` are corresponding API layers. The source includes a simulated checkout path; a connected production payment flow is not established. Exact step persistence and complete first-mailbox journey require current integrated evidence.

## Domains and company setup

`routes/dashboard/domains.tsx` lists organization domains, opens `components/domains/DomainWizard.tsx`, and calls list/verify methods from `lib/api/domains.ts`. Backend contracts are in `services/api/domains.go`. The UI handles permission, missing-domain, and DNS-not-yet-found error cases. Live DNS records and external domain routing require external setup; source presence does not establish successful live verification.

## Mailbox management and members

`routes/dashboard/mailboxes.tsx` and `lib/api/mailboxes.ts` cover organization mailbox administration. `routes/dashboard/members.tsx` and `lib/api/members.ts` contain member list, invitation, role changes, and termination actions. Backend ownership and authorization are in `services/api/mailboxes.go`, `members.go`/related organization handlers and RBAC logic. Private mailbox lifecycle and key boundaries are documented under [security](../../security/security.md); do not treat an administrative mailbox row as equivalent to mailbox decryption access.

## Storage configuration

`routes/dashboard/storage.tsx`, `components/storage/ConnectStorageDialog.tsx`, `ProviderSelector.tsx`, `S3Form.tsx`, and `MockForm.tsx` expose storage connection configuration. `lib/api/storage.ts` connects the UI to API storage endpoints, with capability validation and routing implemented elsewhere. The presence of mock and S3 forms is established; live Google Drive OAuth and real provider connectivity need external credentials/runtime evidence. Storage worker and routing caveats remain in [storage map](../../storage/storage.md) and the C6.9.7.13–15 reports.

## Billing

`routes/dashboard/billing.tsx` reads billing information and allows a bounded seat-count/billing-cycle editing flow through `lib/api/billing.ts` and `services/api/billing.go`. `lib/pricing_math.ts` calculates displayed pricing. The project status register classifies billing/payment integration as `PARTIALLY_IMPLEMENTED`; a real processor, live subscription lifecycle, and production payment reconciliation are not evidenced by the local UI.

## Journey boundaries

Observed source path: authenticate → enter/resume onboarding → configure organization/domain → create/manage mailbox and members → configure storage → review security/billing. The path crosses multiple APIs and may require DNS, provider OAuth, mail services, or payment integration. A full end-to-end organization setup was not exercised during this documentation task.

## Historical evidence

See `docs/control_panel_ui_report.md`, `docs/seat_based_billing_report.md`, onboarding reports, and existing `tests/browser/artifacts/control_panel_*` / onboarding artifacts. Their outputs are historical and scoped to the reported run.
