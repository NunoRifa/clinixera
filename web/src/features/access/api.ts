import type { GrantDTO, SessionDTO } from '../../api/types';

const reference = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const opaque = /^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$/;
const isRef = (v: unknown): v is string => typeof v === 'string' && reference.test(v) && v !== '00000000-0000-0000-0000-000000000000';
function object(value: unknown, keys: string[]): Record<string, unknown> {
  if (value === null || typeof value !== 'object' || Array.isArray(value) || Object.keys(value).length !== keys.length || !keys.every(k => Object.hasOwn(value, k))) throw new Error('invalid_session');
  return value as Record<string, unknown>;
}
export function parseSession(value: unknown): SessionDTO {
  const v = object(value, ['actorId', 'facilityId', 'grants', 'csrfToken']);
  if (!isRef(v.actorId) || !isRef(v.facilityId) || typeof v.csrfToken !== 'string' || !opaque.test(v.csrfToken) || !Array.isArray(v.grants)) throw new Error('invalid_session');
  const grants: GrantDTO[] = v.grants.map(item => {
    const g = object(item, ['permission', 'unitId', 'patientId']);
    if (typeof g.permission !== 'string' || g.permission.length < 1 || g.permission.length > 128 || !isRef(g.unitId) || !isRef(g.patientId)) throw new Error('invalid_session');
    return { permission: g.permission, unitId: g.unitId, patientId: g.patientId };
  });
  return { actorId: v.actorId, facilityId: v.facilityId, grants, csrfToken: v.csrfToken };
}
export async function loadSession(signal: AbortSignal): Promise<SessionDTO | null> {
  try {
    const response = await fetch('/api/v1/session', { signal, credentials: 'same-origin', cache: 'no-store', redirect: 'error' });
    if (response.status === 401) return null;
    if (response.status !== 200 || response.headers.get('Content-Type')?.split(';')[0] !== 'application/json' || response.headers.get('Cache-Control') !== 'no-store') throw new Error();
    return parseSession(await response.json());
  } catch { throw new Error('session_unavailable'); }
}
export async function logoutSession(csrfToken: string, signal: AbortSignal): Promise<void> {
  try {
    if (!opaque.test(csrfToken)) throw new Error();
    const response = await fetch('/auth/logout', { method: 'POST', signal, credentials: 'same-origin', cache: 'no-store', redirect: 'error', headers: { 'X-CSRF-Token': csrfToken } });
    if (response.status !== 204 && response.status !== 401) throw new Error();
  } catch { throw new Error('logout_unconfirmed'); }
}
