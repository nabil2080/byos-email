# C6.9.7.9L Persistent Mail-Stack Containment Implementation Report

**Date:** 2026-12-07  
**Milestone:** C6.9.7.9L (`APPROVE MAIL PROFILE CONTAINMENT C6.9.7.9L`)  
**Verdict:** **PASS** (Both authorized files updated, default startup excludes all five mail processors, explicit `-WithMail` opt-in works in both `-DockerOnly` and normal dev modes, inherited `COMPOSE_PROFILES=mail` is safely stripped for default startup and restored on exit/error, `syntax_errors=0`, Compose default + `--profile mail` validate with `exit=0`, and zero containers/ports changed state).

---

## 1. Authorized Files Modified

| File | Reason |
|---|---|
| `infra/docker-compose.yml` | Added `profiles: ["mail"]` exclusively to `postfix`, `rspamd`, `inbound-bridge`, `outbound-worker`, and `mailpit`; preserved all existing C6.9.7.9 capability settings and kept `mail-router` and all 13 other services in default Core |
| `start_dev.ps1` | Added `[switch]$WithMail` (default `$false`), `Get-ByosComposeStartupCommand`, `Invoke-WithScopedComposeProfiles` (`COMPOSE_PROFILES` guard), `-WithMail` warning banner, and conditional Mailpit summary output across both `-DockerOnly` and normal startup paths |

*(Unrelated uncommitted changes and existing documentation were preserved; `start_dev.bat` required no modifications.)*

### Exact Compose Profile Changes (`git diff infra/docker-compose.yml` C6.9.7.9L Additions)
- `postfix`: `+    profiles: ["mail"]` (after `container_name: byos-postfix`)
- `rspamd`: `+    profiles: ["mail"]` (after `container_name: byos-rspamd`)
- `inbound-bridge`: `+    profiles: ["mail"]` (after `container_name: byos-inbound-bridge`)
- `outbound-worker`: `+    profiles: ["mail"]` (after `container_name: byos-outbound-worker`)
- `mailpit`: `+    profiles: ["mail"]` (after `container_name: byos-mailpit`)
- Core & Admin services (`postgres`, `redis`, `minio`, `migrate`, `minio-init`, `storage-worker`, `crypto-worker`, `api`, `mail-router`, `webmail`, `control-plane`, `admin-api`, `support-crm`, `public-site`) retain **no** `profiles` property.

### Exact `start_dev.ps1` Changes
- Added `[switch]$WithMail` (`$false` by default).
- Added `Get-ByosComposeStartupCommand` covering all 4 paths:
  - Default normal: `docker compose -f infra/docker-compose.yml up -d postgres redis minio api mail-router storage-worker crypto-worker minio-init 2>nul`
  - Default `-DockerOnly`: `docker compose -f infra/docker-compose.yml up -d 2>nul`
  - `-WithMail`: `docker compose -f infra/docker-compose.yml --profile mail up -d postgres redis minio api mail-router storage-worker crypto-worker minio-init outbound-worker inbound-bridge postfix rspamd mailpit 2>nul`
  - `-DockerOnly -WithMail`: `docker compose -f infra/docker-compose.yml --profile mail up -d 2>nul`
- Added `Invoke-WithScopedComposeProfiles`: saves any pre-existing `$env:COMPOSE_PROFILES`, strips `mail` when `-WithMail` is `$false` (preserving any unrelated profile names or unsetting `Env:COMPOSE_PROFILES` if empty), and restores the caller's exact `Env:COMPOSE_PROFILES` in a `finally` block (including on thrown errors).
- Prints explicit `[WARNING] -WithMail specified: activating Compose profile 'mail' (inbound SMTP port 25 and outbound queue processing may become active).` when `-WithMail` is used, and hides `Mailpit: http://127.0.0.1:8025` in default core-only mode.

---

## 2. Static, Configuration & Mocked Command Validation

```text
=== 1. POWERSHELL SYNTAX CHECK ===
syntax_errors=0

=== 2. DEFAULT COMPOSE CONFIG & SERVICES ===
default_config_quiet_exit=0
default_services_count=14: admin-api, api, control-plane, crypto-worker, mail-router, migrate, minio, minio-init, postgres, public-site, redis, storage-worker, support-crm, webmail

=== 3. EXPLICIT --profile mail COMPOSE CONFIG & SERVICES ===
mail_config_quiet_exit=0
mail_services_count=19: admin-api, api, control-plane, crypto-worker, inbound-bridge, mailpit, mail-router, migrate, minio, minio-init, outbound-worker, postfix, postgres, public-site, redis, rspamd, storage-worker, support-crm, webmail
added_by_mail_profile=5: inbound-bridge, mailpit, outbound-worker, postfix, rspamd

=== 4. IN-MEMORY MOCKED START_DEV TESTS ===
CASE [start_dev.ps1] => docker compose -f infra/docker-compose.yml up -d postgres redis minio api mail-router storage-worker crypto-worker minio-init 2>nul
CASE [start_dev.ps1 -DockerOnly] => docker compose -f infra/docker-compose.yml up -d 2>nul
CASE [start_dev.ps1 -WithMail] => docker compose -f infra/docker-compose.yml --profile mail up -d postgres redis minio api mail-router storage-worker crypto-worker minio-init outbound-worker inbound-bridge postfix rspamd mailpit 2>nul
CASE [start_dev.ps1 -DockerOnly -WithMail] => docker compose -f infra/docker-compose.yml --profile mail up -d 2>nul

=== 5. INHERITED COMPOSE_PROFILES GUARD TESTS ===
inside_default_with_inherited_mail: COMPOSE_PROFILES_SET=False
inside_default_leaked_mail_services=0
after_default_restored_COMPOSE_PROFILES=mail
inside_custom_mail: COMPOSE_PROFILES=custom
after_error_restored_COMPOSE_PROFILES=custom,mail
```

- Both default Core (`14` services) and explicit `--profile mail` (`19` services) configs validate with `exit=0` and zero dependency errors.

---

## 3. Before/After Container-State & Port Comparison

| Container | Pre-Edit State | Post-Edit State |
|---|---|---|
| `byos-inbound-bridge` (`f399ff5592be`) | `Exited (0)` | `Exited (0)` (unchanged) |
| `byos-outbound-worker` (`1702eb9f77e0`) | `Exited (137)` | `Exited (137)` (unchanged) |
| `byos-postfix` (`aeb6297be7fb`) | `Exited (143)` | `Exited (143)` (unchanged) |
| `byos-mailpit` (`1e033ca556e8`) | `Exited (0)` | `Exited (0)` (unchanged) |
| `byos-rspamd` (`2db15b1d6278`) | `Exited (0)` | `Exited (0)` (unchanged) |
| `byos-api` (`394ecb348219`) | `Up` (`127.0.0.1:18080`) | `Up` (`127.0.0.1:18080`) |
| `byos-mail-router` (`5885b1201a0e`) | `Up (healthy)` | `Up (healthy)` |
| `byos-crypto-worker` (`d2a8466d6ddd`) | `Up (healthy)` | `Up (healthy)` |
| `byos-storage-worker` (`711f14e1f301`) | `Up (healthy)` (`count=1`) | `Up (healthy)` (`count=1`) |
| `byos-minio` (`227c39d14808`) | `Up (healthy)` | `Up (healthy)` |
| `byos-postgres` (`72e2b4cee994`) | `Up (healthy)` | `Up (healthy)` |
| `byos-redis` (`7199c4dceb5f`) | `Up (healthy)` | `Up (healthy)` |

- SMTP/mail ports (`25`, `465`, `587`, `1025`, `2525`, `8025`, `8085`) remained closed before and after edits.

---

## 4. Operator Startup Commands & Follow-Up Items

- **Core development startup (default, safe — mail processors excluded):**
  `.\start_dev.ps1`
- **Core Docker-only startup (safe — mail processors excluded):**
  `.\start_dev.ps1 -DockerOnly`
- **Explicit mail-processing startup (intentionally activates SMTP port 25 & inbound/outbound mail processors):**
  `.\start_dev.ps1 -WithMail`
- **Docker-only startup with mail processing (intentionally activates SMTP port 25 & inbound/outbound mail processors):**
  `.\start_dev.ps1 -DockerOnly -WithMail`

### Remaining Limitations & Separate Follow-Up
- **Runtime execution of `start_dev.ps1` & `--profile mail` activation:** Intentionally **UNTESTED** in this milestone (`Configuration-only`; runtime testing of the new profile requires separate approval).
- **`byos-outbound-worker` SIGTERM image staleness:** The stopped `byos-outbound-worker` container still references the `2026-10-18` image lacking Release A.2's SIGTERM handler (not rebuilt or edited in this milestone; deferred to a separate approved `outbound-worker` rebuild/shutdown verification).

Stopped after implementation and static/configuration verification. Requesting separate explicit approval before any runtime test of the new `mail` profile or `start_dev.ps1` modes.
