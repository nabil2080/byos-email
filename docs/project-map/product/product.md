# Product and UI

## Purpose and evidence boundary

This area maps the implemented user-facing applications and their backend dependencies. It describes repository source and points to historical UI evidence; source inspection does not establish that every path currently works end to end. The area classification remains `IMPLEMENTED_VERIFICATION_STALE` as defined in [status and classification](../STATUS_AND_CLASSIFICATION.md).

## Product surfaces

| Surface | User and purpose | Current implementation record |
|---|---|---|
| [Webmail](webmail/overview.md) | Mailbox users read, write, organize, and search email; the same app contains Calendar and Notes modules. | SolidJS/Vite app in `apps/webmail`; broad user journeys and dependencies in the linked feature documents. |
| [Control Panel](control-panel/overview.md) | Organization owners and members configure onboarding, domains, mailboxes, members, storage, billing, and security. | SolidJS/Vite app in `apps/control-plane`; backed mainly by `services/api`, with admin operations in `services/admin-api`. |
| [Public site](public-site.md) | Prospective and existing customers read product, pricing, security, privacy, support, and editorial pages and enter signup/login journeys. | Astro with Solid components in `apps/public-site`. |
| [Support and administration](support-and-admin.md) | Support staff work tickets, organizations, delivery queue operations, and audit views. | `apps/support-crm` uses `services/admin-api`; it is distinct from customer Control Panel access. |
| [Design system and interaction patterns](design-system.md) | Shared visual and interaction conventions are documented across the apps. | Most styling and reusable components are app-local; a single shared component package was not found in the inspected paths. |

## Cross-surface journeys

1. Visitors enter through the public site, then follow signup or login links to the Control Panel. Actual external URL configuration depends on environment values and deployment routing.
2. Organization users use Control Panel routes to register, resume onboarding, configure domains and mailboxes, manage members, assign storage, and review security or billing settings. Each screen has API client dependencies; route presence alone does not prove backend completion.
3. Mailbox users open Webmail, select an account/mailbox, unlock private mailbox material where required, then use mail, calendar, or notes. The app handles message metadata/API calls and browser-side crypto paths; email delivery and persistent storage are separate services.
4. Support staff use the separate Support CRM and admin API. Customer actions such as ticket replies and organization changes are privileged operations and are not ordinary Control Panel navigation.

## Established design evidence

- Webmail has a fixed top bar, a mailbox sidebar, message-list/reading-pane composition, and a separate compose drawer in current source (`apps/webmail/src/components/TopFixedBar.tsx`, `Sidebar.tsx`, `MessageList.tsx`, `ReadingPane.tsx`, `ComposeDrawer.tsx`). The reasoning behind the original split-pane choice is not established by source alone.
- Control Panel wraps dashboard routes in a sidebar/header/workspace shell (`apps/control-plane/src/components/layout/DashboardLayout.tsx`). The source persists desktop collapse state in `byos_cp_sidebar_collapsed`; the current implementation of that preference is observable, while its original rationale is UNKNOWN.
- The public-site redesign notes record a warm editorial direction, simplified customer-facing explanations, and removal of an earlier live cryptography demo. Treat those notes as design-history evidence; they do not establish a current build or deployed page.
- Dated reports and screenshots linked from the surface pages are historical evidence and may predate current code.

## Issues, incompleteness, and unknowns

- Current authenticated end-to-end coverage across all Webmail and Control Panel journeys was not run for this documentation task.
- Billing UI/API contains local/simulated behavior; no real payment processor is established by the project-map evidence.
- Public-site build/runtime is unestablished in the current map; `apps/public-site/REDESIGN_NOTES.md` records a prior Node version and dependency-install limitation.
- Google OAuth, live DNS, and external provider behaviors depend on credentials or services and require separate integration evidence.
- Accessibility conformance across all surfaces, current viewport coverage, and consistency of loading/error states need a deliberate current review.
- It is UNKNOWN which current screenshots correspond to the latest deployed or checked-out UI unless a report links them to a dated run and source revision.

## Detailed documents

- [Webmail overview and layout](webmail/overview.md)
- [Webmail mail, compose, organization, and settings](webmail/mail-and-organization.md)
- [Calendar, Notes, and offline-related UI](webmail/calendar-notes-and-offline.md)
- [Control Panel overview and navigation](control-panel/overview.md)
- [Control Panel organization, mailbox, storage, and billing journeys](control-panel/organization-and-mailboxes.md)
- [Public site](public-site.md)
- [Support and administration](support-and-admin.md)
- [Design system, responsiveness, and accessibility](design-system.md)

## Related maps

[Product functionality diagram](../diagrams/06-product-functionality.mmd) · [Service architecture](../diagrams/02-service-architecture.mmd) · [Email functionality](../email/email.md) · [Storage](../storage/storage.md) · [Security](../security/security.md)
