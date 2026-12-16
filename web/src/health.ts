export interface Health { live: boolean; ready: boolean }

export async function checkHealth(signal: AbortSignal): Promise<Health> {
  const options: RequestInit = { signal, cache: 'no-store', credentials: 'same-origin' };
  const live = await fetch('/health/live', options);
  const liveBody: unknown = await live.json();
  if (!live.ok || !liveBody || typeof liveBody !== 'object' || !('status' in liveBody) || liveBody.status !== 'live') {
    throw new Error('Backend tidak dapat dikonfirmasi.');
  }
  const ready = await fetch('/health/ready', options);
  const readyBody: unknown = await ready.json();
  if (!readyBody || typeof readyBody !== 'object' || !('status' in readyBody)) throw new Error('Respons kesiapan tidak valid.');
  if (ready.status === 200 && readyBody.status === 'ready') return { live: true, ready: true };
  if (ready.status === 503 && readyBody.status === 'not_ready') return { live: true, ready: false };
  throw new Error('Respons kesiapan tidak valid.');
}
