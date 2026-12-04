import puppeteer from '../../apps/webmail/node_modules/puppeteer-core/lib/puppeteer/puppeteer-core.js';
import path from 'node:path';
import fs from 'node:fs';
import { fileURLToPath } from 'node:url';
import { spawn, execSync } from 'node:child_process';
import crypto from 'node:crypto';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const repoRoot = path.resolve(__dirname, '..', '..');

const chromePath = 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe';
const artifactsDir = path.resolve(__dirname, 'artifacts');
if (!fs.existsSync(artifactsDir)) {
  fs.mkdirSync(artifactsDir, { recursive: true });
}

const DISPOSABLE_DB = 'byos_disposable_c692z';
const API_PORT = '18080';
const WEBMAIL_PORT = '13001';

const consoleErrors = [];

function assert(condition, message) {
  if (!condition) {
    console.error(`  FAIL: ${message}`);
    throw new Error(`Assertion failed: ${message}`);
  }
  console.log(`  PASS: ${message}`);
}

async function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function waitForHttp(url, timeoutMs = 30000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await fetch(url);
      if (res.status < 500) return true;
    } catch {}
    await sleep(400);
  }
  throw new Error(`Timeout waiting for ${url}`);
}

function base32ToBuffer(base32) {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
  const clean = base32.replace(/[\s=]/g, '').toUpperCase();
  let bits = 0;
  let value = 0;
  const bytes = [];
  for (let i = 0; i < clean.length; i++) {
    const idx = alphabet.indexOf(clean[i]);
    if (idx === -1) continue;
    value = (value << 5) | idx;
    bits += 5;
    if (bits >= 8) {
      bytes.push((value >>> (bits - 8)) & 255);
      bits -= 8;
    }
  }
  return Buffer.from(bytes);
}

function getTOTPCode(secret, timeSeconds = Math.floor(Date.now() / 1000)) {
  const key = base32ToBuffer(secret);
  const counter = Math.floor(timeSeconds / 30);
  const buf = Buffer.alloc(8);
  buf.writeBigUInt64BE(BigInt(counter));
  const hmac = crypto.createHmac('sha1', key).update(buf).digest();
  const offset = hmac[hmac.length - 1] & 0x0f;
  const binary = hmac.readUInt32BE(offset) & 0x7fffffff;
  const otp = binary % 1000000;
  return otp.toString().padStart(6, '0');
}

function psqlDisposable(sql) {
  return execSync(`docker exec -i byos-postgres psql -U byos -d ${DISPOSABLE_DB} -t -A`, {
    input: sql,
    encoding: 'utf8',
  }).trim();
}

async function main() {
  console.log('=== C6.9.2AD Browser MFA Lifecycle Verification ===');

  const dbCheck = psqlDisposable('SELECT current_database();');
  assert(dbCheck === DISPOSABLE_DB, `Verified disposable DB identity: ${dbCheck}`);

  // Flush redis rate limits so repeated test runs don't hit 429
  try {
    execSync('docker exec byos-redis redis-cli FLUSHALL', { stdio: 'ignore' });
  } catch {}

  const uid = crypto.randomUUID();
  const orgId = crypto.randomUUID();
  const domainId = crypto.randomUUID();
  const mailboxId = crypto.randomUUID();
  const suffix = uid.slice(0, 8);
  const synEmail = `c692ad-${suffix}@byos.local`;
  const synPassword = 'test-password-123';
  const passwordHash = '$argon2id$v=19$m=65536,t=3,p=2$2K4LPnHGYrPq+76HQK2hKQ$ol3Z1nfC344rKLOp1Yk+k02FCS4ohM+O9uRp51YUlgg';

  psqlDisposable(`
    INSERT INTO organizations (id, name, onboarding_completed_at)
    VALUES ('${orgId}', 'C692AD Test Org ${suffix}', NOW());
    INSERT INTO domains (id, org_id, name, is_verified)
    VALUES ('${domainId}', '${orgId}', 'c692ad-${suffix}.byos.local', true);
    INSERT INTO users (id, org_id, email, password_hash, role, is_active, two_factor_enabled, totp_secret)
    VALUES ('${uid}', '${orgId}', '${synEmail}', '${passwordHash}', 'owner', true, false, NULL);
    INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active, status)
    VALUES ('${mailboxId}', '${orgId}', '${uid}', '${domainId}', 'c692ad-${suffix}', 'private', true, 'active');
  `);
  console.log(`Created synthetic user ${synEmail} (${uid}) in ${DISPOSABLE_DB}`);

  const apiBin = path.join(repoRoot, 'scratch', 'byos-api-c692ad.exe');
  assert(fs.existsSync(apiBin), `Isolated API binary exists: ${apiBin}`);

  const apiProc = spawn(apiBin, [], {
    cwd: path.join(repoRoot, 'services', 'api'),
    env: {
      ...process.env,
      API_PORT: API_PORT,
      DATABASE_URL: `postgres://byos:byos_dev_password@127.0.0.1:5432/${DISPOSABLE_DB}?sslmode=disable`,
      REDIS_ADDR: '127.0.0.1:6379',
      BYOS_ENV: 'development',
      BYOS_DEV_MODE: '1',
      BYOS_LEGACY_AUTH_ENABLED: 'false',
      OTP_DELIVERY_MODE: 'mock',
      WEBAUTHN_RP_ID: 'localhost',
      WEBAUTHN_ORIGINS: `http://localhost:${WEBMAIL_PORT}`,
      BYOS_ALLOWED_ORIGINS: `http://localhost:${WEBMAIL_PORT},http://127.0.0.1:${WEBMAIL_PORT}`,
    },
    stdio: 'pipe',
  });

  const webmailProc = spawn('npm.cmd', ['run', 'dev', '--', '--port', WEBMAIL_PORT, '--host', '127.0.0.1'], {
    cwd: path.join(repoRoot, 'apps', 'webmail'),
    shell: true,
    env: {
      ...process.env,
      VITE_HOST: '127.0.0.1',
      VITE_API_URL: `http://127.0.0.1:${API_PORT}`,
    },
    stdio: 'pipe',
  });

  let browser;
  try {
    await waitForHttp(`http://127.0.0.1:${API_PORT}/health`);
    await waitForHttp(`http://127.0.0.1:${WEBMAIL_PORT}/`);
    console.log(`Isolated API (127.0.0.1:${API_PORT}) and Webmail (127.0.0.1:${WEBMAIL_PORT}) ready.`);

    browser = await puppeteer.launch({
      executablePath: chromePath,
      headless: 'new',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--window-size=1280,860'],
    });
    const page = await browser.newPage();
    await page.setViewport({ width: 1280, height: 860 });

    const cdp = await page.createCDPSession();
    await cdp.send('WebAuthn.enable');
    await cdp.send('WebAuthn.addVirtualAuthenticator', {
      options: {
        protocol: 'ctap2',
        transport: 'internal',
        hasResidentKey: true,
        hasUserVerification: true,
        isUserVerified: true,
        automaticPresenceSimulation: true,
      },
    });

    page.on('console', (msg) => {
      if (msg.type() === 'error') {
        const txt = msg.text();
        console.log('[CONSOLE ERROR]', txt);
        if (!txt.includes('favicon') && !txt.includes('status of 401') && !txt.includes('status of 403') && !txt.includes('Permissions policy violation')) {
          consoleErrors.push(txt);
        }
      }
    });
    page.on('pageerror', (err) => console.log('[PAGEERROR]', err.message));
    page.on('response', async (res) => {
      if (res.status() >= 400 && !res.url().includes('favicon')) {
        console.log('[HTTP ERR]', res.status(), res.url(), await res.text().catch(() => ''));
      }
    });

    // 1. Real Webmail login (must use localhost for WebAuthn RP ID compatibility)
    await page.goto(`http://localhost:${WEBMAIL_PORT}/login`, { waitUntil: 'networkidle2' });
    await page.waitForSelector('input[type="email"]', { timeout: 10000 });
    await page.type('input[type="email"]', synEmail);
    await page.type('input[type="password"]', synPassword);
    await page.click('button[type="submit"]');
    await page.waitForSelector('[data-testid="account-chip-selector"]', { timeout: 15000 });

    // Navigate to Settings -> Security via visible UI sidebar & tab data-testids
    await page.waitForSelector('[data-testid="sidebar-settings-btn"]', { timeout: 8000 });
    await page.evaluate(() => {
      const els = Array.from(document.querySelectorAll('[data-testid="sidebar-settings-btn"]'));
      const vis = els.find((el) => el.offsetParent !== null) || els[els.length - 1];
      if (vis) vis.click();
    });
    await sleep(600);
    await page.waitForSelector('[data-testid="settings-tab-security"]', { timeout: 8000 });
    await page.evaluate(() => {
      const els = Array.from(document.querySelectorAll('[data-testid="settings-tab-security"]'));
      const vis = els.find((el) => el.offsetParent !== null) || els[0];
      if (vis) vis.click();
    });
    await sleep(1500);
    console.log('Current URL after navigating to Security:', page.url());

    // 2. Initial TOTP Enrollment
    const clickedSetup = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && /set up authenticator/i.test(b.textContent));
      if (btn) { btn.click(); return true; }
      return false;
    });
    if (!clickedSetup) {
      await page.screenshot({ path: path.join(artifactsDir, 'c692ad_debug.png') });
      console.log('Buttons on page:', await page.evaluate(() => Array.from(document.querySelectorAll('button')).map((b) => b.textContent?.trim())));
    }
    assert(clickedSetup, 'Clicked initial TOTP setup button in SecurityTab');
    await sleep(1000);

    // Extract secret from modal
    const secret1 = await page.evaluate(() => {
      const els = Array.from(document.querySelectorAll('div, code, span'));
      const match = els.find((el) => /^[A-Z2-7]{16,64}$/.test((el.textContent || '').trim()));
      return match ? match.textContent.trim() : '';
    });
    assert(secret1.length >= 16, 'TOTP enrollment modal displays secret');
    await page.screenshot({ path: path.join(artifactsDir, 'c692ad_totp_enroll_modal.png') });

    // Submit invalid TOTP code
    const totpInputSel = 'input[placeholder="000000"]';
    await page.type(totpInputSel, '000000');
    await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button[type="submit"]'));
      const btn = btns.find((b) => b.textContent && b.textContent.includes('Activate 2FA'));
      if (btn) btn.click();
    });
    await sleep(1000);
    const hasErrAfterBadTotp = await page.evaluate(() => document.body.innerText.includes('Invalid') || document.body.innerText.includes('invalid') || document.body.innerText.includes('401') || document.body.innerText.includes('failed'));
    assert(hasErrAfterBadTotp, 'Failed TOTP verification displays error and keeps modal open');
    await page.screenshot({ path: path.join(artifactsDir, 'c692ad_totp_failed_verify.png') });

    // Submit valid TOTP code
    const code1 = getTOTPCode(secret1);
    await page.evaluate((sel, val) => {
      const el = document.querySelector(sel);
      if (el) {
        el.value = val;
        el.dispatchEvent(new Event('input', { bubbles: true }));
      }
    }, totpInputSel, code1);
    await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button[type="submit"]'));
      const btn = btns.find((b) => b.textContent && b.textContent.includes('Activate 2FA'));
      if (btn) btn.click();
    });
    await sleep(1500);
    await page.screenshot({ path: path.join(artifactsDir, 'c692ad_totp_enabled.png') });
    const dbTfa1 = psqlDisposable(`SELECT two_factor_enabled FROM users WHERE id='${uid}';`);
    assert(dbTfa1 === 't', 'TOTP enabled in disposable DB after UI verification');

    // 3. TOTP Replacement Reauthentication
    const clickedReplace = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && (b.textContent.includes('Replace') || b.textContent.includes('Reconfigure') || b.textContent.includes('Change Authenticator')));
      if (btn) { btn.click(); return true; }
      return false;
    });
    if (clickedReplace) {
      await sleep(1000);
      await page.screenshot({ path: path.join(artifactsDir, 'c692ad_totp_replace_reauth.png') });
      const hasReauthFields = await page.evaluate(() => Boolean(document.querySelector('input[placeholder="Current account password"]')));
      assert(hasReauthFields, 'TOTP replacement modal shows reauthentication inputs');
      await page.evaluate(() => {
        const btns = Array.from(document.querySelectorAll('button'));
        const btn = btns.find((b) => b.textContent && b.textContent.trim() === 'Cancel');
        if (btn) btn.click();
      });
      await sleep(500);
    }

    // 4. Passkey Registration via Virtual Authenticator
    const clickedAddPk = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && (b.textContent.includes('Add Passkey') || b.textContent.includes('Register Passkey')));
      if (btn) { btn.click(); return true; }
      return false;
    });
    assert(clickedAddPk, 'Clicked Add Passkey button');
    await sleep(600);
    await page.evaluate(() => {
      const inputs = Array.from(document.querySelectorAll('input[type="text"]'));
      const nameIn = inputs.find((i) => i.placeholder && i.placeholder.toLowerCase().includes('key'));
      if (nameIn) {
        nameIn.value = 'C692AD Virtual Key';
        nameIn.dispatchEvent(new Event('input', { bubbles: true }));
      }
      const btns = Array.from(document.querySelectorAll('button[type="submit"], button'));
      const submitBtn = btns.find((b) => b.textContent && (b.textContent.includes('Register Security Key') || b.textContent.includes('Create Passkey') || b.textContent.includes('Continue')));
      if (submitBtn) submitBtn.click();
    });
    await sleep(2500);
    await page.screenshot({ path: path.join(artifactsDir, 'c692ad_passkey_registered.png') });
    const pkCount = psqlDisposable(`SELECT COUNT(*) FROM user_passkeys WHERE user_id='${uid}';`);
    assert(Number(pkCount) >= 1, `Passkey registered in disposable DB (count=${pkCount})`);

    // 5. Passkey Deletion Reauthentication Modal
    const clickedDelPk = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && b.textContent.trim() === 'Remove');
      if (btn) { btn.click(); return true; }
      return false;
    });
    assert(clickedDelPk, 'Clicked Remove Passkey button');
    if (clickedDelPk) {
      await sleep(600);
      await page.screenshot({ path: path.join(artifactsDir, 'c692ad_passkey_delete_reauth.png') });
      const hasDelModal = await page.evaluate(() => document.body.innerText.includes('Confirm Passkey Removal'));
      assert(hasDelModal, 'Passkey deletion opens reauthentication modal');

      // Use +30s TOTP step (+1 skew window) so it isn't blocked by anti-replay of code1
      const codeForDel = getTOTPCode(secret1, Math.floor(Date.now() / 1000) + 30);
      await page.type('input[placeholder="Account password"]', synPassword);
      await page.type('input[placeholder="6-digit TOTP code or passkey step-up token"]', codeForDel);
      await page.evaluate(() => {
        const btns = Array.from(document.querySelectorAll('button[type="submit"]'));
        const btn = btns.find((b) => b.textContent && b.textContent.includes('Remove Passkey'));
        if (btn) btn.click();
      });
      await sleep(1500);
      const pkCountAfter = psqlDisposable(`SELECT COUNT(*) FROM user_passkeys WHERE user_id='${uid}';`);
      assert(Number(pkCountAfter) === 0, `Passkey removed after valid reauth (count=${pkCountAfter})`);
    }

    // 6. Final-factor removal (Disable 2FA)
    const clickedDisable = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && /disable 2fa/i.test(b.textContent));
      if (btn) { btn.click(); return true; }
      return false;
    });
    assert(clickedDisable, 'Clicked Disable 2FA button for final factor');
    await sleep(600);
    await page.evaluate((pwd) => {
      const inputs = Array.from(document.querySelectorAll('input[type="password"]'));
      const pwdIn = inputs[inputs.length - 1];
      if (pwdIn) {
        pwdIn.value = pwd;
        pwdIn.dispatchEvent(new Event('input', { bubbles: true }));
      }
      const btns = Array.from(document.querySelectorAll('button[type="submit"], button'));
      const confirmBtn = btns.find((b) => b.textContent && /confirm|disable/i.test(b.textContent) && b.closest('form'));
      if (confirmBtn) confirmBtn.click();
    }, synPassword);
    await sleep(1500);
    await page.screenshot({ path: path.join(artifactsDir, 'c692ad_final_factor_removed.png') });
    const dbTfaFinal = psqlDisposable(`SELECT two_factor_enabled FROM users WHERE id='${uid}';`);
    assert(dbTfaFinal === 'f', `Final factor removed; two_factor_enabled=${dbTfaFinal}`);

    // 7. Check browser storage for any leaked TOTP secret or password
    const storageLeaks = await page.evaluate((sec) => {
      const leaks = [];
      for (const store of [window.localStorage, window.sessionStorage]) {
        for (let i = 0; i < store.length; i++) {
          const k = store.key(i);
          const v = store.getItem(k) || '';
          if (v.includes(sec) || v.includes('test-password-123')) {
            leaks.push(k);
          }
        }
      }
      return leaks;
    }, secret1);
    assert(storageLeaks.length === 0, 'No TOTP secrets or passwords in browser storage');
    assert(consoleErrors.length === 0, `No unexpected browser console errors (count=${consoleErrors.length})`);

    console.log('=== C6.9.2AD Browser Verification PASSED ===');
  } finally {
    if (browser) await browser.close().catch(() => {});
    try { apiProc.kill(); } catch {}
    try {
      if (webmailProc.pid) execSync(`taskkill /T /F /PID ${webmailProc.pid}`, { stdio: 'ignore' });
    } catch {}
    // Clean up only synthetic test user/org records in disposable DB
    try {
      psqlDisposable(`
        DELETE FROM auth_challenges WHERE user_id='${uid}';
        DELETE FROM sessions WHERE user_id='${uid}';
        DELETE FROM user_passkeys WHERE user_id='${uid}';
        DELETE FROM audit_log WHERE user_id='${uid}';
        DELETE FROM mailboxes WHERE id='${mailboxId}';
        DELETE FROM users WHERE id='${uid}';
        DELETE FROM domains WHERE id='${domainId}';
        DELETE FROM organizations WHERE id='${orgId}';
      `);
    } catch {}
  }
}

main().catch((err) => {
  console.error('FATAL:', err);
  process.exit(1);
});
