# Historical Security Work and Open Findings

## Historical work retained as scoped evidence

| Topic | Historical record | What it supports | Current limit |
|---|---|---|---|
| HTML email rendering | `docs/email_html_isolation_release_c1_2_final_closure_report.md` | Report includes browser evidence for sanitization, sandboxed iframe, link restrictions, tracker handling, and CSP behavior in its test environment. | Dated browser run; current browser session and deployed headers were not exercised. |
| Crypto and attachment handling | `docs/crypto_api_attachment_hardening_release_c2_report.md`; `docs/attachment_encryption_protocol_v2.md` | Scoped crypto/attachment hardening evidence and current v2 wire-format documentation. | Attachment v2 owner CEK wrap is X25519; protocol doc defers X-Wing owner wrap and records a mailbox-key-version concern. |
| Sessions and API authorization | C4 session report, C5 cross-mailbox authorization report, C6.9.2W–X session reports | Dated tests/runtime findings for session lifecycle, cookie isolation and selected cross-mailbox checks. | Older finding sets and specific endpoints; not a current route-wide assurance. |
| Admin/recovery/database grants | C6.9.4 admin route and auth/recovery reports; C6.9.5 private-mailbox authorization and PostgreSQL grants | Route matrices and scoped runtime/database evidence in report environments. | Current deployed routes, roles, grants and environment were not inspected. |
| Crypto-worker and storage capability boundary | C6.9.7 reports, including `docs/c692_storage_crypto_worker_security_remediation_c6_9_7_report.md` and capability/replay reports | Source, unit, and selected runtime evidence for internal auth, capability validation and storage isolation work. | Reports record secret provisioning/deployment gates and replay-state limitations. Current deployment state remains unknown. |
| Outbound worker | `docs/c692_outbound_worker_runtime_shutdown_verification_c6_9_7_11.md` | Historical graceful-shutdown exercises for the stated worker build/environment. | Not current runtime evidence and not a claim about external SMTP confidentiality. |
| Storage routing and DB identity | `docs/c697_storage_routing_remediation_c6_9_7_13.md`, `docs/c697_storage_worker_database_identity_c6_9_7_14.md`, `docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md` | C6.9.7.13/14 source and provisioning findings; C6.9.7.15 isolated PostgreSQL 16.16 synthetic identity/ACL exercise. | Existing DB was not the fixture. Runtime database identity remains blocked/unknown as recorded in project status. |
| Mailbox ownership migration | `docs/crypto_audit_and_private_mailbox_migration_report.md`, `_v1.md`, and migration 058 | Historical transition intent and source migration that removes org-managed mailbox escrow columns/table in its target schema. | Does not establish migration 058 was applied to any current database; compatibility code and old names remain. |

The C1.2 classification below applies only to its reported HTML-isolation browser suite, not to all browser/API security or a current deployment. The report records this raw result:

Scoped historical status: `COMPLETED_AND_VERIFIED`
```text
ALL 9 BROWSER SECURITY ISOLATION CHECKS PASSED (0 FAILURES)
```

## Legacy organization-managed / recovery references

| Concept | Current evidence | Classification |
|---|---|---|
| `wrapped_sk_org`, `temp_wrapped_sk`, `org_recovery_principals` | Migration 058 checks and drops mailbox/invitation escrow fields and drops the principal table. Later migrations mention dropped legacy objects in cleanup/grant lists; test fixtures and historical utilities still refer to them. | Historical schema / test and compatibility residue; live schema unknown. |
| `organizations.org_recovery_pk` | Migration 058 makes it nullable; `services/api/auth.go` accepts deprecated registration JSON but inserts NULL. Older tests/admin comments/query fixtures still mention the column. | Residual database column and API compatibility field in source; no current org private key should be inferred. |
| `org_managed` / `organization_managed` | Current mailbox create rejects org-managed mode, invitation code restricts privacy mode, but auth/org search/onboarding/storage mode and fallback code still contain org-managed strings/branches. | Residual code with mixed mailbox/storage meanings; owner should clarify policy and eventual removal. |
| `recoverMailboxSecret` | No current production identifier with this exact name was found in the searched app/service paths. Recovery APIs operate on user recovery-auth and mailbox-key-reactivation structures. | Historical term not found in current searched source; absence from those paths is not proof that all branches are removed. |
| `privacy_mode` | Current API invitation routes and frontend types keep a private-only invitation mode; old migrations define wider values. | Active compatibility/schema field constrained by migration and handlers; running schema unknown. |

## Observed source-level gaps or mismatches

1. **Inbound X-Wing decrypt compatibility:** Native crypto-worker dispatches to X-Wing when mail-router provides an X-Wing public key, while the ordinary Webmail stored-message helper invokes X25519 `wasm_hpke_open`. A different branch handles Path A `xwing_envelope_json`. This is a call-path mismatch/question; runtime effect and deployed prevalence are unknown. Evidence: `services/mail-router/main.go:732-743`; `packages/crypto-core/src/lib.rs:812-830`; `apps/webmail/src/App.tsx:4529-4553`; `apps/webmail/src/message_crypto.ts:230-255`.
2. **Attachment owner-wrap PQ scope:** Attachment v2 uses X25519 owner wrapping and the protocol document explicitly defers X-Wing. That is a documented design limitation, not a hidden algorithm substitution. Evidence: `docs/attachment_encryption_protocol_v2.md`, `apps/webmail/src/attachment_crypto.ts`, `services/api/attachments.go`.
3. **Mailbox key version transitions:** The attachment protocol report identifies recovery/password-reset paths where public-key changes may not increment `mailbox_sk_version`. This map did not independently resolve the paths. Treat it as an open source finding with the report as provenance.
4. **Development mock auth (`BYOS_DEV_MODE`-gated):** Admin API source contains mock-login and mock WebAuthn branches gated by `IsDevMode()` (`services/admin-api/main.go:269-280,297,306-308`); `apps/support-crm/src/lib/api.ts:70-76` calls `/admin/v1/auth/mock-login` on HTTP 401 only when `import.meta.env?.DEV`. Active process environment remains uninspected.
5. **Additional source-level review items (2026-12-28 reconciliation — not confirmed vulnerabilities):**
   - `services/api/caldav.go:412-423`: `getEffectiveMailboxKey` falls back to deterministic `sha256("byos-caldav-deterministic-key:" + mailboxID)` when `BYOS_ENV != "production"` and `len(mailboxSk) != 32` (alongside server-memory `MailboxSk` unwrap at `caldav.go:35,349-409`).
   - `services/api/tracking.go:73-91`: unauthenticated `GET /v1/track/{token}` opens a fresh `pgx.Connect` per request (no pool) with a dev DB fallback URI (value omitted).
   - `services/api/onboarding.go:625-634,657-658,1237,1306,1315`: rejects non-MinIO providers as "coming soon" (contradicting `GoogleDriveStorage` adapter in `services/storage-worker/main.go:94`), contains dev MinIO fallback literals (values omitted — **F-002**), and returns `"simulated"` checks.
   - `services/api/invitations.go:682-687` unconditionally returns HTTP `403` (only comment `L626-628` is stale). Active legacy `org_managed` branches remain at `auth.go:1062`, `org_search.go:134`, and `onboarding.go:128,549-558`.
   - `infra/docker-compose.yml:332`: `inbound-bridge` publishes host `"25:25"` (all interfaces) when `--profile mail` is active; `api` mounts **6** secrets (incl. `api_database_url`).

## Unverified runtime assumptions

- Applied migration level, current organization/mailbox rows, and presence of any legacy escrow bytes.
- Active user/admin/internal identities, database memberships, effective ACLs, and production RLS/tenant posture.
- Current secrets, their ACLs, key rotation state, replica consistency and provider permissions.
- Browser CSP/cookie behavior behind production proxies and full email/attachment user paths.
- Live mailbox key algorithm distribution and whether ordinary inbound X-Wing envelopes are consumed by Webmail.
- Logging of plaintext, key fragments, addresses, mailbox IDs, and provider errors across all services.

## Owner decisions

- Define the supported mailbox key hierarchy and whether root-secret wrapping remains first-class or transitional.
- Define multi-device enrollment and device revocation semantics.
- Define recovery promise and user-visible loss behavior for private mailbox keys.
- Decide whether X-Wing is required for inbound stored messages, Path A, both, or neither, and publish one compatibility contract per flow.
- Decide supported legacy org-managed compatibility period and migration policy; no cleanup is recommended here.
- Define public-key trust/authenticity expectations and production key-directory compromise assumptions.

## Future security considerations (not implementation instructions)

Reconcile the source-level X-Wing read/write paths, key-version increments, current database role provisioning, development mock-auth guards, and per-route access matrix in separately authorized engineering work. This document does not create milestones or authorize remediation.

