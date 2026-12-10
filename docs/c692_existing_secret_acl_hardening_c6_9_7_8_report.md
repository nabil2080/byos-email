# C6.9.7.8 Existing Secret ACL Hardening Report

**Date:** 2026-12-06  
**Milestone:** C6.9.7.8 & C6.9.7.8F  
**Result:** **PASS** (see pasted raw verification output below)

## 1. What Was Done
- Operator executed `scratch/apply_acl_hardening_c6978.ps1` in an elevated Administrator PowerShell session to harden:
  - `F:\Codex\byos-email\infra\secrets\crypto_worker_internal_key.txt`
  - `F:\Codex\byos-email\infra\secrets\outbound_delivery_sk.b64`
- Subsequent read-only verification (`C6.9.7.8F`) checked `Get-Acl`, `icacls.exe`, and `icacls.exe /verify` on both hardened files, all three capability-key files, and all four ACL backup files in `scratch\`.

## 2. Raw Evidence — Hardened Existing Secret Files
```text
=== FILE: F:\Codex\byos-email\infra\secrets\crypto_worker_internal_key.txt ===
OWNER=O:S-1-5-21-1967371656-4150619253-980975202-1004 | PROTECTED=True
SDDL=D:PAI(A;;FA;;;SY)(A;;FA;;;BA)(A;;FA;;;S-1-5-21-3558881326-1351579959-197193836-1001)
  ACE: id=NT AUTHORITY\SYSTEM | type=Allow | rights=FullControl | inherited=False
  ACE: id=BUILTIN\Administrators | type=Allow | rights=FullControl | inherited=False
  ACE: id=DESKTOP-F533K6I\USER | type=Allow | rights=FullControl | inherited=False
F:\Codex\byos-email\infra\secrets\crypto_worker_internal_key.txt NT AUTHORITY\SYSTEM:(F)
                                                                 BUILTIN\Administrators:(F)
                                                                 DESKTOP-F533K6I\USER:(F)

Successfully processed 1 files; Failed processing 0 files
icacls_show_exit=0
processed file: F:\Codex\byos-email\infra\secrets\crypto_worker_internal_key.txt
Successfully processed 1 files; Failed processing 0 files
icacls_verify_exit=0
=== FILE: F:\Codex\byos-email\infra\secrets\outbound_delivery_sk.b64 ===
OWNER=O:S-1-5-21-1967371656-4150619253-980975202-1004 | PROTECTED=True
SDDL=D:PAI(A;;FA;;;SY)(A;;FA;;;BA)(A;;FA;;;S-1-5-21-3558881326-1351579959-197193836-1001)
  ACE: id=NT AUTHORITY\SYSTEM | type=Allow | rights=FullControl | inherited=False
  ACE: id=BUILTIN\Administrators | type=Allow | rights=FullControl | inherited=False
  ACE: id=DESKTOP-F533K6I\USER | type=Allow | rights=FullControl | inherited=False
F:\Codex\byos-email\infra\secrets\outbound_delivery_sk.b64 NT AUTHORITY\SYSTEM:(F)
                                                           BUILTIN\Administrators:(F)
                                                           DESKTOP-F533K6I\USER:(F)

Successfully processed 1 files; Failed processing 0 files
icacls_show_exit=0
processed file: F:\Codex\byos-email\infra\secrets\outbound_delivery_sk.b64
Successfully processed 1 files; Failed processing 0 files
icacls_verify_exit=0
```

- Inheritance disabled (`PROTECTED=True`, `D:PAI(...)`, `inherited=False` on all ACEs).
- Exactly 3 explicit `Allow` `FullControl` ACEs (`NT AUTHORITY\SYSTEM`, `BUILTIN\Administrators`, `DESKTOP-F533K6I\USER`).
- Zero `NT AUTHORITY\Authenticated Users`, zero `BUILTIN\Users`, zero `Deny` ACEs, zero unexpected ACEs.
- Original owner `O:S-1-5-21-1967371656-4150619253-980975202-1004` preserved on both files.
- `icacls /verify` exited `0` on both files.

## 3. Preserved ACL Backups
```text
FullName                                                                         Length LastWriteTime        
--------                                                                         ------ -------------        
F:\Codex\byos-email\scratch\acl_backup_crypto_internal.acl                          474 12/6/2026 10:19:12 AM
F:\Codex\byos-email\scratch\acl_backup_crypto_internal_c6978_20261206_185959.acl    474 12/6/2026 6:59:59 PM 
F:\Codex\byos-email\scratch\acl_backup_outbound_sk.acl                              462 12/6/2026 10:19:12 AM
F:\Codex\byos-email\scratch\acl_backup_outbound_sk_c6978_20261206_185959.acl        462 12/6/2026 6:59:59 PM 
```

**Rollback commands (if ever required, run in elevated Administrator PowerShell):**
```powershell
icacls.exe "F:\Codex\byos-email\infra\secrets\" /restore "F:\Codex\byos-email\scratch\acl_backup_crypto_internal_c6978_20261206_185959.acl" /c
icacls.exe "F:\Codex\byos-email\infra\secrets\" /restore "F:\Codex\byos-email\scratch\acl_backup_outbound_sk_c6978_20261206_185959.acl" /c
```
