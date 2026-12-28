# Authentication and Sessions

## User authentication

`services/api/auth.go` hashes passwords with Argon2id (m=65536 KiB, t=3, p=2, 32-byte output; random 16-byte salt) and compares derived hashes in constant time (`auth.go:81-114`). Session tokens are 32 random bytes encoded as URL-safe base64; the database stores SHA-256(token), expiry, activity metadata, and revocation state (`auth.go:117-134,351-383`). Login/registration also include MFA and passkey routes; WebAuthn relying-party config and assertion behavior are handled separately in `passkeys.go` and `webauthn_config.go`.

Account recovery has user-level recovery-auth public-key registration/challenge routes. That is separate from organization-managed mailbox key escrow. Some passkey assertion/enrollment paths are described as paused or constrained by current source comments; consult the relevant handler and historical report rather than assuming every factor is available in each onboarding route.

## Cookies and browser session handling

- API sets distinct `byos_cp_session` and `byos_webmail_session` cookies based on client detection, with `HttpOnly`, `SameSite=Lax`, expiry, and `Secure` outside explicit development (`auth.go:137-169,198-238`; `env.go:IsCookieSecure`). A generic `byos_session` path exists for callers without a detected app.
- API validates cookie token hashes against active, unexpired, non-revoked database sessions. Logout records revocation and clears cookies.
- Webmail has client-side session isolation and a session vault (`apps/webmail/src/session_isolation.ts`). This is browser-side hygiene; server authorization remains authoritative.
- Multi-account mailbox-session links exist in process memory with optional Redis synchronization (`auth.go:927-1114`). Their cross-replica and runtime durability depend on configuration not inspected here.

## CSRF, CORS, and headers

`services/api/cors.go` returns credentialed CORS only for exact allowed origins (with development-only local-origin allowances) and checks Origin/Referer for cookie-authenticated state-changing methods. `security.go` sets CSP and other response security headers, with environment-dependent development allowances. `env.go` defines production fail-closed checks and trusted-proxy parsing. Source configuration does not establish the currently deployed allowlist, proxy chain, TLS termination, or browser header behavior.

## Historical evidence

Session lifecycle, app-specific cookie isolation, recovery, passkey/TOTP, and browser session hygiene reports are linked from [historical/open findings](../historical-and-open-findings.md). They remain scoped historical evidence; no current login journey or live session was exercised for this documentation update.

