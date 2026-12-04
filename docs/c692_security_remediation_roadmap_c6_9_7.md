# C6.9.7 Security Remediation Roadmap

**Date:** 2026-12-04  
**Baseline:** C6.9.6 Residual Audit + C6.9.7 Gate A Source Remediation

| Milestone | Scope | Findings Addressed | Status |
|---|---|---|---|
| **C6.9.4** | Auth, Recovery & Admin RBAC Hardening | `C693-CRIT-02`, `C693-HIGH-05`, `C693-HIGH-09` | **FIXED** (Deployed / Active) |
| **C6.9.5** | Private Mailbox Auth & Postgres Runtime Role Separation | `C693-CRIT-01`, `C693-HIGH-02`, `C693-HIGH-03` | **FIXED** (`byos-api` deployed on `role_api_runtime`) |
| **C6.9.6** | Residual Critical & High Security Audit | Full verification of C6.9.4/C6.9.5 + scoping of remaining gaps | **COMPLETE** |
| **C6.9.7 (Gate A)** | Storage Worker Isolation & Crypto Worker Authentication (Source) | `C693-CRIT-03`, `C693-HIGH-01`, `storage-worker` `go vet` unreachable code | **SOURCE COMPLETE** (Go + Rust `cargo check --locked` / `cargo test` verified; `cargo fmt --check` **UNTESTED**) |
| **C6.9.7 (Gate B)** | Build & Deploy `crypto-worker`, `storage-worker`, `mail-router`, `api` | Live verification of `C693-CRIT-03` & `C693-HIGH-01` | **PENDING APPROVAL** |
| **C6.9.8** | Backup & Disaster Recovery (`tools/byos-backup`) | `C693-CRIT-04` (`ExecuteLiveBaseBackup` PGDATA + AWS KMS `GetKeyVersion` + manifest hashes) | **NEXT** (Untouched in C6.9.7) |
| **C6.9.9+** | Remaining Medium/Hardening Backlog | `C693-HIGH-04`..`11` residual items per C6.9.6 matrix | **BACKLOG** |
