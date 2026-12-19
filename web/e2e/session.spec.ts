import { test, expect } from '@playwright/test';
const fixture = { actorId: '10000000-0000-4000-8000-000000000001', facilityId: '20000000-0000-4000-8000-000000000001', grants: [{ permission: 'patients.read', unitId: '30000000-0000-4000-8000-000000000001', patientId: '40000000-0000-4000-8000-000000000001' }], csrfToken: 'A'.repeat(43) };
const headers = { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' };

test('anonymous login navigation is fixed and keyboard reachable', async ({ page }) => {
  await page.route('**/api/v1/session', r => r.fulfill({ status: 401 }));
  await page.goto('/session');
  await expect(page.getByRole('status')).toContainText('Belum masuk');
  const login = page.getByRole('link', { name: 'Masuk melalui penyedia identitas' });
  await expect(login).toHaveAttribute('href', '/auth/login');
  await page.keyboard.press('Tab'); await page.keyboard.press('Tab'); await expect(login).toBeFocused();
});
test('active session and confirmed logout keep secrets off DOM and storage', async ({ page }) => {
  await page.route('**/api/v1/session', r => r.fulfill({ status: 200, headers, body: JSON.stringify(fixture) }));
  let posts = 0;
  await page.route('**/auth/logout', async r => {
    posts++;
    expect(r.request().method()).toBe('POST');
    expect(r.request().headers()['x-csrf-token']).toBe(fixture.csrfToken);
    await r.fulfill({ status: 204 });
  });
  await page.goto('/session');
  await expect(page.getByRole('status')).toContainText('Sesi aktif');
  await expect(page.locator('body')).not.toContainText(fixture.csrfToken);
  await expect(page.locator('body')).not.toContainText(fixture.grants[0].patientId);
  await page.getByRole('button', { name: 'Keluar' , exact: true }).click();
  await expect(page.getByRole('status')).toContainText('Belum masuk');
  expect(posts).toBe(1);
  expect(await page.evaluate(() => ({ local: localStorage.length, session: sessionStorage.length }))).toEqual({ local: 0, session: 0 });
});
test('unconfigured or unavailable session never shows login or stale identity', async ({ page }) => {
  let status = 404;
  await page.route('**/api/v1/session', r => r.fulfill({ status, body: 'private upstream failure' }));
  await page.goto('/session');
  await expect(page.getByRole('status')).toContainText('Sesi belum dapat diperiksa');
  await expect(page.getByRole('link', { name: 'Masuk melalui penyedia identitas' })).toHaveCount(0);
  status = 503;
  await page.getByRole('button', { name: 'Periksa sesi' }).click();
  await expect(page.getByRole('status')).toContainText('Sesi belum dapat diperiksa');
  await expect(page.locator('body')).not.toContainText('private upstream');
});
test('failed logout hides old identity and never claims success', async ({ page }) => {
  await page.route('**/api/v1/session', r => r.fulfill({ status: 200, headers, body: JSON.stringify(fixture) }));
  await page.route('**/auth/logout', r => r.fulfill({ status: 403, body: 'private' }));
  await page.goto('/session');
  await expect(page.getByRole('status')).toContainText('Sesi aktif');
  await page.getByRole('button', { name: 'Keluar', exact: true }).click();
  await expect(page.getByRole('status')).toContainText('Keluar belum terkonfirmasi');
  await expect(page.locator('body')).not.toContainText(fixture.actorId);
  await expect(page.getByRole('link', { name: 'Masuk melalui penyedia identitas' })).toHaveCount(0);
});
test('pending logout prevents duplicate POST and keeps focus', async ({ page }) => {
  await page.route('**/api/v1/session', r => r.fulfill({ status: 200, headers, body: JSON.stringify(fixture) }));
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  let posts = 0;
  await page.route('**/auth/logout', async r => { posts++; await pending; await r.fulfill({ status: 204 }); });
  await page.goto('/session');
  const logout = page.getByRole('button', { name: 'Keluar', exact: true });
  await expect(logout).toBeVisible(); await logout.click();
  const busy = page.getByRole('button', { name: 'Sedang keluar...' });
  await expect(busy).toHaveAttribute('aria-disabled', 'true'); await expect(busy).toBeFocused(); await busy.press('Enter');
  release();
  await expect(page.getByRole('status')).toContainText('Belum masuk');
  expect(posts).toBe(1);
});
test('session timeout does not accept late response', async ({ page }) => {
  await page.clock.install();
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  await page.route('**/api/v1/session', async r => { await pending; await r.fulfill({ status: 200, headers, body: JSON.stringify(fixture) }).catch(() => {}); });
  await page.goto('/session'); await page.clock.fastForward(5100);
  await expect(page.getByRole('status')).toContainText('Sesi belum dapat diperiksa'); release();
  await expect(page.getByRole('status')).not.toContainText('Sesi aktif');
});
test('mobile session layout and focus at200percent', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 720 });
  await page.route('**/api/v1/session', r => r.fulfill({ status: 200, headers, body: JSON.stringify(fixture) }));
  await page.goto('/session'); await expect(page.getByRole('status')).toContainText('Sesi aktif');
  await page.evaluate(() => { document.documentElement.style.fontSize = '200%'; });
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  const logout = page.getByRole('button', { name: 'Keluar', exact: true }); await logout.focus();
  expect(await logout.evaluate(el => getComputedStyle(el).outlineStyle)).not.toBe('none');
  expect((await logout.boundingBox())!.height).toBeGreaterThanOrEqual(44);
});
