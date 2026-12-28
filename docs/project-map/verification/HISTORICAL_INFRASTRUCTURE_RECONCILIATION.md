# Historical-to-Current Infrastructure Reconciliation

## Repository preservation

Initial `git status --short --branch` recorded `main...origin/main`, modified tracked files `docs/05-local-dev-start.md`, `infra/docker-compose.yml`, `services/storage-worker/main.go`, and three storage-worker test files. Untracked entries included the existing master status report, C6.9.7.13–15 reports, `docs/project-map/`, migration 077, a storage-worker test, and the SQL verification tool. No staged files were listed. These files were preserved. This report is the only file created by this task.

## Historical report inventory

Repository path inventory found the requested C6.8.3 and C6.8.4 reports, C6.9.7.9 verification and deployment reports, and later C6.9.7.9 substage reports. The search also found current storage-worker identity and routing reports. Search presence establishes only that report paths exist, not their claims or current applicability.

## Evidence boundary and stop limitation

The repository path inventory also returned filenames under `docs/recovery-and-specs/` that indicate recovery material. Those files were not opened. No secret-bearing or recovery-material contents were inspected or reproduced. Because safely reading all relevant historical evidence and Compose entrypoint declarations could not be assured after the recent fallback-value output incident, this task stops short of substantive report-content reconciliation.

## Historical-to-current findings

| File or component | Historical state | Current state | Evidence | Assessment |
|---|---|---|---|---|
| C6.8.3/C6.8.4 reports | Report paths exist in repository | Contents not reviewed in this pass | `rg --files` path inventory | UNCONFIRMED |
| C6.9.7.3/.4 reports | Exact requested report names were not established by the path search | Current security and worker files have pre-existing worktree modifications | Git status and path inventory | UNCONFIRMED |
| C6.9.7.5/.9 reports | Multiple C6.9.7.9 report paths exist | Detailed claims and file-by-file comparison not reviewed | `rg --files` path inventory | UNCONFIRMED |
| Main Compose | Prior investigation found a current modified file and fixed container names/ports in resolved output | Current working-tree version remains modified | Git status and previous safe inspection; no Compose command here | MODIFIED_AFTER_VERIFICATION; exact historical delta unestablished |
| Disposable Compose | Prior attempt reported unresolved build-context service error | Cause has not been established from a safe static comparison | Prior command outcome only | UNCONFIRMED |
| Current fallback-value declaration | Prior inspection output exposed a local development fallback in an entrypoint | This task did not reopen the declaration or inspect history | Prior incident record | CLASSIFICATION_UNCONFIRMED |

## Current project-map status

Verification records already exist under `docs/project-map/verification/`, including a 25-item investigation and four recorded test runs. This report adds no milestones or components and does not change component classifications. Historical runtime evidence remains historical; it is not promoted to current runtime verification.

## Unconfirmed questions and genuine gaps

- Which exact files and configurations were covered by historical C6.8.3/C6.8.4 and C6.9.7.x verification?
- Does the current disposable Compose build context point to a missing directory, an incorrect relative path, a moved path, or an unresolved override dependency?
- Does the fallback declaration match historical reviewed configuration, and is it a placeholder or a security-sensitive value?
- Do current files preserve the historical storage capability, signing-key separation, public-key-only worker access, replay-cache single-instance requirement, and WAL recovery boundaries?
- Are any current source differences approved evolution or possible regressions?

## Work not repeated

No infrastructure implementation, repair, test, Compose resolution, Docker inspection, startup script, migration, or cleanup was performed. No historical test was represented as current runtime evidence. No existing report was overwritten.

## Commands actually executed

- `git status --short --branch`
- `rg --files` with report and recovery-related path filters

## Commands deliberately not executed

Compose configuration resolution, Docker commands, application tests, migrations, startup or cleanup scripts, secret searches, and Git-history searches that could print sensitive values.

## Recommended next action

Use a human-reviewed, field-allowlisted inspection of the targeted historical reports and current Compose/script structure, excluding recovery-material files and suppressing all environment and entrypoint values. Then establish historical/current diffs and the disposable build-context path using path existence and structure only. Until that review is possible, preserve the current `UNCONFIRMED` assessments and do not repeat infrastructure work or create a runtime environment.

Follow-up status and parser limitation: see [HISTORICAL_EVIDENCE_AND_COMPOSE_DIAGNOSIS.md](HISTORICAL_EVIDENCE_AND_COMPOSE_DIAGNOSIS.md).
