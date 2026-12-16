# Clinixera

Fondasi awal SIMRS, saat ini hanya menyediakan backend health check dan halaman status pengembangan. Belum ada alur pasien, RME, antrean, resep, billing atau pembayaran untuk digunakan.

Arsitektur yang disetujui: satu deployment backend Go dengan modul domain terpisah, satu frontend, PostgreSQL sebagai penyimpanan otoritatif, dan Redis untuk cache/notifikasi nonotoritatif. Lihat [ADR-003](specs/spec.md#adr-003--modular-monolith-dan-batas-domain-2026-12-16) dan [constitution](specs/constitution.md).

## Persyaratan development

- Go 1.27.5, kandidat versi yang dipakai verifikasi C01.
- Node.js 26.15.0, kandidat versi untuk tooling frontend.
- Go modules dapat mengakses `proxy.golang.org` saat pertama kali mengunduh dependency.
- Tidak perlu PostgreSQL atau Redis untuk menjalankan health page. Tanpa PostgreSQL, readiness dengan sengaja menunjukkan database belum siap.

Versi dan compatibility masih harus diperiksa ulang sebelum bootstrap deployment. Lihat [compatibility matrix](research/p1-compatibility.md). Bila toolchain belum tersedia, instal sesuai kebijakan mesin development; repo tidak memasang software host otomatis.

## Jalankan backend

Terminal pertama, dari root repository:

```sh
go run ./cmd/simrs
```

Backend mendengarkan `127.0.0.1:8080` secara default.

- `GET http://127.0.0.1:8080/health/live` menunjukkan proses HTTP hidup. Tidak membutuhkan database.
- `GET http://127.0.0.1:8080/health/ready` menunjukkan kesiapan PostgreSQL. Tanpa `DATABASE_URL`, status `503` dengan `not_ready` memang diharapkan.
- Untuk menguji koneksi, jalankan PostgreSQL development/disposable yang sudah diotorisasi dan set `DATABASE_URL` di environment terminal sebelum menjalankan backend. Jangan menaruh DSN atau password di source control, README, screenshot atau log.
- `HTTP_ADDR` opsional untuk alamat bind. Default hanya loopback lokal. Jangan bind ke jaringan publik untuk development.

Backend tidak melakukan migrasi saat startup dan belum memiliki handler bisnis.

## Jalankan frontend

Terminal kedua, dari root repository:

```sh
npm --prefix web ci --ignore-scripts
npm --prefix web run dev
```

Buka alamat loopback yang dicetak Vite, biasanya `http://127.0.0.1:5173`. Proxy development meneruskan `/health/*` ke backend di port `8080`. Backend harus berjalan pada terminal pertama agar status layanan aktual muncul.

Halaman hanya untuk development. Tanpa database, UI menyatakan backend hidup tetapi database belum siap. Tidak ada data pasien, autentikasi pengguna, alur klinis atau penerimaan transaksi.

## Verifikasi lokal

Backend:

```sh
go test ./...
go test -tags=integration -count=1 ./...
go test -race ./...
go vet ./...
gofmt -l cmd internal
go mod verify
go build ./cmd/simrs
```

Integration tests membutuhkan Docker lokal yang berjalan. Harness disposable membuat PostgreSQL baru milik test, memverifikasi marker dan ownership sebelum write, lalu menghapus hanya container tersebut. Jangan set `SIMRS_TEST_DISPOSABLE=1` untuk DB selain fixture disposable.

Frontend:

```sh
npm --prefix web test
npm --prefix web run build
npm --prefix web run test:e2e
```

Playwright menjalankan Chromium. Test E2E memulai Vite, tetapi skenario readiness nyata membutuhkan backend development berjalan pada `127.0.0.1:8080`. Tes menggunakan data sintetis; test fixture tidak membuktikan kebijakan klinis atau kesiapan rumah sakit.

CI workflow ada di `.github/workflows/verify.yml`. Status workflow harus diperiksa pada Actions untuk commit yang diuji. Menjalankan pemeriksaan lokal tidak dengan sendirinya membuktikan CI remote lulus.

## Batas keselamatan dan status

Development dan automated test hanya memakai data sintetis serta environment disposable. Jangan memasukkan PHI, kredensial, DSN atau token ke source, fixture, README, log atau prompt.

C01 adalah foundation awal, bukan aplikasi SIMRS yang siap pelayanan. Belum tersedia login/OIDC BFF, authorization, migrasi, RME, antrean bisnis, dispensing, billing, deployment production, backup operasional atau UAT rumah sakit. Redis belum menjadi prasyarat menjalankan halaman status. Smoke C00 hanya membuktikan sebagian compatibility library dan engine, bukan kesiapan production. Lihat [laporan smoke C00](research/c00-smoke-results.md), [mini-spec P1](specs/p1-journey/spec.md) dan [TODO C01](specs/p1-journey/plan.md).
