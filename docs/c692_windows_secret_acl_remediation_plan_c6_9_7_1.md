# C6.9.7.1 Windows Secret ACL Remediation Plan

**Date:** 2026-12-04  
**Status:** Proposed Plan Only (NOT executed in Gate A per strict boundaries)

## 1. Current State Observed (`icacls`)

Both secret files currently inherit overly permissive ACEs from `infra\secrets`:
- `NT AUTHORITY\Authenticated Users:(I)(M)` — allows any authenticated Windows user to **modify** the secret files.
- `BUILTIN\Users:(I)(RX)` — allows any local Windows user to **read** the secret files.
- `BUILTIN\Administrators:(I)(F)` and `NT AUTHORITY\SYSTEM:(I)(F)`.

Docker Desktop on Windows mounts host NTFS files into Linux containers via `9p`/`drvfs` (`ro`), projecting synthetic `0777 root:root` mode bits inside the container. Compose `uid`, `gid`, and `mode` attributes on file-backed secrets are **not** enforced on Windows bind mounts.

## 2. Intended Policy

- Remove `NT AUTHORITY\Authenticated Users` and `BUILTIN\Users` access on:
  - `infra\secrets\crypto_worker_internal_key.txt`
  - `infra\secrets\outbound_delivery_sk.b64`
- Preserve access required by the current interactive owner (`$env:USERNAME`), `BUILTIN\Administrators`, and `NT AUTHORITY\SYSTEM` (which covers the Docker Desktop Windows service / WSL2/Hyper-V host file-sharing context running under the user/SYSTEM context).

## 3. Exact Proposed Remediation Commands (Gate B / Operator Review)

```powershell
# 1. Backup current ACLs for rollback before changing anything
icacls infra\secrets\crypto_worker_internal_key.txt /save scratch\acl_backup_crypto_internal.txt
icacls infra\secrets\outbound_delivery_sk.b64 /save scratch\acl_backup_outbound_sk.txt

# 2. Break inheritance and grant access ONLY to current user, Administrators, and SYSTEM
icacls infra\secrets\crypto_worker_internal_key.txt /inheritance:r /grant:r "${env:USERNAME}:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
icacls infra\secrets\outbound_delivery_sk.b64 /inheritance:r /grant:r "${env:USERNAME}:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"

# 3. Verify resulting ACLs
icacls infra\secrets\crypto_worker_internal_key.txt
icacls infra\secrets\outbound_delivery_sk.b64

# 4. Verify Docker Desktop can still mount and read both files inside byos-crypto-worker
docker exec byos-crypto-worker sh -c 'test -r /run/secrets/crypto_worker_internal_key && test -r /run/secrets/outbound_delivery_sk && echo OK'
```

## 4. Rollback Instructions

```powershell
# Restore original inherited ACLs if Docker Desktop mount fails
icacls infra\secrets\crypto_worker_internal_key.txt /reset
icacls infra\secrets\outbound_delivery_sk.b64 /reset
# Or restore exact saved SDDL from backup:
icacls infra\secrets /restore scratch\acl_backup_crypto_internal.txt
icacls infra\secrets /restore scratch\acl_backup_outbound_sk.txt
```

## 5. Production Linux Note
In Linux Swarm/Kubernetes production deployments, do not rely on Windows bind-mount semantics; provision secrets via orchestrator-native secret mounts with `mode: 0440`, `uid: 65534`, `gid: 65534`.
