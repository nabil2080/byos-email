# Webmail: Overview and Layout

## Purpose and users

Webmail is the authenticated mailbox-user application. Its source implements mail, calendar, and notes modules, account switching, mailbox selection, search, settings, and session/security workflows. Main entry and orchestration are in `apps/webmail/src/App.tsx`; the feature is implemented in the repository, while current broad journey status remains `IMPLEMENTED_VERIFICATION_STALE` per the project [status register](../../STATUS_AND_CLASSIFICATION.md).

## Routes and shell

The main user interface is largely state-driven in `App.tsx`, rather than a small declarative route table. It also imports the account setup route (`src/routes/setup-account.tsx`), OAuth callback (`src/routes/import/OAuthCallback.tsx`), and settings tabs. Do not infer a URL map from filenames alone.

The mailbox shell has a fixed top bar (`components/TopFixedBar.tsx`), a sidebar (`components/Sidebar.tsx`), message list (`components/MessageList.tsx`, `MessageRow.tsx`), and reading pane (`components/ReadingPane.tsx`). Compose is a drawer (`components/ComposeDrawer.tsx`). The sidebar source includes system folders, custom folders, nested labels, counts, account/mailbox switching, contacts, module selection, and settings actions. The top bar contains global search and module/appearance controls. On smaller viewports, mobile navigation controls and alternate bars are present (`BottomFixedBar.tsx`); exact current behavior should be checked against a dated browser run.

## Dependencies and data boundaries

`src/api.ts` exposes client calls for authentication, mailbox and message data, drafts, attachments, folders, labels, contacts, outbound sending, scheduling, search, settings, key publication/lookup, sessions, recovery, calendar, and linked accounts. `App.tsx` coordinates those APIs with context and browser crypto helpers. Message content, attachment bodies, key envelopes, and metadata have distinct paths; see [security](../../security/security.md), [email](../../email/email.md), and [storage](../../storage/storage.md) maps for service boundaries.

## Supported interaction families visible in source

- Login, passkey/2FA paths, logout, mailbox/account selection, persistent-session handling, and mailbox unlock/recovery helpers.
- Inbox, folders, labels, selection, read state, star, snooze, archive/trash actions, threads, message reading, attachment handling, contacts, and compose/reply/forward flows.
- Mail search and focused-inbox category state; local token/search helpers exist alongside API calls, so do not describe every query as server-side full-text search.
- Settings, including account appearance/profile, signatures, masked email, bridge, auto-reply, security, filters, and import.
- Calendar and Notes modules, described in [their module document](calendar-notes-and-offline.md).

These are code-supported interaction families. This documentation pass did not execute the full real-login journey.

## Historical UI evidence

- [Webmail design consistency report](../../../webmail_design_consistency_report.md)
- [Webmail design refinements report](../../../webmail_design_refinements_report.md)
- [Settings and layout report](../../../webmail_settings_and_layout_report.md)
- [`actual_desktop_view.png`](../../../../tests/browser/artifacts/actual_desktop_view.png), [`gmail_fixed_split_layout.png`](../../../../tests/browser/artifacts/gmail_fixed_split_layout.png), and [`settings_header_cleaned.png`](../../../../tests/browser/artifacts/settings_header_cleaned.png) illustrate named states from historical browser runs. They are not asserted to represent the current checkout.

## Unknowns and follow-up

The exact canonical URL behavior for every app mode, current persistence for every setting, complete accessibility state behavior, and end-to-end availability of every action are UNKNOWN without current interactive checks. Existing tests and historical screenshots are scoped evidence, not blanket feature acceptance.
