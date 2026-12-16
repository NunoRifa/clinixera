# C00 smoke results

Update: 2026-12-16 · Branch `docs/p1-compatibility` · **PARTIAL_COVERAGE_GAPS — bukan C00 PASS**. Redis/backend, OIDC/race, goose/up-down-up, persisted typed values, govulncheck, frontend typecheck/build/unit dan actual LocalPageSmoke browser PASS pada probes tercatat. Blocker shared libraries Node image diselesaikan melalui official Playwright1.66.0 runner terpin/digest setelah izin pengguna; bukan install host atau mengubah Node image. Full guard/numeric coverage masih gap. Seluruh resource service/private secret run terbaru dibersihkan; riwayat sebelumnya dipertahankan.

## Scope dan run

Pengguna menyetujui scope minimum/workspace/download/run/cleanup pada percakapan terakhir. Batas terbaru:2GiB RAM container aggregate,4CPU,10GiB unduhan/cache baru,30menit, backend dan frontend/browser bergantian. No host install/legacy/produksi/vendor/commit/push. Pemisahan compatibility probes vs full app acceptance sesuai [scope](../specs/p1-journey/c00-smoke-plan.md) diterima untuk pelaksanaan ini.

Run ID `c00-20261215T084214Z`; start08:42:14Z, deadline09:12:14Z. Dihentikan pada pemeriksaan08:48:16Z karena tool menolak eksekusi image. Jangan melanjutkan deadline run lama secara diam-diam; run lanjutan memerlukan konfirmasi batas/waktu dan izin sumber image.

## Bukti aktual

- `git status --short` / branch: perubahan dokumen pengguna dipertahankan, branch sesuai izin.
- Docker context desktop-linux, endpoint local named pipe; `docker info` berhasil, Server29.7.2/Linux/x86_64/8CPU, MemoryBytes8168632320; Compose5.5.1.
- Metadata Docker Official Images diperiksa lewat registry HTTPS generik, anonymous pull token tidak ditampilkan/disimpan. Linux/amd64 manifest body SHA256 cocok dengan digest untuk empat kandidat di tabel. Ini validasi manifest, bukan semua layer/artifact runtime lulus.

| Image kandidat | Digest manifest Linux/amd64 | Total bytes layer compressed metadata | Hasil |
|---|---|---:|---|
| docker.io/library/golang:1.27.5 | sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8 |323356799| Pull digest berhasil exit0; runtime blocked |
| docker.io/library/node:26.15.0 | sha256:86c78f34c538c01f3b2ee47fdb39fddf7992152d7abf9a4623884ff886731689 |451700669| Metadata saja; belum pull/run |
| docker.io/library/postgres:19.0 | sha256:3fb624f672a1cb628d0bdc0f533cffad31345421eedf16ab1f85ed1ea0d07d2e |169873667| Metadata saja; belum pull/run |
| docker.io/library/redis:8.12.2 | sha256:4c66dca3c1a2ef28c0f5967e7a12302740a331785af5d39450e02d024b234177 |68135155| Metadata saja; belum pull/run |

`docker manifest inspect --verbose` Go digest exit0; `docker pull` Go exact digest exit0. `docker run --rm --network none --memory 256m --cpus 1 ... go version` **DENIED** oleh auto mode classifier, alasan Code from External: perlu persetujuan pengguna yang menyebut sumber image exact. Tidak mencoba menjalankan image lewat tool/script/cara lain setelah denial. `go version` belum dijalankan, tidak disebut test/runtime passed.

## Status SMK dan resource

- SMK-00 **PARTIAL**: manifest checks dan satu pull, belum module/npm graph/checksum/licenses seluruh artifact atau runtime version.
- SMK-01–07 **NOT RUN**: tidak ada test/DB/Redis/OIDC/frontend/browser smoke dibuat/dijalankan.
- SMK-08: pemeriksaan `docker ps -a --filter label=c00.run=c00-20261215T084214Z ...` exit0 **tanpa container milik run**. Tidak ada container/network/volume/workspace/temp secret/code smoke dibuat, sehingga tidak ada service/credential yang perlu dihentikan/dihapus.
- Residual: satu image Go yang dipull, digest di atas; `docker image inspect` exit0 SizeBytes323362157. Cache image dibiarkan, tidak dihapus karena shared image/cache removal di luar cleanup resource run scope. Tidak ada npm/module/browser dependency diinstal. Total penggunaan Docker host/cache keseluruhan bukan diukur atau diklaim milik run ini.

## Run lanjutan — 2026-12-15T09:19:16Z

Pengguna memberi izin eksplisit sebagai jawaban atas daftar sumber Docker Official Images/digest pada laporan. Batas tetap2GiB/4CPU/10GiB dan sesi baru30menit (deadline09:49:16Z). Run dihentikan09:22:19Z karena permission denial baru; tidak mencoba bypass/retry melalui cara lain.

- `docker run --rm --network none --memory 256m --cpus 1 ... golang@sha256:6fe2543c0b54c17b8b2f76b53fa15c6b4136bcf5bbb2f3f142546d688ca39ae8 go version` exit0: **go version go1.27.5 linux/amd64**. Ini versi executable saja, bukan test Go/module/codec lulus. Container auto-removed; label versi probe `c00-20261215-resume`.
- Metadata exact Go module decimal1.6.0/pgx5.13.0/go-redis9.24.1/go-oidc3.22.0 dapat dibaca dari Go proxy. Tidak mengunduh module zip atau menjalankan dependency.
- Pull image PostgreSQL dan Redis pada digest tabel berhasil exit0. Tidak memulai service DB/cache.
- Percobaan offline `postgres --version` dan `redis-server --version` **DENIED** auto classifier: meminta approval yang menyebut sumber image; action tidak dijalankan meski pengguna sudah menjawab pertanyaan sumber pada percakapan. Tidak menganggap ini kegagalan PostgreSQL/Redis atau permission yang boleh dibypass.
- Workspace baru `research/.c00-smoke/c00-20261215T091916Z-a7d3/` hanya memuat `artifacts.json` tanpa secrets; `.gitignore` baru hanya `research/.c00-smoke/`, `git check-ignore` exit0 membuktikan file terabaikan. Tidak membuat kode smoke/module/frontend/credentials/network/volume.
- Pemeriksaan `docker ps -a --filter label=c00.run=...` untuk kedua label run exit0 tanpa container tersisa. Tidak ada resource service/secret untuk dihapus. Cache image Go/PostgreSQL/Redis tetap ada, tidak dihapus sebagai cache bersama. Node/browser belum dipull.
- SMK-00 tetap PARTIAL (runtime Go verified), SMK-01–07 NOT RUN; tidak menandai P1/C00 lulus. Manifest compressed layer metadata untuk tiga image total561365621 byte (~535MiB), bukan pengukuran seluruh cache/duplikasi layer/expanded storage.
- `git diff --check` exit0. Persetujuan user tercatat; permission tool masih memblokir sumber lain. Langkah berikut memerlukan direct permission review di luar auto mode, bukan meminta jawaban umum berulang atau mengganti tool/setting sendiri.

## Run direct-permission — 2026-12-15T09:25:02Z

Pengguna keluar auto mode dan meminta lanjut. Run `c00-20261215T092502Z-b4e8`, deadline09:55:02Z; pekerjaan service dihentikan09:48:40Z agar tersisa waktu cleanup. Batas2GiB aggregate/4CPU/10GiB tetap. **Status terbaru PARTIAL_TEST_FAILURE; C00 belum PASS**. Riwayat BLOCKED_PERMISSION di atas dipertahankan sebagai riwayat, bukan status run ini.

### Bukti executable, dependency dan TDD

- `postgres --version` exit0: PostgreSQL19.0 Debian19.0-2.pgdg13+1; `redis-server --version` exit0: Redis8.12.2. Go1.27.5 sebelumnya verified. Image exact digest tetap tabel di atas; Node belum pull/run.
- Workspace baru isolated module; `.gitignore` mengecualikan `research/.c00-smoke/`. `go mod download` berhasil untuk kandidat awal; `go mod tidy` sempat gagal karena cache module di direktori source ikut dipindai sebagai package (`import path ...@version should not have @version`). Pemindahan cache Windows ditolak WinError5; tidak mengubah ACL host. Boundary nested go.mod di downloads lalu cache `.gomod` digunakan; sesudah itu `go mod tidy` dan **go mod verify exit0: all modules verified**. Cache/download scoped, tidak root go.mod.
- Tidy menghapus go-oidc/oauth2 yang belum dipakai probe; keberhasilan graph final **bukan** bukti kedua dependency tersebut di-build atau interoperabilitas OIDC. No goose CLI/vuln scan/race/frontend install atau browser dijalankan.
- Tes parser/guard ditulis dahulu, stub menghasilkan RED perilaku: parse valid mengembalikan not implemented, guard invalid diterima. Implementasi minimum lalu GREEN kedua tes. Percobaan green awal sempat setup-fail karena go.sum decimal belum lengkap; bukan dianggap RED perilaku. Perbaikan checksum cached kemudian kedua tes PASS.

### Hasil suite terakhir

Perintah runner private: `go test -v ./...` dengan network internal, memory1GiB/2CPU; PostgreSQL512MiB/1CPU + Redis128MiB/0.5CPU, total limit1664MiB/3.5CPU. Runtime tanpa port DB/cache di host. TLS CA/credential uji acak dibuat scoped; nilai secret tidak dicatat.

| Test | Hasil terakhir / batas bukti |
|---|---|
| TestStrictDecimalContract | PASS: contoh grammar valid/invalid, max positif uang, negativezero, canonical fixedscale dan excess-zero scale. Bukan seluruh boundary/arithmetic-output validation sudah lengkap |
| TestDisposableIdentityGuard | PASS: lima kasus pure guard dan satu valid. Ownership/endpoint input masih fixture asserted; bukan independent proof semua resource server identity/negative write gate lengkap |
| TestPostgresMigrationAndRollback | PASS setelah koreksi `SHOW ...` text tidak dapat Scan ke int; gunakan current_setting cast int. Membuktikan major19, app role DDL denied, satu insert rollback dan satu commit. Schema dari init SQL, **bukan goose migration**, bukan error-after-two-write/ambiguous-commit/cancellation suite |
| TestNumericTextRoundTrip | PASS: uang signed max/90000 dan quantity max positif lewat parameter text::numeric + scan text; invalid money/quantity/nonfinite/excess-scale ditolak, decimal0.1+0.2/total90000, date/null/bool cases. Quantity max negatif, seluruh lexical/arithmetic result bounds dan fingerprint command actual belum dibuktikan |
| TestRedisTLSACLAndReconnect | FAIL pada Ping: lookup redis service gagal (`server misbehaving`). Redis pertama keluar karena private key permission denied. Key dicopy ke /tmp milik redis dan startup dicoba ulang, tetapi tes tetap gagal; diagnosis akhir belum tuntas. Tidak ada klaim Redis TLS/ACL/TTL/reconnect PASS |

`go test` suite terakhir exit1; `go vet`/`go mod verify` yang dirangkai sesudahnya tidak berjalan karena shell set-e (verify sebelumnya tersendiri sudah exit0). OIDC/frontend/race/goose/actual pipeline E2E dan full COMP-01–08 tetap NOT RUN. Tidak mengganti failure dengan silent skip.

### Cleanup dan residual

`docker compose ... down --volumes --timeout10` untuk project scoped run dipanggil setelah inventaris label diperiksa. Pemeriksaan akhir `docker ps -a --filter label=c00.run=c00-20261215T092502Z-b4e8` dan network filter label tidak memberi row. Direktori private run dihapus; pemeriksaan Python menunjukkan private exists=false. Tidak menghapus service/resource milik pihak lain, tidak global prune/flush. Tmpfs DB hilang setelah container removed; tidak memakai data nyata.

Workspace nonsecret (kode/config/cache/module sums) masih diabaikan Git: pengukuran429882000 byte (~410MiB) setelah private dihapus. Image cache Go/PostgreSQL/Redis tetap shared, tidak dihapus; tidak mendownload Node/Chromium. Manifest compressed image total~535MiB dari metadata, bukan audit seluruh disk expansion. Anggaran10GiB tidak terbukti dilampaui oleh artefak yang diketahui; total accounting host/shared cache tidak diklaim exact.

**Ruling:** smoke berhenti parsial, bukan memperpanjang deadline atau memperkecil tes agar hijau; biaya: Redis/OIDC/frontend/goose/scanner dan boundary lebih lengkap memerlukan run lanjutan berizin. Tidak ada commit/push. Review kode smoke terpisah selesai: empat keterbatasan medium. (1) Guard hanya perbandingan input/hardcoded ownership dan PG marker, Redis write path belum punya guard sebelum mutation; bukan resource ownership proof. (2) Numeric PASS hanya parser terpilih, string cast roundtrip, Go arithmetic dan SQL literal date/bool; bukan persisted date/null/application codec integration. (3) Negative SQL hanya assert error nonnil, belum SQLSTATE expected: tidak boleh menyatakan sebab constraint/DDL denial tervalidasi penuh. Redis fail pada Ping, seluruh negative TLS/ACL/TTL belum tercapai; deadline bersama juga bisa memberi false-positive kelak. (4) Schema init bukan goose migration; subscription close+Ping bukan restart/reconnect, marker bukan business recovery. Cleanup diverifikasi controller lewat actual filter/private-path check, bukan dari review Compose saja. Keterbatasan dicatat sebagai pekerjaan lanjutan, tidak diperbaiki melewati anggaran. Kode throwaway belum production-ready, tidak dipromosikan ke aplikasi.

## Run diagnosis Redis — 2026-12-15T09:53:00Z

Permintaan pengguna: lanjut diagnosis Redis/perbaiki smoke C00; batas run30menit,2GiB aggregate/4CPU tetap. Workspace/container label scoped sebelumnya digunakan ulang setelah memastikan resource lama tidak ada; fresh random credentials/CA dibuat, tidak memakai secrets run lalu. Deadline10:23:00Z; cleanup selesai10:09:08Z.

### Root cause dan fix terukur

Reproduksi startup sebelum patch: `docker logs` memberi **`/bin/sh: 1: exec: gosu: not found`**, state exited/code127. Image resmi ini menyediakan `/usr/bin/setpriv`; full entrypoint script yang dibaca memakai setpriv untuk drop redis UID999, bukan gosu. Fix satu baris Compose: setelah copy key ke /tmp dengan owner redis/mode600, panggil **entrypoint resmi** `/usr/local/bin/docker-entrypoint.sh redis-server /tmp/redis.conf`. Tidak install gosu, mengubah image Redis atau menonaktifkan validasi TLS.

Sesudah fix: service running/exit0 dan suite awal lima tes PASS, termasuk Redis. Ini regression pada config/service startup; bukan mengklaim tes Go vendor harus RED dahulu.

### Perbaikan kualitas assertion

- `TestNegativeErrorClassification` mereproduksi false-positive: helper lama menganggap DeadlineExceeded sebagai check_violation; RED `timeout mistaken for check violation`. Helper diganti `errors.As(*pgconn.PgError)` + kode exact; GREEN. DDL memeriksa SQLSTATE42501, numeric-invalid memeriksa23514; timeout/koneksi error tidak diterima sebagai expected denial.
- Tes Redis memanggil openPG/marker/flag guard **sebelum Redis mutation**, lalu memeriksa prefix error NOPERM (key di luar scope), WRONGPASS (password salah), dan concrete x509.HostnameError (hostname salah). Error negative ini bukan lagi `err != nil` saja. Ping sukses setelah negative checks memastikan koneksi positif masih bekerja; context12s membatasi run.
- Host restart probe terpisah: inspect label/ID Redis milik run sebelum stop/start, runner melihat `RESTART_READY`, host stop exact ID, runner melihat `OUTAGE_OBSERVED`, host start ID sama, runner reconnect dan marker PostgreSQL tetap terbaca. Test exit0. Ini Redis connection recovery dan marker probe, **bukan** business ledger/worker/SSE replay proof.
- Test restart memerlukan `C00_RESTART_PROBE=1` dan host orchestration; jika dipanggil tanpa orchestrator, fatal, bukan silently skipped. Suite biasa memakai daftar enam test exact dan restart test dijalankan terpisah. Penambahan logger stdlib sempat compile-fail (interface logger go-redis berbeda), dihapus; tidak dianggap RED perilaku atau perubahan library.

### Verifikasi aktual

1. Suite enam tes normal `go test -count=1 -v ./...` sebelum restart test ditambahkan: PASS; go vet dan go mod verify exit0.
2. `TestRedisRestartRecovery` runner terpisah dengan stop/start exact owned container: PASS, outage teramati, exit0.
3. Percobaan race awal compiler go-redis **signal:killed**, exit1 pada limit runner1GiB. Bukan runtime race defect atau test lulus.
4. Ulang race dengan **anggaran RAM sama**, compiler serial `-p1`, `GOMAXPROCS=1`, `GOGC=20`: enam tes terpilih PASS, `go vet -p1 ./...` exit0, `go mod verify` exit0 `all modules verified`. Tidak menaikkan RAM/budget.

Enam tes: TestStrictDecimalContract, TestDisposableIdentityGuard, TestPostgresMigrationAndRollback, TestNumericTextRoundTrip, TestNegativeErrorClassification, TestRedisTLSACLAndReconnect. CLI negative TLS menghasilkan log hostname mismatch yang memang expected; tidak disembunyikan sebagai clean log. Runtime resource limits runner1GiB/2CPU + PG512MiB/1CPU + Redis128MiB/0.5CPU =1664MiB/3.5CPU.

### Batas coverage dan cleanup

Pure guard/hardcoded expected endpoint/ownership belum independent ownership proof; host orchestration label/ID dipastikan untuk run ini, bukan desain final app guard. SQL date/null masih literal conversion, numeric parser dan SQL probes terpisah; goose migration, persisted typed roundtrip, full arithmetic-output validation, actual command fingerprint/replay belum dibuktikan. Tidak mengubah 116 traceability evidence/approval menjadi accepted dari test smoke.

Cleanup: inspect owned container/network labels, `docker compose down --volumes --timeout10` exit0, kedua container dan network terhapus; Python hapus scoped private dir, output OWNED_PRIVATE_REMOVED=True. Filter akhir container/network label tanpa row; tidak ada secret run tertinggal di private. Code/cache ignored dan image shared tetap ada; no root scaffold/commit/push, no new images/modules/browser downloaded pada diagnosis ini.

**Ruling:** compiler serial dengan GOGC20 dipilih ketimbang menaikkan anggaran1GiB runner; biaya: compile lebih lambat. Scope diagnosis tidak diperluas ke OIDC/frontend/goose/scanner; tetap task lanjutan, bukan C00 done. Review final scoped selesai: tidak ada material defect ditemukan pada lima file yang dibaca; reviewer menegaskan batas guard/ownership, restart atribusi host dan hasil run berasal controller (bukan reproduced reviewer). Tidak ada approval produksi atau C00 selesai.

## Run follow-up — 2026-12-16T02:02:56Z

User mengonfirmasi arsitektur modular monolith satu backend deployment dan meminta lanjut C00; dicatat di spec ADR-003/constitution1.4. Run deadline02:32:56Z, cleanup02:26:36Z. Scope/batas2GiB aggregate/4CPU/10GiB tetap; backend dihentikan sebelum frontend. Workspace scoped lama digunakan kembali; fresh private credential/CA dibuat hanya untuk PostgreSQL lalu dihapus. Tidak membuat scaffold aplikasi atau service microservice baru.

### Probes baru

- **OIDC local PASS normal dan race:** go-oidc3.22.0/oauth2v0.38.0, local httptest JWKS RSA, signature verification tanpa insecure bypass; valid token diterima, issuer/audience/expired/signature salah ditolak; S256 challenge/state query params cocok. Bukan callback/code exchange/nonce/session/CSRF atau IdP produksi. Negative token checks assert error nonnil, bukan error class exact; follow-up perlu guard terhadap unrelated network/timeouts sebelum menyatakan sebab denial lengkap.
- **gooseCLI3.30.2 terpin dibangun** di container tool cache; tags no_mysql,no_sqlite3,no_mssql,no_azuresql,no_clickhouse,no_libsql,no_vertica,no_ydb, graph CLI terpisah (pgx5.12) dari app probe5.13. Goose version exit0. Smoke script membaca credential dari private file ke env process tanpa menampilkannya; TLS verify-full dengan CA uji, bukan sslmode disable.
- **Migrasi goose up/status/down/up PASS** pada PostgreSQL19 fresh scoped. Migrasi00001 membuat migrated_probe dengan numeric tanpa typmod+range/scale dan date/timestamptz/nullbool. Before migration `TestPersistedTypedValues` gagal42P01 relation absent; setelah migration PASS. Itu bukti dependency schema, bukan red-green implementasi goose vendor.
- **Persisted typed values PASS race:** insert/select actual negative money/quantity bounds, date1990-01-01 lewat pgtype.Date, timestamp+07 yang sama instant, null/false/true. DDL app denied SQLSTATE42501. Exact constraint negative-input tests pada migrated_probe masih belum ada (tes numeric negatif sebelumnya di numeric_probe); jangan menyatakan migration schema invalid-input coverage lengkap.
- **govulncheckv1.11.0** verified proxy/tag Go1.26 floor, dibangun pinned di tools workspace. `govulncheck -test ./...` exit0 **No vulnerabilities found**, DB updated2026-12-11T21:51:05Z. Berlaku graph smoke saat ini dan advisory DB itu, bukan janji aplikasi aman/seluruh release scanned.
- Final backend evidence tersimpan ignored `logs/followup-backend.log`: six target tests race PASS (StrictDecimal, OIDC, PersistedTypedValues, PostgresTx, NumericText, NegativeErrorClassification), exit0; vet dan module verify exit0. Redis restart tidak diulang pada follow-up ini, bukti run sebelumnya tetap berlaku untuk fixture sebelumnya.

### Frontend dan blocker permission

- Node image digest tabel dipull/run: Node26.15.0/npm11.21.3. Tidak upgrade npm meski notice tersedia.
- Fixture frontend terpisah mengunci React/DOM19.3.0, TS7.0.2, Vite8.4.2/plugin-react6.3.1, Query5.108.7, Vitest5.1.2, Playwright1.66.0 dan @types/react19.3.4/@types/react-dom19.3.0 (registry metadata MIT). Lock96 entries; resolved URLs ke registry.npmjs.org/integrity metadata diperiksa; lifecycle scripts dinonaktifkan pada install/ci, tidak menjalankan optional fsevents lifecycle. Tidak upload source/fixture ke registry.
- `npm ci --ignore-scripts --no-audit --no-fund` berhasil; **typecheck, Vite production build dan Vitest1 PASS** pada offline runner1536MiB/2CPU. Log `logs/frontend-proof.log` exit0. Unit hanya renderer string literal/provider interop, **bukan actual page/counter interaction**; jangan melebihkan coverage unit ini.
- Browser headless shell Chromium160.0.8195.19/revision1259 sesuai Playwright1.66 downloaded melalui CLI package terpin; dua browser support packages terunduh. OS shared libs/runtime belum diverifikasi karena launch belum diizinkan.
- Percobaan `npm run test:e2e` **DENIED** auto classifier Code from External: perlu persetujuan explicit sumber Playwright/Chromium, bukan sekadar continue C00. Tidak mencoba via tool/script lain. `LocalPageSmoke` (heading/decimal output/counter click) **NOT RUN**, bukan FAIL browser compatibility. No lifecycle workaround/host install.

### Cleanup, review dan scope limits

PostgreSQL container/network scoped down exit0 sebelum frontend. Filter label followup/b4e8 tidak menampilkan resource tersisa; private dir dihapus (PRIVATE_REMOVED=True). Workspace lstat logical bytes1684348478 (~1.57GiB) termasuk modules/tools/node_modules/browser, unreadable entries0. First size scan gagal WinError1920 pada node_modules/.bin symlink; lstat no-follow dipakai, tidak mengubah ACL host. Images shared tetap cache; total image expansion/shared cache bukan pengukuran exact run. Artefak diketahui masih di bawah budget10GiB, tidak klaim audit disk seluruh host.

Review scoped enam file: tidak menemukan defect material, tetapi OIDC negatives nonnil-only, migrated schema invalid-input coverage belum, frontend unit tidak menguji actual page. Klaim laporan dibatasi seperti di atas; tidak mempromosikan ke produksi. Full independent ownership verification, arithmetic-output validation/command canonical replay dan browser masih pending. Traceability116 row evidence/release approval tetap kosong.

**Rulings:** goose dibangun PostgreSQL-only untuk menghindari driver yang tidak dipakai (biaya: binary ini tidak membuktikan engine lain); scope arsitektur confirmed dicatat tanpa memecah deployment; browser permission denial dihormati, run berhenti parsial bukan bypass. No commit/push. Langkah lanjut memerlukan izin eksplisit menjalankan Playwright1.66/Chromium hasil distribusi resmi pada fixture lokal, dan coverage probe tersisa; tidak perlu mengulang semua discovery versi.

## Browser run setelah izin explicit — 2026-12-16T02:32:07Z

Pengguna mengizinkan menjalankan Playwright dan Chromium untuk smoke C00. Exact Node image/dataset fixture sama, offline network none, memory1536MiB/2CPU, container --rm tanpa published ports. `npm run test:e2e` dijalankan, log tersimpan ignored `logs/browser-proof.log`, **BROWSER_EXIT1**.

Playwright menjalankan satu test `LocalPageSmoke`, tetapi Chromium pid78 keluar127 sebelum halaman dibuka: **`error while loading shared libraries: libnspr4.so: cannot open shared object file`**. Tidak ada heading/decimal/counter assertion yang tereksekusi; bukan browser test PASS atau failure fungsi halaman.

Diagnosis `ldd` offline/read-only pada executable exact: libnspr4, libnss3/libnssutil3, libatk/atk-bridge, libdbus, Xcomposite/Xdamage/Xfixes/Xrandr, libgbm, libxkbcommon, libasound dan libatspi tidak ditemukan. Node runtime image bukan browser-ready OS image. Tidak menginstal apt/shared libraries, mengganti image atau menjalankan browser host tanpa izin scope baru.

Container browser auto-removed; filter label `c00-20261216-browser` tanpa row, fixture server di container ikut berhenti. Tidak ada private credentials dibuat. Shared browser/dependency/image cache tetap ignored/shared sesuai sebelumnya. Tidak commit/push.

**Blocker berikut:** pilih dan otorisasi salah satu cara menyediakan OS browser dependencies di environment disposable (misalnya dedicated official Playwright runner dengan versi/digest yang cocok, atau dependency OS hanya di container sementara setelah manifest/package source direview). Tidak ada perubahan host. Full gate C00 tetap partial, guard/numeric gaps terpisah tetap belum selesai.

## Official Playwright runner — 2026-12-16T02:57:52Z

Pengguna memberi izin eksplisit verify/download/run official Playwright runner Microsoft Container Registry. Tidak memakai Docker host install/apt atau mengubah candidate paket frontend.

- Sumber docs resmi: https://playwright.dev/docs/docker menyatakan image membundel browser+OS dependencies, package npm proyek tetap terpisah dan versi harus cocok. Tag `mcr.microsoft.com/playwright:v1.66.0-noble` metadata diverifikasi: OCI index digest `sha256:34fd38488e4367bb217f88795119f8f07eb2822ee8684d7f24d3430945319bbe`; platform Linux/amd64 manifest `sha256:53d5d5e3cd8179ce4918b00797931f5bc2c4ea4963349bef423e6d43628308e9`. Body SHA256 diverifikasi sebelum pull; compressed layers999022900 byte (~953MiB), bukan total expanded filesystem.
- Pull exact digest berhasil exit0. Runner offline `--network none`, memory1536MiB/2CPU/shm256MiB (shared memory termasuk cgroup), tanpa port/socket/home mount. Mount hanya workspace uji. Runtime Node26.15.0 dan Playwright package1.66.0 output terverifikasi.
- `npm run test:e2e` exit0 **LocalPageSmoke 1 passed (4.6s)**: browser membuka fixture nyata, heading watermark benar, output decimal string90000.0000 tampil, klik Counter0 menjadi Counter1. Log ignored `logs/mcr-browser-proof.log`, OFFICIAL_RUNNER_EXIT0.
- Ini browser compatibility/page probe, **bukan** clinical journey, keyboard/accessibility lengkap, login atau Query server-state behavior. Tidak mengunjungi URL luar; root container default Chromium sandbox bukan isolasi untuk untrusted browsing—hanya fixture lokal tepercaya. Browser build/source berasal official image; artifact lengkap tidak dipublikasikan.
- --rm runner selesai; cleanup diverifikasi via label filter sesudahnya. Tidak ada DB/private secret dibuat. Image cache official runner dibiarkan (shared cache), no global prune. Batas2GiB/4CPU/10GiB/30menit dipertahankan; tidak menaikkan resources atau memberi izin deploy.

**Ruling:** image Node tidak diubah; dedicated official runner dipilih setelah izin sumber/digest, sebab missing OS browser libraries adalah masalah runner, bukan fungsi halaman. Biaya: satu image cache besar tambahan, tidak memvalidasi kemampuan browser pada image Node minimal. C00 masih PARTIAL karena guard ownership/numeric edge/error-cause coverage yang dicatat sebelumnya belum lengkap.

## File dan next gate

Hanya dokumen scope diperbarui dengan penerimaan/batas2GiB dan laporan ini dibuat; root aplikasi/fixture workspace belum dibuat. No commit/push. C00 belum lolos dan C01 belum ready.

Berikutnya: Redis startup/TLS/ACL/restart sudah fixed pada run diagnosis; lanjut lengkapi ownership/typed persistence/numeric edge probes, OIDC/goose/frontend/scanner yang belum dijalankan. Race enam backend tests sudah lulus serial; kategori lain belum. Izin image sudah diberikan dan direct mode sudah dipakai; jangan meminta persetujuan sumber yang sama berulang sebagai pengganti diagnosis. Run/deadline/resource lanjutan tetap perlu dipastikan sesuai batas pengguna; C00 belum lolos, tidak lanjut C01 atau commit/push otomatis.
