# C01 foundation progress

Task: C01 awal / T00, FR-15, NFR-05. Branch master diotorisasi eksplisit pengguna pada 2026-12-16 untuk pekerjaan ini saja; tidak ada commit/push. Perubahan dokumen C00 yang sudah ada tetap dipertahankan.

## Gate terbatas C00

Pengguna menerima rencana review akhir C00 dan mulai C01 foundation terbatas. Evidence pada research/c00-smoke-results.md cukup untuk toolchain/driver/frontend compatibility minimum; **bukan full C00/G0/P1 PASS**. Numeric/business command edge tests tetap gate sebelum C03/C04 persistence bisnis. OIDC callback/session/CSRF tetap C02; worker/SSE/Redis app replay tetap child terkait. Ownership guard independent wajib sebelum reset/write integration test aplikasi; C01 awal tidak mengakses/write/reset DB actual.

Ruling: mulai entry point, HTTP lifecycle/health dan pool config tanpa menunggu acceptance seluruh bisnis; gap terkait feature tidak dianggap lulus. Biaya: tidak boleh menjalankan integration destructive/reset atau mengklaim foundation C01 penuh selesai sebelum guard/CI/frontend lengkap.

## File implementasi awal

- go.mod/go.sum: satu module clinixera, Go1.27.5, pgx/v5 v5.13.0 serta indirect dependencies terpin.
- cmd/simrs/main.go: signal lifecycle, bind loopback default, env config tanpa mencetak secret.
- internal/app/server.go/server_test.go: live/readiness, method guard, no-store, body/header bound, panic response redaction, bounded shutdown dan worker lifecycle.
- internal/platform/postgres/pool.go/pool_test.go: bounded lazy pool, no DSN detail pada parse/open errors; readiness tidak menganggap DB absent sebagai ready.
- ops/development.md: run/verify/config serta batas implementasi.

Tidak menambah dependency decimal/Redis/OIDC yang belum dipakai atau folder domain kosong. Tidak mempromosikan smoke policy/test stub ke runtime aplikasi.

## Verifikasi aktual

RED app: health handlers404, oversized body200, timeouts/lifecycle belum ada; assertions gagal sebelum implementasi. RED pool: max connection config unbounded, lazy open not implemented. Kegagalan compile/environment tidak dipakai sebagai RED.

GREEN final Linux cached container: `go test -p 1 -race -count=1 -v ./...` exit0, 13 app tests + 3 pool tests PASS; `go vet -p1 ./...`, build cmd/simrs ke/tmp dan go mod verify exit0/all modules verified. No actual DB service, no destructive write/reset. Format gofmt dijalankan.

SSE test hanya memeriksa server tidak punya global write timeout dan header/idle/header-size limits; **belum uji streaming SSE actual**. Worker hook tested cancel dan error, concrete dispatcher belum dibuat. Tidak ada clinical/financial acceptance terpenuhi dari suite ini.

## Review dan perbaikan

Review backend independen menemukan dua P2: body read belum timeout dan cancellation worker dapat menjadi error tergantung branch select. Body deadline test RED lalu diberi server ReadTimeout10detik (tidak global WriteTimeout), real TCP withheld-body test GREEN. Cancellation scheduler test sendiri sempat PASS (tidak diklaim reproducer); helper deterministic TestWorkerResultCancellation RED lalu parent-triggered cancellation dinormalisasi tanpa menyembunyikan worker failure. Final16 tests/race/vet/build/module verify GREEN. Reviewer tidak menjalankan suite target dirty; bukti actual dari container controller. Tidak ada minor deferred dari review.

Ruling: initial C01 tanpa mutation/reset/integration DB actual sehingga ownership guard masih wajib sebelum child integration write, bukan dipalsukan sebagai complete. Biaya: C01 penuh belum DONE. Worker noncooperative masih dibatasi shutdown timeout5detik; goroutine yang menolak context tidak dapat dipaksa aman oleh Go, concrete worker tetap perlu lifecycle tests.

## Frontend C01

Mode antislop DURING dipilih eksplisit pengguna (session only). Draft visual tanpa brand final: halaman status developer Clinixera, ENERGY1/RHYTHM1/MOTION1; bukan deliverable brand klinis. System sans untuk status mudah dibaca tanpa fetch font, Georgia untuk wordmark/headline memberi identitas teks tanpa logo baru. Latar terang untuk inspeksi status development, accent teal hanya tindakan refresh; layout satu kolom karena hanya satu job, whitespace memisahkan status aktual dan batas penggunaan. Tidak ada card-grid/KPI/menu palsu/ilustrasi/shadow/glow/animation. Fixed light draft untuk scope developer ini, bukan keputusan tema UI klinis.

File web/package.json/lock,tsconfig,vite.config,index.html,src/main.tsx/App.tsx/health.ts/health.test.ts/styles.css/vite-env.d.ts,playwright.config dan e2e/foundation.spec.ts dibuat. Hanya React/DOM runtime; Query tidak ditambahkan karena health sekali-per-click cukup fetch native. Semua dev deps exact versi yang sudah smoke. npm install/ci lifecycle scripts off, lock terpin; typecheck CSS import diperbaiki dengan vite/client declaration.

RED dua success cases health client melempar not implemented; setelah minimum fetch/response validation4 unit PASS. Windows output wrapper sempat UnicodeDecode/EncodeError, tidak dianggap tes RED; output UTF8 diperbaiki. Unit command awal sempat memungut Playwright specs (gagal suite), script dibatasi `vitest run src`; rerun4 unit green. Build awal gagal deklarasi side-effect CSS, ditambahkan vite-env, strict build green.

Final npm test/build/test:e2e exit0 di official MCR1.66 runner cached, network none/memory1536MiB2CPU, backend binary Go berjalan di container sama lalu dihentikan via PID trap. Lima browser tests PASS: empty→loading→live/not_ready→ready→network error, keyboard refresh/focus, duplicate check guard, timeout→retryable error, real Go backend live/not_ready tanpa database, mobile320px/200%font zoom tanpa overflow/focus/tap-target>=44px. Empat unit success/payload mismatch/network rejection PASS. React scoped review tidak menemukan actionable issue; timeout/browser tambahan dijalankan sesudah review; unmount explicit test belum ada.

### Delivery gate antislop (draft foundation only)

- Hard Gate PASS: R02 no emdash pada web copy; R03 mobile320/200%font no overflow browser; R17/18/36/38 tidak statistik/testimoni/claim fabricated; R23 wordmark teks tanpa asset; R24 satu anchor status nyata; R25 token text/background/button contrast dibuktikan pemeriksaan lokal; R26 button refresh betul-betul request health; R27 empty/loading/result/error dan timeout tested; R28 no FAQ; R32 keyboard/focus browser; R33 CSS ditulis langsung, no script patch; R34 no theme toggle; R35 build+5 browser pass; R37 visible draft without final brand; R39 lang/title/main/header/footer, accessible anchor/button/status and disabled behavior; R40 no media/external scripts/performance claims, min-height result reserved.
- Purpose Gate PASS: tidak gradients/icons/grid/glass/shadow/glow/illustration/animations; typography dan accent/layout reasons di atas, tidak clone produk.
- Liveliness PASS within honest draft: dials1/1/1, headline/status satu focal point, ruang struktur, teal action accent, serif wordmark/headline motif yang sama. No final brand claim.
- Craft/Quality PASS draft: controls native berfungsi, label tindakan khusus, status dari server bukan marketing, scoped palette/light decision explicit, no fake module nav. Field performance/production WCAG/screenreader belum diukur/disahkan; tidak disebut compliance.

## Belum selesai

- [Selesai scope awal] Frontend React health page,4 unit client tests/build dan5 browser cases termasuk backend real tanpa database PASS; scope detail di bawah. Bukan UI klinis final.
- [Dibuat dan lokal verified] Independent disposable fixture guard+integration denial/cleanup; detail di bawah. Tidak untuk arbitrary DB atau produksi.
- [Dibuat, remote NOT RUN] CI pinned unit/race/integration/frontend/browser/vuln workflow. Clean checkout GitHub Actions green belum terbukti sampai workflow dieksekusi; scan aplikasi terpin masih gate workflow.
- Full request/SSE timeout/error handling dan lifecycle edge review; tidak menandai T00/C01 penuh selesai.
- Tidak ada commit/push/deploy produksi atau penggunaan data nyata.
