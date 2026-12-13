# Clinixera

## Mulai sesi atau task

Sebelum merencanakan atau mengubah proyek, baca berurutan:
1. [Constitution](specs/constitution.md) — aturan wajib dan batas kewenangan.
2. [Specification](specs/spec.md) — requirement, acceptance criteria, keputusan dan blockers.
3. [Plan](specs/plan.md) — dependensi task, interface dan verifikasi target.

Setelah pembacaan awal, muat bagian yang relevan untuk task aktif. Ketiga dokumen di `specs/` adalah baseline aktif; jangan membuat salinan bersaing di root atau mengedit salinan legacy sebagai spesifikasi proyek baru.

## Lokasi dan keputusan

- Nama produk: Clinixera, pembangunan ulang SIMRS berbasis analisis Avicenna.
- `TARGET_ROOT`: `D:/Nuno/clinixera`.
- `LEGACY_ROOT`: `D:/Source/avicenna-emr`, hanya untuk pembacaan.
- Path implementasi pada plan relatif TARGET_ROOT, bukan folder `specs/`.
- Bukti E01–E16 merujuk source LEGACY_ROOT; verifikasi ulang sebelum mengandalkannya.
- Stack confirmed: Go + React 19/TypeScript + PostgreSQL + Redis. Backend baru tidak memakai .NET atau Hono.
- Detail versi dalam spec adalah baseline yang wajib diperiksa terhadap sumber resmi dan compatibility test sebelum bootstrap; bukan jaminan semua versi sudah kompatibel.

## Status handoff — 2026-12-13

Dokumen v1.3 menyesuaikan nama/path Clinixera. Implementasi aplikasi baru belum dimulai dalam pekerjaan handoff ini; periksa filesystem dan Git sebelum melanjutkan karena sesi lain dapat mengubah status.

Build, runtime compatibility, migrasi dan acceptance bisnis belum diverifikasi. Koneksi MCP DB pernah gagal pada sesi analisis legacy; periksa koneksi saat dibutuhkan, jangan menganggap kegagalan tersebut permanen atau bahwa akses tidak tersedia.

## Pelaksanaan

- Kerjakan satu task/child task yang dependensinya siap. Discovery T01 dapat mendahului T00; selesaikan keputusan pemblokir sebelum menebak aturan bisnis.
- Pertahankan perubahan pengguna. Source legacy dan dokumen lama tidak diubah melalui pekerjaan Clinixera tanpa permintaan terpisah.
- Development/test memakai data sintetis dan environment disposable. Rahasia/PHI tidak masuk source, fixture, log atau prompt.
- Izin menulis dokumen bukan izin scaffold, instalasi, produksi, panggilan vendor, migrasi, commit atau push; ikuti cakupan permintaan pengguna.
- Untuk perubahan perilaku: bukti red test, implementasi minimum, green/regression; perintah test pada plan baru berlaku setelah file/tooling target dibuat.
- Handoff setiap task: AC/requirement IDs, file berubah, perintah/hasil verifikasi aktual, hal belum diverifikasi, blocker dan langkah berikut.
