# Recovered Historical Evidence Integration

## Scope, Preservation, and Evidence Boundary

- **Input sources used exclusively:**
  1. The **six** historical reports already safely reviewed in the preceding capability test (not reopened here):
     - `docs/c692_compose_capability_enforcement_c6_9_7_5.md` *(Date: 2026-12-06; title: `# C6.9.7.9 Compose Capability Enforcement Verification`)*
     - `docs/c692_compose_capability_enforcement_c6_9_7_9_verification.md` *(Date: 2026-12-06; title: `# C6.9.7.9A Compose Capability Integration Verification`)*
     - `docs/c692_gate_b_readiness_c6_9_7_9b.md` *(Date: 2026-12-06; 1 line suppressed, key/value RHS redacted)*
     - `docs/c692_gate_b_api_background_worker_safety_c6_9_7_9d.md` *(Date: 2026-12-06; 7 lines suppressed)*
     - `docs/c692_gate_b_stage_d_final_safety_check_c6_9_7_9h1.md` *(Date: 2026-12-07)*
     - `docs/c692_persistent_mail_containment_implementation_c6_9_7_9l.md` *(Date: 2026-12-07; 3 lines suppressed, key/value RHS redacted)*
  2. Existing documentation under `docs/project-map/` and `docs/project-map/verification/` (verified clean of PEM/credential-URI/JWT/cloud-key patterns before reading).
- **Explicitly excluded:** All 12 flagged/unopened historical reports (including C6.8.3, C6.8.4, C6.9.7.9 deployment runtime, and C6.9.7.9H Stage D runtime), recovery-material directories, Compose files, entrypoints, environment declarations, secrets, and application/test source files.
- **No automatic reclassification:** No existing status in `docs/project-map/STATUS_AND_CLASSIFICATION.md`, `explorer/data/components.json`, or `verification/data/verification-results.json` was changed.
- **Initial Git state (`main` @ `863b246f7d343a6afcfded39295d48759884491d`):**
  - Modified (6): `docs/05-local-dev-start.md`, `infra/docker-compose.yml`, `services/storage-worker/main.go`, `services/storage-worker/retrieve_stream_test.go`, `services/storage-worker/roundtrip_test.go`, `services/storage-worker/storage_c697_test.go`
  - Untracked (9): `docs/BYOS_MASTER_PROJECT_STATUS_AND_LOCAL_COMPLETION_ROADMAP.md`, `docs/c697_storage_routing_remediation_c6_9_7_13.md`, `docs/c697_storage_worker_database_identity_c6_9_7_14.md`, `docs/c697_storage_worker_postgresql16_identity_verification_c6_9_7_15.md`, `docs/project-map.zip`, `docs/project-map/`, `infra/postgres/migrations/077_storage_worker_least_privilege.sql`, `services/storage-worker/storage_routing_test.go`, `tools/storage_worker_db_identity_verify.sql`
  - Preserved all pre-existing modified and untracked files; no reset, clean, stash, checkout, restore, commit, push, or runtime commands executed.

> **Evidence rule:** Every claim from the six reports is strictly historical (`2026-12-06`–`2026-12-07`). None proves current runtime behavior, especially given current uncommitted modifications in `infra/docker-compose.yml` and `services/storage-worker/`.

---

## Summary Matrix: Recovered Historical Claims vs. Project Map

| # | Historical Claim | Source Report(s) | Related Project-Map Component(s) | Current Project-Map Status | Historical Evidence Label(s) | Current Verification Label | Documented in Project Map? |
|---|---|---|---|---|---|---|---|
| 1 | Separate `api` and `mail-router` capability signing-key grants | `c6_9_7_5`, `c6_9_7_9_verification`, `c6_9_7_9b` | `compose`, `api-services`, `mail-router`, `authorization`, `service-trust-boundaries` | `IMPLEMENTED_VERIFICATION_STALE` (except `mail-router`: `PARTIALLY_IMPLEMENTED` via F-001) | `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED` | `CURRENT_VERIFICATION_MISSING` | Partially (concept described; specific grants and reports absent) |
| 2 | `storage-worker` public-key-only capability verification | `c6_9_7_5`, `c6_9_7_9_verification`, `c6_9_7_9b` | `compose`, `authorization`, `service-trust-boundaries`, `s3-storage`, `storage-encryption` | `IMPLEMENTED_VERIFICATION_STALE` (except `storage-encryption`: `PARTIALLY_IMPLEMENTED` via F-001) | `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED` | `CURRENT_VERIFICATION_MISSING` | Partially (public-key check described; no-private-key grant evidence and reports absent) |
| 3 | API background-worker & migration startup controls | `c6_9_7_9d` | `api-services`, `message-api`, `migration-tool`, `compose` | `IMPLEMENTED_VERIFICATION_STALE` (`message-api`: `PARTIALLY_IMPLEMENTED` via F-001) | `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `INSUFFICIENT_EVIDENCE` *(7 redacted lines + unopened Stage C report)* | `CURRENT_VERIFICATION_MISSING` | No (janitor/monitor disable flags and pre-API Path A SQL gate absent) |
| 4 | Stage D port containment & capability scoping | `c6_9_7_9h1` | `minio`, `mail-router`, `compose`, `authorization`, `service-trust-boundaries`, `s3-storage` | `IMPLEMENTED_VERIFICATION_STALE` (`mail-router`: `PARTIALLY_IMPLEMENTED` via F-001) | `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED` | `CURRENT_VERIFICATION_MISSING` | Partially (ports documented; `issuerAllowedOps` store-only/exact-prefix scoping absent) |
| 5 | Replay-cache activation (`globalCapabilityReplayCache`) | `c6_9_7_9h1`, `c6_9_7_9_verification` | `authorization`, `service-trust-boundaries`, `compose`, `security-tests` | `IMPLEMENTED_VERIFICATION_STALE` | `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED` | `CURRENT_VERIFICATION_MISSING` | Partially (replay ID mentioned; activation check and single-instance note absent) |
| 6 | Persistent `mail`-stack Compose profile separation | `c6_9_7_9l` | `compose`, `mail-stack`, `inbound-bridge`, `outbound-worker`, `mail-router`, `local-launch` | `IMPLEMENTED_VERIFICATION_STALE` (`mail-router`: `PARTIALLY_IMPLEMENTED` via F-001) | `HISTORICALLY_IMPLEMENTED_AND_TESTED` *(static config only)*, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED` | `CURRENT_VERIFICATION_MISSING` | Yes (topology documented; C6.9.7.9L report link and static counts missing) |
| 7 | `-WithMail` startup behavior & `COMPOSE_PROFILES` guard | `c6_9_7_9l` | `local-launch`, `compose`, `mail-stack` | `IMPLEMENTED_VERIFICATION_STALE` | `HISTORICALLY_IMPLEMENTED_AND_TESTED` *(syntax + mocked commands only)*, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED` | `CURRENT_VERIFICATION_MISSING` | No (`-WithMail` and `COMPOSE_PROFILES` guard absent) |

---

## Detailed Claim Assessment

### 1. API and `mail-router` Separate Signing-Key Grants
- **Historical claims recovered:**
  - `api` rendered Compose config set `STORAGE_CAPABILITY_REQUIRED: "true"` and `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/api_storage_cap_sk`, mounting only `api_storage_cap_sk` (neither `mail_router_storage_cap_sk` nor `outbound_delivery_sk`).
  - `mail-router` rendered Compose config set `STORAGE_CAPABILITY_REQUIRED: "true"` and `STORAGE_CAPABILITY_SIGNING_KEY_FILE: /run/secrets/mail_router_storage_cap_sk`, mounting only `mail_router_storage_cap_sk` (neither `api_storage_cap_sk` nor `outbound_delivery_sk`).
  - Host secret files existed (`45B` each) and passed `icacls /verify` (`exit=0`) with restricted 3-principal ACLs.
  - `c6_9_7_9_verification` attributed an earlier Compose exit code `1` to PowerShell 5.1 setting `$?=False` on stderr optional-variable warnings while `$LASTEXITCODE=0`.
- **Static vs. runtime:** Static Compose rendering and host ACL verification only. `c6_9_7_9b` explicitly marked live service-container readability/startup **`UNTESTED`** (prior probe used disposable Alpine `65534:65534` only).
- **Project-map comparison:**
  - `security/identity-and-access/authorization-and-access-control.md` and `security/service-boundaries/trust-boundaries.md` describe signed capabilities generically and state secret distribution is unestablished.
  - `verification/HISTORICAL_EVIDENCE_AND_COMPOSE_DIAGNOSIS.md` still records "Service-specific identities" as `UNCONFIRMED` (contents not reviewed).
  - None of `c6_9_7_5`, `c6_9_7_9_verification`, or `c6_9_7_9b` is linked anywhere in `docs/project-map/`.
- **Labels:** `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED`, `CURRENT_VERIFICATION_MISSING`.

### 2. Storage-Worker Public-Key-Only Capability Verification
- **Historical claims recovered:**
  - `storage-worker` rendered Compose config set `STORAGE_CAPABILITY_REQUIRED: "true"` and `STORAGE_CAPABILITY_PUBLIC_KEYS_FILE: /run/secrets/storage_capability_public_keys`, mounting `storage_capability_public_keys` (`125B`), `storage_dek`, and `storage_worker_internal_key`, with **zero** capability private keys.
  - `c6_9_7_9_verification` confirmed single-instance `byos-storage-worker` was preserved.
  - Host ACL checks passed (`icacls /verify` exit `0`); live container loading was explicitly `UNTESTED` in `c6_9_7_9b`.
- **Important separation:** This capability-key boundary is **distinct** from `storage-worker-identity` (`BLOCKED` due to missing `infra/secrets/storage_worker_database_url.txt` and manual DB role provisioning). Do not conflate the two.
- **Project-map comparison:**
  - `authorization-and-access-control.md` confirms the worker verifies with configured public keys in source, but `HISTORICAL_EVIDENCE_AND_COMPOSE_DIAGNOSIS.md` marks "Storage-worker public-key-only access" `UNCONFIRMED`.
  - Existing `WEB-UNIT-01` run recorded on `storage-encryption` covers Webmail unit tests only — not Go `storage-worker` secret mounts or capability verification.
- **Labels:** `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED`, `CURRENT_VERIFICATION_MISSING`.

### 3. API Background-Worker and Migration Startup Controls
- **Historical claims recovered (`c6_9_7_9d`):**
  - No automatic DB migrations run on API startup (`services/api/main.go:301-351` runs a read-only `SELECT EXISTS (...)` check for `scheduled_messages.is_path_a` and fails closed if missing).
  - `loadRateLimits()` (`main.go:129-170`) and `startRateCacheRefresh` (`main.go:172-179`, `303`, every 5 minutes) are read-only `SELECT` operations on `rate_limits`.
  - `JANITOR_INTERVAL=0` disables `startJanitor()` (`services/api/janitor.go:44-55`; defaults to 1h, not wired in Compose).
  - `STORAGE_HEALTH_INTERVAL=0` disables storage health monitoring via `infra/docker-compose.yml:168` (`${STORAGE_HEALTH_INTERVAL:-300}`).
  - Proposed Stage C required a read-only pre-API SQL gate confirming `0` pending Path A rows in `scheduled_messages` before launching `api` with `STORAGE_HEALTH_INTERVAL=0`.
- **Limitations / redaction gap:** 7 lines in `c6_9_7_9d` were conservatively suppressed by the redacting reader (covering remaining background-worker table rows and specific flag lines), and the Stage C execution report (`c6_9_7_9g`) was not opened. Therefore, claims about `startScheduledPathADelivery`, `startStorageMonitor`, calendar startup reconciliation, and whether Stage C executed remain incomplete from this subset alone.
- **Project-map comparison:** `infrastructure/service-inventory.md` notes janitor and scheduled-message code live inside API handlers/jobs, but `docs/project-map/` does not document `JANITOR_INTERVAL`, `STORAGE_HEALTH_INTERVAL`, the non-migrating `is_path_a` startup check, or `c6_9_7_9d`.
- **Labels:** `HISTORICALLY_IMPLEMENTED_STATIC_ONLY` (for visible read-only startup/flag findings), `INSUFFICIENT_EVIDENCE` (for redacted worker lines and Stage C runtime execution), `CURRENT_VERIFICATION_MISSING`.

### 4. Stage D Port Containment and Capability Scoping
- **Historical claims recovered (`c6_9_7_9h1`):**
  - `byos-minio` (`minio`) bound loopback-only: `127.0.0.1:9000` (API) and `127.0.0.1:9001` (Console) — neither `0.0.0.0` nor `::`.
  - `byos-mail-router` (`mail-router`) exposed `8081/tcp` and `8082/tcp` internally only (no published host ports, no SMTP ports).
  - `services/storage-worker/storage_capability.go:48-50, 243-246`: `issuerAllowedOps["mail-router"] = {"store": true}` only; `delete` and `list` return `403 Forbidden`.
  - `services/storage-worker/storage_capability.go:39-47, 255-264` & `main.go:856-873, 1242-1290`: `issuerAllowedOps["api"]` allows `delete`, enforcing `validateMailboxObjectKey`, `claims.MailboxID == expectedMailboxID`, `mailboxes/<id>/` prefix, and exact-key prefix scoping.
  - Direct MinIO object check for the synthetic smoke object was explicitly **`UNTESTED`** in `c6_9_7_9h1` (`byos-minio` was stopped; PostgreSQL metadata returned `0` matches).
- **Project-map comparison:**
  - `infrastructure/local-development.md` already lists loopback `9000`/`9001` for MinIO and no host mapping for `mail-router`.
  - `docs/project-map/` does **not** document `issuerAllowedOps` (`mail-router` store-only restriction, `api` exact-key delete scoping) or link `c6_9_7_9h1`.
- **Labels:** `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED`, `CURRENT_VERIFICATION_MISSING`.

### 5. Replay-Cache Activation
- **Historical claims recovered (`c6_9_7_9h1`, `c6_9_7_9_verification`):**
  - `services/storage-worker/storage_capability.go:53-78, 269-272` activates `globalCapabilityReplayCache.checkAndRecord(claims.Iss + ":" + claims.JTI, claims.Exp, now)` under `STORAGE_CAPABILITY_REQUIRED=true`.
  - `c6_9_7_9_verification` noted single-instance `byos-storage-worker` configuration was preserved.
- **Static vs. runtime:** Source inspection only. No runtime replay-rejection proof is present in the 6 reviewed reports (`c6_9_7_9h` runtime verification report remains unopened), and multi-replica replay consistency is not established.
- **Project-map comparison:** `trust-boundaries.md` and `authorization-and-access-control.md` mention replay identifiers and note "replay behavior across replicas" is not established; `HISTORICAL_EVIDENCE_AND_COMPOSE_DIAGNOSIS.md` marks "Replay-cache single-instance requirement" `UNCONFIRMED`.
- **Labels:** `HISTORICALLY_IMPLEMENTED_STATIC_ONLY`, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED`, `CURRENT_VERIFICATION_MISSING`.

### 6. Persistent Mail-Stack Profile Separation
- **Historical claims recovered (`c6_9_7_9l`):**
  - `profiles: ["mail"]` added exclusively to `postfix`, `rspamd`, `inbound-bridge`, `outbound-worker`, and `mailpit`.
  - All 14 core/admin services (`postgres`, `redis`, `minio`, `migrate`, `minio-init`, `storage-worker`, `crypto-worker`, `api`, `mail-router`, `webmail`, `control-plane`, `admin-api`, `support-crm`, `public-site`) retained **no** `profiles` property (`mail-router` explicitly kept in core).
  - `docker compose config --quiet` passed for default core (`14` services) and `--profile mail` (`19` services) with zero dependency errors; container states were unchanged before/after edits.
- **Static vs. runtime:** Static Compose validation passed (`HISTORICALLY_IMPLEMENTED_AND_TESTED` for configuration validation); runtime activation of `--profile mail` was explicitly **`UNTESTED`**.
- **Project-map comparison:** `infrastructure/infrastructure.md`, `local-development.md`, and `service-inventory.md` already describe those 5 services under the `mail` profile, but none links `c6_9_7_9l` or records the static `14` vs. `19` validation.
- **Labels:** `HISTORICALLY_IMPLEMENTED_AND_TESTED` *(static Compose config only)*, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED`, `CURRENT_VERIFICATION_MISSING`.

### 7. `-WithMail` Startup Behavior and Historical Verification Limitations
- **Historical claims recovered (`c6_9_7_9l`):**
  - `start_dev.ps1` added `[switch]$WithMail` (default `$false`).
  - PowerShell 5.1 syntax check passed (`syntax_errors=0`).
  - In-memory mocked command-construction tests verified all 4 invocations (`start_dev.ps1`, `-DockerOnly`, `-WithMail`, `-DockerOnly -WithMail`), keeping default modes free of the 5 mail-profile services and emitting a warning when `-WithMail` is passed.
  - Inherited `COMPOSE_PROFILES` guard tests passed (stripping inherited `mail` during default startup and restoring original value on exit/error; exact implementation detail lines were conservatively suppressed by the redactor).
  - **Explicit historical limitations:** Runtime execution of `start_dev.ps1` and `--profile mail` activation were **`UNTESTED`** (`Configuration-only`). `c6_9_7_9l` also noted `byos-outbound-worker` still referenced a stale `2026-10-18` image at that time.
- **Project-map comparison:** **Completely undocumented** in `docs/project-map/`. `local-development.md` references `docs/05-local-dev-start.md` and `scripts/`, and `HISTORICAL_EVIDENCE_AND_COMPOSE_DIAGNOSIS.md` lists "Startup-script behavior" as `UNCONFIRMED`.
- **Labels:** `HISTORICALLY_IMPLEMENTED_AND_TESTED` *(syntax + mocked commands only)*, `HISTORICALLY_IMPLEMENTED_RUNTIME_UNVERIFIED`, `CURRENT_VERIFICATION_MISSING`.

---

## Existing Current Verification Check

Per `docs/project-map/verification/EVIDENCE_REGISTER.md` and `verification-results.json`:
- **No current verification record exists** for any of the 7 claims (`CURRENT_VERIFICATION_EXISTS` = **0 / 7**; `CURRENT_VERIFICATION_MISSING` = **7 / 7**).
- The 4 executed baseline runs (`WEB-UNIT-01`, `GO-INBOUND-01`, `GO-ROUTER-01`, `GO-DNS-01`) do **not** test Compose capability grants, `storage-worker` public-key-only loading, `issuerAllowedOps`, replay rejection, API startup flags, `mail` profile separation, or `start_dev.ps1 -WithMail`.

---

## Classification Discrepancies Worth Human Review (No Auto-Changes Made)

1. **None of the reviewed components is *incorrectly* marked `IMPLEMENTED_VERIFICATION_STALE`.** That status accurately reflects "source/historical evidence exists, current state unconfirmed." It should **not** be upgraded based solely on dated `2026-12-06`/`2026-12-07` static reports while `infra/docker-compose.yml` and `services/storage-worker/` have uncommitted modifications.
2. **`mail-router`, `message-api`, and `storage-encryption` remain appropriately `PARTIALLY_IMPLEMENTED`** because of **F-001** (ordinary inbound X-Wing wrapper sent to X25519 Webmail opener), which none of the 6 reviewed reports addresses.
3. **Sub-scope clarity worth human review:**
   - `authorization` / `service-trust-boundaries` currently blend capability-key separation (`HISTORICALLY_IMPLEMENTED_STATIC_ONLY`) with unverified live ACLs/routes and `storage-worker-identity` (`BLOCKED`). Adding explicit historical report links would separate solved static design items from open runtime blockers without changing the top-level classification.
   - `HISTORICAL_EVIDENCE_AND_COMPOSE_DIAGNOSIS.md` still records 4 rows (`Service-specific identities`, `Storage-worker public-key-only access`, `Replay-cache single-instance requirement`, `Startup-script behavior`) as `UNCONFIRMED` with "contents not reviewed" — a human editor may annotate those rows with the *historical static* findings from this report while keeping current-state verification `UNCONFIRMED`.
   - `local-launch` (`components.json`) omits `start_dev.ps1` and `c6_9_7_9l` from its references even though `start_dev.ps1` is the primary Windows launch script covered by `c6_9_7_9l`.

---

## Naming Discrepancies (Recorded Only — No Files Renamed)

| Filename | Internal Report Title | Milestone Note |
|---|---|---|
| `docs/c692_compose_capability_enforcement_c6_9_7_5.md` | `# C6.9.7.9 Compose Capability Enforcement Verification` | Filename carries `c6_9_7_5`; title carries `C6.9.7.9` (body also refers to C6.9.7.8 ACL hardening as remaining Gate B prerequisite). |
| `docs/c692_compose_capability_enforcement_c6_9_7_9_verification.md` | `# C6.9.7.9A Compose Capability Integration Verification` | Filename carries `c6_9_7_9_verification`; title carries `C6.9.7.9A`. |

No files were renamed and no milestone numbering was changed.

---

## Historical Limitations & Unopened Evidence Gaps

- **12 flagged reports remain unopened** (4 with credential-URI/env-assignment/recovery-word hits including C6.8.3, C6.8.4, C6.9.7.9 deployment runtime, and C6.9.7.9H Stage D runtime; 8 with long base64/hex hits).
- **Redaction omissions within the 6 reviewed reports:** 1 line in `c6_9_7_9b`, 7 lines in `c6_9_7_9d`, and 3 lines in `c6_9_7_9l` were conservatively suppressed (plus RHS redaction on env-like lines). One Windows owner principal SID appeared transiently in prior `c6_9_7_9b` tool output and is intentionally omitted here.
- **No current runtime evidence:** None of the 6 reviewed reports proves current container status, mounted secret readability inside live containers, live replay-rejection behavior, live `start_dev.ps1` execution, or current `infra/docker-compose.yml` alignment after subsequent edits.
- **Non-claim note on `c6_9_7_9l`:** `c6_9_7_9l` explicitly leaves runtime execution of `start_dev.ps1` and `--profile mail` `UNTESTED` and notes `byos-outbound-worker` staleness at that historical date.

---

## Items That Should NOT Be Reimplemented (Historically Implemented)

Do **not** re-implement these based on documentation silence in `docs/project-map/` (verify against current source/diff first instead):
1. Separate `api` vs. `mail-router` Compose capability signing-key grants and `STORAGE_CAPABILITY_REQUIRED=true` declarations (`c6_9_7_5`, `c6_9_7_9_verification`, `c6_9_7_9b`).
2. `storage-worker` public-key-only capability verification mount (zero capability private keys) (`c6_9_7_5`, `c6_9_7_9_verification`, `c6_9_7_9b`).
3. `issuerAllowedOps` restriction (`mail-router` `store`-only; `api` exact-key `delete`) and `globalCapabilityReplayCache` wiring (`c6_9_7_9h1`).
4. `JANITOR_INTERVAL=0` and `STORAGE_HEALTH_INTERVAL=0` disable flags and non-migrating `is_path_a` startup check (`c6_9_7_9d`).
5. `profiles: ["mail"]` separation on the 5 mail-stack services keeping `mail-router` in core (`c6_9_7_9l`).
6. `start_dev.ps1` `-WithMail` switch and process-scoped `COMPOSE_PROFILES` guard (`c6_9_7_9l`).

---

## Items Requiring Future Current-Source / Scoped Verification

1. Safe structural diff of **current** `infra/docker-compose.yml` (modified in worktree) confirming all 5 `mail` profile entries, single-instance `storage-worker`, separate signing-key mounts, public-key-only worker mount, loopback-only MinIO ports, and `mail-router` internal-only exposure remain intact.
2. Current-source verification of `services/storage-worker/storage_capability.go` (`issuerAllowedOps`, prefix enforcement, `globalCapabilityReplayCache`) alongside uncommitted `services/storage-worker/` changes.
3. Current-source confirmation of `services/api/` startup guards (`JANITOR_INTERVAL=0`, `STORAGE_HEALTH_INTERVAL=0`, `is_path_a` read-only check, and the 7 redacted background-worker lines).
4. Scoped runtime verification (only on an approved isolated environment) of:
   - Live container secret readability (`:ro`, non-root) for `api`, `mail-router`, and `storage-worker`.
   - Live replay rejection and cross-issuer denial (`mail-router` rejected on `delete`/`list`).
   - Live `start_dev.ps1` default vs. `-WithMail` behavior (excluding real mail traffic unless explicitly approved).
   - Separate resolution of `storage-worker-identity` (`BLOCKED`) and **F-001** (inbound X-Wing compatibility).

---

## Exact Files Changed

| File | Action | Reason |
|---|---|---|
| `docs/project-map/verification/RECOVERED_HISTORICAL_EVIDENCE_INTEGRATION.md` | Created | Integrate safely recovered historical claims from the 6 reviewed reports against `docs/project-map/` without modifying existing classifications, source, config, or historical reports. |
