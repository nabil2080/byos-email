# C6.9.6 Security Remediation Roadmap

## Priority Overview

| Milestone | Target Findings | Scope & Dependencies | Required Regression Tests |
|---|---|---|---|
| **C6.9.7 (Next — Highest Priority)** | `C693-CRIT-03`, `C693-HIGH-01`, `C693-HIGH-04` (`onboarding.go`), `C693-HIGH-10`, `C693-HIGH-11` (workers + Redis auth) | **Service-to-Service & Worker Isolation:** Enforce `mailbox_id` prefix + remove `Bucket` override + S3 TLS (`Secure: true`) in `storage-worker`; require `x-internal-key` on all `native-crypto-worker` `/v1/*` routes and fail closed on missing keys; fix `onboarding.go` org-admin checks and `mail-router` masked-alias/support auth; enable Redis auth & non-superuser worker DB roles. | `storage-worker` tenant-prefix/bucket-override/TLS tests; `native-crypto-worker` auth unit tests; `onboarding` RBAC tests; `mail-router` masked-alias/X-Wing tests. |
| **C6.9.8** | `C693-HIGH-06`, `C693-HIGH-07`, `C693-HIGH-08` | **Auth Step-Up, Recovery Privacy & Browser Key Custody:** Remove legacy `'passkey'`/`'totp'` step-up bypass; enforce MFA step-up on `totpDisableHandler` and `recoveryEnrollHandler`; rate-limit/de-enumerate `/v1/auth/recovery/*` and withhold `wrapped_sk_user` until proof; eliminate `sessionStorage["byos_session_vault"]` plaintext private-key persistence in `apps/webmail`. | `services/api` step-up/recovery tests; `apps/webmail` `session_isolation` & browser verification confirming zero `mailboxSkHex`/`xwingSeedHex`/`signingSeedHex` in `sessionStorage`. |
| **C6.9.9** | `C693-CRIT-04`, `C693-MED-06` | **Backup & PITR Integrity:** Implement real PGDATA `pg_basebackup` in `ExecuteLiveBaseBackup`, compute manifest hashes before marshaling in `CreateBaseBackupPackage`, resolve rotated KMS DEKs via `GetKeyVersion`, and harden `byos-backup` key-file/WAL verification. | End-to-end isolated container PITR restore test from `ExecuteLiveBaseBackup` + rotated KMS key + WAL replay. |

## Deployment Approval Requirements
- Each milestone (`C6.9.7`, `C6.9.8`, `C6.9.9`) must follow the two-gate model:
  - **Gate A:** Disposable DB & schema/role verification before any active `byos` migration.
  - **Gate B:** Scoped container rebuild/recreate (`--no-deps`) only after Gate A passes, keeping SMTP ports closed until `C6.9.7` mail-router/storage-worker/crypto-worker boundaries are verified.
