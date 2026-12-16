# C00 disposable smoke Implementation Plan

> **For agentic workers:** gunakan superpowers:executing-plans setelah persetujuan scope dan pelaksanaan. Checkbox adalah bukti, bukan perkiraan.

**Goal:** membuktikan kandidat runtime/driver/tooling dan kontrak desimal minimum pada environment disposable; bukan membangun C01 atau journey bisnis.

**Architecture:** workspace smoke terpisah dari aplikasi, Go module dan frontend fixture sendiri; PostgreSQL/Redis serta runner Linux terisolasi dalam container lokal. Tidak ada schema pasien atau koneksi legacy/vendor.

**Tech Stack:** kandidat dan kontrak pada [matrix C00](../../research/p1-compatibility.md); PostgreSQL19, Redis8 AGPLv3 development-only, Go/net/http/pgx/decimal, React19/TypeScript/Vite/Vitest/Playwright.

**Spec:** [constitution](../constitution.md), [parent spec](../spec.md), [P1 spec](spec.md), [child plan](plan.md).

Status: **PELAKSANAAN MINIMUM DISETUJUI pengguna pada 2026-12-15; belum hasil test**. Persetujuan atas pertanyaan terakhir mencakup workspace/kode smoke, download artefak, pengujian disposable bertahap dan cleanup resource milik run, tanpa software host/commit/push. Anggaran terbaru maksimum2GiB RAM container aggregate,4CPU,10GiB unduhan/cache baru,30menit; backend dahulu lalu frontend/browser. Mulai run 2026-12-15T08:42:14Z, deadline09:12:14Z. Branch `docs/p1-compatibility` tetap digunakan. C00/C01 belum lulus/ready.

## Global Constraints

- Synthetic/disposable saja, tidak membaca credentials/DB legacy/PHI. Tidak mengubah source legacy, konfigurasi host, PATH, package global, Docker daemon, firewall atau layanan yang sudah ada.
- Tidak membuat root go.mod, web/, cmd/simrs, kontrak API aplikasi atau migrations aplikasi. Semua kode smoke hanya workspace di bawah. Tidak mengklaim smoke sebagai TDD aplikasi atau kode siap produksi.
- Dependensi/image exact dan digest/checksum ditinjau sebelum download; metadata lalu artefak, bukan tag latest. Perubahan kandidat besar atau fallback PostgreSQL18 perlu keputusan terpisah, bukan auto-upgrade/downgrade.
- Source/library/image dari luar dianggap untrusted. Unduhan mentah/archive masing-masing direktori kosong baru; runner/build scripts buatan sendiri tetap terpisah, jangan menjalankan interpreter dari direktori arsip belum dipercaya. Jangan mengeksekusi curl-pipe-shell.
- Redis AGPLv3, tanpa modifikasi/proses terpisah, development lokal; notices artefak dicatat. Tidak memilih lisensi source aplikasi atau mempublikasikan image.
- Tidak commit/push, install software host, deploy publik, panggil sandbox vendor atau mengirim source/dataset ke registry. Registry hanya menerima request paket publik generik; tidak upload telemetry/source.

## Review Focus

1. Salah endpoint/volume terhapus: resource ownership/run-ID/allowlist diperiksa sebelum write/cleanup (SMK-01).
2. Numeric dibulatkan sebelum validation atau melalui float: API lexical check dan direct DB CHECK keduanya diuji (SMK-03/04).
3. Instalasi menjalankan script paket tanpa review: lifecycle scripts off dahulu, allowance exact jika diperlukan dan disetujui (SMK-00/07).
4. Gate C00 bergantung aplikasi yang belum boleh dibuat: adapter-level smoke dipisah dari acceptance C02–C15 (§6).
5. Service/secret tertinggal saat gagal: deadline, scoped cleanup dan laporan residual resource (SMK-08).

## 1. Batas izin yang diminta untuk pelaksanaan nanti

| Aksi | Target/batas |
|---|---|
| Preflight read-only | Status Git, executable Docker/Compose dan versi/daemon/platform/resources; tidak memulai/install Docker/WSL sendiri |
| Membuat file smoke | Hanya allowlist §2; dokumen matrix/hasil diperbarui; .gitignore satu entri workspace bila belum ada |
| Download | Image resmi toolchain Go1.27.5, Node26.15.0, PostgreSQL19.0, Redis8.12.2; paket kandidat §3 dan transitive, browser Chromium Playwright1.66.0. Seluruh digest/arsip harus di-resolve/review sebelum eksekusi |
| Menjalankan kode | Kode smoke milik sesi dan package build/test yang dipin di container terisolasi; bukan aplikasi/skrip legacy |
| Menjalankan service | PostgreSQL, Redis, runner dan server fixture lokal, resource baru berlabel run-ID; maksimal4CPU/2GiB RAM container aggregate dan10GiB unduhan/cache baru, timeout30menit; backend dan frontend/browser bergantian. Jika tidak cukup, stop dan minta scope baru |
| Write/reset DB | Hanya DB/container baru sesi ini; role bootstrap scoped dan role app terpisah. Tidak menerima DSN dari environment pengguna/legacy |
| Cleanup | Stop/remove hanya container/network/volume/binary/temp credential yang dibuat run ini dan ID-nya dicatat; tanpa global prune/flush, tanpa hapus cache/image bersama |

Anggaran di atas **usulan**, bukan resource host yang sudah diperiksa. Tool/daemon tidak tersedia, port bentrok, digest tidak ada atau anggaran lewat: laporkan blocker, jangan install/menutup proses lain/mengganti versi diam-diam.

## 2. File exact dan tanggung jawab

Workspace baru: `research/.c00-smoke/<run-id>/`, run-id bentuk `c00-YYYYMMDDTHHMMSSZ-<random>` server-generated dan ditolak jika path sudah ada. Path file di bawah relatif workspace; tidak memakai template run-id sebagai path literal.

| File/direktori | Tujuan |
|---|---|
| `compose.yaml` | Services/resources/volumes/private network scoped run-ID; image digest verified |
| `artifacts.json` | Versi, sumber, resolved digest/integrity, platform, license/notices; tanpa credentials |
| `go.mod`, `go.sum` | Module smoke independen; tidak mengubah module aplikasi |
| `decimal.go`, `decimal_test.go` | Parser/canonical codec dan arithmetic contract smoke |
| `guard_test.go`, `postgres_test.go`, `redis_test.go`, `oidc_test.go` | Tes SMK-01–06; test names §4, tanpa data pasien |
| `migrations/00001_probe.sql` | Table/domain numeric/date probe dan migration smoke, bukan schema bisnis |
| `frontend/package.json`, `frontend/package-lock.json`, `frontend/tsconfig.json`, `frontend/vite.config.ts`, `frontend/index.html`, `frontend/src/main.tsx`, `frontend/src/main.test.tsx`, `frontend/e2e/smoke.spec.ts`, `frontend/playwright.config.ts` | Halaman counter/string decimal sintetis minimum; typecheck/build/unit/browser probe |
| `private/` | Secret/certificate sementara, permission restricted, tidak di-log/commit; hapus seusai run |
| `downloads/`, `tools/`, `logs/` | Artefak mentah per subdir kosong; CLI goose binary scoped; log teredaksi/tanpa DSN/token |

File persisten di repo: `research/c00-smoke-results.md` (record test/exit/status/residual resources), update `research/p1-compatibility.md`, `research/decisions.md`, `specs/p1-journey/plan.md`; `.gitignore` tambah hanya `research/.c00-smoke/` setelah Read. Jangan masukkan log mentah, dependencies, secret, image, compiled binary atau node_modules ke Git. Tidak membuat semua file sekarang.

## 3. Kandidat download dan jaringan

Kandidat untuk persetujuan awal, **bukan pin final**: Go1.27.5, pgx5.13.0, decimal1.6.0, go-redis9.24.1, go-oidc3.22.0, oauth2v0.38.0, uuid1.6.0; gooseCLI3.30.2 di tool graph terpisah. React/ReactDOM19.3.0, TypeScript7.0.2, Vite8.4.2, plugin-react6.3.1, Query5.108.7, Vitest5.1.2, Playwright1.66.0. React types dan plugin/testing peer/transitive exact belum diselesaikan; metadata-only lock review sebelum install. Optional React Compiler/Babel peers tidak ditambahkan tanpa kebutuhan.

SMK-00 harus recheck metadata, paket/platform/artefak, integrity/sumdb dan license graph sebelum execute. Jika kandidat tidak tersedia/tidak cocok, hasil BLOCKED/FAIL; tidak mengarang checksum atau memakai tag latest sebagai fallback. Pinned govulncheck/tool version juga harus ditetapkan sebelum download.

Download tahap terbatas ke upstream/registry resmi Go proxy/sumdb, npm registry, Docker Official Images registry dan browser distribution resmi Playwright. Recheck docs resmi bila API/command baru diperlukan. Registry mirror pihak lain, redirect host tidak dikenali atau package lifecycle script yang tidak diharapkan memerlukan review/izin, bukan bypass. Package install awal lifecycle scripts dinonaktifkan; build hook/native binary yang diperlukan diverifikasi dan disetujui secara spesifik sebelum dijalankan.

Runtime PostgreSQL/Redis tidak publish port host; runner pada network internal private, tanpa internet. Tidak mount Docker socket/source legacy/home pengguna ke container. Docker orchestration dan stop/restart dilakukan host runner pada **ID resource milik run**, bukan dari container dengan socket. App-like fixture hanya bind loopback jika browser host dipilih; lebih sederhana browser di runner network sama. Internet hanya saat tahap download terkontrol; jangan menjanjikan isolation bila proxy/runner tak dapat dibatasi.

Secrets acak baru per run, tidak fixed dalam dokumen/CLI/history/log; konfigurasi private runtime. PostgreSQL TLS dengan CA uji dan hostname verified; Redis TLS+ACL scope probe keys. Tidak menonaktifkan certificate validation untuk meloloskan smoke.

## 4. Smoke minimum dan test oracle

Test files §2 dibuat **setelah** izin. Nama test target, semuanya NOT RUN. Unit parser menggunakan tes gagal perilaku, lalu minimum implementation dan green; connection/tool hilang bukan bukti RED. Backend service probes adalah compatibility tests, bukan pura-pura TDD implementasi library vendor.

| ID / file / test | Assertion minimum untuk C00 |
|---|---|
| SMK-00 / artifacts.json | Exact metadata/checksum/license/OS tersedia; Go/Node/module/frontend graph dapat di-resolve dalam workspace, tidak root. Integrity diverifikasi saat download; jangan menyamakan metadata SRI dengan actual checksum |
| SMK-01 / guard_test.go / `TestDisposableIdentityGuard` | Flag saja/marker saja/wrong endpoint/wrong run-ID ditolak **sebelum write**; DB identity, private network/resource IDs dan marker benar diterima. Negative case memakai in-memory guard input atau resource probe scoped, tidak menghubungi DB arbitrer |
| SMK-02 / postgres_test.go / `TestPostgresMigrationAndRollback` | pgx connect ke major19 yang exact, TLS validation, goose forward probe migration; app role tak boleh DDL; tx insert dua probe lalu error rollback nol, commit dua tetap ada; bounded pool/context cancellation cleanup |
| SMK-03 / decimal_test.go / `TestStrictDecimalContract` | JSON number/exponent/space/plus/leading zero/nonfinite/null nonnullable ditolak; uang scale5 termasuk90000.00000 ditolak, qty scale7 termasuk1.0000000 ditolak; negativezero canonical0; positive-only field reject0/negative; 90000/90000.0/90000.0000 fingerprint decimal sama, ID0001 tidak berubah |
| SMK-04 / postgres_test.go / `TestNumericTextRoundTrip` | Bind string parameter typed text lalu cast numeric; scan numeric::text exact; max money±9999999999999999.9999 dan qty±99999999999999.999999 roundtrip. Direct DB write nonfinite/overflow/excess scale ditolak CHECK, bukan rounded. API grammar dan DB numeric semantics berbeda (DB tidak perlu memeriksa whitespace string asal). Arithmetic0.1+0.2=0.3,75000+3×5000=90000,10−3=7; excess nonzero result reject tanpa rounding; null/false/true/date/offset roundtrip |
| SMK-05 / redis_test.go / `TestRedisTLSACLAndReconnect` | Redis8.12.2/go-redis connect TLS/ACL, set/get namespace run-id dan TTL expiry; wrong credential/certificate denied; PubSub disconnect/restart dilaporkan dan fresh authoritative PostgreSQL probe tetap ada. Tidak mengklaim app fallback/cursor replay sudah dibuat |
| SMK-06 / oidc_test.go / `TestOIDCLocalIssuerContract` | go-oidc+oauth2 local issuer synthetic token: valid signature/issuer/audience/expiry verify, mismatch/signature salah/expired ditolak. Library PKCE parameter construction smoke; **bukan** bukti BFF state/nonce/session/CSRF lengkap |
| SMK-07 / frontend tests / `DecimalStringProbe`, `LocalPageSmoke` | React19/DOM/Query typecheck dengan TS candidate, Vite production build, Vitest counter/string fixedscale dan browser Chromium load fixture. UI menampilkan decimal sebagai string tanpa Number untuk arithmetic; bukan E2E journey/keyboard clinical |
| SMK-08 / results | Record perintah/exit/stdout ringkas, artifact graph/digest/OS, hasil cleanup; tidak ada secret/PHI. Hapus scoped credential dan stop semua service milik run, catat jika gagal/residual |

Bootstrap marker: fresh DB/container resource ID ditentukan host orchestrator yang membuatnya, kemudian bootstrap role menulis marker ke DB baru tersebut. Jalur bootstrap hanya untuk resource baru yang dicatat, **bukan** izin menanam marker di DB existing untuk membuatnya tampak disposable. Semua reset/re-run setelahnya harus melewati SMK-01. Runner tidak memakai environment DSN umum untuk fallback.

## 5. Tahap pelaksanaan yang akan diminta izin

- [ ] **A. Preflight + manifest:** read-only tool/resources check; resolve/review exact artifact/license/peer graph, anggaran dan daftar baru run. Docker/WSL tidak tersedia: STOP, jangan install host software.
- [ ] **B. Workspace/test:** buat file scope §2 dalam folder baru; parser tests RED→GREEN; tidak mengeksekusi kode dari arsip mentah atau membuat package aplikasi.
- [ ] **C. Download/run:** pull image verified digest dan install dependencies di workspace/container; build tools sesuai izin lifecycle spesifik; service scoped/TLS/ACL lalu SMK-01–07. Deadline/budget enforced, no global reset.
- [ ] **D. Cleanup/report:** stop/delete scoped resource + secret setelah inventory dicek, simpan hasil teredaksi; update matrix sebagai PASS/FAIL/BLOCKED per check. Temp source/cache tetap tidak di-commit; cleanup tambahan di luar owned resource meminta izin.

Target perintah setelah tooling tersedia (runner cwd workspace; bukan instruksi menjalankan sekarang): `go test -v ./...`, `go test -race ./...` pada runner Linux dengan race toolchain, `go vet ./...`, `go mod verify`; frontend `npm ci` dengan lifecycle dibatasi sebagaimana §3, typecheck/build/unit/browser dari scripts yang didefinisikan saat B. goose CLI hanya probe migrations. Jangan menganggap `go test` tanpa assertions semua test ran; expected result menunjukkan nama/subcase dan jumlah >0, exit0 semua checks required. Failure atau skip kategori wajib membuat gate minimum belum lolos.

Tidak perlu menjalankan Redis flush global, Docker prune, kill proses lain, production migrations atau schema business. Tidak menjanjikan total download/runtime pasti cukup sebelum preflight; anggaran terlampaui adalah blocker, bukan izin menghabiskan resource lebih besar.

## 6. Memisahkan C00 minimum dari full application acceptance

**Klarifikasi gate diterima pengguna untuk pelaksanaan minimum ini (2026-12-15):** matrix COMP-01–08 adalah target verifikasi program lintas child, bukan seluruhnya prasyarat C01. Jika seluruh full app tests dituntut pada C00, timbul cycle: C01 belum boleh dibuat tetapi C00 menuntut BFF/worker/SSE/app fallback/normal SYN boundary. Scope SMK minimum hanya engine/library/toolchain/codec probes di workspace terpisah.

| Matrix / bagian luas | C00 minimum | Tetap wajib pada child setelah foundation |
|---|---|---|
| COMP-01/02/03/04 | Graph/build/scanner, pgx/goose TLS/tx, exact numeric/date serialization probes | Actual app lifecycle, commands/idempotency/version/schema features C01–C12 |
| COMP-05 | Redis TLS/ACL, cache primitives/reconnect, PostgreSQL probe unchanged | Bounded app fallback, SSE replay/cursor/lost invalidation, worker business correctness C14/T17 |
| COMP-06 | Local OIDC token verification, oauth2 library interoperability | BFF state/nonce/PKCE callback/session crypto/revocation/CSRF C02; bukan membuat authorization server sendiri |
| COMP-07 | Minimal frontend types/build/unit/browser fixture | Operator workflow, accessibility, PHI-cache controls C15 |
| COMP-08 | Artifact checksum/license/digest and tool provenance | Actual cmd/simrs normal build excludes SYN harness C07/C08/C15; tidak mengarang normal binary saat C00 |

C00 minimum dapat diberi hasil **PASS COMPATIBILITY PROBE** hanya setelah SMK-00–08 lulus dan pengguna menerima scope gate yang diperjelas ini. Itu memberi dasar menyusun/menyetujui C01, **bukan izin otomatis implementasi C01**. Outstanding full checks tetap tercatat PARTIAL/PENDING pada matrix/traceability; tidak mengubah 116 AC records menjadi accepted. Jika klarifikasi ini belum diterima, C00 tetap partial menurut gate lama; tidak mengganti aturan induk secara diam-diam.

Tidak ada source DB/clinical policy/remote vendor/renderer/production license clearances dianggap selesai. Major stack tidak berubah. Prototype-only license/precision keputusan diterima sebelumnya tetap berlaku; semua runtime checks belum dijalankan.

## 7. Handoff dan persetujuan yang dibutuhkan

Pelaksanaan A dimulai setelah persetujuan; hasil aktual di [smoke results](../../research/c00-smoke-results.md). Dua run awal blocked permission; run setelah auto mode keluar mencapai empat tes backend PASS/satu Redis FAIL, module verify PASS. Workspace smoke dibuat; runtime Go/PostgreSQL/Redis versions verified. Run terakhir dihentikan sebelum deadline, service/network/secret run dibersihkan. OIDC/goose/frontend/race/scanner belum dijalankan dan review mencatat coverage/false-positive limitations. Lihat residual code/cache serta hasil partial di laporan; tidak mengklaim C00 lulus.

Persetujuan rencana A–D dan batas baru telah diberikan pengguna. Namun permission tool menolak run image eksternal tanpa persetujuan yang menyebut sumber exact; diperlukan izin sumber image/digest pada laporan sebelum pelaksanaan lanjut. Penerimaan rencana tidak mengizinkan bypass denial atau perubahan permission settings. Scope tetap: workspace/kode smoke/dokumen, download dan service/tests lokal sesuai anggaran, cleanup hanya resource/credential **milik run ini saja**. Instalasi Docker/WSL/software host atau perubahan di luar scope tidak termasuk. Tidak commit/push.
