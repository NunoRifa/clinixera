import { afterEach, expect, test, vi } from 'vitest';
import { loadSession, logoutSession, parseSession } from './api';
import contractText from '../../../../contracts/openapi.yaml?raw';

const valid = { actorId: '10000000-0000-4000-8000-000000000001', facilityId: '20000000-0000-4000-8000-000000000001', grants: [{ permission: 'patients.read', unitId: '30000000-0000-4000-8000-000000000001', patientId: '40000000-0000-4000-8000-000000000001' }], csrfToken: 'A'.repeat(43) };
afterEach(() => vi.unstubAllGlobals());
const signal = () => new AbortController().signal;

test('checked session keys match OpenAPI and reject additions', () => {
  const schemas = JSON.parse(contractText).components.schemas;
  expect(Object.keys(valid).sort()).toEqual(schemas.Session.required.slice().sort());
  expect(Object.keys(valid.grants[0]).sort()).toEqual(schemas.Grant.required.slice().sort());
  for (const key of schemas.Session.required as string[]) {
    const missing: Record<string, unknown> = { ...valid }; delete missing[key];
    expect(() => parseSession(missing)).toThrow();
  }
});

test('accepts exact session and preserves grant tuples', () => {
  expect(parseSession(valid)).toEqual(valid);
  expect(parseSession({ ...valid, grants: [] }).grants).toEqual([]);
});
test.each([
  null, {}, { ...valid, actorId: 'not-id' }, { ...valid, facilityId: '00000000-0000-0000-0000-000000000000' },
  { ...valid, csrfToken: 'A'.repeat(42) }, { ...valid, csrfToken: 'B'.repeat(43) },
  { ...valid, csrfToken: valid.csrfToken + '\n' }, { ...valid, actorId: valid.actorId + '\n' },
  { ...valid, accessToken: 'must-not-enter-state' }, { ...valid, grants: null },
  { ...valid, grants: [{ ...valid.grants[0], permission: '' }] },
  { ...valid, grants: [{ ...valid.grants[0], patientId: 'wrong' }] },
  { ...valid, grants: [{ ...valid.grants[0], token: 'unexpected' }] },
])('rejects malformed or expanded session DTO %#', value => expect(() => parseSession(value)).toThrow());

test('loads same-origin session with no-store and no redirect', async () => {
  const fetcher = vi.fn().mockResolvedValue(new Response(JSON.stringify(valid), { status: 200, headers: { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' } }));
  vi.stubGlobal('fetch', fetcher);
  expect(await loadSession(signal())).toEqual(valid);
  expect(fetcher).toHaveBeenCalledWith('/api/v1/session', expect.objectContaining({ credentials: 'same-origin', cache: 'no-store', redirect: 'error' }));
});
test('only401 means anonymous', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('', { status: 401 })));
  expect(await loadSession(signal())).toBeNull();
});
test.each([404, 403, 429, 503, 302])('status %i is unavailable, not anonymous', async status => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('private upstream error', { status })));
  await expect(loadSession(signal())).rejects.toThrow('session_unavailable');
});
test('invalid200 never enters session state', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({ ...valid, refreshToken: 'secret' }), { status: 200, headers: { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' } })));
  await expect(loadSession(signal())).rejects.toThrow('session_unavailable');
});
test.each([204, 401])('logout %i clears session', async status => {
  const fetcher = vi.fn().mockResolvedValue(new Response(null, { status }));
  vi.stubGlobal('fetch', fetcher);
  await logoutSession(valid.csrfToken, signal());
  expect(fetcher).toHaveBeenCalledWith('/auth/logout', expect.objectContaining({ method: 'POST', credentials: 'same-origin', cache: 'no-store', redirect: 'error', headers: { 'X-CSRF-Token': valid.csrfToken } }));
});
test.each([403, 404, 503, 200])('logout %i is not confirmed', async status => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('private', { status })));
  await expect(logoutSession(valid.csrfToken, signal())).rejects.toThrow('logout_unconfirmed');
});
test('invalid CSRF never sends request', async () => {
  const fetcher = vi.fn(); vi.stubGlobal('fetch', fetcher);
  await expect(logoutSession('bad', signal())).rejects.toThrow('logout_unconfirmed');
  expect(fetcher).not.toHaveBeenCalled();
});
