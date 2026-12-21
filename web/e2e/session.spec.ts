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
test('active refresh clears identity before503 and401 without reload', async ({ page }) => {
  let status=200; let release!:()=>void;
  await page.route('**/api/v1/session',async r=>{
    if(status!==200) await new Promise<void>(resolve=>{release=resolve;});
    await r.fulfill({status,headers,body:status===200?JSON.stringify(fixture):'{}'});
  });
  await page.goto('/session');await expect(page.locator('body')).toContainText(fixture.actorId);
  await page.evaluate(()=>{document.body.dataset.documentMarker='same';});
  for(const code of [503,401]){
    if(code===401){status=200;await page.getByRole('button',{name:'Periksa sesi',exact:true}).click();await expect(page.locator('body')).toContainText(fixture.actorId);}
    status=code;const response=page.waitForResponse('**/api/v1/session');
    await page.getByRole('button',{name:'Periksa sesi',exact:true}).click();
    await expect(page.locator('body')).not.toContainText(fixture.actorId);
    await expect(page.getByRole('status')).toContainText('Memeriksa sesi');release();await response;
    await expect(page.getByRole('status')).toContainText(code===503?'Sesi belum dapat diperiksa':'Belum masuk');
    expect(await page.locator('body').getAttribute('data-document-marker')).toBe('same');
  }
});

test('focus revalidation aborts stale response after new401',async({page})=>{
 let calls=0;let hold=false;let revoke=false;let release!:()=>void;let completed!:()=>void;
 const staleCompleted=new Promise<void>(resolve=>{completed=resolve;});
 await page.route('**/api/v1/session',async r=>{
  calls++;const delayed=hold;
  if(delayed)await new Promise<void>(resolve=>{release=resolve;});
  const denied=revoke && !delayed;
  await r.fulfill({status:denied?401:200,headers,body:denied?'{}':JSON.stringify(fixture)}).catch(()=>{});
  if(delayed)completed();
 });
 await page.goto('/session');await expect(page.locator('body')).toContainText(fixture.actorId);
 const before=calls;hold=true;
 await page.evaluate(()=>window.dispatchEvent(new Event('focus')));
 await expect.poll(()=>calls).toBe(before+1);await expect(page.locator('body')).not.toContainText(fixture.actorId);
 hold=false;revoke=true;
 await page.getByRole('button',{name:'Periksa sesi',exact:true}).click();
 await expect(page.getByRole('status')).toContainText('Belum masuk');release();await staleCompleted;
 await expect(page.getByRole('status')).not.toContainText('Sesi aktif');
});

test('visibility clears identity and revalidates without interrupting logout',async({page})=>{
 let calls=0;let release!:()=>void;
 await page.route('**/api/v1/session',r=>{calls++;return r.fulfill({status:200,headers,body:JSON.stringify(fixture)});});
 await page.route('**/auth/logout',async r=>{await new Promise<void>(resolve=>{release=resolve;});await r.fulfill({status:204});});
 await page.goto('/session');await expect(page.locator('body')).toContainText(fixture.actorId);
 await page.evaluate(()=>{Object.defineProperty(document,'visibilityState',{configurable:true,value:'hidden'});document.dispatchEvent(new Event('visibilitychange'));});
 await expect(page.locator('body')).not.toContainText(fixture.actorId);
 await page.evaluate(()=>{Object.defineProperty(document,'visibilityState',{configurable:true,value:'visible'});document.dispatchEvent(new Event('visibilitychange'));});
 await expect(page.getByRole('status')).toContainText('Sesi aktif');
 const before=calls;await page.getByRole('button',{name:'Keluar',exact:true}).click();
 await expect(page.getByRole('button',{name:'Sedang keluar...'})).toBeVisible();
 await page.evaluate(()=>window.dispatchEvent(new Event('focus')));expect(calls).toBe(before);
 release();await expect(page.getByRole('status')).toContainText('Belum masuk');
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
