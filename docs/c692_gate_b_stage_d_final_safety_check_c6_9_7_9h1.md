# C6.9.7.9H1 Final Stage D Deployment Safety Checks

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9H1 (Read-Only Verification; Zero Containers Started)  
**Scope:** Port bindings, synthetic object preflight, and capability/cleanup source verification. No Compose files, containers, objects, databases, secrets, ACLs, or Git state modified.

---

## 1. MinIO & `mail-router` Port Exposure

### Raw Evidence (`docker inspect`, `docker image inspect`, `docker compose config`)
```text
=== MINIO CONTAINER PORT BINDINGS ===
ContainerPorts={"9000/tcp":[{"HostIp":"127.0.0.1","HostPort":"9000"}],"9001/tcp":[{"HostIp":"127.0.0.1","HostPort":"9001"}]} Exposed={"9000/tcp":{},"9001/tcp":{}}
=== MAIL-ROUTER BUILT IMAGE EXPOSED PORTS ===
ImageExposedPorts={"8081/tcp":{},"8082/tcp":{}}
=== EFFECTIVE COMPOSE PORTS & EXPOSE (MINIO & MAIL-ROUTER) ===
[minio] ports=[{"mode":"ingress","host_ip":"127.0.0.1","target":9000,"published":"9000","protocol":"tcp"},{"mode":"ingress","host_ip":"127.0.0.1","target":9001,"published":"9001","protocol":"tcp"}] expose=
[mail-router] ports= expose=["8081","8082"]
=== HOST PORT LISTENERS (9000,9001,8081,8082,25,2525,1025) ===
```

| Service | Port | Host Binding | Scope |
|---|---|---|---|
| `byos-minio` (`minio`) | `9000/tcp` (API) | `127.0.0.1:9000` | Loopback only (not `0.0.0.0` or `::`) |
| `byos-minio` (`minio`) | `9001/tcp` (Console) | `127.0.0.1:9001` | Loopback only (not `0.0.0.0` or `::`) |
| `byos-mail-router` (`mail-router`) | `8081/tcp` (HTTP API) | None (`expose` only) | Internal container networking only |
| `byos-mail-router` (`mail-router`) | `8082/tcp` (HTTP Health) | None (`expose` only) | Internal container networking only |
| `byos-mail-router` (`mail-router`) | SMTP (`25/465/587`) | None | Not exposed or published |

---

## 2. Synthetic Object Preflight (`mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc`)

- **PostgreSQL metadata check (`psql -U byos -d byos`):**
```text
           check           | val 
---------------------------+-----
 mailboxes_synthetic_match |   0
(1 row)

              check               | val 
----------------------------------+-----
 message_metadata_synthetic_match |   0
(1 row)
```
- **Direct MinIO volume object check:** **UNTESTED** — `byos-minio` is stopped (`Exited (0)`) and `"Do not start containers"` prohibits starting `byos-minio` or launching a container to inspect `byos-email_minio-data`.
- **Mandatory Stage D Pre-Write Gate:** Immediately after `docker start byos-minio` is approved and executed in Stage D, perform a metadata-only `HEAD` check on `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc` before any `store`; **STOP and do not overwrite** if it exists.

---

## 3. Capability & Cleanup Source Verification (`services/storage-worker/`)

- **`mail-router` issuer restrictions (`storage_capability.go:48-50, 243-246`):**
  - `issuerAllowedOps["mail-router"] = {"store": true}` only.
  - Requests presenting a `mail-router` capability for `"delete"` or `"list"` fail with `403 Forbidden` (`"issuer not authorized for operation"`).
- **`api` narrowly scoped cleanup (`storage_capability.go:39-47, 255-264` & `main.go:856-873, 1242-1290`):**
  - `issuerAllowedOps["api"]` includes `"delete": true`.
  - `deleteHandler` enforces `validateMailboxObjectKey` and `requireStorageCapability(resp, req, "delete", mailboxID, objectKey)`.
  - `verifyStorageCapabilityAt` enforces `claims.MailboxID == expectedMailboxID`, `strings.HasPrefix(claims.Prefix, "mailboxes/"+expectedMailboxID+"/")`, and `strings.HasPrefix(targetKeyOrPrefix, claims.Prefix)`. Setting `claims.Prefix` to the exact key `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc` restricts deletion strictly to that single synthetic object.
- **Replay detection (`storage_capability.go:53-78, 269-272`):**
  - `globalCapabilityReplayCache.checkAndRecord(claims.Iss + ":" + claims.JTI, claims.Exp, now)` remains enabled (`STORAGE_CAPABILITY_REQUIRED=true`).

---

## 4. Readiness Summary

Port exposures (`127.0.0.1` loopback for MinIO; internal-only `8081`/`8082` for `mail-router`; zero SMTP ports) and capability/cleanup rules are verified safe. Direct MinIO existence check for `mailboxes/00000000-0000-4000-8000-000000c6979d/stage_d_smoke.enc` remains **UNTESTED** until `byos-minio` starts (gated by pre-write metadata `HEAD` check in Stage D).

Stopped after report. Requesting explicit **Stage D** approval.
