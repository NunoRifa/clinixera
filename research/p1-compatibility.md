# P1 compatibility — C00

Tanggal observasi: 2026-12-13. Branch diotorisasi pengguna: `docs/p1-compatibility`, dibuat dari master `0a4901a`. Status: **DOCUMENT LOOKUP PARTIAL; C00 BELUM LOLOS / C01 BELUM READY**.

Baseline: [constitution](../specs/constitution.md), [spec §4](../specs/spec.md#4-arsitektur-dan-stack-target), [child plan C00](../specs/p1-journey/plan.md#c00--compatibility-dan-precision-sebelum-bootstrap). Requirements: D02/D05, NFR-05, FR-15; mendukung AC-P1-14 dan invariant uang/stok, bukan acceptance bisnis yang sudah lulus.

## 1. Cakupan bukti dan metode

**CONFIRMED:** pengguna mengizinkan branch baru dan melanjutkan C00. Scope yang dibahas adalah lookup resmi/dokumen; bukan instalasi, scaffold, menjalankan DB, smoke runtime, migrasi, panggilan vendor, commit atau push.

**OBSERVED:** working tree bersih sebelum branch dibuat; HEAD master aktual `0a4901a` berbeda dari hash commit sesi terdahulu. Tidak menulis ulang history atau menganggap hash lama masih HEAD. Tidak mengubah legacy.

Public URL resmi dibaca melalui WebFetch dengan pertanyaan generik (versi/requirement/lisensi), tanpa source atau metadata privat proyek. Context7 awalnya belum terautentikasi; setelah notifikasi tool tersedia, dua percobaan discovery tool mengembalikan `No matching deferred tools found`, sehingga tidak ada query Context7 yang berhasil. Bukti berikut berasal dari halaman resmi langsung, **bukan** Context7 atau dependency resolver/test lokal.

WebFetch mengekstrak konten halaman; responsnya bukan lockfile, signature artefak, manifest registry lengkap atau bukti kompatibilitas runtime. Tanggal GitHub yang hanya menampilkan bulan/hari/jam tidak diberi tahun buatan. `latest` adalah observasi mutable, bukan pin. Konflik antarsumber ditandai BLOCKED, tidak dipilih diam-diam.

Label:
- **OBSERVED-DOC:** tercantum di sumber resmi yang dibaca.
- **PROPOSED-CANDIDATE:** kandidat kombinasi uji, belum disetujui/dipin.
- **UNKNOWN/NOT RUN:** belum diverifikasi atau belum dijalankan.

## 2. Kandidat runtime dan frontend

Semua nomor exact di tabel adalah kandidat observasi, **belum pin yang lolos compatibility**.

| Komponen | Observasi sumber resmi | Penilaian C00 / langkah lanjut |
|---|---|---|
| Go | S01 menampilkan Go **1.27.5**, rilis 2026-12-08; seri lain 1.26.12. Support setiap major sampai dua major lebih baru tersedia | PROPOSED-CANDIDATE 1.27.5. Memenuhi minimum Go yang dibaca dari pgx/go-redis/goose/OIDC/oauth2; resolver/build/race belum dijalankan |
| PostgreSQL | S02 menampilkan **19.0**, supported, first release 2026-11-19, final 2031-11-19; 18.7 supported sampai 2030-11-14. Rekomendasi current minor untuk major yang dipakai | PROPOSED-CANDIDATE 19.0 sesuai major baseline. Tidak mengaktifkan fallback18 tanpa ADR; pgx/backup/migration/report major19 tetap perlu smoke |
| Redis server | S03 menampilkan latest **8.12.2**, tanggal `08 Dec 07:23` tanpa tahun eksplisit. Release page bukan bukti lifecycle/EOL | PROPOSED-CANDIDATE 8.12.2. go-redis menyebut 8.12 dalam daftar dukungan/CI, bukan hasil test proyek ini. TLS/ACL/fallback/memory/restart belum diuji |
| Node.js tooling | S04 menampilkan latest LTS **26.15.0**, updated2026-12-07; 24.24.0/22.24.0 juga LTS. Halaman ini tidak membedakan fase active/maintenance untuk setiap row | PROPOSED-CANDIDATE 26.15.0 untuk build/test frontend saja; bukan backend. Verifikasi phase/EOL exact sebelum pin image |
| React/ReactDOM | S05 menampilkan stable **19.3.0**, tanggal2026-09-09 | PROPOSED-CANDIDATE kedua paket versi identik 19.3.0; peer types/plugin runtime belum di-resolve |
| Vite | S06 guide dan tagged manifest8.4.2 menampilkan **8.4.2**; engines `^20.19.0 || >=22.12.0`; MIT | PROPOSED-CANDIDATE8.4.2, Node26 berada dalam range dokumen. React plugin exact/peer requirements belum dibaca; app build belum diuji |
| TypeScript | S07 awal release7.0.2 vs root manifest6.0.0; follow-up S22 menemukan release merujuk `microsoft/typescript-go` tag `typescript/v7.0.2`. Registry npm exact `typescript@7.0.2`: engines>=16.20.0, Apache-2.0, dist integrity tersedia | Konflik dokumentasi dijelaskan oleh perbedaan source-root dan published package. PROPOSED-CANDIDATE7.0.2 memakai metadata paket npm, bukan root manifest. Tarball/SRI/native platform/install/typecheck belum diverifikasi; bukan pin final |
| TanStack React Query | S08 release2026-12-08 menyebut **@tanstack/react-query5.108.7**; install docs menyebut React18+ | PROPOSED-CANDIDATE5.108.7. Versi paket TanStack lain berbeda, jangan samakan seluruh paket. TypeScript floor/license artifact dan browser in-memory/logout scope reset belum diuji |
| Vitest | S09 latest/guide **5.1.2**, Node>=22.12, Vite>=6.4.0 | PROPOSED-CANDIDATE5.1.2, range dokumen mencakup kandidat Node26/Vite8; peer resolution/React tests belum dijalankan |
| Playwright | S10 latest **1.66.0**, tanggal `10 Dec20:33` tanpa tahun eksplisit; intro mendukung Node22/24/26 terbaru; Windows11+, Linux Debian12/13 atau Ubuntu22.04/24.04/26.04 | PROPOSED-CANDIDATE1.66.0. Browser binaries/OS deps tidak diunduh; Linux race/E2E CI runner belum ditetapkan/dibuktikan. Tidak menganggap Windows native Redis service tersedia |

Tidak ada package-lock/go.sum/container digest baru. React tetap major19; pilihan TS/plugin/Node exact perlu dependency graph nyata setelah izin smoke. Tidak mengklaim kombinasi ini sudah kompatibel hanya karena ranges beririsan.

## 3. Dependency Go dan tooling

| Komponen | Observasi sumber resmi | Status kandidat / gap |
|---|---|---|
| pgx/v5 | S11 README: Go>=1.25/PostgreSQL>=14, MIT; follow-up S23 GitHub latest release5.11.0, tetapi tag5.12.0/5.13.0 tersedia dan Go proxy latest/module5.13.0. GitHub API release5.12/5.13 memberi404: tag/module ada tanpa Release object | Konflik latest dijelaskan oleh beda metadata GitHub Releases dan Go module tags; WebFetch awal yang menyebut release page5.12 bukan bukti Release object. PROPOSED-CANDIDATE app5.13.0, goose CLI3.30.2 memiliki graph sendiri pgx5.12.0; graph/checksum/build/smoke masih NOT RUN. PG>=14 bukan bukti perilaku PG19 teruji |
| goose/v3 CLI | S12 latest **v3.30.2**; tagged go.mod go1.26.0, dependency pgx/v5 **v5.12.0**. README dialect postgres, MIT | PROPOSED-CANDIDATE CLI3.30.2 terpisah app module; install/build belum. Tidak menurunkan pgx dependency CLI dengan paksa ke v5.11.0. Goose PostgreSQL dialect bukan bukti schema/PG19 semua compatible |
| go-redis/v9 | S13 latest **v9.24.1**; README go.mod minimum go1.26; supported/CI list mencakup Redis8.12, BSD-2-Clause | PROPOSED-CANDIDATE9.24.1; README list/policy berbeda jumlah branch, lifecycle belum dipastikan; actual TLS/cache/timeout/fallback tests belum |
| shopspring/decimal | S14 latest **v1.6.0**, README minimum Go1.10, MIT; addition/subtraction/multiplication exact, inexact division punya precision/rounding yang harus eksplisit; JSON string default | PROPOSED-CANDIDATE1.6.0; cek tagged go.mod/serialization serta global config saat smoke. Jangan mengandalkan default output scale atau global numeric JSON flag; domain codec eksplisit |
| google/uuid | S15 latest **v1.6.0**; repository memiliki version7.go. S24 tagged LICENSE BSD-3-Clause; tagged go.mod hanya module, tanpa go directive | PROPOSED-CANDIDATE1.6.0; UUIDv7 behavior/API/build belum diuji. Ketiadaan go directive bukan bukti minimum runtime berapa pun |
| go-oidc/v3 | S16 latest **v3.22.0**; tagged go.mod go1.25.0, requires oauth2v0.36.0 | PROPOSED-CANDIDATE3.22.0. S24 tagged LICENSE Apache-2.0 diperiksa; transitive graph dan local issuer/token validation flow belum dites |
| oauth2 | S17 pkg.go.dev **v0.38.0**, published2026-11-06, BSD-3-Clause; tagged go.mod go1.26.0 | PROPOSED-CANDIDATE0.38.0 (lebih baru daripada dependency go-oidc). MVS graph/compatibility perlu build; tidak menganggap upgrade transitive otomatis aman |
| OpenTelemetry Go | S18 latest stable API/SDK **v1.48.0**, beberapa experimental versions0.70.0/0.24.0/0.1.1 terpisah | Belum pin: exact exporter/instrumentation module belum dipilih. Jangan samakan stable API version dengan semua contrib/exporter. Minimum Go/license tagged/PHI redaction belum diverifikasi |
| govulncheck | Parent mewajibkan pinned tool | Exact release/minimum Go belum dibaca; tetap UNKNOWN sebelum CI pin, jangan menyatakan vulnerability scan dilakukan |
| go-mssqldb | Hanya legacy/migrator T13 | Tidak diperlukan untuk prototipe P1 tanpa source SQL Server; exact version/licensing/compatibility ditunda sampai task terkait, bukan diinstal sekarang |

Lisensi: observasi MIT/BSD/Apache pada sebagian sumber bukan audit lisensi dependency graph. Sumber tanpa exact license confirmation tetap UNKNOWN, bukan dianggap permissive. Tool CLI goose tidak perlu menjadi runtime bisnis; module graph CLI terpisah masih memerlukan reproducible pin/checksum.

## 4. Redis licensing dan renderer

S19 dan LICENSE.txt pada tag kandidat Redis8.12.2 menyediakan pilihan **RSALv2, SSPLv1, atau AGPLv3**. Redis server tidak otomatis BSD hanya karena go-redis client BSD-2-Clause.

**CONFIRMED pengguna:** pilih **AGPLv3 untuk Redis tanpa modifikasi**, sebagai proses/container terpisah, khusus **development/test lokal P1 dengan data sintetis dan environment disposable**. Referensi persetujuan: pengguna menjawab “ya setuju, catat pilihan lisensi Redis dan perbarui TODO-nya”. Ini pilihan penggunaan development, bukan penetapan lisensi source Clinixera atau penggantian lisensi client go-redis.

Batas keputusan:
- Redis private/lokal, tidak mengekspos endpoint ke publik; belum bundling/distribusi Redis/image produk ke pelanggan, SaaS atau managed Redis untuk pihak lain.
- Saat download nanti, catat artefak exact/digest, LICENSE/notices dan license pilihan; preservasi notices serta penilaian kewajiban artefak tetap wajib. Belum ada artefak diunduh/diinstal pada pencatatan ini.
- **Review ulang sebelum** modifikasi Redis, redistribusi/bundling/image distribusi, deployment rumah sakit atau layanan pihak ketiga/SaaS. Pilihan ini tidak menyatakan model tersebut otomatis boleh/dilarang atau kewajiban source aplikasinya sudah diputuskan.
- Penggunaan proses terpisah bukan jaminan legal bebas kewajiban; AGPL Redis juga bukan keputusan otomatis bahwa semua source Clinixera wajib publik. Penilaian kombinasi/distribusi dan license graph belum selesai; bukan nasihat hukum/legal clearance produksi.
- Tidak mengganti Redis dengan fork/produk lain, memanggil vendor atau memberi izin instalasi lewat keputusan lisensi. Keputusan development Redis selesai; audit dependency/transitive notices dan production review tetap OPEN.

Sumber tambahan yang dibaca sebelum persetujuan: [LICENSE Redis tag8.12.2](https://raw.githubusercontent.com/redis/redis/8.12.2/LICENSE.txt), berisi pilihan dan teks lisensi, serta [teks RSALv2 resmi](https://redis.io/legal/rsalv2-agreement/). Ringkasan perbandingan tidak menggantikan teks hukum; tidak memilih RSAL/SSPL di samping AGPL untuk penggunaan development yang sama.

Renderer Chromium/Gotenberg: parent masih spike D08; versi, license/font/browser dependency dan SSRF/egress limits belum dipilih/dibaca pada C00 ini. C13/production tetap blocked sampai spike/evidence terkait. Tidak menambah renderer hanya untuk membuktikan numeric smoke. Identity provider existing/Keycloak juga opsi belum dipilih; local OIDC test issuer tidak menjadi persetujuan IdP produksi.

## 5. Kontrak precision dan codec prototipe — CONFIRMED desain teknis

Pengguna menyetujui kontrak pada percakapan C00, termasuk penolakan digit pecahan berlebih meskipun seluruh tambahannya nol. Penerimaan ini menutup keputusan desain C00-B05 saja; implementasi/constraint/codec dan smoke COMP-03/04 **NOT STARTED / NOT RUN**. Bukan persetujuan aturan pembulatan rumah sakit, parity migrasi atau closure D02/D05 operasional.

### 5.1 Rentang yang perlu dijaga

Bukti discovery generated source sebelumnya: numeric(18,2) menyisakan16 digit integer; numeric(19,4) hanya15. Maksimum positif:

- source(18,2): `9999999999999999.99`
- usulan lama(19,4): `999999999999999.9999`
- kandidat uang(20,4): `9999999999999999.9999`
- kandidat quantity(20,6): `99999999999999.999999`

Range arithmetic ini dapat diverifikasi Python Decimal; bukan profiling source DB. Numeric(20,4) mencakup contoh rentang(18,2), tetapi tidak membuktikan semua field/agregasi/valuation legacy muat. D02/D05 schema aktual dan aturan bisnis tetap OPEN.

### 5.2 Representasi yang diterima untuk prototipe

**CONFIRMED:** uang maksimum16 digit integer/scale<=4, quantity/faktor konversi maksimum14 digit integer/scale<=6, dengan batas absolut §5.1. Arithmetic `decimal.Decimal`, transport JSON string. PostgreSQL **numeric tanpa typmod, dengan CHECK finite/range/scale eksplisit**; tidak memakai numeric(p,s) untuk membulatkan input sebelum validasi. Constraint DB menjadi penjaga direct write finite/range/scale; grammar JSON tetap trust boundary aplikasi. Null/NOT NULL dan tanda positif/negatif ditetapkan per field. Tidak menambah library adapter decimal atau ORM. Desain diterima; kemampuan runtime/migration/roundtrip belum dibuktikan.

Alasan: S20 PostgreSQL numeric docs menyatakan input numeric(p,s) dibulatkan ke declared scale sebelum overflow check; CHECK scale pada kolom ber-typmod tidak dapat memulihkan pecahan yang sudah dibuang. Parent melarang silent rounding. Alternatif numeric(20,4)/(20,6) hanya layak jika pre-assignment validation seluruh write path dapat dibuktikan; tidak dipilih final di sesi dokumen ini.

- Tolak NaN/Infinity/-Infinity, float JSON number dan nilai nondecimal di trust boundary. DB domain finite bounds/scale menahan direct write invalid juga; nullable punya policy eksplisit, bukan coerce null→0.
- Payment/receipt/invoice positif sesuai resource; compensation/movement reversal bertanda mengikuti kontrak mini-spec. Jangan menerapkan CHECK positif ke semua ledger sehingga reversal gagal.
- Input JSON harus string desimal ASCII dengan bagian integer `0` atau digit1–9 diikuti digit; tanda minus opsional hanya untuk field bertanda, titik desimal opsional dengan1–4 digit pecahan uang atau1–6 digit quantity/factor. Tidak menerima JSON number, exponent/scientific notation, koma/pemisah ribuan, whitespace, plus sign, leading zero integer, `.5`, `1.`, NaN/Infinity atau string kosong. Panjang input dibatasi grammar/range sebelum parsing untuk menghindari alokasi tak berbatas; tidak trim/coerce diam-diam. Nol negatif dinormalisasi menjadi nol; field yang wajib positif tetap menolak nol. Identifier/MRN bukan decimal dan leading zero-nya tetap utuh.
- Pecahan input berlebih **ditolak walau tambahannya nol**: uang `90000.00000` dan quantity `1.0000000` invalid. Validasi lexical scale dilakukan sebelum normalisasi; jangan membulatkan `90000.00001` atau membuang nol input untuk menyamarkan error. Null hanya untuk field nullable; null tidak menjadi0.
- Codec yang diterima: string tervalidasi → `decimal.Decimal`; parameter SQL **text berparameter, cast text ke numeric**; baca kolom numeric sebagai text (`::text`) → parse exact decimal dan validasi bound/scale. Tidak interpolasi SQL; tidak melewati float/Float64Value; tidak memakai direct shopspring-to-pgx native codec atau pgtype.Numeric sebagai alternatif kedua. SQL shape/parameter typing exact dibuktikan COMP-03/04 sebelum dianggap bekerja.
- Output JSON uang fixed4 dan quantity/factor fixed6, setelah nilai terbukti dapat direpresentasikan tanpa rounding. Arithmetic tambah/kurang/kali exact; trailing zero hasil arithmetic boleh dinormalisasi **tanpa mengubah nilai**, tetapi pecahan nonzero berlebih/range overflow membuat operasi gagal atomik. Strict lexical input scale berbeda dari normalisasi hasil arithmetic. Pembagian/alokasi pembulatan belum didukung P1 sampai rumus disahkan; tidak memakai default rounding library sebagai policy.
- Canonical fingerprint untuk field decimal memakai nilai yang sudah valid dan fixedscale yang sama dengan output: uang `90000`, `90000.0`, `90000.0000` setara; quantity `3`/`3.000000` setara. Nol negatif menjadi canonical zero. Input invalid tetap ditolak, tidak diberi replay sukses hanya karena dapat dibulatkan menjadi nilai yang sama. Auth/CSRF/authorization, lookup receipt dan version untuk eksekusi baru tetap parent; validasi/canonicalisasi payload mendahului pencocokan fingerprint. Ini hanya decimal fields bertipe dalam schema, bukan mengubah semua string/identifier.
- Date-only memakai date/string valid; timestamp offset/UTC dengan fixture zone explicit. Ini gate lain, tidak selesai hanya dengan uang.

## 6. Gate smoke — rencana diotorisasi, hasil PARTIAL_COVERAGE_GAPS

Update2026-12-15: pengguna menyetujui minimum smoke, sumber image exact dan batas2GiB/4CPU/10GiB/30menit; setelah auto mode keluar, runtime Go/PostgreSQL/Redis diverifikasi. [Hasil terbaru](c00-smoke-results.md): Redis diagnosis menemukan gosu tidak ada; fix memanggil official entrypoint yang memakai setpriv. Enam probe backend normal/race serial PASS (termasuk NOPERM/WRONGPASS/x509 dan SQLSTATE exact), host-orchestrated restart Redis terpisah PASS, vet/module verify PASS. Race compile awal signal:killed tetap dicatat, bukan ditutupi. Follow-up2026-12-16: OIDC lokal normal/race, goose3.30.2 up/down/up TLS, persisted date/instant/nullbool/signed numeric, govulncheck1.11.0 (No vulnerabilities found), serta Node26/frontend typecheck/build/Vitest1 PASS. Setelah izin explicit Playwright/Chromium, launch dijalankan dan gagal exit127 missing libnspr4.so serta OS dependencies lain pada Node image. Sesudah izin official MCR Playwright runner, image1.66.0-noble Linux/amd64 digest53d5d5e3... terverifikasi/pull dan LocalPageSmoke1 PASS (heading/decimal/counter actual page), log/identitas lengkap pada laporan. Tidak install host/container packages atau ganti image diam-diam; runner baru diotorisasi terpisah. Blocker OS browser kini selesai untuk official runner saja. Guard ownership/full numeric edge dan negative rejection reason coverage belum lengkap; unit frontend bukan actual page. Lihat laporan exact commands/results/limits. Resource service dan private credentials sudah dibersihkan, cache/code smoke diabaikan Git. **PARTIAL_COVERAGE_GAPS / COVERAGE_GAPS**, C00 belum lolos. Pernyataan historis belum diotorisasi/NOT RUN di matriks adalah target yang belum seluruhnya terpenuhi; bukan klaim run terbaru tidak terjadi.

Daftar ini acceptance untuk calon task smoke, bukan skrip/perintah yang sudah dijalankan. Memerlukan izin terpisah membuat file/tooling, install/pull image dan menjalankan service disposable. Tidak mengambil konfigurasi legacy/produksi.

| Check ID | Oracle minimum |
|---|---|
| COMP-01 toolchain/build | Pin candidate Go/libs/CLI dengan checksum; resolve graph memperjelas pgx/goose; go build/test/vet dan go mod verify; race Linux. Dependency scanner pinned, result dicatat |
| COMP-02 PostgreSQL19 | Connect pgx bounded pool; migrate schema minimal forward pada engine major19; role app tidak DDL; health/readiness dan explicit rollback/commit outcome. TLS sesuai disposable setup eksplisit |
| COMP-03 exact numeric | `0.1+0.2=0.3`, fixture75000+3×5000=90000, stock10−3=7; uang ±max16integer/4scale dan quantity ±max14integer/6scale roundtrip exact. Satu digit melewati range, nonfinite dan scale berlebih ditolak API/DB tanpa truncate/round |
| COMP-04 serialization/date | JSON strings fixed scale fixture, reject float input; null/false/true tetap beda; leading-zero ID utuh; date birth/service tak bergeser zona dan offset timestamptz roundtrip |
| COMP-05 Redis/client | Go-redis ke8.12: TLS/ACL, hit/miss/TTL/invalidation; disconnect/restart/lost PubSub tidak hilangkan state/replay PostgreSQL; fallback bounded bukan auth fail-open |
| COMP-06 auth/crypto | go-oidc+oauth2 local issuer: state/nonce/PKCE, issuer/audience/expiry mismatch ditolak; session encryption/key version roundtrip tanpa secret/log/token browser |
| COMP-07 frontend | Resolve React/DOM19, TS verified artifact, Vite/plugin types, Query/Vitest/Playwright under Node LTS candidate; clean lock install/build/unit/local E2E. OS/browser dependencies recorded, no external patient data |
| COMP-08 release artifacts | Recheck exact upstream releases/tag/license; freeze image digests/package checksums only setelah smoke. Normal build dependency boundary excludes synthetic harness; acceptance lengkap SYN tetap child C07 |

COMP-01–08 tidak disebut terpenuhi. [Scope smoke disposable](../specs/p1-journey/c00-smoke-plan.md) tersedia sebagai PROPOSED: SMK-00–08 hanya probes library/engine/toolchain/codec; BFF/worker/SSE/app-fallback/normal SYN build tetap child terkait. Pemisahan gate ini memerlukan penerimaan pengguna untuk menghindari cycle C00 menuntut aplikasi yang baru dibangun C01+. Belum mengubah acceptance program menjadi lulus. C00 document substep tidak sama dengan C00 compatibility gate. C01 tetap NOT READY sebelum keputusan pin/precision, review, smoke prerequisites dan permintaan implementasi siap; persetujuan mulai C00 bukan izin install.

## 7. Blocker dan next action

| ID | Blocker / owner teknis | Penutupan yang diperlukan |
|---|---|---|
| C00-B01 | DOCUMENT CONFLICT EXPLAINED: pgx GitHub Release latest5.11 berbeda dari tag/proxy5.13; goose module5.12 tersedia; pengguna/IT teknis | Kandidat app5.13.0/CLIgoose3.30.2, graph CLI terpisah. Metadata closed hanya pada level penjelasan; module checksum/artefak/graph/build/PG19 smoke tetap pending, bukan pin final |
| C00-B02 | DOCUMENT CONFLICT EXPLAINED: TypeScript release7.0.2 menunjuk repo native typescript-go; published npm7.0.2 berbeda dari root source manifest6.0.0 | Kandidat npm typescript7.0.2 dengan engines>=16.20.0 dan Apache-2.0. Exact artifact/SRI/install/host platform/Vite typecheck belum diuji |
| C00-B03 | PARTIAL: pengguna memilih AGPLv3 untuk Redis tanpa modifikasi, development/test lokal P1 sintetis saja | Keputusan Redis-dev CLOSED; exact artifact/notices dan dependency license graph masih pending. Review terpisah sebelum modifikasi/distribusi/bundling/SaaS/deployment nyata; bukan legal clearance produksi |
| C00-B04 | Smoke numeric/driver/migration/Redis/OIDC/frontend belum diizinkan/dijalankan | Minta scope smoke disposable + instalasi/tooling secara eksplisit; desain test/harness sebelum write |
| C00-B05 | DESAIN DITERIMA: precision uang16integer/4scale, quantity14integer/6scale, numeric tanpa typmod+constraint, codec text exact, strict input dan canonical fixedscale | Keputusan desain CLOSED untuk prototipe; implementasi/constraint/codec dan smoke COMP-03/04 NOT RUN. D02/D05 operasional dan parity migrasi tetap OPEN |
| C00-B06 | Renderer/contrib telemetry/react plugin/types/vuln tool exact belum lengkap | Verifikasi saat child terkait sebelum pin; tidak klaim stack lengkap verified |

**Langkah berikut yang aman:** pertahankan pilihan AGPLv3 Redis-dev sesuai batas §4, lengkapi review artefak/notices kandidat dan susun izin smoke terisolasi untuk verifikasi checksum/artefak/graph/runtime serta kontrak precision/codec yang sudah diterima. B01/B02 sudah dijelaskan pada level metadata, bukan smoke lulus. Instalasi/smoke adalah keputusan terpisah. Belum mengubah major stack, membuat ADR fallback, go.mod, package.json, Dockerfile atau migrasi.

## 8. Sumber resmi yang dibaca

Semua diakses sesi C00 tanggal2026-12-13; URLs publik generik, bukan endpoint rumah sakit. Sumber versi `latest` berubah; recheck sebelum pin. Tidak memakai hasil search snippet sebagai bukti final.

- S01 [Go releases dan support](https://go.dev/doc/devel/release).
- S02 [PostgreSQL versioning/support](https://www.postgresql.org/support/versioning/).
- S03 [Redis releases](https://github.com/redis/redis/releases).
- S04 [Node previous releases/LTS](https://nodejs.org/en/about/previous-releases).
- S05 [React versions](https://react.dev/versions).
- S06 [Vite guide](https://vite.dev/guide/), [Vite8.4.2 manifest](https://raw.githubusercontent.com/vitejs/vite/v8.4.2/packages/vite/package.json).
- S07 [TypeScript latest](https://github.com/microsoft/TypeScript/releases/latest), [tag7.0.2 package manifest](https://raw.githubusercontent.com/microsoft/TypeScript/v7.0.2/package.json) — mismatch dicatat, bukan resolved.
- S08 [TanStack release](https://github.com/TanStack/query/releases/latest), [React installation](https://tanstack.com/query/latest/docs/framework/react/installation).
- S09 [Vitest latest](https://github.com/vitest-dev/vitest/releases/latest), [guide requirements](https://vitest.dev/guide/).
- S10 [Playwright latest](https://github.com/microsoft/playwright/releases/latest), [intro/OS/runtime](https://playwright.dev/docs/intro).
- S11 [pgx README](https://github.com/jackc/pgx), [latest redirect](https://github.com/jackc/pgx/releases/latest), [tag5.12.0](https://github.com/jackc/pgx/releases/tag/v5.12.0), [tagged go.mod](https://raw.githubusercontent.com/jackc/pgx/v5.12.0/go.mod).
- S12 [goose README](https://github.com/pressly/goose), [latest](https://github.com/pressly/goose/releases/latest), [tagged go.mod](https://raw.githubusercontent.com/pressly/goose/v3.30.2/go.mod).
- S13 [go-redis README](https://github.com/redis/go-redis), [latest](https://github.com/redis/go-redis/releases/latest).
- S14 [decimal README](https://github.com/shopspring/decimal), [latest](https://github.com/shopspring/decimal/releases/latest).
- S15 [UUID README](https://github.com/google/uuid), [latest](https://github.com/google/uuid/releases/latest).
- S16 [go-oidc latest](https://github.com/coreos/go-oidc/releases/latest), [tagged go.mod](https://raw.githubusercontent.com/coreos/go-oidc/v3.22.0/go.mod).
- S17 [oauth2 package/version/license](https://pkg.go.dev/golang.org/x/oauth2), [tagged go.mod](https://raw.githubusercontent.com/golang/oauth2/v0.38.0/go.mod).
- S18 [OpenTelemetry Go releases](https://github.com/open-telemetry/opentelemetry-go/releases/latest).
- S19 [Redis licenses](https://redis.io/legal/licenses/), ringkasan bukan nasihat hukum/persetujuan lisensi.
- S20 [PostgreSQL numeric precision/rounding](https://www.postgresql.org/docs/current/datatype-numeric.html).
- S21 [pgx pgtype numeric/custom decimal](https://pkg.go.dev/github.com/jackc/pgx/v5/pgtype); halaman panjang hanya excerpt awal dibaca, bukan seluruh reference.

### 8.1 Follow-up metadata primer setelah reload plugin

Context7 tetap tidak terdaftar saat tool discovery setelah reload (`No matching deferred tools found`); tidak ada klaim Context7 digunakan. Python stdlib `urllib`/`json` membaca HTTPS publik metadata/manifests/licenses **ke memori**, tanpa mengambil tarball/module zip, menjalankan package, menginstal dependency atau menulis cache source. Semua URL/query generik. Fetch per URL mencatat HTTP success/404; perintah keseluruhan exit0 bukan berarti setiap URL berhasil.

- S22 [TypeScript npm exact metadata](https://registry.npmjs.org/typescript/7.0.2), [latest package metadata](https://registry.npmjs.org/typescript/latest), [GitHub release JSON](https://api.github.com/repos/microsoft/TypeScript/releases/tags/v7.0.2), [native release JSON](https://api.github.com/repos/microsoft/typescript-go/releases/tags/typescript%2Fv7.0.2). Release wrapper published2026-08-20T18:09:49Z, body merujuk native tag published2026-07-08T15:58:56Z, keduanya prerelease=false. Ini tanggal object berbeda, bukan satu tanggal yang direkayasa sama. Native repo root manifest versi0.0.0 juga bukan published npm manifest. Registry exact/latest setuju name typescript/version7.0.2/engines>=16.20.0/Apache-2.0. SRI tercantum `sha512-8FYau96o3NKOhbjKi/qNvG/W5jhzxkbdm5sj9AbZ/5T5sWqn3hJgLfGx27sRKZWTvyzCP8dLRBTf5tBTSRVUNA==`; **tarball belum diambil/diverifikasi**, SRI metadata bukan bukti integritas hasil unduhan.
- S23 [pgx latest GitHub Release JSON](https://api.github.com/repos/jackc/pgx/releases/latest), [Go proxy latest](https://proxy.golang.org/github.com/jackc/pgx/v5/@latest), [v5.13.0 info](https://proxy.golang.org/github.com/jackc/pgx/v5/@v/v5.13.0.info), [module5.13.0](https://proxy.golang.org/github.com/jackc/pgx/v5/@v/v5.13.0.mod), [tag5.13](https://api.github.com/repos/jackc/pgx/git/ref/tags/v5.13.0), [tag5.12](https://api.github.com/repos/jackc/pgx/git/ref/tags/v5.12.0), [goose exact module](https://proxy.golang.org/github.com/pressly/goose/v3/@v/v3.30.2.mod). Proxy5.13 time2026-11-11T18:26:18Z, origin hash `1e38d71d74e94fd3b35cbe5b3415109a870d5b91` sama dengan GitHub tag commit; go1.25.0. Goose module go1.26.0 memerlukan pgx5.12.0, proxy5.12.mod tersedia. GitHub `/releases/tags/v5.12.0` dan `/releases/tags/v5.13.0` **404**, walau tag Git tersedia. Github latest5.11 bukan bukti tag5.12/5.13 tidak ada. Hash isi module5.13 yang dibaca SHA256 `87910b34ffe509e2bab3e82b717e3c4b1d3853831f9735c397b8b2ee61ff35f5`; ini hash observasi dokumen, **bukan** Go module zip/sumdb verification.
- S24 exact license files: [pgx5.13 MIT](https://raw.githubusercontent.com/jackc/pgx/v5.13.0/LICENSE), [goose3.30.2 MIT](https://raw.githubusercontent.com/pressly/goose/v3.30.2/LICENSE), [go-oidc3.22 Apache-2.0](https://raw.githubusercontent.com/coreos/go-oidc/v3.22.0/LICENSE), [uuid1.6 BSD-3-Clause](https://raw.githubusercontent.com/google/uuid/v1.6.0/LICENSE), [uuid1.6 go.mod](https://raw.githubusercontent.com/google/uuid/v1.6.0/go.mod). Direct notices dibaca; tidak menyatakan seluruh dependency graph cleared.
- S25 [@vitejs/plugin-react6.3.1 metadata](https://registry.npmjs.org/@vitejs%2fplugin-react/6.3.1): MIT, node `^20.19.0 || >=22.12.0`, required vite peer `^8.0.0`. Peer oxc-transform-react, @rolldown/plugin-babel dan babel-plugin-react-compiler ditandai **optional** dalam peerDependenciesMeta; tidak menambah semuanya ke baseline. [React Query5.108.7 metadata](https://registry.npmjs.org/@tanstack%2freact-query/5.108.7): MIT, peer React dan @types/react `^18 || ^19`. Ranges cocok kandidat pada level dokumen, bukan npm install/build proof.

B01/B02 kini **explained** secara dokumenter. C00-B03 parsial (keputusan lisensi Redis-dev diterima, artefak/notices/graph belum), C00-B05 desain precision/codec diterima tetapi smoke belum; C00-B04/B06 tetap OPEN. B01/B02 masih membutuhkan artifact/graph/runtime checks sebelum compatibility dinyatakan lulus. Tidak ada major stack berubah, fallback ADR atau pin baru.

## 9. Handoff aktual

Files: tambah `research/p1-compatibility.md`; update status C00 pada child/program plan dan keputusan D02 serta caveat lookup spec. Tidak ada implementasi atau aplikasi test dijalankan. Dokumentasi kandidat bukan bukti build/engine/runtime lulus. Verifikasi aktual: `git diff --check` exit0; Python stdlib `-I` exit0 memeriksa tautan file lokal lima dokumen (fragment belum dicek), enam blocker C00-B01–06, delapan COMP-01–08, Decimal range/fixture invoice90000 stock7, 116 row traceability tetap tanpa evidence/approval, belum ada go.mod/web/package.json dan branch aktif sesuai izin. Ini document/arithmetic check, bukan uji PostgreSQL/pgx atau aplikasi. Seluruh COMP tetap NOT RUN.
