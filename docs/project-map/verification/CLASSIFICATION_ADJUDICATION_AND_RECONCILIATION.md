# Classification Adjudication and Explorer Reconciliation

**Date:** 2026-12-28
**Mode:** Documentation, inventory, metadata, and Project Explorer reconciliation only (no application source, test, infrastructure, migration, Docker, database, secret, or Git state changes).
**Input audit (preserved unchanged):** `docs/project-map/verification/INDEPENDENT_CLASSIFICATION_CHALLENGE_AUDIT.md`
**Starting Branch / HEAD:** `main` / `863b246f7d343a6afcfded39295d48759884491d`

---

## 1. Adjudication of the 7 Challenged Classifications

| Component | Audit Proposal (`impl` / `ver`) | Prior (`impl` / `ver`) | Final Decision (`impl` / `ver`) | Outcome | Rationale |
|---|---|---|---|---|---|
| `webmail` | `PARTIALLY_IMPLEMENTED` / `VERIFICATION_STALE` | `IMPLEMENTED` / `HISTORICALLY_VERIFIED` | **`IMPLEMENTED` / `VERIFICATION_STALE`** | **Adjusted** | Do **not** downgrade the whole Webmail application because `F-001` affects one inbound X-Wing decryption path. Core inbox, compose, reading, settings, calendar, and notes modules exist and `webmail-tests` (`WEB-UNIT-01`) passed 735 assertions. `F-001` stays explicit as a scoped issue on `webmail`, `mail-router`, `message-api`, `storage-encryption`, and `message-crypto-flows`. Verification **is** changed to `VERIFICATION_STALE` because `webmail` has no direct live-browser E2E artifact linked. |
| `storage-worker-identity` | `PARTIALLY_IMPLEMENTED` / `BLOCKED` | `BLOCKED` / `BLOCKED` | **`PARTIALLY_IMPLEMENTED` / `BLOCKED`** | **Accepted** | Code (`main.go:834,853` `DATABASE_URL_FILE`), Compose secret grant, migration `077`, `tools/storage_worker_db_identity_verify.sql`, and offline DSN unit test (`GO-STORAGE-SEAL-01`) all exist. Only local secret provisioning (`infra/secrets/storage_worker_database_url.txt`) and live DB identity/privilege verification are blocked. Strictly separated from capability-key verification identity (public-key-only, implemented, offline-tested). |
| `rust-tests` | `IMPLEMENTED` / `BLOCKED` | `BLOCKED` / `BLOCKED` | **`IMPLEMENTED` / `BLOCKED`** | **Accepted** | Seven `.rs` test files exist under `packages/crypto-core/tests/` plus Cargo tests in `services/outbound-worker`. Missing host `cargo` blocks test **execution**, not test **implementation** — matching `browser-tests` and `release-acceptance`. |
| `oauth-provider` | `PARTIALLY_IMPLEMENTED` / `BLOCKED` | `BLOCKED` / `BLOCKED` | **`PARTIALLY_IMPLEMENTED` / `BLOCKED`** | **Accepted** | `services/api/storage.go:43-99` implements authorize/callback handlers and OAuth state persistence (returning `503` when `GOOGLE_DRIVE_CLIENT_ID` / `GOOGLE_DRIVE_REDIRECT_URI` are unset). External credentials and callback configuration block **live execution**, consistent with `google-drive`. |
| `control-onboarding` | `PARTIALLY_IMPLEMENTED` / `SOURCE_CONFIRMED` | `IMPLEMENTED` / `SOURCE_CONFIRMED` | **`PARTIALLY_IMPLEMENTED` / `SOURCE_CONFIRMED`** | **Accepted** | `services/api/onboarding.go:549-558` explicitly rejects Individual and Hybrid storage modes with `mode_not_supported` ("Only Organization-managed storage is currently supported"). Preserved as an architectural mismatch against the private-mailbox direction; source code untouched. |
| `legacy-org-recovery` | `PARTIALLY_IMPLEMENTED` / `SOURCE_CONFIRMED` | `IMPLEMENTED` / `SOURCE_CONFIRMED` | **`PARTIALLY_IMPLEMENTED` / `SOURCE_CONFIRMED`** (`componentKind: "legacy_tracking"`) | **Accepted** | Tracks *removal* of legacy org-managed/recovery code — not an actively supported feature. Residual compatibility code remains at `auth.go:1062`, `org_search.go:134`, `onboarding.go:128,549-558`, stale comment `invitations.go:627`, comment `root_rotation.go:14`, and nullable `organizations.org_recovery_pk`. |
| `email-quality` | `PARTIALLY_IMPLEMENTED` / `VERIFICATION_STALE` | `IMPLEMENTED` / `VERIFICATION_STALE` | **`IMPLEMENTED` / `VERIFICATION_STALE`** (`componentKind: "evidence_collection"`) | **Rejected (reframed)** | `email-quality` is a documentation and acceptance-evidence collection (`tests/`, `TEST_READY.md`), not a software feature. Changing `impl` to `PARTIALLY_IMPLEMENTED` would imply partial code; adding `componentKind: "evidence_collection"` clarifies its role without distorting counts. |

---

## 2. Reconciliation of All 16 Findings from Audit Section 9

| # | Finding | Disposition | Placed Under | Key Notes |
|---|---|---|---|---|
| 1 | `tools/byos-bridge` + `services/api/bridge.go` + `BridgeTab.tsx` | **Genuine new component (`tool`)** | `byos-bridge` (`infrastructure`) | Section 19 loopback IMAP (`127.0.0.1:1143`) / SMTP (`127.0.0.1:1025`). **Unresolved port 1025 overlap with Mailpit recorded; ports unchanged.** |
| 2 | `tools/byos-export` | **Genuine new component (`tool`)** | `byos-export` (`storage`) | Section 24 raw opaque copy + SHA-256 manifest only. `--mnemonic` exits `2` (unimplemented). |
| 3 | `services/api/caldav.go` (1,855 LOC) | **Genuine new component (`component`)** | `caldav` (`email`) | 10 routes; records server-memory `CalDavUser.MailboxSk []byte` unwrap data-handling/security review note (no vulnerability declared). |
| 4 | `services/api/calendar_feed_proxy.go` (275 LOC) | **Genuine new component (`component`)** | `calendar-feed-proxy` (`security`) | SSRF-guarded ICS feed proxy; records redirect/DNS-rebinding review note (no vulnerability declared). |
| 5 | `apps/control-plane` `test` script | **Genuine new component (`test_suite`)** | `control-plane-tests` (`testing`) | `IMPLEMENTED` / `NOT_VERIFIED` — script exists with no recorded run yet. |
| 6 | `services/api/tracking.go` (292 LOC) | Subcomponent / privacy responsibility | `message-api`, `service-trust-boundaries` | Plaintext `Subject` / `Recipient` with 1×1 GIF open tracking; privacy review required. |
| 7 | `services/api/import.go` + `OAuthCallback.tsx` | Subcomponent | `message-api`, `webmail-settings` | 7 import endpoints + OAuth callback route. |
| 8 | `services/api/aliases.go` + `MaskedEmailTab.tsx` | Subcomponent | `message-api`, `webmail-settings` | 7 alias/masked-email endpoints. |
| 9 | `services/api/startup_guard.go` (347 LOC) | Cross-cutting security review item | `identity`, `api-services` | Contains `devCandidatePasswords` helper (values omitted); security review item. |
| 10 | `services/outbound-worker/legacy/` | Legacy code | `outbound-worker` | Deprecated 517-LOC Go worker + `.exe` + dev DB fallback (L44, value omitted). |
| 11 | Compiled binaries & tunnel artifacts | Infrastructure / hygiene gap | `operations` | Root `.exe` files, `cloudflared.exe`, `CURRENT_TUNNEL_URL.txt`, `tmp_fix.sql`, `services/admin-api/admin-api.exe`, `tools/*/*.exe`, `byos-backup-linux`. |
| 12 | 20 secondary `services/api/*.go` modules | Already-covered / subcomponents | `api-services`, `message-api`, `identity`, `authorization` | Added explicit path references for `rbac`, `two_factor`, `devices`, `webauthn_config`, `sessions`, `otp_delivery`, `autoreply`, `snooze`, `rules`, `filters`, `events`, `tours`, `profile_photo`, `org_search`, `support_tickets`, `support_notifications`, `scheduled_*`. |
| 13 | Support CRM & Public Site sub-features | Documentation enrichment | `support-crm`, `control-org-admin`, `public-site` | Recorded `DynamicPricingCalculator`, `DeliveryOperationsConsole`, `dashboard/support.tsx`, and 8 Astro pages. |
| 14 | Migration sequence gap (`005` missing) | Documentation gap | `postgres`, `migration-tool` | `76` files spanning `001_init.sql`..`077_storage_worker_least_privilege.sql`; sequence `005` absent. |
| 15 | Operational scripts & SQL verification corpus | Test / developer tooling | `local-launch`, `security-tests` | Added `start_dev.ps1`, `start_dev.bat`, `tools/c67_security_boundary_audit.sql`, `tools/c661_least_privilege_verification.sql`, `tools/staged_key_reactivation_verify.sql`. |
| 16 | `packages/{crypto,shared,storage}/README.md` | Placeholder stubs | `crypto-core`, `product-design-system`, `s3-storage` | Clarified as 6-line README placeholders, not active shared libraries. |

---

## 3. Explorer Reference Links & Flagged Report Exclusion

- **Broken links fixed (`docs/project-map/explorer/server.mjs`):** Resolved allowlisted entries against `repoRoot` (checking exact allowlist membership for both `TEST_READY.md` / `TEST_INFRA.md` / `apps/public-site/REDESIGN_NOTES.md` and `docs/...` paths) while preserving `inside(repoRoot, target)` traversal protection.
- **Flagged historical reports excluded:** Removed `docs/controlled_wal_activation_and_first_recovery_chain_c6_8_4_report.md` and `docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md` from `components.json` `docs` arrays, **and** added an explicit `excludedFlaggedReports` denylist in `server.mjs` covering all **12** previously flagged filenames (returning HTTP `404` regardless of allowlist). **No historical report files were opened, deleted, or modified.**

---

## 4. Verification Evidence Reconciliation (`verification-results.json`)

Checked all **7** runs for overlap (zero duplicates; subtests and skips tracked separately):

| Run ID | Date | Package | Passed (top-level / assertions) | Subtests Passed | Skipped | Failed | Prior or New? |
|---|---|---|---:|---:|---:|---:|---|
| `WEB-UNIT-01` | 2026-12-28 | `apps/webmail` | 735 | 0 | 0 | 0 | Prior |
| `GO-INBOUND-01` | 2026-12-28 | `services/inbound-bridge` | 1 | 0 | 0 | 0 | Prior |
| `GO-ROUTER-01` | 2026-12-28 | `services/mail-router` | 1 | 0 | 0 | 0 | Prior |
| `GO-DNS-01` | 2026-12-28 | `services/api` | 1 | 0 | 0 | 0 | Prior |
| `GO-STORAGE-SEAL-01` | 2026-12-28 | `services/storage-worker` | 24 | 103 | 1 | 0 | **New (offline seal)** |
| `GO-API-SEAL-01` | 2026-12-28 | `services/api` | 4 | 0 | 0 | 0 | **New (offline seal)** |
| `GO-ROUTER-SEAL-01` | 2026-12-28 | `services/mail-router` | 2 | 0 | 0 | 0 | **New (offline seal)** |
| **Total** | | **7 non-overlapping runs** | **768** | **103** | **1** | **0** | Offline only |

Zero components were upgraded to `CURRENTLY_VERIFIED` or runtime-verified from offline unit tests.

---

## 5. `worktreeModified` Reconciliation (Direct Ownership Only)

Recomputed strictly from directly modified/untracked files (**10** records marked `worktreeModified: true`):
- `local-launch` (`docs/05-local-dev-start.md`)
- `compose` (`infra/docker-compose.yml`)
- `storage-worker-identity` (`infra/docker-compose.yml`, `services/storage-worker/main.go`, migration `077`, `tools/storage_worker_db_identity_verify.sql`)
- `storage-routing` (`services/storage-worker/main.go`, `storage_routing_test.go`)
- `s3-storage` (`services/storage-worker/main.go`)
- `storage-encryption` (`services/storage-worker/main.go`, `roundtrip_test.go`, `retrieve_stream_test.go`)
- `go-tests` (`services/storage-worker/*_test.go`)
- `security-tests` (`services/storage-worker/storage_c697_test.go`, `tools/storage_worker_db_identity_verify.sql`)
- `postgres` (migration `077`)
- `migration-tool` (migration `077`)

Unrelated components that merely reference `infra/` or `services/` broadly or depend on Compose (`redis`, `inbound-bridge`, `google-drive`, `backup-restore`, `release-acceptance`, `production-platform`, `monitoring`, `mail-stack`, `service-trust-boundaries`) remain `worktreeModified: false`.

---

## 6. Reconciled Totals (`58` Records)

- **Original retained:** `53`
- **Added genuinely independent:** `5` (`byos-bridge`, `byos-export`, `caldav`, `calendar-feed-proxy`, `control-plane-tests`)
- **Implementation:** `IMPLEMENTED: 41`, `PARTIALLY_IMPLEMENTED: 15`, `NOT_IMPLEMENTED: 2`, `BLOCKED: 0`
- **Verification:** `SOURCE_CONFIRMED: 31`, `VERIFICATION_STALE: 17`, `BLOCKED: 5`, `HISTORICALLY_VERIFIED: 2`, `NOT_APPLICABLE: 2`, `NOT_VERIFIED: 1`
- **Kinds:** `component: 45`, `tool: 4`, `test_suite: 6`, `evidence_collection: 2`, `legacy_tracking: 1`

---

## 7. Deliberately Unchanged Source/Security Items & Unavailable Evidence

- **Not changed in this task:** `F-001` (inbound X-Wing vs Webmail X25519), `F-002` (dev fallback defaults), `storage-worker-identity` secret provisioning / migration `077` execution, `caldav.go` `MailboxSk` unwrap path, `tracking.go` plaintext columns, `calendar_feed_proxy.go` redirect review, `startup_guard.go`, `onboarding.go:549-558` storage mode, `org_search.go:134`, `auth.go:1062`, `byos-bridge`/Mailpit port `1025` overlap, `byos-export` `--mnemonic`, `outbound-worker/legacy/`, and repo `.exe` binaries.
- **Unavailable historical evidence:** The 12 excluded/flagged historical reports remain unopened pending explicit safe review tooling.
- **Interactive Explorer browser check:** Still `UNTESTED` (HTTP smoke checks and `node --check` do not establish browser rendering or 375px layout correctness).

---

## 8. Rust Test Suite Completion Addendum (2026-12-28)

Following isolated Dockerized execution against `HEAD` (`863b246f7d343a6afcfded39295d48759884491d`) documented in `docs/project-map/verification/RUST_TEST_SUITE_COMPLETION_REPORT.md`, **only `rust-tests`** was updated:

- `rust-tests`: `IMPLEMENTED` / `BLOCKED` → **`IMPLEMENTED` / `CURRENTLY_VERIFIED`** (`crypto-core`: 16/16, `packages/crypto-core`: 110/110 [108 unique], `services/outbound-worker`: 60/60 unit + 38/38 ephemeral PG16 integration; 0 failed, 0 ignored, 0 skipped).
- Unrelated component classifications were left unchanged.
- New non-overlapping runs recorded in `verification-results.json`: `RUST-CRYPTO-ROOT-01`, `RUST-CRYPTO-PKG-01`, `RUST-OUTBOUND-UNIT-01`, `RUST-OUTBOUND-PG-01` (total **11** runs, **992** passed, **103** subtests, **1** skipped, **0** failed).
