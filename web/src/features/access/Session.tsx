import { useCallback, useEffect, useRef, useState } from 'react';
import type { SessionDTO } from '../../api/types';
import { loadSession, logoutSession } from './api';

type State = { kind: 'loading' | 'anonymous' | 'logging-out' | 'error' | 'logout-error' } | { kind: 'active'; session: SessionDTO };
export default function SessionPanel() {
  const [state, setState] = useState<State>({ kind: 'loading' });
  const active = useRef<AbortController | null>(null);
  const mutation = useRef(false);
  const perform = useCallback(async (csrf?: string, automatic = false) => {
    if (mutation.current || (automatic && active.current)) return;
    active.current?.abort();
    const controller = new AbortController();
    active.current = controller;
    mutation.current = csrf !== undefined;
    setState({ kind: csrf ? 'logging-out' : 'loading' });
    const timeout = window.setTimeout(() => controller.abort(), 5000);
    try {
      const session = csrf ? (await logoutSession(csrf, controller.signal), null) : await loadSession(controller.signal);
      if (active.current === controller && !controller.signal.aborted) setState(session ? { kind: 'active', session } : { kind: 'anonymous' });
    } catch {
      if (active.current === controller) setState({ kind: csrf ? 'logout-error' : 'error' });
    } finally {
      window.clearTimeout(timeout);
      if (active.current === controller) { active.current = null; mutation.current = false; }
    }
  }, []);
  useEffect(() => {
    const refresh = () => { if (document.visibilityState === 'visible') void perform(undefined, true); };
    const visibility = () => {
      if (document.visibilityState === 'hidden' && !mutation.current) {
        active.current?.abort(); active.current = null; setState({ kind: 'loading' });
      } else refresh();
    };
    refresh();
    window.addEventListener('focus', refresh);
    document.addEventListener('visibilitychange', visibility);
    return () => {
      window.removeEventListener('focus', refresh);
      document.removeEventListener('visibilitychange', visibility);
      active.current?.abort(); active.current = null; mutation.current = false;
    };
  }, [perform]);
  const busy = state.kind === 'loading' || state.kind === 'logging-out';
  return <>
    <header className="masthead"><span className="wordmark">Clinixera</span><a href="/">Status sistem</a></header>
    <main>
      <h1>Sesi pengguna.</h1>
      <p className="intro">Pemeriksaan sesi pengembangan. Jangan masukkan data pasien atau kredensial di halaman ini.</p>
      <section className="connection" aria-labelledby="session-heading">
        <h2 id="session-heading">Akses akun</h2>
        <div role="status" aria-live="polite" aria-atomic="true" className="result">
          {state.kind === 'loading' && <p>Memeriksa sesi...</p>}
          {state.kind === 'anonymous' && <><h3>Belum masuk</h3><p>Gunakan penyedia identitas yang dikonfigurasi operator.</p></>}
          {state.kind === 'active' && <><h3>Sesi aktif</h3><p>Identitas terverifikasi oleh server. Hak tindakan tetap diperiksa pada setiap permintaan.</p><dl><dt>ID akun</dt><dd>{state.session.actorId}</dd><dt>ID fasilitas</dt><dd>{state.session.facilityId}</dd></dl></>}
          {state.kind === 'logging-out' && <p>Menunggu konfirmasi keluar dari server...</p>}
          {state.kind === 'error' && <><h3>Sesi belum dapat diperiksa</h3><p>Layanan sesi mungkin belum diaktifkan, tidak terjangkau, atau memberi respons tidak valid. Periksa konfigurasi lalu coba lagi.</p></>}
          {state.kind === 'logout-error' && <><h3>Keluar belum terkonfirmasi</h3><p>Sesi server mungkin masih aktif. Periksa sesi sebelum mencoba lagi; jangan menganggap akun sudah keluar.</p></>}
        </div>
        <div className="session-actions">
          {state.kind === 'anonymous' && <a href="/auth/login">Masuk melalui penyedia identitas</a>}
          <button type="button" aria-disabled={state.kind === 'logging-out'} onClick={() => { if (state.kind !== 'logging-out') void perform(); }}>Periksa sesi</button>
          {(state.kind === 'active' || state.kind === 'logging-out') && <button type="button" aria-disabled={busy} onClick={() => { if (state.kind === 'active') void perform(state.session.csrfToken); }}>
            {state.kind === 'logging-out' ? 'Sedang keluar...' : 'Keluar'}
          </button>}
        </div>
      </section>
      <aside><strong>Hanya untuk pengembangan.</strong> Status sesi bukan persetujuan penggunaan klinis. Halaman ini tidak mengaktifkan autentikasi backend.</aside>
    </main>
  </>;
}
