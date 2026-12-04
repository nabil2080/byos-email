# C6.9.4 API Host-Port Migration Report (`8080` → `18080`)

**Verdict:** **PASS (Configuration Migration)** / **PRE-EXISTING DEFECT DOCUMENTED (`apps/public-site` `cpUrl` bug)**  
**Deployment Status:** Stopped before runtime deployment. No containers were started, stopped, rebuilt, or recreated, and no databases, volumes, or migrations were modified.

---

## 1. Changed Files

| File | Reason |
|---|---|
| `infra/docker-compose.yml` | Updated `api` host port mapping from `127.0.0.1:8080:8080` to `127.0.0.1:18080:8080` (line 149) and `public-site` `PUBLIC_API_URL` to `http://localhost:18080` (line 468); preserved `api:8080` and `admin-api` `8087`. |
| `infra/docker-compose.disposable-test.yml` | Updated disposable `api` host port mapping from `127.0.0.1:18080:8080` to `127.0.0.1:${DISPOSABLE_API_HOST_PORT:-28080}:8080` (line 19) to prevent collision with main `api` on `18080`. |
| `start_dev.ps1` | Updated host API health check URL and status message from `127.0.0.1:8080` to `127.0.0.1:18080` (lines 132–147). |
| `apps/webmail/vite.config.ts` | Updated `/v1` and `/api/v1` dev proxy fallback targets from `http://127.0.0.1:8080` to `http://127.0.0.1:18080` (lines 17–18). |
| `apps/control-plane/vite.config.ts` | Updated `/v1` and `/health` dev proxy fallback targets from `http://127.0.0.1:8080` to `http://127.0.0.1:18080` (lines 14, 18). |
| `apps/control-plane/src/lib/api/storage.ts` | Updated `VITE_API_BASE` fallback from `http://127.0.0.1:8080` to `http://127.0.0.1:18080` (line 57). |
| `apps/public-site/astro.config.mjs` | Updated development CSP `connect-src` (`'self' http://127.0.0.1:18080 http://localhost:18080`, line 11) and `/v1` dev proxy fallback (`http://127.0.0.1:18080`, line 56). |
| `apps/public-site/Dockerfile` | Updated `ENV PUBLIC_API_URL=http://localhost:18080` (line 15). |
| `apps/public-site/.env.example` | Updated `PUBLIC_API_URL=http://localhost:18080` (line 2). |
| `tools/byos-bridge/main.go` | Updated `-api-url` default flag from `http://127.0.0.1:8080` to `http://127.0.0.1:18080` (line 301). |
| `tools/seed_dummy_emails_full_variations.mjs` | Updated `API_BASE` to `process.env.BYOS_API_URL \|\| "http://127.0.0.1:18080"` (line 5). |

---

## 2. Final Port Mappings

- **Main `api` (`byos-api`)**: `127.0.0.1:18080:8080` (host `18080` → container `8080`)
- **Disposable-test `api` (`byos-test-c631-api`)**: `127.0.0.1:${DISPOSABLE_API_HOST_PORT:-28080}:8080` (verified host port `28080` free: `NETSTAT_28080_EXIT=1`)
- **Admin API (`byos-admin-api`)**: `127.0.0.1:8087:8087` (unchanged)
- **Steam (`steamwebhelper.exe`, PID `20488`)**: Untouched on `127.0.0.1:8080`

---

## 3. Classification of Remaining `8080` References

| Category | References |
|---|---|
| **Intentional Docker-internal address** | `infra/docker-compose.yml:378` (`BYOS_API_ADDR: "api:8080"`), `infra/docker-compose.yml:438` (`control-plane` `VITE_API_URL: "http://api:8080"`), `infra/docker-compose.yml:452` (`webmail` `VITE_API_URL: "http://api:8080"`), `apps/control-plane/Dockerfile:13` (`ENV VITE_API_URL=http://api:8080`), `apps/webmail/Dockerfile:13` (`ENV VITE_API_URL=http://api:8080`), `services/outbound-worker/src/main.rs:793` (default `"api:8080"`). |
| **Container port** | `infra/docker-compose.yml:149` (`127.0.0.1:18080:8080`), `infra/docker-compose.disposable-test.yml:19` (`127.0.0.1:${DISPOSABLE_API_HOST_PORT:-28080}:8080`). |
| **Test configuration (unit tests)** | `services/api/cors_test.go:32`, `services/api/passkeys_test.go:49`. |
| **Legacy / unused default (host-side scripts & fallbacks)** | `services/api/webauthn_config.go:102` (dev origin list), `services/api/import.go:67` (empty `r.Host` fallback), `services/mail-router/main.go:371` (host-run fallback), `tests/browser/*.mjs`, `tests/*.ps1`, `tests/manual_otp_delivery_test.mjs`, `tests/manual_verification_path_a.mjs`, `scratch/test_control_plane_passkey.cjs`. |
| **Host-facing address** | **None remaining** in active Compose, `start_dev.ps1`, `apps/webmail`, `apps/control-plane`, `apps/public-site`, or `tools/`. |

*(Note: `apps/public-site` `PUBLIC_API_URL` is a browser/Vite-dev host-facing URL — used by `astro.config.mjs` dev proxy and client-side public-site fetches — so `http://localhost:18080` is the correct host-facing address.)*

---

## 4. Verification Results

### Task A: Webmail Tests & Production Build
- `cd apps/webmail; npm.cmd test; npm.cmd run build`:
```text
Command exited with code 0.
ATTACHMENT CRYPTO TESTS: 22 passed, 0 failed
TOTP TESTS: 5 passed, 0 failed
DATE TIME TESTS: 10 passed, 0 failed
FILE TYPE TESTS: 10 passed, 0 failed
MULTI ACCOUNT TESTS: 70 passed, 0 failed
PASSWORD REWRAP TESTS: 1 passed, 0 failed
PATH A COMPOSE TESTS: 10 passed, 0 failed
PATH A READ TESTS: 9 passed, 0 failed
MIME PARSER TESTS: 11 passed, 0 failed
SIGNATURE TESTS: 11 passed, 0 failed
REPLY SIGNATURE TESTS: 6 passed, 0 failed
MBOX STREAM TESTS: 7 passed, 0 failed
MBOX LABELS TESTS: 8 passed, 0 failed
IMPORT QUEUE TESTS: 3 passed, 0 failed
CONVERSATION THREADING TESTS: 6 passed, 0 failed
UNDO SEND TESTS: 5 passed, 0 failed
KEYBOARD SHORTCUTS TESTS: 5 passed, 0 failed
SNOOZE TESTS: 2 passed, 0 failed
SCHEDULED FOLDER TESTS: 15 passed, 0 failed
DISPLAY PARTY TESTS: 13 passed, 0 failed
NESTED LABELS TESTS: 4 passed, 0 failed
API ERROR HANDLING TESTS: 4 passed, 0 failed
UNIFIED INBOX TESTS: 19 passed, 0 failed
MASKED EMAIL TESTS: 11 passed, 0 failed
FOCUSED INBOX TESTS: 6 passed, 0 failed
OFFLINE SUPPORT TESTS: 18 passed, 0 failed
COMPOSER SANITIZER TESTS: 19 passed, 0 failed
CONTACTS MANAGEMENT TESTS: 7 passed, 0 failed
CALENDAR CATEGORY 05-15 TESTS: all passed, 0 failed
CALENDAR INTERVAL & LAYOUT TESTS: All 9 passed, 0 failed
GOOGLE NOTE FEATURE TESTS: All 36 passed, 0 failed
WEBMAIL NOTES SYNC TESTS: 11 passed, 0 failed
UNLOCK & 2FA PERSISTENCE TESTS: 5 passed, 0 failed
TRACK 2 & ZERO-KNOWLEDGE SECURITY TESTS: 18 passed, 0 failed
CALENDAR TRACK 3 TESTS: 8 passed, 0 failed
TRACK 4 RESILIENCE TESTS: 7 passed, 0 failed
SUBSCRIPTIONS & UNSUBSCRIBE STORE TESTS: 4 passed, 0 failed
IMAGE PRIVACY STORE TESTS: 4 passed, 0 failed
KASHCAL PARSER TESTS: 6 passed, 0 failed
TRANSLATOR & LOCALIZATION TESTS: 15 passed, 0 failed
FOLDER & TRASH TESTS: 9 passed, 0 failed
REPLY & REPLY ALL TESTS: 8 passed, 0 failed
✓ built in 17.92s
```

### Task B: `apps/public-site` `TypeError: cpUrl is not a function` Investigation
- **Exact File & Line:** `apps/public-site/src/pages/index.astro`:
  - Line 6 defines `cpUrl` as a **string**: `const cpUrl = import.meta.env.PUBLIC_CP_URL || "http://localhost:3000";`
  - Line 273 invokes `cpUrl()` as a **function**: `<a href={`${cpUrl()}/signup`} ...>`
- **Relation to Port Migration:** **Pre-existing defect, NOT caused by port migration.** `astro.config.mjs` and `apps/public-site/Dockerfile` changes only updated `18080` in `cspConnectSrc`, `/v1` dev proxy target, and `ENV PUBLIC_API_URL`.
- **Baseline Proof (`HEAD` `astro.config.mjs` in isolated `scratch/public-site-baseline`):**
```text
22:41:17   ├─ /index.html22:41:17 [ERROR] TypeError: cpUrl is not a function
    at Object.default (file:///F:/Codex/byos-email/scratch/public-site-baseline/dist/.prerender/chunks/index_BIKTJRgA.mjs:247:4627)
...
BASELINE_EXIT=1
```
- **Re-run on migrated `apps/public-site` (`npm.cmd run build`):**
```text
22:41:34   ├─ /index.html22:41:34 [ERROR] TypeError: cpUrl is not a function
    at Object.default (file:///F:/Codex/byos-email/apps/public-site/dist/.prerender/chunks/index_DKvZExzK.mjs:249:4627)
...
PUBLIC_SITE_BUILD_EXIT=-1073740791
```

### Task C & D: Compose Config Validation & Control Plane Tests/Build
- **Compose validation (`docker compose -f infra/docker-compose.yml config --quiet` & `-f infra/docker-compose.disposable-test.yml config --quiet`):** `COMPOSE_CONFIG_OK`, no conflicting host-port mappings:
```text
Main:       published: "8087", published: "18080", VITE_API_URL: http://api:8080, BYOS_API_ADDR: api:8080, PUBLIC_API_URL: http://localhost:18080
Disposable: published: "18087", published: "28080", VITE_API_URL: http://api:8080, BYOS_API_ADDR: api:8080
```
- **`apps/control-plane` (`npm.cmd test` + `npm.cmd run build`):** Exit `0`, all 13 test suites passed (177 assertions, 0 failed), `✓ built in 6.68s`.

---

## 5. Exact Runtime Deployment Plan (Awaiting Separate Approval)

```powershell
# 1. Confirm host port 18080 is free (Steam stays untouched on 8080)
netstat -ano | findstr :18080

# 2. Rebuild and recreate ONLY api and admin-api with the new 18080:8080 mapping
docker compose -f infra/docker-compose.yml up -d --build --no-deps api admin-api

# 3. Verify container ports, health, and C6.9.4 live checks
docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
curl.exe -sS -i http://127.0.0.1:18080/health
curl.exe -sS -i http://127.0.0.1:8087/admin/v1/organizations
```
