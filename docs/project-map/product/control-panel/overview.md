# Control Panel: Overview and Navigation

## Purpose and users

The Control Panel is the authenticated organization-facing app for setup and ongoing administration. It is implemented as a SolidJS/Vite application in `apps/control-plane`. Its overall status remains `IMPLEMENTED_VERIFICATION_STALE`; individual paths have different backend and evidence scope.

## Route structure

`apps/control-plane/src/App.tsx` declares `/login`, `/register`, `/onboarding/pricing`, `/onboarding/checkout`, `/onboarding` and `/onboarding/:step`, plus a protected `/dashboard` tree. Dashboard children include overview, domains, mailboxes, storage, billing, settings, members, security, and support. `ProtectedDashboard`, `ProtectedOnboarding`, `AuthGuard`, and `OrgContext` establish the app-level auth/organization boundary.

## Layout and navigation

`components/layout/DashboardLayout.tsx` composes `Sidebar`, `Header`, and a scrollable workspace card. It reads and stores desktop sidebar collapse state under `byos_cp_sidebar_collapsed`; it provides a mobile drawer and a resume-onboarding banner. `Header.tsx` and `GlobalSearch.tsx` provide breadcrumbs/search/account controls and a command palette. `control_panel_ui_report.md` records prior browser evidence for the sidebar, route breadcrumbs, search, and responsive shell; current behavior was not rerun here.

## Route-to-surface map

| Route | Source | Main purpose |
|---|---|---|
| `/login`, `/register` | `src/routes/login.tsx`, `register.tsx` | Authentication and account entry. |
| `/onboarding/*` | `src/routes/onboarding/*` | Guided organization setup, pricing/checkout screens, and resume path. |
| `/dashboard` | `src/routes/dashboard/index.tsx` | Organization overview. |
| `/dashboard/domains` | `domains.tsx`, `components/domains/DomainWizard.tsx` | Domain list, wizard, and verification request. |
| `/dashboard/mailboxes` | `mailboxes.tsx` | Mailbox inventory and management. |
| `/dashboard/storage` | `storage.tsx`, `components/storage/*` | Provider selection/configuration and connection management. |
| `/dashboard/members` | `members.tsx` | Member list, invitations/roles, and access management. |
| `/dashboard/billing` | `billing.tsx` | Seat count and billing-cycle UI; live processor boundary is incomplete. |
| `/dashboard/security` | `security.tsx` | Passkeys, 2FA, sessions, and recovery-related controls. |
| `/dashboard/settings`, `/dashboard/support` | matching route files | Organization settings and support entry. |

## Backend relationship

The UI uses `src/lib/api/*` clients, with authentication/session and organization context. Most customer organization behavior is in `services/api`; privileged support/administration is in `services/admin-api`. See `services/api/main.go`, `services/admin-api/main.go`, and the relevant handlers for exact contracts. Do not infer API success from a rendered form.

## Design evidence and unknowns

The current shell is warm-neutral, with a collapsible desktop sidebar and mobile drawer. `DashboardLayout.tsx` and `control_panel_ui_report.md` provide source and historical test evidence. Existing artifacts include [`control-panel-desktop-expanded.png`](../../../../tests/browser/artifacts/control-panel-desktop-expanded.png), [`control-panel-desktop-collapsed.png`](../../../../tests/browser/artifacts/control-panel-desktop-collapsed.png), and [`control-panel-mobile-navigation.png`](../../../../tests/browser/artifacts/control-panel-mobile-navigation.png). Their names indicate the captured state; they are historical screenshots, not evidence of the current checkout. Why this visual direction was selected is documented in reports where explicit; otherwise the rationale is UNKNOWN. Current responsive and keyboard accessibility across every dashboard screen need a fresh scoped review.
