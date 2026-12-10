# C6.9.7.8B ACL Rollback & Docker Readability Verification

**Date:** 2026-12-04  
**Scope:** Read-only DACL inspection, elevated rollback status, and disposable Docker readability test preparation (no ACLs, secrets, Compose files, or containers modified).

## 1. Component Status Summary

| Check | Status | Notes |
|---|---|---|
| Elevated `icacls /restore` rollback verification | **NOT VERIFIED (Blocked: `IsAdmin=False`)** | Current agent PowerShell session is non-elevated; requires operator elevated Administrator PowerShell session (`SeRestorePrivilege`). |
| Explicit vs Inherited ACE inventory (both real files) | **PASS** | `0` explicit ACEs, `6` inherited `Allow` ACEs, `0` `Deny` ACEs on both files. |
| Proposed `/inheritance:r /grant:r` command verification | **PASS** | Removes all 6 inherited ACEs and leaves only the 3 intended explicit `Allow FullControl` ACEs. |
| Local disposable Docker image availability (`alpine:latest`) | **PASS** | `alpine:latest` (`f59abe656b69`, `13MB`) is present locally. |
| Disposable Docker `65534:65534` `:ro` readability & write-denial test | **NOT VERIFIED (Awaiting Approval)** | Exact command prepared below; not executed per Section 3. |

## 2. Elevated Rollback Verification (Operator Action Required)
- `IsAdmin=False` in this session; per Section 1, no UAC bypass or privilege modification was attempted.
- **Exact commands for the operator to run in an elevated Administrator PowerShell session (disposable file only):**
```powershell
New-Item -ItemType Directory -Force -Path scratch\acl_elevated_test | Out-Null
$d = "scratch\acl_elevated_test\probe.txt"
$s = "scratch\acl_elevated_test\probe.acl"
Set-Content -Path $d -Value "disposable"
icacls $d
icacls $d /save $s
icacls $d /inheritance:r /grant:r "desktop-f533k6i\user:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
icacls . /restore $s
icacls $d
Remove-Item -Recurse -Force scratch\acl_elevated_test
```

## 3. Explicit vs Inherited ACE Inventory (Both Real Files)
Both `infra\secrets\crypto_worker_internal_key.txt` and `infra\secrets\outbound_delivery_sk.b64` returned identical `Get-Acl` output:
- **Explicit ACEs (`IsInherited=False`):** None (`0`).
- **Inherited ACEs (`IsInherited=True`):**
```text
S-1-5-21-1967371656-4150619253-980975202-1005              Modify, Synchronize             Allow        True
S-1-5-21-1129600231-1945447773-202506759-389639489         Modify, Synchronize             Allow        True
BUILTIN\Administrators                                             FullControl             Allow        True
NT AUTHORITY\SYSTEM                                                FullControl             Allow        True
NT AUTHORITY\Authenticated Users                           Modify, Synchronize             Allow        True
BUILTIN\Users                                      ReadAndExecute, Synchronize             Allow        True
```
- **Corrected proposed ACL commands (for later approval):**
```powershell
icacls infra\secrets\crypto_worker_internal_key.txt /save scratch\acl_backup_crypto_internal.acl
icacls infra\secrets\outbound_delivery_sk.b64 /save scratch\acl_backup_outbound_sk.acl
icacls infra\secrets\crypto_worker_internal_key.txt /inheritance:r /grant:r "desktop-f533k6i\user:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
icacls infra\secrets\outbound_delivery_sk.b64 /inheritance:r /grant:r "desktop-f533k6i\user:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
```

## 4. Prepared Disposable Docker Readability & Write-Denial Test (Awaiting Approval)
`alpine:latest` (`f59abe656b69`) is available locally. Exact command using a harmless disposable probe file (never mounting real secrets, never printing contents):
```powershell
New-Item -ItemType Directory -Force -Path scratch\docker_acl_probe | Out-Null
$p = "scratch\docker_acl_probe\probe.txt"
Set-Content -Path $p -Value "harmless-probe"
icacls $p /inheritance:r /grant:r "desktop-f533k6i\user:(F)" "BUILTIN\Administrators:(F)" "NT AUTHORITY\SYSTEM:(F)"
docker run --rm --user 65534:65534 --read-only `
  -v "${PWD}\scratch\docker_acl_probe\probe.txt:/run/secrets/probe:ro" `
  alpine:latest sh -c 'test -r /run/secrets/probe && echo "READ_OK"; if touch /run/secrets/probe 2>/dev/null; then echo "WRITE_UNEXPECTED"; exit 1; else echo "WRITE_DENIED"; fi'
Remove-Item -Recurse -Force scratch\docker_acl_probe
```
