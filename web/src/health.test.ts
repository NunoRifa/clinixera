import { afterEach, expect, test, vi } from 'vitest';
import { checkHealth } from './health';

afterEach(() => vi.unstubAllGlobals());
test('reports live but not ready without database', async () => {
  const fetcher = vi.fn().mockResolvedValueOnce(new Response('{"status":"live"}', {status:200})).mockResolvedValueOnce(new Response('{"status":"not_ready"}', {status:503}));
  vi.stubGlobal('fetch', fetcher);
  expect(await checkHealth(new AbortController().signal)).toEqual({ live:true, ready:false });
  expect(fetcher.mock.calls.map(call => call[0])).toEqual(['/health/live','/health/ready']);
  expect(fetcher.mock.calls[0][1].cache).toBe('no-store');
});
test('validates response payload instead of HTTP success alone', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('{"status":"unknown"}', {status:200})));
  await expect(checkHealth(new AbortController().signal)).rejects.toThrow();
});
test('reports ready only when both endpoints confirm it', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValueOnce(new Response('{"status":"live"}')).mockResolvedValueOnce(new Response('{"status":"ready"}')));
  expect(await checkHealth(new AbortController().signal)).toEqual({live:true,ready:true});
});
test('does not turn network failures into readiness', async () => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('private-network-detail')));
  await expect(checkHealth(new AbortController().signal)).rejects.toThrow();
});
