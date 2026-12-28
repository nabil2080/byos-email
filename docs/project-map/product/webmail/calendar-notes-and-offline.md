# Webmail: Calendar, Notes, and Offline-Related UI

## Calendar

Calendar is a module in Webmail, not a separate app. `apps/webmail/src/components/calendar/CalendarView.tsx` composes views and toolbar/sidebar/modals; source includes month, week, day, agenda, year, mobile split, event editing, invitations, recurrence, sharing, holidays, appointment/booking, task, timezone, and settings modules. `src/calendar_crypto.ts` provides calendar payload crypto helpers; `src/api.ts` contains calendar data calls. Additional stores implement linked mail events, offline sync, and notifications.

User flows represented in source include switching into Calendar, navigating views, creating/editing/deleting events, handling invitations, configuring calendars, and opening specialized modules. The breadth is large; not every specialized path is equally validated. Historical category reports and `tests/browser/artifacts/calendar_*` provide dated screenshots. Treat each artifact as evidence for its named state only.

## Notes

Notes UI and storage helpers live in `components/notes/NotesView.tsx`, `NotesList.tsx`, `NotesEditor.tsx`, `notesStore.ts`, and `notesSync.ts`. The implementation includes note list/editor/toolbar, labels, drawings, and version-history UI. The project-map source record describes AES-GCM sensitive-payload handling and a sync queue. This is a source-derived description, not a fresh crypto or sync audit.

## Offline and synchronization

Webmail includes `offline.ts`, `offline_cache.ts`, `send_queue.ts`, `persistent_session.ts`, `components/OfflineBanner.tsx`, and feature-specific sync helpers. Calendar has `calendar/offline/calendarOfflineSync.ts`; Notes has `notesSync.ts`. These are multiple feature-scoped mechanisms, not proof of one universal offline mode. State retained, replay guarantees, conflict policy, and behavior after credential/key changes need per-feature evidence.

## Status and historical references

Tests exist for calendar, Notes, offline, and session behaviors; the current map did not run them. Historical reports include calendar category work, invitation and recovery flows, and Notes security/synchronization phases. See the project [status register](../../STATUS_AND_CLASSIFICATION.md) and [testing map](../../testing/testing.md) for evidence scope.
