# BYOS Project Explorer — Second Audit Findings Reconciliation

**Reconciliation date:** 2026-12-28
**Repository:** `F:\Codex\byos-email`
**Branch / HEAD:** `main` / `863b246f7d343a6afcfded39295d48759884491d`
**Source audit:** [SECOND_INDEPENDENT_PROJECT_EXPLORER_AUDIT.md](SECOND_INDEPENDENT_PROJECT_EXPLORER_AUDIT.md) (preserved unchanged)
**Scope:** Documentation, metadata, diagrams, and Explorer data under `docs/project-map/` only. Zero edits to application source, tests, Dockerfiles, Compose, infrastructure, migrations, databases, or secrets. Zero Docker commands executed. Zero parallel subagents used.

---

## 1. Classification Changes Applied

| Component ID | Before (`impl` / `ver` / `kind`) | After (`impl` / `ver` / `kind`) | Reason & Evidence |
|---|---|---|---|
| `control-plane-tests` | `IMPLEMENTED` / `NOT_VERIFIED` / `test_suite` | `IMPLEMENTED` / `VERIFICATION_STALE` / `test_suite` | Historical executed runs found in `docs/control_panel_ui_report.md` (committed `f86e269`, `2026-10-18`: **8 suites**, 146 assertions) and `docs/support_platform_phase_01_completion_report.md` (committed `516031b`, `2026-11-01`: **12 suites**, 172 assertions — *correction vs. audit summary which cited 8*). Runner `apps/control-plane/src/run_test.node.js` now registers **13** suites (`client.test.ts` / `runClientTests()` not recorded in those two reports); latest `apps/control-plane` commit is `9c08843` (`2026-12-04`). |
| `webmail-tests` | `IMPLEMENTED` / `HISTORICALLY_VERIFIED` / `test_suite` | `IMPLEMENTED` / `VERIFICATION_STALE` / `test_suite` | `WEB-UNIT-01` (735 pass) ran only `apps/webmail/src/run_test.node.js` (**72** legacy modules). `apps/webmail/src` contains **79** `.test.*` files: **5** Vitest-only TSX files were NOT run by `WEB-UNIT-01`, and **2** utils test files (`documentExport.test.ts`, `eml_export.test.ts`) are excluded from **both** `run_test.node.js` and `vitest.config.ts`. |
| `rust-tests` | `IMPLEMENTED` / `CURRENTLY_VERIFIED` / `test_suite` | *(unchanged)* | Preserved `COMPLETED_AND_VERIFIED` / `CURRENTLY_VERIFIED` (224 passed / 222 unique @ HEAD `863b246f`, 4 runs across 3 crates). Added formal `CURRENTLY_VERIFIED` definition to [STATUS_AND_CLASSIFICATION.md](../STATUS_AND_CLASSIFICATION.md). |
| `backup-restore` | `IMPLEMENTED` / `VERIFICATION_STALE` / `component` | `IMPLEMENTED` / `VERIFICATION_STALE` / `tool` | Scoped cleanly to the backup CLI engine (`tools/byos-backup`) to eliminate duplicated exclusive ownership with `backup-recovery`. |

All other **54** records retain their existing `implementationStatus` and `verificationStatus`.

**Reconciled totals across 58 records:**
- **Implementation:** `IMPLEMENTED: 41`, `PARTIALLY_IMPLEMENTED: 15`, `NOT_IMPLEMENTED: 2` (`0` `BLOCKED`, `0` `UNKNOWN`).
- **Verification:** `CURRENTLY_VERIFIED: 1`, `SOURCE_CONFIRMED: 31`, `VERIFICATION_STALE: 19`, `BLOCKED: 4`, `HISTORICALLY_VERIFIED: 1`, `NOT_VERIFIED: 0`, `NOT_APPLICABLE: 2`.
- **Kinds:** `component: 44`, `tool: 5`, `evidence_collection: 2`, `test_suite: 6`, `legacy_tracking: 1`.

---

## 2. Component Scope & Evidence Reconciliations

- **`crypto-core`:** Added `crypto/core`, `crypto/envelope`, and `crypto/hpke` to `paths`. Explicitly distinguishes 3 implementations: (1) Go `crypto/` (**8** non-test `.go` files, **9** `*_test.go` files, **2** JSON vector fixtures — *direct disk count corrects the audit summary's 9/7 figure*), (2) root Rust `crypto-core/`, and (3) Rust `packages/crypto-core/` (`byos-crypto-core`). Linked `HIST-GO-CRYPTO-01` (`docs/webmail_settings_and_layout_report.md`, `97acbb6` `2026-11-08`).
- **`attachment-crypto`:** Added `services/outbound-worker/src/attachments.rs` and linked `RUST-OUTBOUND-UNIT-01` (13/13 unit tests PASS @ `863b246f`).
- **`mail-stack`:** Added `infra/postfix/init/10-byos-routing.sh` and `infra/rspamd/local.d/byos.conf`; noted `inbound-bridge` `"25:25"` all-interface binding under `profiles: ["mail"]`.
- **`backup-restore` vs. `backup-recovery`:** Split cleanly (`backup-restore` owns `tools/byos-backup`; `backup-recovery` owns `scripts/backup_db.ps1`, `scripts/restore_db.ps1`, `docs/runbooks/backup_and_disaster_recovery.md`, and depends on `backup-restore`). Both IDs preserved.
- **`api-services`:** Reframed as umbrella integration record (removed duplicated exclusive `paths` for `services/admin-api`, `services/mail-router`, `services/inbound-bridge`); documented **6** secrets mounted on `api` (incl. `api_database_url`) and `IsDevMode()`-gated `/admin/v1/auth/mock-login` (`services/admin-api/main.go:269-280,297,306-308`).
- **Additional scoped evidence notes:** `compose`, `postgres` (migration `005` gap; `049` blank-DB FK failure), `inbound-bridge` (`"25:25"`), `outbound-worker` (stale Go 1.23 `Dockerfile` + `Dockerfile.rust` copying root `Cargo.lock` without `--locked`, `EXPOSE 8086`), `storage-worker-identity` (`Dockerfile` `go mod tidy` / no `USER`), `monitoring` (**7** persistent services without healthchecks), `operations` (**26** compiled binaries), `control-onboarding` (`onboarding.go:625-634,657-658,1237,1306,1315`), `s3-storage` & `google-drive` (onboarding contradiction vs. `GoogleDriveStorage` at `services/storage-worker/main.go:94`), `support-crm` (`import.meta.env?.DEV` gate at `apps/support-crm/src/lib/api.ts:70-76`), `caldav` (non-prod deterministic fallback key `caldav.go:412-423`), `service-trust-boundaries` (`tracking.go:73-91` per-request `pgx.Connect`), `legacy-org-recovery` (`invitations.go:682-687` hard-returns HTTP `403`), `message-api` (`outbound.go:1232,1274` empty `send_token_hash` placeholder bytes), `webmail-calendar-notes` (orphaned `documentExport.test.ts`), `migration-tool`, `go-tests`, `authorization`, `security-tests`.

---

## 3. Dependency Metadata Cleanup

- Refreshed **48** stale `dependencies[].knownStatus` entries from `"UNKNOWN"` to match each target component's exact current `status` in `components.json`.
- Marked **3** runtime environment pseudo-targets (`go-runtime`, `rust-runtime`, `node-runtime` on `go-tests`, `rust-tests`, `webmail-tests`) as `"knownStatus": "EXTERNAL_PREREQUISITE"` with `"externalPrerequisite": true`.
- Verified **0** remaining stale `dependencies[].knownStatus` mismatches.

---

## 4. Historical Runs Indexed (Separate From Current Totals)

The **11 non-overlapping baseline/current runs** remain unchanged (**992** passed, **103** subtests, **1** skipped, **0** failed). Six historical runs were added under `verification-results.json`'s new `historicalRuns` array with `"currentSourceVerified": false` and `"countedInCurrentTotals": false` so unique current totals are **not** inflated:

| Historical Run ID | Scope | Source Report | Commit / Date | Reported Result |
|---|---|---|---|---|
| `HIST-CP-UI-01` | `apps/control-plane` (`run_test.node.js`) | `docs/control_panel_ui_report.md` | `f86e269` (`2026-10-18`) | 8 suites, 146 assertions PASS |
| `HIST-CP-SUP-01` | `apps/control-plane` (`run_test.node.js`) | `docs/support_platform_phase_01_completion_report.md` | `516031b` (`2026-11-01`) | 12 suites, 172 assertions PASS |
| `HIST-GO-C67-01` | `byos-migrate`, `byos-backup`, `admin-api`, `services/api` | `docs/production_security_and_disaster_recovery_release_c6_7_report.md` | `33c0526` (`2026-11-27`; logs `2026-11-24`) | `go test` PASS (`16.638s`, `0.895s`, cached, `0.278s` targeted) |
| `HIST-GO-C68-01` | `byos-backup`, `byos-migrate`, `admin-api`, `services/api` | `docs/production_backup_infrastructure_and_full_disaster_recovery_c6_8_report.md` | `33c0526` (`2026-11-27`; logs `2026-11-24`) | `go test` PASS (`1.121s`, `15.945s`, `1.917s`/`4.540s`, `14.319s`) |
| `HIST-GO-CRYPTO-01` | `crypto/{core,envelope,hpke}`, `admin-api`, `services/api` | `docs/webmail_settings_and_layout_report.md` | `97acbb6` (`2026-11-08`) | `go test` PASS (`0.698s`, `0.689s`, `0.911s`, `1.412s`/`0.505s`, `21.348s`) |
| `HIST-GO-SEC-01` | `services/api`, `admin-api`, `mail-router` | `docs/security_gap_closure_final_report.md` | `f2befc1` (`2026-11-01`) | `go test` PASS (`19.311s`/`20.359s`, `0.892s`/`0.946s`, `0.153s`) |

*(All 12 excluded historical reports remained strictly unopened and denylisted in `explorer/server.mjs`.)*

---

## 5. Files Updated Under `docs/project-map/`

| File | Reason |
|---|---|
| `docs/project-map/explorer/data/components.json` | Applied classification, scope, evidence, doc-link, and 48 dependency + 3 runtime prerequisite updates across 58 records. |
| `docs/project-map/explorer/data/areas.json` | Reconfirmed `subareaCount: 49` and `componentCount: 58`. |
| `docs/project-map/verification/data/verification-results.json` | Updated `rust-tests` / `webmail-tests` entries, cleared stale `unexecutedVerification.rustTests`, added 6 non-counted `historicalRuns`. |
| `docs/project-map/diagrams/04-security-crypto.mmd` | Replaced stale "admin mock-auth runtime mode unknown" with `BYOS_DEV_MODE` gate; added `CalDAVNote` and `TrackNote`. |
| `docs/project-map/diagrams/07-status-map.mmd` | Updated verification totals (`19 VERIFICATION_STALE`, `1 HISTORICALLY_VERIFIED`, `0 NOT_VERIFIED`) and `Tests` line. |
| `docs/project-map/STATUS_AND_CLASSIFICATION.md` | Added formal `CURRENTLY_VERIFIED` definition and dual-dimension status vocabulary. |
| `docs/project-map/MASTER_INDEX.md` | Reconciled `49` grouped subareas vs `58` Explorer records, `11` runs (`992` pass), and `rust-tests: CURRENTLY_VERIFIED`. |
| `docs/project-map/verification/EVIDENCE_REGISTER.md` | Added reconciliation banner; updated `rust-tests`, `webmail-tests`, and added `control-plane-tests`. |
| `docs/project-map/verification/UNKNOWN_INVENTORY.md` | Added short superseding pointer preserving original pre-investigation inventory intact. |
| `docs/project-map/infrastructure/data-and-migrations.md` | Documented 76 migrations (`005` gap) and `049_masked_domain_dkim.sql` blank-DB org seed requirement. |
| `docs/project-map/testing/testing.md` | Updated Rust Docker runner status, Webmail 72/5/2 split, and Control Plane 13-suite history. |
| `docs/project-map/security/historical-and-open-findings.md` | Updated admin mock-auth `IsDevMode()` gate and recorded source-level review notes (`caldav`, `tracking`, `onboarding`, `invitations` 403, `inbound-bridge` `25:25`). |
| `docs/project-map/storage/storage.md` | Noted `onboarding.go:625-634` vs `GoogleDriveStorage` adapter (`services/storage-worker/main.go:94`). |
| `docs/project-map/FINAL_PROJECT_BASELINE.md` | Regenerated from reconciled JSONs (58 records, 11 runs + 6 historical runs). |
| `docs/project-map/verification/SECOND_AUDIT_RECONCILIATION.md` | This reconciliation record. |

---

## 6. Direct Corrections vs. Second Audit Summary

1. `docs/support_platform_phase_01_completion_report.md` actually recorded **12** passing suites (172 assertions) in `apps/control-plane/src/run_test.node.js`, not 8 — only `client.test.ts` (`runClientTests()`) is absent from both historical reports.
2. `crypto/` contains **8** non-test `.go` files and **9** `*_test.go` files (plus 2 JSON vector fixtures), rather than 9 non-test / 7 test.

---

## 7. Remaining Limitations & Untested Items

- Interactive browser rendering of the Explorer (click-through, filters, Mermaid SVG rendering, 375px layout) remains **`UNTESTED`** (no browser session run in this documentation-only pass).
- Mermaid CLI (`mmdc`) rendering not run if absent on host PATH.
- No application tests, Docker commands, migrations, or live services were executed in this pass.
- All 12 previously excluded historical reports remain unopened and HTTP `404`-blocked in `explorer/server.mjs`.
- Application defects/review items (`F-001`, `F-002`, `caldav.go:35,412-423`, `tracking.go:73-91`, `onboarding.go`, `inbound-bridge` `"25:25"`, Dockerfiles, migration `049`, orphaned Webmail tests, 26 compiled binaries) remain documented and **unmodified** pending separate implementation tasks.
