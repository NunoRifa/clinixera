import { useEffect, useRef, useState } from 'react';
import { checkHealth, type Health } from './health';
import SessionPanel from './features/access/Session';

type State = { kind: 'empty' | 'loading' | 'error' } | { kind: 'result'; health: Health };

export default function App() {
  return window.location.pathname === '/session' ? <SessionPanel /> : <HealthPage />;
}

function HealthPage() {
  const [state, setState] = useState<State>({ kind: 'empty' });
  const active = useRef<AbortController | null>(null);
  const checking = useRef(false);
  useEffect(() => () => active.current?.abort(), []);

  async function refresh() {
    if (checking.current) return;
    checking.current = true;
    const controller = new AbortController();
    active.current = controller;
    const timeout = window.setTimeout(() => controller.abort(), 5000);
    setState({ kind: 'loading' });
    try {
      const health = await checkHealth(controller.signal);
      if (active.current === controller) setState({ kind: 'result', health });
    } catch {
      if (active.current === controller) setState({ kind: 'error' });
    } finally {
      window.clearTimeout(timeout);
      if (active.current === controller) { active.current = null; checking.current = false; }
    }
  }

  return <>
    <header className="masthead"><span className="wordmark">Clinixera</span><a href="#status">Status sistem</a></header>
    <main id="status">
      <p className="context">Lingkungan pengembangan</p>
      <h1>Periksa fondasi sistem.</h1>
      <p className="intro">Halaman ini memeriksa proses backend dan kesiapan koneksi PostgreSQL. Belum ada layanan pasien atau transaksi bisnis.</p>
      <section aria-labelledby="connection-heading" className="connection">
        <h2 id="connection-heading">Koneksi backend</h2>
        <div role="status" aria-live="polite" aria-atomic="true" className="result">
          {state.kind === 'empty' && <p>Belum diperiksa. Jalankan pemeriksaan untuk melihat status aktual.</p>}
          {state.kind === 'loading' && <p>Memeriksa backend dan database...</p>}
          {state.kind === 'error' && <><h3>Pemeriksaan belum berhasil</h3><p>Backend tidak terjangkau, respons tidak valid, atau batas waktu terlewati. Periksa proses backend lalu coba lagi.</p></>}
          {state.kind === 'result' && <>
            <h3>{state.health.ready ? 'Backend siap' : 'Backend hidup, database belum siap'}</h3>
            <p>{state.health.ready ? 'Kedua endpoint mengonfirmasi proses hidup dan koneksi database tersedia.' : 'Endpoint liveness merespons. Readiness belum terpenuhi; periksa konfigurasi DATABASE_URL dan ketersediaan PostgreSQL.'}</p>
          </>}
        </div>
        <button type="button" aria-disabled={state.kind === 'loading'} onClick={refresh}>{state.kind === 'loading' ? 'Sedang memeriksa...' : 'Periksa ulang koneksi'}</button>
      </section>
      <aside aria-label="Batas penggunaan"><strong>Hanya untuk pengembangan.</strong> Jangan masukkan data pasien atau kredensial pada halaman ini. Kesiapan koneksi bukan bukti aplikasi layak digunakan untuk pelayanan.</aside>
    </main>
    <footer>Draft fondasi tanpa arahan brand final. Bukan antarmuka klinis.</footer>
  </>;
}
