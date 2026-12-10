# C6.9.7.8A Existing Secret ACL Hardening Preflight

**Date:** 2026-12-04  
**Scope:** Read-only preflight for `infra/secrets/crypto_worker_internal_key.txt` and `infra/secrets/outbound_delivery_sk.b64` (no ACLs, secrets, Compose files, or containers modified).

## 1. Preflight Item Results

| Preflight Item | Result | Summary |
|---|---|---|
| Target file existence, type & owner inspection | **PASS** | Both are regular `Archive` files (`LinkType=` empty), Owner `O:S-1-5-21-1967371656-4150619253-980975202-1004`. |
| Current DACL & parent ACL inspection | **PASS** | Both inherit `Authenticated Users:(I)(M)` and `BUILTIN\Users:(I)(RX)` from `infra\secrets`. |
| Proposed target ACL & exact commands | **PASS** | Prepared `/inheritance:r /grant:r` for `desktop-f533k6i\user`, `BUILTIN\Administrators`, `NT AUTHORITY\SYSTEM`. |
| Elevated exact `icacls /restore` verification | **FAIL (BLOCKED — Non-Elevated Shell)** | Current session is `IsAdmin=False`; both `icacls . /restore` and `Set-Acl` exited `1300` (`SeRestorePrivilege` / `SeSecurityPrivilege` not held). |
| Stopped-container mount inspection | **PASS (Readability NOT YET VERIFIED while stopped)** | All 4 containers are `exited`; disposable `alpine:latest` mount test specified for post-ACL verification. |

## 2. Current State & ACLs

- **Files:**
  - `infra\secrets\crypto_worker_internal_key.txt`: `Exists=True | PSIsContainer=False | Attributes=Archive | LinkType= | Owner=O:S-1-5-21-1967371656-4150619253-980975202-1004`
  - `infra\secrets\outbound_delivery_sk.b64`: `Exists=True | PSIsContainer=False | Attributes=Archive | LinkType= | Owner=O:S-1-5-21-1967371656-4150619253-980975202-1004`
- **Current DACL on both files (all inherited `(I)`, zero explicit ACEs):**
```text
S-1-5-21-1967371656-4150619253-980975202-1005:(I)(M)
S-1-5-21-1129600231-1945447773-202506759-389639489:(I)(M)
BUILTIN\Administrators:(I)(F)
NT AUTHORITY\SYSTEM:(I)(F)
NT AUTHORITY\Authenticated Users:(I)(M)
BUILTIN\Users:(I)(RX)
```
- **Parent directory (`infra\secrets`):** Inherits the same `Authenticated Users:(I)(OI)(CI)(IO)(M)` and `BUILTIN\Users:(I)(OI)(CI)(IO)(GR,GE)` rules.

## 3. Proposed Target ACL & Exact Commands (Not Executed)
Target DACL removes inheritance and grants Full Control `(F)` **only** to `desktop-f533k6i\user`, `BUILTIN\Administrators`, and `NT AUTHORITY\SYSTEM`:
```powershell
# 1. Save SDDL backups for elevated exact restore
icacls infra\secrets\crypto_worker_internal_key.txt /save scratch\acl_backup_crypto_internal.acl
icacls infra\secrets\outbound_delivery_sk.b64 /save scratch\acl_backup_outbound_sk.acl

# 2. Harden DACLs
icacls infra\secrets\crypto_worker_internal_key.txt /inheritance:r /grant:r "desktop-f533k6i\user:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
icacls infra\secrets\outbound_delivery_sk.b64 /inheritance:r /grant:r "desktop-f533k6i\user:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"

# 3. Verify resulting ACLs
icacls infra\secrets\crypto_worker_internal_key.txt
icacls infra\secrets\outbound_delivery_sk.b64
```

## 4. Rollback Procedure & Blocker
- **Disposable test output (`IsAdmin=False`):**
```text
icacls . /restore scratch\acl_restore_test\probe.acl -> Not all privileges or groups referenced are assigned to the caller. (icacls_restore_exit=1300)
Set-Acl -> PrivilegeNotHeldException: SeSecurityPrivilege (set_acl_exit=1300)
```
- **Exact DACL restoration command (requires an elevated Administrator PowerShell session with `SeRestorePrivilege`):**
```powershell
# From repository root in an elevated Administrator PowerShell:
icacls . /restore scratch\acl_backup_crypto_internal.acl
icacls . /restore scratch\acl_backup_outbound_sk.acl
```
- **Note:** Non-elevated `icacls <file> /reset` re-enables inheritance to the current `infra\secrets` parent defaults, which is **not** guaranteed to be identical to a saved historical DACL if parent permissions ever change.

## 5. Docker Desktop Compatibility & Post-ACL Verification
- **Stopped-container mounts (`docker inspect`):** `byos-crypto-worker` (`Status=exited`, `User=65534:65534`) mounts both secrets `RW=false`; `byos-outbound-worker` (`Status=exited`, `User=65534:65534`) mounts both `RW=false`; `byos-api` and `byos-mail-router` (`Status=exited`) will mount `crypto_worker_internal_key` upon Gate B recreate.
- **Limitation:** Container readability is **NOT VERIFIED** while containers are stopped.
- **Separately approved disposable-container verification command (does not start production containers or print secrets):**
```powershell
docker run --rm --user 65534:65534 --read-only `
  -v F:\Codex\byos-email\infra\secrets\crypto_worker_internal_key.txt:/run/secrets/crypto_worker_internal_key:ro `
  -v F:\Codex\byos-email\infra\secrets\outbound_delivery_sk.b64:/run/secrets/outbound_delivery_sk:ro `
  alpine:latest sh -c 'test -r /run/secrets/crypto_worker_internal_key && test -r /run/secrets/outbound_delivery_sk && echo READABLE'
```
