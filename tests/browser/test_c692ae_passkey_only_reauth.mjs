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

function psqlDisposable(sql) {
  return execSync(`docker exec -i byos-postgres psql -U byos -d ${DISPOSABLE_DB} -t -A`, {
    input: sql,
    encoding: 'utf8',
  }).trim();
}

async function main() {
  console.log('=== C6.9.2AE Passkey-Only Reauthentication Browser Verification ===');

  const dbCheck = psqlDisposable('SELECT current_database();');
  assert(dbCheck === DISPOSABLE_DB, `Verified disposable DB identity: ${dbCheck}`);

  try {
    execSync('docker exec byos-redis redis-cli FLUSHALL', { stdio: 'ignore' });
  } catch {}

  const uid = crypto.randomUUID();
  const orgId = crypto.randomUUID();
  const domainId = crypto.randomUUID();
  const mailboxId = crypto.randomUUID();
  const suffix = uid.slice(0, 8);
  const synEmail = `c692ae-${suffix}@byos.local`;
  const synPassword = 'test-password-123';
  const passwordHash = '$argon2id$v=19$m=65536,t=3,p=2$2K4LPnHGYrPq+76HQK2hKQ$ol3Z1nfC344rKLOp1Yk+k02FCS4ohM+O9uRp51YUlgg';

  psqlDisposable(`
    INSERT INTO organizations (id, name, onboarding_completed_at)
    VALUES ('${orgId}', 'C692AE Test Org ${suffix}', NOW());
    INSERT INTO domains (id, org_id, name, is_verified)
    VALUES ('${domainId}', '${orgId}', 'c692ae-${suffix}.byos.local', true);
    INSERT INTO users (id, org_id, email, password_hash, role, is_active, two_factor_enabled, totp_secret)
    VALUES ('${uid}', '${orgId}', '${synEmail}', '${passwordHash}', 'owner', true, false, NULL);
    INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active, status)
    VALUES ('${mailboxId}', '${orgId}', '${uid}', '${domainId}', 'c692ae-${suffix}', 'private', true, 'active');
  `);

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
    await waitForHttp(`http://localhost:${WEBMAIL_PORT}/`);

    browser = await puppeteer.launch({
      executablePath: chromePath,
      headless: 'new',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--window-size=1280,860'],
    });
    const page = await browser.newPage();
    await page.setViewport({ width: 1280, height: 860 });

    const cdp = await page.createCDPSession();
    await cdp.send('WebAuthn.enable');
    const authRes = await cdp.send('WebAuthn.addVirtualAuthenticator', {
      options: {
        protocol: 'ctap2',
        transport: 'internal',
        hasResidentKey: true,
        hasUserVerification: true,
        isUserVerified: true,
        automaticPresenceSimulation: true,
      },
    });
    const authenticatorId = authRes.authenticatorId;

    page.on('console', (msg) => {
      if (msg.type() === 'error') {
        const txt = msg.text();
        if (!txt.includes('favicon') && !txt.includes('status of 401') && !txt.includes('status of 403') && !txt.includes('Permissions policy violation')) {
          consoleErrors.push(txt);
        }
      }
    });

    // 1. Login as passkey-only candidate (TOTP inactive)
    await page.goto(`http://localhost:${WEBMAIL_PORT}/login`, { waitUntil: 'networkidle2' });
    await page.waitForSelector('input[type="email"]', { timeout: 10000 });
    await page.type('input[type="email"]', synEmail);
    await page.type('input[type="password"]', synPassword);
    await page.click('button[type="submit"]');
    await page.waitForSelector('[data-testid="account-chip-selector"]', { timeout: 15000 });

    // Navigate to SecurityTab
    await page.evaluate(() => {
      const els = Array.from(document.querySelectorAll('[data-testid="sidebar-settings-btn"]'));
      const vis = els.find((el) => el.offsetParent !== null) || els[els.length - 1];
      if (vis) vis.click();
    });
    await sleep(600);
    await page.evaluate(() => {
      const els = Array.from(document.querySelectorAll('[data-testid="settings-tab-security"]'));
      const vis = els.find((el) => el.offsetParent !== null) || els[0];
      if (vis) vis.click();
    });
    await sleep(1500);

    // 2. Register Passkey (account becomes Passkey-Only: totp_secret IS NULL, two_factor_enabled = true)
    const clickedAddPk = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && (b.textContent.includes('Add Passkey') || b.textContent.includes('Register Passkey')));
      if (btn) { btn.click(); return true; }
      return false;
    });
    assert(clickedAddPk, 'Clicked Add Passkey');
    await sleep(600);
    await page.evaluate(() => {
      const inputs = Array.from(document.querySelectorAll('input[type="text"]'));
      const nameIn = inputs.find((i) => i.placeholder && i.placeholder.toLowerCase().includes('key'));
      if (nameIn) {
        nameIn.value = 'Passkey-Only Key';
        nameIn.dispatchEvent(new Event('input', { bubbles: true }));
      }
      const btns = Array.from(document.querySelectorAll('button[type="submit"], button'));
      const submitBtn = btns.find((b) => b.textContent && (b.textContent.includes('Register Security Key') || b.textContent.includes('Create Passkey')));
      if (submitBtn) submitBtn.click();
    });
    await sleep(2500);
    const pkCount = psqlDisposable(`SELECT COUNT(*) FROM user_passkeys WHERE user_id='${uid}';`);
    assert(Number(pkCount) === 1, `Passkey-only user has 1 passkey registered (count=${pkCount})`);

    // 3. Open Confirm Passkey Removal modal
    const clickedRemove = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && b.textContent.trim() === 'Remove');
      if (btn) { btn.click(); return true; }
      return false;
    });
    assert(clickedRemove, 'Opened Confirm Passkey Removal modal');
    await sleep(600);

    const hasVerifyBtn = await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      return btns.some((b) => b.textContent && b.textContent.includes('Verify with Passkey'));
    });
    assert(hasVerifyBtn, 'Verify with Passkey button is rendered in removal modal');
    await page.screenshot({ path: path.join(artifactsDir, 'c692ae_passkey_only_modal.png') });

    // 4. Test cancelled/failed WebAuthn prompt (disable automaticPresenceSimulation temporarily -> userPresence=false or timeout)
    await cdp.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: false });
    await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && b.textContent.includes('Verify with Passkey'));
      if (btn) btn.click();
    });
    await sleep(1500);
    const pkStillPresent = psqlDisposable(`SELECT COUNT(*) FROM user_passkeys WHERE user_id='${uid}';`);
    assert(Number(pkStillPresent) === 1, 'Failed/unverified passkey step-up preserves passkey');

    // 5. Re-enable UV, click Verify with Passkey -> succeeds, enter password -> Remove Passkey
    await cdp.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: true });
    await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button'));
      const btn = btns.find((b) => b.textContent && b.textContent.includes('Verify with Passkey'));
      if (btn) btn.click();
    });
    await sleep(2000);
    const verifiedReady = await page.evaluate(() => document.body.innerText.includes('Passkey verified (single-use authorization ready)'));
    assert(verifiedReady, 'Verify with Passkey obtained single-use step-up authorization');
    await page.screenshot({ path: path.join(artifactsDir, 'c692ae_passkey_verified_ready.png') });

    await page.type('input[placeholder="Account password"]', synPassword);
    await page.evaluate(() => {
      const btns = Array.from(document.querySelectorAll('button[type="submit"]'));
      const btn = btns.find((b) => b.textContent && b.textContent.includes('Remove Passkey'));
      if (btn) btn.click();
    });
    await sleep(1500);

    const pkAfter = psqlDisposable(`SELECT COUNT(*) FROM user_passkeys WHERE user_id='${uid}';`);
    const tfaAfter = psqlDisposable(`SELECT two_factor_enabled FROM users WHERE id='${uid}';`);
    const auditDel = psqlDisposable(`SELECT COUNT(*) FROM audit_log WHERE user_id='${uid}' AND action='delete_passkey';`);
    assert(Number(pkAfter) === 0, `Passkey deleted after passkey step-up (count=${pkAfter})`);
    assert(tfaAfter === 'f', `Final factor removed; two_factor_enabled=${tfaAfter}`);
    assert(Number(auditDel) === 1, `delete_passkey audit_log recorded (count=${auditDel})`);
    await page.screenshot({ path: path.join(artifactsDir, 'c692ae_passkey_only_deleted.png') });

    assert(consoleErrors.length === 0, `No unexpected browser console errors (count=${consoleErrors.length})`);
    console.log('=== C6.9.2AE Browser Verification PASSED ===');
  } finally {
    if (browser) await browser.close().catch(() => {});
    try { apiProc.kill(); } catch {}
    try {
      if (webmailProc.pid) execSync(`taskkill /T /F /PID ${webmailProc.pid}`, { stdio: 'ignore' });
    } catch {}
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
