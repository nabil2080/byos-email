# Webmail: Mail, Compose, and Organization

## Inbox and message reading

`apps/webmail/src/components/MessageList.tsx`, `MessageRow.tsx`, `InboxToolbar.tsx`, and `ReadingPane.tsx` provide the visible list/toolbar/reader structure. `App.tsx` coordinates mailbox, folder, label, thread, selection, and read state with `src/api.ts`. The source has paths for message metadata and body separately, plus thread listing and thread-message retrieval. Message HTML handling is discussed in the [email map](../../email/email.md); this document does not claim all content is safe or all browser cases are currently exercised.

The sidebar source supports Inbox, Sent, Scheduled, Drafts, Snoozed, Archive, Spam, Trash, unified inbox, custom folders, and labels. Folder/label actions include create, edit, nesting/reparenting, move, and delete callbacks. User journey: select account/mailbox or unified inbox → choose folder/label/category → select a message/thread → read in the reading pane → apply available state or organization actions.

## Compose, reply, forwarding, and attachments

`components/ComposeDrawer.tsx`, `RecipientInput.tsx`, and `RichTextEditor.tsx` own compose UI primitives; `App.tsx`, `attachment_crypto.ts`, `attachment_upload_pipeline.ts`, and `src/api.ts` orchestrate draft persistence, recipient/key preparation, encryption helpers, upload grants/chunks, and send/schedule calls. Reply recipient calculation and quoted content helpers are in `reply_recipients.ts` and `signature.ts`. The send action can involve local queued/offline state and backend outbound APIs; the UI alone does not guarantee SMTP delivery.

Supported source-level journey: open compose or a reply/forward action → edit recipients and content → optionally add attachments → save draft or start send/scheduled flow → show resulting UI state. Exact acceptance for retries, large/chunked attachments, undo-send timing, and offline recovery must be tied to specific existing reports/tests, not inferred from component presence.

## Search and organization

Search input is in `TopFixedBar.tsx`; search-related state and calls are coordinated in `App.tsx`. `focused_inbox.ts`, `unified_inbox.ts`, `nested_labels.ts`, `snooze.ts`, and `send_queue.ts` provide supporting local behavior. Folder, label, star, read, snooze, archive, and trash operations are separate actions. Contacts use `components/modals/ContactsModal.tsx`, `utils/contacts.ts`, and contact API methods.

## Settings

`routes/settings/SettingsLayout.tsx` groups tabs and includes settings-specific navigation/search. The current tab IDs are account, signatures, masked email, bridge, auto-reply, filters, security, and import. Their views live in `routes/settings/*Tab.tsx`; these are not all separate URL routes. Historical details and screenshots are linked from [settings and layout report](../../../webmail_settings_and_layout_report.md) and [design refinements](../../../webmail_design_refinements_report.md).

## Evidence and uncertainty

The repository contains focused tests for compose, reply, folders/trash, labels, attachments, search-related utilities, threading, settings, and other flows under `apps/webmail/src`. Those files establish test presence only. Dated browser reports have recorded selected user journeys and screenshot artifacts, but this task did not rerun them. Full backend-to-SMTP end-to-end behavior is not established here.
