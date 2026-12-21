import { chromium, expect } from '@playwright/test';
import { createInterface } from 'node:readline';

const input = createInterface({ input: process.stdin, crlfDelay: Infinity })[Symbol.asyncIterator]();
const read = async () => { const next = await input.next(); if (next.done) throw Error('parent_closed'); return JSON.parse(next.value); };
const send = action => process.stdout.write(JSON.stringify({ action }) + '\n');
async function command(action) { send(action); const reply = await read(); if (reply.ok !== true) throw Error('fixture_failed'); }
let browser;
let stage = 'startup';
try {
  const { baseURL, issuerURL, spki } = await read();
  const allowed = new Set([baseURL, issuerURL]);
  browser = await chromium.launch({ headless: true, args: [`--ignore-certificate-errors-spki-list=${spki}`, '--disable-background-networking'] });
  const context = await browser.newContext({ serviceWorkers: 'block' });
  let escaped = false, tokenInConsole = false, pageError = false, sawProvider = false, sawCallback = false;
  const protectedToken = /synthetic-provider-(access|refresh)|eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+/;
  await context.route('**/*', route => {
    const origin = new URL(route.request().url()).origin;
    if (!allowed.has(origin)) { escaped = true; return route.abort(); }
    return route.continue();
  });
  const page = await context.newPage();
  page.on('console', message => { if (protectedToken.test(message.text())) tokenInConsole = true; });
  page.on('pageerror', () => { pageError = true; });
  page.on('request', request => {
    const url = new URL(request.url());
    if (url.origin === issuerURL && url.pathname === '/authorize') sawProvider = true;
    if (url.origin === baseURL && url.pathname === '/auth/callback') sawCallback = true;
  });
  const status = page.getByRole('status');
  const assertPrivate = async () => {
    const result = await page.evaluate(() => ({
      storage: localStorage.length + sessionStorage.length,
      cookie: document.cookie.includes('__Host-clinixera'),
      tokens: /synthetic-provider-(access|refresh)|eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+/.test(document.documentElement.outerHTML + [...document.querySelectorAll('input,textarea')].map(el => el.value).join(' ')),
    }));
    if (result.storage !== 0 || result.cookie || result.tokens || tokenInConsole || escaped || pageError) throw Error('privacy_or_network_boundary');
  };
  const checkSession = async () => page.getByRole('button', { name: 'Keluar', exact: true }).isVisible();
  const sessionResponse = () => page.waitForResponse(r => r.url() === baseURL + '/api/v1/session' && r.request().method() === 'GET');
  const assertIdentity = async () => {
    await expect(page.locator('body')).toContainText('10000000-0000-4000-8000-000000000001');
    await expect(page.locator('body')).toContainText('20000000-0000-4000-8000-000000000001');
  };
  const assertNoIdentity = async () => {
    for (const id of ['10000000-0000-4000-8000-000000000001', '20000000-0000-4000-8000-000000000001']) await expect(page.locator('body')).not.toContainText(id);
  };
  const refresh = async () => { const response = sessionResponse(); await page.getByRole('button', { name: 'Periksa sesi', exact: true }).click(); if ((await response).status() !== 200) throw Error('session_status'); await expect(status).toContainText('Sesi aktif'); await assertIdentity(); };
  const login = async () => {
    await expect(status).toContainText('Belum masuk');
    await page.getByRole('link', { name: 'Masuk melalui penyedia identitas' }).click();
    await page.waitForURL(baseURL + '/');
    const response = sessionResponse();
    await page.goto(baseURL + '/session');
    if ((await response).status() !== 200) throw Error('login_session_status');
    await expect(status).toContainText('Sesi aktif');
    await assertIdentity();
    if (!sawProvider || !sawCallback) throw Error('oidc_navigation_missing');
    const cookies = await context.cookies(baseURL);
    const session = cookies.find(c => c.name === '__Host-clinixera-session');
    if (!session || !session.secure || !session.httpOnly || session.path !== '/' || session.sameSite !== 'Lax' || session.domain !== new URL(baseURL).hostname) throw Error('cookie_attributes');
    await assertPrivate();
    return session;
  };
  stage = 'anonymous';
  const anonymousResponse = sessionResponse();
  await page.goto(baseURL + '/session');
  if ((await anonymousResponse).status() !== 401) throw Error('anonymous_status');
  stage = 'verified-login';
  await login();
  stage = 'shared-session';
  await command('second'); await refresh(); await assertPrivate();
  stage = 'csrf-denied';
  const badCSRF = await page.evaluate(async () => (await fetch('/auth/logout', { method: 'POST', headers: { 'X-CSRF-Token': 'invalid' } })).status);
  if (badCSRF !== 403) throw Error('csrf_not_denied');
  await refresh();
  stage = 'audit-failure';
  await page.evaluate(() => { document.body.dataset.sessionDocument = 'same'; });
  await command('audit-off');
  const auditResponse = sessionResponse(); await page.getByRole('button', { name: 'Periksa sesi', exact: true }).click();
  if ((await auditResponse).status() !== 503) throw Error('audit_status');
  await expect(status).toContainText('Sesi belum dapat diperiksa');
  await assertNoIdentity();
  if (await checkSession()) throw Error('stale_session_on_audit_failure');
  await assertPrivate();
  await command('audit-on');
  await page.getByRole('button', { name: 'Periksa sesi', exact: true }).click();
  await expect(status).toContainText('Sesi aktif');
  stage = 'revocation';
  await command('revoke');
  const revokedResponse = sessionResponse(); await page.getByRole('button', { name: 'Periksa sesi', exact: true }).click();
  if ((await revokedResponse).status() !== 401) throw Error('revoked_status');
  await expect(status).toContainText('Belum masuk');
  await assertNoIdentity();
  await assertPrivate();
  if (await page.locator('body').getAttribute('data-session-document') !== 'same') throw Error('document_reloaded');
  stage = 'fresh-login';
  await command('first');
  const oldCookie = await login();
  stage = 'logout-other-instance';
  await command('second');
  const logoutResponse = page.waitForResponse(r => r.url() === baseURL + '/auth/logout' && r.request().method() === 'POST');
  await page.getByRole('button', { name: 'Keluar', exact: true }).click();
  if ((await logoutResponse).status() !== 204) throw Error('logout_status');
  await expect(status).toContainText('Belum masuk');
  await assertNoIdentity();
  if ((await context.cookies(baseURL)).some(c => c.name === '__Host-clinixera-session')) throw Error('logout_cookie_retained');
  await assertPrivate();
  stage = 'old-cookie-replay';
  // Replay only after a real OIDC login and confirmed logout; never used to authenticate setup.
  await context.addCookies([oldCookie]);
  for (const target of ['first', 'second']) {
    await command(target);
    const code = await page.evaluate(async () => (await fetch('/api/v1/session', { cache: 'no-store' })).status);
    if (code !== 401) throw Error('revocation_not_shared');
  }
  await context.clearCookies();
  await page.reload(); await expect(status).toContainText('Belum masuk');
  await assertPrivate();
  await command('done');
} catch {
  send('failed:' + stage);
  process.exitCode = 1;
} finally {
  await browser?.close();
  process.stdin.destroy();
}
