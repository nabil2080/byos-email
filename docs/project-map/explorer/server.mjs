import { createServer } from 'node:http';
import { readFile, stat } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const mapRoot = path.resolve(here, '..');
const docsRoot = path.resolve(mapRoot, '..');
const repoRoot = path.resolve(docsRoot, '..');
const components = JSON.parse((await readFile(path.join(here, 'data/components.json'), 'utf8')).replace(/^\uFEFF/, ''));
const referenceAllowlist = new Set(components.flatMap((item) => item.docs ?? []));
const excludedFlaggedReports = new Set([
  'docs/safe_compose_wal_activation_c6_8_3_report.md',
  'docs/controlled_wal_activation_and_first_recovery_chain_c6_8_4_report.md',
  'docs/c692_gate_b_dependency_startup_safety_c6_9_7_9c.md',
  'docs/c692_gate_b_infrastructure_startup_preflight_c6_9_7_9e.md',
  'docs/c692_mail_stack_and_minio_containment_c6_9_7_9f.md',
  'docs/c692_gate_b_api_stage_c_runtime_verification_c6_9_7_9g.md',
  'docs/c692_gate_b_deployment_runtime_verification_c6_9_7_9.md',
  'docs/c692_gate_b_stage_d_safety_preflight_c6_9_7_9h.md',
  'docs/c692_gate_b_stage_d_runtime_verification_c6_9_7_9h.md',
  'docs/c692_gate_b_residual_authenticated_security_verification_c6_9_7_9i.md',
  'docs/c692_mail_stack_recontainment_and_restart_policy_audit_c6_9_7_9j.md',
  'docs/c692_persistent_mail_containment_architecture_c6_9_7_9k.md',
]);
const mime = new Map([
  ['.html', 'text/html; charset=utf-8'], ['.css', 'text/css; charset=utf-8'],
  ['.js', 'text/javascript; charset=utf-8'], ['.mjs', 'text/javascript; charset=utf-8'],
  ['.json', 'application/json; charset=utf-8'], ['.md', 'text/markdown; charset=utf-8'],
  ['.mmd', 'text/plain; charset=utf-8'], ['.svg', 'image/svg+xml'], ['.woff2', 'font/woff2'],
]);

function inside(base, candidate) {
  const rel = path.relative(base, candidate);
  return rel !== '' && !rel.startsWith('..') && !path.isAbsolute(rel);
}

async function resolveRequest(urlPath) {
  let decoded;
  try { decoded = decodeURIComponent(urlPath); } catch { return null; }
  if (decoded.includes('\0') || decoded.includes('\\')) return null;
  if (decoded === '/') decoded = '/index.html';

  if (decoded.startsWith('/map/')) {
    const rel = decoded.slice('/map/'.length);
    if (rel === 'explorer' || rel.startsWith('explorer/')) return null;
    const target = path.resolve(mapRoot, rel);
    return inside(mapRoot, target) ? target : null;
  }

  if (decoded.startsWith('/reference/')) {
    const rel = decoded.slice('/reference/'.length);
    const repoRel = referenceAllowlist.has(rel)
      ? rel
      : (referenceAllowlist.has(`docs/${rel}`) ? `docs/${rel}` : null);
    if (!repoRel || excludedFlaggedReports.has(repoRel)) return null;
    const target = path.resolve(repoRoot, repoRel);
    return inside(repoRoot, target) ? target : null;
  }

  const target = path.resolve(here, `.${decoded}`);
  return target === here || inside(here, target) ? target : null;
}

const server = createServer(async (req, res) => {
  if (req.method !== 'GET' && req.method !== 'HEAD') {
    res.writeHead(405, { Allow: 'GET, HEAD' }).end('Method not allowed');
    return;
  }
  let pathname;
  try { pathname = new URL(req.url, 'http://127.0.0.1').pathname; } catch {
    res.writeHead(400).end('Bad request'); return;
  }
  const target = await resolveRequest(pathname);
  if (!target) { res.writeHead(404).end('Not found'); return; }
  try {
    const info = await stat(target);
    if (!info.isFile()) { res.writeHead(404).end('Not found'); return; }
    const body = req.method === 'HEAD' ? null : await readFile(target);
    res.writeHead(200, {
      'Content-Type': mime.get(path.extname(target).toLowerCase()) ?? 'application/octet-stream',
      'Content-Length': info.size,
      'Cache-Control': 'no-cache',
      'X-Content-Type-Options': 'nosniff',
      'Referrer-Policy': 'no-referrer',
    });
    res.end(body);
  } catch (error) {
    const status = error?.code === 'ENOENT' ? 404 : 500;
    res.writeHead(status).end(status === 404 ? 'Not found' : 'Local file read failed');
  }
});

const port = Number(process.env.BYOS_EXPLORER_PORT || 4177);
server.listen(port, '127.0.0.1', () => {
  process.stdout.write(`BYOS Project Explorer: http://127.0.0.1:${port}\n`);
});


