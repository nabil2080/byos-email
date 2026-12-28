# Read-Only Runtime Isolation Investigation

## Repository preservation

Initial `git status --short --branch` showed branch `main...origin/main`, modified tracked paths `docs/05-local-dev-start.md`, `infra/docker-compose.yml`, `services/storage-worker/main.go`, and three storage-worker test files; untracked paths included the master status report, C6.9.7.13–15 reports, `docs/project-map/`, the migration, a storage-worker test, and SQL verification tool. No staged paths were listed. All were preserved. Only this report was added.

## Files inspected and limits

The repository path inventory found `infra/docker-compose.yml`, `infra/docker-compose.disposable-test.yml`, `start_dev.ps1`, `start_dev.bat`, and multiple scripts under `scripts/`, `tests/`, and `tools/`. The Compose file is modified in the worktree. Full effective Compose resolution and complete script call-chain review were not completed in this pass. No secret-bearing configuration values are reproduced.

## Docker inventory (read-only)

`docker ps -a` returned 22 containers, all stopped at inspection time. Existing names include `byos-*` services, including database, Redis, MinIO, mail, API, and worker containers. Existing published mappings include 127.0.0.1-bound ports 3000, 3001, 3002, 5432, 6379, 9000–9001, 55432, 56379, and 8087. These names and resources must be treated as occupied and must not be reused or altered.

The network inventory returned five networks, including `byos-email_byos-net` and `byos-email_default`. The volume inventory returned 106 volumes, including names associated with BYOS databases, Redis, MinIO, Rust build caches, and prior disposable tests. Volume contents were not inspected. Docker container mount paths, project labels, and environment settings were not inspected; exact association of every volume and network to existing BYOS data remains unconfirmed.

One initial Docker format attempt failed because its template expression was parsed as an unsupported template function. It did not change resources. A simpler read-only format then returned the container inventory above.

## Host ports

Read-only listener enumeration found listeners on several ports, including 4177 and 5432. The command grouped listeners by port and did not identify owning processes or distinguish a Docker-published port from a host process. Compose-declared ports were not exhaustively extracted, so availability and collision status for any proposed port remain unconfirmed. Port availability is time-sensitive.

## Data and credential boundary

Existing BYOS-named containers, networks, and volumes are present. No bind mounts or volume contents were inspected. A future runtime cannot be declared isolated until each mount source, external network, project label, and startup helper side effect is checked. No credentials were read or printed. Independent synthetic credentials appear feasible in principle, but separation is unconfirmed until effective configuration interpolation and application dependencies are reviewed.

## Proposed architecture

If separately authorized later, use a unique Compose project identity, unique explicit container names, newly created internal networks, newly named disposable volumes, synthetic-only database state, and explicitly selected host ports shown free immediately before creation. Prohibit host bind mounts and external networks. Use direct Docker resource identity checks before any cleanup; avoid project-wide cleanup until exact IDs and labels are compared. This is a design proposal only, not an executable command set.

## Isolation gate

| Gate | Status | Evidence / gap |
|---|---|---|
| Compose configuration understood | UNCONFIRMED | Current file is modified; effective configuration not resolved. |
| Startup scripts understood | UNCONFIRMED | Script inventory found; full call chain and side effects not established. |
| Existing Docker resources inventoried | UNCONFIRMED | Container, network, and volume lists collected; mount paths and project labels not inspected. |
| Host port conflicts assessed | UNCONFIRMED | Listener ports collected; owners and complete Compose port declarations not reconciled. |
| Data isolation demonstrated | BLOCKED | Existing BYOS resources are present and mount boundaries are not established. |
| Credential separation demonstrated | UNCONFIRMED | No secret values inspected; effective interpolation and dependencies not resolved. |
| Cleanup isolation demonstrated | UNCONFIRMED | Exact future resource IDs do not exist and no cleanup plan has been exercised. |

**Overall readiness: BLOCKED.** A separate environment may be feasible, but evidence does not establish safe isolation today. No runtime creation is authorized by this report.

## Exact next steps before runtime creation

1. Inspect the current modified Compose files and all referenced overrides using a Compose-aware read-only configuration view with secret values suppressed; record service names, project identity, ports, mounts, networks, dependencies, health checks, profiles, and external resources.
2. Read the startup and helper scripts in full and trace invoked scripts without executing them; identify file writes, migration/reset behavior, fixed names, and cleanup targets.
3. Inspect existing containers’ Compose labels, mounts, network attachments, and published ports using sanitized output; map volume names to mounts without reading volume contents.
4. Identify host listener owners for every declared port and choose ports only after an immediate pre-creation availability check.
5. Document exact proposed resource names, IDs after creation, synthetic data boundaries, credential source, and identity-checked cleanup commands.
6. Request separate explicit approval for any creation or runtime test after the above evidence is reviewable.

## Commands executed / deliberately not executed

Executed: `git status --short --branch`; `rg --files` path inventory; `docker ps -a` formatted read-only listing (first template attempt failed, simpler attempt succeeded); `docker network ls --format`; `docker volume ls --format`; `Get-NetTCPConnection -State Listen` grouped by port.

Not executed: Compose config/start/stop/build/down; startup or shutdown scripts; migration, reset, application tests, cleanup, container inspection of mounts or environment, volume-content inspection, or credential inspection. No Docker resource was created, started, stopped, removed, or modified.
