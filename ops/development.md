# Development foundation C01

Status: backend dan frontend foundation awal dibuat; disposable ownership guard dan CI aplikasi belum selesai. Bukan aplikasi klinis atau izin produksi. Arsitektur: ADR-003, satu backend deployment, domain ditambah saat diperlukan; PostgreSQL dan Redis terpisah.

## Backend lokal

Toolchain kandidat yang sudah diuji: Go1.27.5; pgx/v5 v5.13.0 dipin di go.mod/go.sum. Tidak perlu library bisnis yang belum dipakai.

```text
go mod download
go run ./cmd/simrs
```

Default listener `127.0.0.1:8080`. `HTTP_ADDR` dapat mengubah bind address; jangan expose ke publik untuk development. `DATABASE_URL` opsional berasal environment/secret store milik environment berizin, bukan file legacy atau CLI argument. Nilainya tidak dicetak/dicatat. Jangan memasukkan DSN/password ke source, log atau commit.

Tanpa DATABASE_URL, host tetap hidup: `GET /health/live` 200, `GET /health/ready` 503. Dengan pool, readiness memanggil PostgreSQL Ping dengan timeout1detik; kegagalan tidak mengirim detail koneksi ke client. Pool maksimum4 koneksi, connect timeout2detik. Koneksi salah syntax menghasilkan pesan generik. Aplikasi belum menulis atau mereset DB, tidak melakukan migrasi pada startup.

`Ctrl+C`/SIGTERM membatalkan lifecycle dan graceful shutdown berbatas5detik. Belum ada concrete business worker, endpoint SSE, login atau API pasien. Hook worker untuk lifecycle bukan bukti queue delivery. Tidak memakai global WriteTimeout; route SSE kelak memerlukan deadline/reconnect/flush tests sendiri.

## Verifikasi backend

```text
go test ./...
go test -race ./...
go vet ./...
gofmt -l cmd internal
go mod verify
go build ./cmd/simrs
```

Race diverifikasi pada Linux container; jangan menganggap tag integration/crossengine/Redis ikut pada unit suite ini. Fixture guard C01 memiliki integration test yang membuat PostgreSQL container baru scoped; tidak menulis DB aplikasi/legacy yang sudah ada. Helper internal/testsupport/disposable memverifikasi local engine (menolak DOCKER_HOST/DOCKER_CONTEXT override), ID/label run acak, actual loopback binding, pool database/endpoint serta marker sebelum WithTx. Tidak menerima DSN/pool caller. Marker bootstrap hanya setelah container baru hasil Start diverifikasi. Cleanup hanya exact container ID/label; lost provisioning response dicari melalui generated name+label, bukan global prune. Plaintext PostgreSQL hanya untuk fixture fresh loopback ini; bukan policy TLS aplikasi/production.

Untuk integration tests, Docker Linux aktif dan image exact sudah dipull melalui digest yang diotorisasi. Tes tidak auto-pull dan gagal bila Docker/image tidak ada. Jalankan `go test -tags=integration ./...`; integration fixture mengaktifkan disposable flag secara eksplisit di dalam test, bukan memakai credentials environment umum. `Database.WithTx` selalu verify sebelum callback; jangan mengekspor pool atau menambahkan arbitrary target/bootstrap path.

Pada sesi C01 digunakan Go image Docker Official digest `sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8`, network none untuk tests/build, memory1536MiB/2CPU. Cache module dipasang dari workspace smoke lokal yang diabaikan Git; instruksi clean checkout tidak bergantung folder cache tersebut, hanya dependency terpin yang dapat diunduh melalui sumber resmi. Tidak menginstal Go atau software host otomatis.

## Frontend lokal

Node26.15.0 untuk tooling; paket exact pada web/package.json dan package-lock.json. Pada terminal backend tetap berjalan di127.0.0.1:8080, lalu terminal kedua:

```text
npm --prefix web ci --ignore-scripts
npm --prefix web run dev
```

Buka URL loopback yang dicetak Vite (default5173). Request/health diproxy Vite ke backend8080; browser tidak menyimpan token/data pasien atau memakai third-party telemetry. Tidak ada DATABASE_URL: UI dengan pemeriksaan nyata menampilkan backend hidup/database belum siap. Tombol hanya memeriksa GET health, bukan mengirim patient/clinical data.

```text
npm --prefix web test
npm --prefix web run build
npm --prefix web run test:e2e
```

Browser E2E memakai Chromium dari instalasi Playwright1.66.0 atau official runner yang versinya cocok. Test real-backend mengharuskan backend loopback8080 aktif; tanpa backend test tersebut gagal, tidak silently skip. Test lain membatasi intercept health fixture di browser untuk state ready/error/loading/timeout. Perubahan port backend perlu menyelaraskan proxy development. Build dist adalah asset frontend, **belum dilayani Go atau reverse proxy production**; deployment same-origin terintegrasi masih pekerjaan berikut, jangan menganggap preview Vite sebagai production server.

CI tersedia di .github/workflows/verify.yml: least-privilege contents:read, checkout/setup-go pinned SHA, Go1.27.5, unit/race/vet/format/build/modules, disposable PostgreSQL integration dan govulncheck1.11.0. Frontend memakai official Playwright runner exact digest, npm ci lifecycle off, unit/build/5browser dengan real backend job loopback. CI tidak memakai deployment/production credentials. Workflow belum dieksekusi GitHub Actions karena belum commit/push; keberhasilan lokal bukan bukti remote CI green. Tidak membuat dummy menu core/RME/antrian atau project kosong. Seed/live credentials, Docker daemon, production deploy dan commit/push di luar scope implementasi saat ini.
