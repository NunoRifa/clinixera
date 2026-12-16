import { test, expect } from '@playwright/test';

test('health states and keyboard refresh', async ({page}) => {
  let ready = false;
  const errors: string[] = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.route('**/health/live', route => route.fulfill({status:200,contentType:'application/json',body:'{"status":"live"}'}));
  await page.route('**/health/ready', route => route.fulfill({status:ready?200:503,contentType:'application/json',body:ready?' {"status":"ready"}':'{"status":"not_ready"}'}));
  await page.goto('/');
  await expect(page.getByRole('status')).toContainText('Belum diperiksa');
  await page.keyboard.press('Tab'); await expect(page.getByRole('link',{name:'Status sistem'})).toBeFocused();
  await page.keyboard.press('Tab'); await expect(page.getByRole('button')).toBeFocused();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('status')).toContainText('Backend hidup, database belum siap');
  ready=true;
  await page.getByRole('button').click();
  await expect(page.getByRole('status')).toContainText('Backend siap');
  await page.unroute('**/health/live');
  await page.route('**/health/live', route=>route.abort());
  await page.getByRole('button').click();
  await expect(page.getByRole('status')).toContainText('Pemeriksaan belum berhasil');
  expect(errors).toEqual([]);
});

test('loading state prevents duplicate checks and preserves focus', async ({page})=>{
 let calls=0;
 await page.route('**/health/live', async route=>{calls++;await new Promise(resolve=>setTimeout(resolve,500));await route.fulfill({status:200,contentType:'application/json',body:'{"status":"live"}'});});
 await page.route('**/health/ready',route=>route.fulfill({status:503,contentType:'application/json',body:'{"status":"not_ready"}'}));
 await page.goto('/'); const button=page.getByRole('button'); await button.click();
 await expect(page.getByRole('status')).toContainText('Memeriksa backend');await expect(button).toHaveAttribute('aria-disabled','true');await button.press('Enter');
 await expect(page.getByRole('status')).toContainText('database belum siap');expect(calls).toBe(1);await expect(button).toBeFocused();
});

test('timeout becomes retryable error', async ({page})=>{
 await page.clock.install();
 await page.route('**/health/live',async route=>{await new Promise(resolve=>setTimeout(resolve,6000));await route.fulfill({status:200,contentType:'application/json',body:'{"status":"live"}'}).catch(()=>{});});
 await page.goto('/');await page.getByRole('button').click();await page.clock.fastForward(5100);
 await expect(page.getByRole('status')).toContainText('Pemeriksaan belum berhasil');
 await expect(page.getByRole('button')).toHaveAttribute('aria-disabled','false');
});

test('real backend readiness without database', async ({page})=>{
 await page.goto('/');await page.getByRole('button').click();
 await expect(page.getByRole('status')).toContainText('Backend hidup, database belum siap');
});

test('mobile layout and focus visible',async({page})=>{
 await page.setViewportSize({width:320,height:720});await page.goto('/');
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth)).toBe(true);
 await page.evaluate(()=>{document.documentElement.style.fontSize='200%'});
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth)).toBe(true);
 const button=page.getByRole('button');const box=await button.boundingBox();expect(box!.height).toBeGreaterThanOrEqual(44);
 await button.focus();expect(await button.evaluate(el=>getComputedStyle(el).outlineStyle)).not.toBe('none');
});
