# Clinixera SIMRS Implementation Plan

> **For agentic workers:** gunakan superpowers:subagent-driven-development atau superpowers:executing-plans bila tersedia; agent lain mengikuti protokol task/verification yang sama. Checkbox mencatat bukti selesai, bukan perkiraan.

**Goal:** Membangun SIMRS baru dengan vertical slice rawat jalan yang aman, kemudian mengganti capability legacy bertahap setelah parity dan recovery terbukti.

**Architecture:** Modular monolith Go, same-origin BFF/API, PostgreSQL target terpisah dan Redis cache/fan-out nonotoritatif. Stok, biaya, audit, receipt dan outbox satu aksi bisnis memakai satu `pgx.Tx`. SQL Server hanya sumber legacy; tidak ada runtime .NET pada backend baru.

**Tech Stack:** Go 1.27.x, net/http, pgx/v5 + pgxpool, goose/v3 SQL migrations, shopspring/decimal, google/uuid, go-redis/v9, go-oidc/v3 + oauth2; React 19/TypeScript strict/Vite; PostgreSQL 19.x; Redis 8.12.x; Go testing/httptest, Vitest, Playwright, OpenTelemetry Go. Versi supported patch/package/image digest dipin setelah compatibility gate `spec.md` §4.

**Spec:** [`spec.md`](spec.md). Aturan wajib: [`constitution.md`](constitution.md).

Versi: 1.3 · Tanggal: 2026-12-13 · Status: **implementasi belum dimulai; discovery T01 parsial source-only**. Go + React 19/TypeScript + PostgreSQL + Redis confirmed pengguna; modular monolith satu backend deployment/domain terpisah confirmed pengguna2026-12-16 (ADR-003); kebijakan bisnis dan detail operasi lain tetap proposed.

## Global Constraints

- Backend Go memakai stdlib net/http; tidak memakai .NET atau Hono. SQL Server/.NET legacy hanya retained berizin dengan exit plan, bukan dependency build backend baru.
- Go supported patch di `go.mod`/CI image; pgx/v5, goose/v3, go-redis/v9 dan dependency lain dipin di `go.mod`/`go.sum`. Node.js LTS hanya untuk frontend build/test; `web/package-lock.json` dipertahankan.
- PostgreSQL 19.x target; PostgreSQL 18.x fallback hanya ADR bila dependency 19 belum supported. Redis 8.12.x; pin image digest setelah smoke kompatibilitas. Versi SQL Server sumber mengikuti T01.
- PostgreSQL source of truth untuk transaksi/audit/idempotency/outbox/replay; Redis hanya cache referensi non-PHI dan Pub/Sub best-effort dengan polling fallback. Session/token, permission, saldo, harga final dan safety guard bukan cache baseline.
- Semua ID internal UUIDv7 (`uuid.UUID`); versi `int64`; API uang/kuantitas/faktor konversi berupa string desimal eksak, arithmetic `decimal.Decimal`, bukan float. Date-only API `YYYY-MM-DD`, DB `date`; instant ISO-8601 offset/UTC, zona fasilitas disimpan terpisah bila diperlukan.
- DB target terpisah dari legacy; source credentials read-only. Migration role terpisah dari app role. Backup base + WAL/PITR dan cache rebuild wajib diuji.
- Data pasien/token tidak berada di localStorage/sessionStorage/service worker cache/analytics pihak ketiga. Semua fixture otomatis sintetis dan environment disposable; suite legacy yang menulis DB/remote tidak dijalankan otomatis.
- Dokumen ini bukan izin implementasi, commit/push, akses produksi, kirim data vendor, migrasi atau cutover. Perubahan pengguna pada legacy dipertahankan.

## Review Focus

1. Salah pasien/episode/fasilitas: direct request ditolak, read audit durable sebelum response — T02, T05, T06.
2. Retry setelah commit/ETag lama dan pencabutan permission: replay benar tanpa double stock/payment atau bocor hasil — T03, T08, T09.
3. Null flags, merge, numeric/date/collation serta batch/expiry: mapping dan oracle explicit — T01, T04, T07–T10, T13.
4. Remote timeout, lease hilang dan goroutine shutdown: tidak mengklaim sukses/gagal palsu atau melompati urutan booking — T00, T11, T17.
5. Rollback setelah target menerima write: tidak kehilangan signed note/ledger; retention tidak membuka transaksi duplikat — T14.

---

## 1. Protokol pelaksanaan dan file

Ini program plan: T00–T14 dan T17 untuk foundation/pilot; T15/T16 gate dekomposisi modul lanjut, bukan klaim seluruh SIMRS sudah rinci. Pecah task besar menjadi child task sebelum kode; setiap child memuat requirement/AC ID, file exact, signature, red test, expected assertion dan approval yang diperlukan. Query/DTO rinci serta policy klinis ditetapkan mini-spec, bukan ditebak implementer.

Satu unit perubahan: tulis acceptance test kecil, buktikan red karena perilaku belum ada, implementasi minimum, green + regression + review, perbarui traceability. Kegagalan karena environment bukan red test yang sah. Commit hanya jika manusia meminta.

### Workspace dan ownership

Lokasi **CONFIRMED** pengguna: `TARGET_ROOT = D:/Nuno/clinixera`, nama produk **Clinixera**. `LEGACY_ROOT = D:/Source/avicenna-emr`, read-only. Baseline aktif adalah `specs/constitution.md`, `specs/spec.md`, `specs/plan.md` relatif TARGET_ROOT; petunjuk sesi `CLAUDE.md` di root. Tautan antarketiga dokumen relatif folder specs; semua path implementasi/research/ops/child specs di bawah relatif TARGET_ROOT. Referensi E01–E16 menunjuk LEGACY_ROOT (path absolut pada tabel bukti). Dokumen handoff sudah tersedia, bukan perlu disalin lagi; file aplikasi target pada rencana belum dibuat oleh pekerjaan ini. Periksa filesystem/Git sebelum melanjutkan.

Satu Go module dan binary `cmd/simrs` untuk API/worker awal. Feature package lowercase di `internal/`; tests co-located. Shared infrastructure hanya untuk transaksi, auth, transport dan storage yang benar-benar digunakan. Fitur tidak mengimpor handler fitur lain; koordinasi lintas fitur melalui application service tanpa membuat generic repository/framework.

```text
CLAUDE.md                             Context pointer dan handoff sesi
specs/constitution.md                 Aturan wajib agent
specs/spec.md                         Requirement dan acceptance baseline
specs/plan.md                         Program plan (dokumen ini)
go.mod, go.sum                         Toolchain dan dependency pinned
cmd/simrs/main.go                      Wiring, signal, lifecycle host
cmd/migrate/main.go                    Migrator data lintas engine (T13)
cmd/inventorycheck/main.go              Checker traceability stdlib Go (T01)
internal/app/server.go                 NewHandler/Run, middleware dan lifecycle
internal/platform/postgres/pool.go     Bounded pgxpool, readiness
internal/platform/command/executor.go  Receipt/transaksi/commit outcome
internal/platform/cache/redis.go       Cache non-PHI dan fan-out
internal/access/                      OIDC/session/policy
internal/audit/                       Mutation dan sensitive-read audit
internal/<capability>/                 handler.go, service.go, model.go, query.sql,
                                      query.go serta *_test.go sesuai kebutuhan
internal/integrations/<provider>/      Adapter versi spesifik, fixture testdata/
internal/migration/                    Data map, batch/checkpoint (T13)
migrations/                           goose versioned SQL, review sebelum apply
contracts/openapi.yaml                HTTP schema sumber kontrak lintas bahasa
web/src/api/                          TS client/types generated atau checked
web/src/features/<capability>/        UI + unit test fitur
web/e2e/                              Playwright synthetic operator journey
research/legacy-inventory.md           Modul aktif, owner dan replace/retain/retire
research/behavior-matrix.csv           Action/state/guard/side effect/oracle
research/data-map.csv                  Mapping SQL Server -> PostgreSQL
research/integration-contracts.md      Versi vendor, errors, retry/ordering
research/report-catalog.csv            Report/dataset/varian/owner/criticality
research/requirements-traceability.csv AC/NFR -> release/task/test/evidence/owner
research/decisions.md                  D01–D10, approvals dan blockers
ops/                                  Dev, deploy, recovery, cutover, retention
```

Tidak membuat semua package kosong. Kebutuhan typed query besar dapat memakai sqlc setelah ADR kecil; baseline parameterized SQL via pgx cukup. `goose` hanya schema migrations; `cmd/migrate` memindahkan data legacy, keduanya berbeda.

### Kontrak interface bersama

- Go signature dalam task memakai `context.Context` sebagai argumen pertama, explicit error, `uuid.UUID`, `int64` version, `decimal.Decimal` untuk nilai domain. API DTO tetap mengikuti OpenAPI: UUID string, version melalui ETag opaque, decimal/date-only string tervalidasi.
- Setiap fungsi yang menulis dalam aksi atomik menerima **`pgx.Tx` yang sama**; tidak commit sendiri atau memakai pool alternatif. Endpoint memperoleh actor/facility dari server session. Whole-transaction retry membangun ulang semua operasi DB; efek HTTP tidak masuk callback transaksi.
- Handler memakai `(http.ResponseWriter, *http.Request)`. Service error typed dipetakan ke Problem Details 400/401/403/404/409/412/428/503 tanpa SQL detail. Response sensitif `Cache-Control: no-store` dan tidak dilog body-nya.
- API `/api/v1` konsisten dengan spec. `contracts/openapi.yaml` memuat request/response/error/ETag/idempotency; uji schema terhadap handler dan regenerasi/check TypeScript client pada perubahan kontrak.

### Verifikasi target (belum dijalankan)

- Unit/local contract: `go test ./...`; SQL/Redis/vendor **stub** tetap dapat diuji lokal tanpa efek remote. Tes bergantung service nyata memakai build tag.
- PostgreSQL: `go test -tags=integration ./...` memakai engine target disposable.
- Redis: `go test -tags=redisintegration ./...` memakai PostgreSQL + Redis disposable.
- Cross-engine: `go test -tags=crossengine ./...` memakai SQL Server sumber sintetis + PostgreSQL target disposable; fixture creator terpisah, koneksi migrator source read-only.
- Sandbox vendor: `go test -tags=vendorsandbox ./internal/integrations/...` hanya atas izin; default excluded. Tag ini bukan untuk mock/stub lokal.
- Race semua non-vendor: `go test -race -tags=integration,redisintegration,crossengine ./...` pada Linux CI dengan race toolchain/CGO yang diperlukan. Jangan menganggap `go test -race ./...` menguji integration bertag.
- Static/build: `gofmt -l .` harus kosong, `go vet ./...`, pinned `govulncheck ./...`, `go mod verify`, `go build ./cmd/simrs ./cmd/migrate`. Sebelum T13 ada, build hanya command yang sudah dibuat; gate release final wajib keduanya.
- Frontend: `npm --prefix web ci`, `npm --prefix web run test -- --run`, `npm --prefix web run build`, `npm --prefix web run test:e2e`.

Harness wajib menguji `SIMRS_TEST_DISPOSABLE=1` **dan** identity/marker DB disposable + allowlist endpoint sebelum reset/write destruktif. Marker saja bukan izin produksi. Tes tidak boleh silently skip saat service wajib CI tidak tersedia; laporkan failure. Semua kategori yang telah diimplementasikan dijalankan CI, lulus unit-only bukan lulus suite.

Nama tes di task adalah nama runnable Go `Test...`; kasus UI disebut eksplisit. Integration file memakai build tag yang sesuai dan dapat menyimpan test table/subtest. Saat mini-spec pecah menjadi child, pertahankan assertions dan traceability.

## 2. Dependensi dan gates

```text
T00 + T01 -> T02 -> T03 -> T04 -> T05 -> T06 -> T07
T03 + T04 + T05 -> T09
T03 + T04 -> T10
T07 + T09 + T10 -> T08
T03 -> T11; T09 + T11 -> T12
T01 + T04–T12 (model pilot stabil) -> T13
T00 + T01 + T03 + T05 + T11 -> T17
T02–T13 + T17 + dependency pilot approved -> T14
T01 -> T15 dan T16 (dekomposisi dapat independen)
```

T01 discovery dapat mulai sebelum T00. Nomor bukan urutan numerik; T09/T10 mendahului T08. T05 test guard invoice/order yang memerlukan model lanjut dimasukkan sebagai child integration setelah T08/T09; T05/G1 tidak mengklaim guard dependency masa depan telah terbukti. Child task tersebut wajib sebelum G2/G3.

| Gate | Bukti wajib | Owner persetujuan |
|---|---|---|
| G0 | T01, D01–D10 punya owner/status; policy pemblokir slice resolved | Sponsor, klinis, farmasi, keuangan, IT/DBA |
| G1 Demo W1 | T00–T06 synthetic journey, access, note/sign, concurrency; future dependency guards dibatasi eksplisit | Tech lead + operator; bukan produksi |
| G2 Kandidat W2 | T07–T13, dependency penjamin, intake/dispense/payment/report/arsip dan guard lintas modul lengkap | Owner pilot |
| G3 Pilot | T14 + T17, seluruh AC/NFR included punya evidence/approval, Redis fallback, lifecycle, PITR/rollback | Owner layanan + keamanan + operasi |
| G4 Full parity | Mini-spec T15/T16 **dan semua child implementation/UAT/migration/report/integration/cutover aktif lulus**; retained/retired disahkan | Sponsor + owner domain |

## 3. Tasks

### T00 — Foundation Go dan reproducible verification

**Requirements:** FR-15, NFR-05. **Dependensi:** permintaan implementasi/lokasi target disetujui; T01 compatibility decision wajib sebelum ready.

**Files:** `go.mod`, `go.sum`, `cmd/simrs/main.go`, `internal/app/server.go`, `server_test.go`, `internal/platform/postgres/pool.go`, `web/package.json`, `web/package-lock.json`, `web/tsconfig.json`, `web/vite.config.ts`, `web/playwright.config.ts`, `.github/workflows/verify.yml`, `ops/development.md`.

**Interfaces:** `app.NewHandler(deps Dependencies) http.Handler` testable dengan dependency explicit minimum; `app.Run(ctx context.Context, cfg Config) error` memiliki HTTP server + worker lifecycle. `/health/live` 200 tanpa DB; `/health/ready` 503 saat PostgreSQL tidak tersedia. Redis degraded tidak menggagalkan readiness hanya setelah fallback T17 terbukti.

- [ ] Verifikasi Go supported patch/pgx/PostgreSQL/go-redis/Redis, goose, OIDC, decimal UUID dan React/TS/Vite/Node LTS. Pin go.mod/go.sum/toolchain/images; buat skeleton minimum, bukan module boilerplate. Smoke numeric/date/JSON/migration dan record compatibility/lisensi.
- [ ] Tulis `TestLiveWithoutDatabase`, `TestReadyWithoutDatabase`, `TestShutdownStopsWorker`, `TestRequestBodyLimit`, `TestSSEUsesRouteSpecificTimeout`; assert 200/503, tidak ada worker leak, oversize ditolak, stream sah tidak diputus timeout global. Jalankan `go test ./internal/app -run 'Test(Live|Ready|Shutdown|RequestBody|SSE)'`; buktikan red.
- [ ] Implementasikan net/http limits, header/idle timeout, per-route context/deadline, graceful shutdown dan bounded pgxpool. Config/secret dari provider berizin; OIDC test stub bukan production bypass. Siapkan harness build tags dan disposable DB guard.
- [ ] Jalankan unit/vet/format/build/frontend; clean checkout tanpa dependency drift. Race/worker lifecycle di Linux CI. Jangan mengklaim E2E sukses sebelum journey dibuat.

### T01 — Discovery, mapping dan parity contracts

**Requirements:** seluruh FR/NFR inventory, D01–D10. **Dependensi:** akses source; schema export hanya berizin.

**Status discovery 2026-12-13:** parsial source-only, belum T01 selesai/G0. Handoff: [legacy inventory](../research/legacy-inventory.md), [decisions/blockers](../research/decisions.md). Ditemukan gap rentang uang precision 18/scale 2 terhadap usulan numeric(19,4); D02/D05 tetap blocked. CLI/test belum dibuat karena permintaan sesi hanya discovery/dokumen. T01.1 IN PROGRESS, dokumen saja: pengguna solo tanpa tim rumah sakit; owner produk/teknis adalah pengguna. Urutan P1 umum/bayar sendiri, P2 asuransi/perusahaan, P3 BPJS memakai gate stabilitas teknis sintetis. Gate operasional, owner domain dan dependency nyata tetap belum terpenuhi; tidak ada izin implementasi/produksi dari pembaruan TODO.

**Files:** seluruh `research/*` di peta, `cmd/inventorycheck/main.go`, `main_test.go`.

**Interfaces:** behavior CSV = `requirement_id,acceptance_id,capability,action,source,symbol,legacy_state,guard,side_effect,configuration,target_decision,oracle,owner,status`; data CSV = `source_table,source_column,target_entity,target_field,source_type,target_type,transform,null_policy,key_policy,verification,status`; traceability = `acceptance_id,release,disposition,task,test_id,evidence,owner,approval,dependency_status`. Disposition included/retained/deferred; ID AC mengikuti spec §6 dan diperluas untuk kewajiban normatif yang belum punya AC.

- [ ] Inventaris modul/fasilitas aktif + owner replace/retain/retire. Telusuri ulang E05–E15; export schema/SP/trigger/view/constraint tanpa row pasien/secret, record versi/collation/hash.
- [ ] Mapping T-SQL→PostgreSQL: identity/sequence, rowversion→version bigint, null flags, numeric range/scale, datetime/timezone, case/accent/trailing spaces, null uniqueness, binary/signature, report query, merge/reversal dan expiry sentinel. Semua logic aktif punya keputusan rewrite/retain/retire; bukan copy SQL mentah.
- [ ] Tulis `TestInventoryRejectsMissingAcceptance`, `TestInventoryRejectsMissingNFR`, `TestReleaseRejectsMissingEvidence`, `TestDeferredNeedsApproval`. Implementasikan CLI stdlib Go `go run ./cmd/inventorycheck --mode=structure` dan `--mode=release --release=pilot`; struktur memeriksa ID unik/oracle/owner/task, release menolak included tanpa evidence/approval/dependency closure.
- [ ] Jalankan `go test ./cmd/inventorycheck`, buktikan red lalu green; validasi semua AC/NFR, bukan satu row per FR. G0 didapat sebelum policy bisnis ditulis; blockers D04/D05/D06 tetap explicit.

#### T01.1 — TODO cakupan pilot dan owner

**Status:** IN PROGRESS, dokumen saja; D01 sebagian terjawab, belum resolved. **Requirements:** inventory FR-01–FR-15, NFR-06, AC-FR-12-01/AC-FR-13-01 terkait ownership. **Files:** `specs/spec.md` §3 menetapkan keputusan cakupan; checklist di `specs/plan.md` ini; `research/decisions.md` menyimpan keputusan/blocker; `research/legacy-inventory.md` mencatat handoff. `research/requirements-traceability.csv` baru dipetakan ke release setelah lingkup/owner/approval per AC jelas; tidak otomatis memberi approval pada 93 row inventaris.

**Batas:** tidak ada implementasi, scaffold, instalasi, produksi, panggilan vendor, migrasi, commit atau push. Checklist fitur di bawah adalah peta kerja ke T00–T17; tiap task masih perlu child spec/interface/test yang ready dan izin implementasi. Penanda selesai hanya untuk keputusan/bukti aktual.

##### Keputusan cakupan

- [x] Jenis fasilitas: rumah sakit; mulai satu poli rawat jalan — CONFIRMED pengguna.
- [x] Urutan: P1 umum/bayar sendiri stabil teknis, lalu kembangkan P2 asuransi/perusahaan; P1/P2 stabil teknis, lalu kembangkan P3 BPJS — CONFIRMED pengguna.
- [x] Mode sekarang: pengembangan solo, data sintetis/environment disposable; owner produk/teknis pengguna, belum ada tim/owner domain rumah sakit. Stabil operasional bukan syarat memulai pengembangan tahap berikutnya, tetapi tetap syarat penggunaan nyata — CONFIRMED pengguna.
- [x] Pilihan journey utama P1: dengan resep uji fiktif dan tunai simulasi terlebih dahulu — CONFIRMED pengguna. Belum ada implementasi atau bukti stabil.
- [ ] Rinci scope skenario poli sintetis, oracle berlabel dan matriks tes per tahap. Kebijakan bisnis/klinis yang belum tersedia tidak ditebak untuk menghilangkan blocker.
- [ ] Tetapkan alias rumah sakit, nama poli, jam layanan, populasi/jenis kunjungan dan volume pilot; jangan menganggap seluruh jenis kasus masuk.
- [ ] Inventaris dependency poli: lab/radiologi/tindakan/rujukan, farmasi, arsip, integrasi dan laporan wajib; tetapkan replace/retain/defer beserta ownership/handoff tanpa dual-write liar. Modul di luar pilot bukan otomatis retired.
- [ ] Rinci kontrak tunai simulasi P1: nominal pembayaran, validasi invoice, receipt/replay, reversal dan rekonsiliasi; seluruh nilai/aturan fixture diberi label sintetis. Transfer/EDC/QRIS/gateway tidak dikembangkan pada pilihan pertama; metode pembayaran operasional kelak belum disahkan.
- [ ] Sahkan scope tahap, pemilik keputusan dan kriteria stabil sebelum menyebut D01 resolved. Identitas fasilitas/poli, owner dan approval masih UNKNOWN.

##### Owner pengembangan dan owner operasional

**CONFIRMED:** pengguna owner produk/teknis untuk prioritas prototipe, implementasi, test, dokumentasi dan environment pengembangan. Penerimaan teknis pengguna dicatat terpisah dari UAT/persetujuan domain. Agent membantu sesuai izin, bukan owner klinis atau pemberi izin go-live.

**Belum tersedia:** seluruh owner domain rumah sakit di tabel berikut. Perannya **PROPOSED** untuk kelak; nama/penunjukan **UNKNOWN**. Kekosongan ini memblokir keputusan bisnis terkait dan penggunaan nyata, bukan semua pekerjaan teknis sintetis yang independen.

| Tanggung jawab | Calon peran pemilik keputusan | Gate |
|---|---|---|
| Scope, prioritas, keputusan lanjut tahap | Sponsor/kepala operasional | D01, keputusan stabil/lanjut |
| Pasien, MRN, admisi, arsip | Kepala admisi/rekam medis | D01/D10 |
| Workflow poli, asesmen, sign/addendum, keselamatan | Penanggung jawab klinis + perwakilan perawat | D04, UAT klinis |
| Resep, dispensing, stok, retur | Penanggung jawab farmasi/gudang | D04/D05, UAT farmasi |
| Tarif, invoice, pembayaran/reversal, rekonsiliasi | Penanggung jawab keuangan/kasir | D05, UAT keuangan |
| Kontrak asuransi/perusahaan, piutang dan klaim | Penanggung jawab penjamin + keuangan | D05/D06 P2 |
| BPJS, SEP/Antrol/klaim sesuai kontrak aktif | Penanggung jawab BPJS/casemix | D06 P3 |
| Data, integrasi, compatibility, deploy/recovery | Penanggung jawab IT/DBA | D02/D06/D09 |
| Akses, keamanan, privasi/retensi dan legal | Penanggung jawab keamanan + legal/compliance | D03/D07 |
| Dataset, format dan penerimaan laporan | Pemilik laporan terkait + IT | D08 |

- [ ] Isi nama/alias penanggung jawab tiap row, pengganti dan bukti penerimaan tanggung jawab. Satu orang boleh beberapa peran; review klinis/keuangan tetap oleh pihak berwenang dan segregasi tugas tidak dihapus.
- [ ] Tetapkan operator UAT dari pendaftaran, poli, farmasi dan kasir; catat siapa menyetujui hasil, bukan hanya siapa mengembangkan.

##### P1 — umum/bayar sendiri, satu poli

**CONFIRMED:** journey dengan resep uji fiktif dan tunai simulasi terlebih dahulu. **PROPOSED** rincian awal: pasien/registrasi → asesmen/alergi/catatan signed → order fiktif → draft/review/approval dispense dari stok uji → invoice/finalize → pembayaran tunai simulasi → kwitansi uji dan rekonsiliasi. Penerimaan stok uji dibentuk melalui workflow sebelum dispense. Urutan ini contoh uji, bukan policy rumah sakit; dosis/terapi nyata tidak dibuat. Label `DATA UJI — BUKAN UNTUK PELAYANAN` pada fixture/output contoh. Rincian fixture/state/API diterima untuk desain teknis mini-spec v0.1; instruksi fiktif/harness SYN-01 diterima pada v0.2. Ini bukan policy rumah sakit atau bukti implementasi/gate stabil.

- [x] Tulis draft [mini-spec sintetis P1](p1-journey/spec.md) v0.1 untuk journey resep/tunai: permission, state/API, fixture exact, invoice/receipt/reversal dan 16 AC child. Ini penyelesaian penulisan draft, bukan approval/readiness/tes lulus.
- [x] Pengguna menerima desain teknis mini-spec v0.1, termasuk fixture invoice 90000 dan batas reversal; bukan approval domain/produksi, izin implementasi atau bukti stabil.
- [x] Catat penerimaan desain SYN-01 pada [mini-spec v0.2 §3](p1-journey/spec.md#3-kontrak-syn-01--harness-sintetis-terisolasi): instruksi fiktif, struktur passed/clinical unavailable terpisah, harness tidak masuk build normal, guard disposable/provenance dan tujuh AC tambahan. Closure desain saja; bukan approval D04/D05.
- [x] Petakan 16 AC-P1 dan 7 AC-SYN ke [child plan P1](p1-journey/plan.md): C00–C15, dependency, file/test exact dan assertions; 23 row child ditambah ke traceability, evidence/approval kosong. Mapping PROPOSED, bukan tes lulus atau implementation ready.
- [x] Catat lookup C00 dokumentasi awal pada [compatibility matrix](../research/p1-compatibility.md), branch `docs/p1-compatibility` sesuai izin pengguna. Kandidat dan konflik dipisahkan dari hasil test; tanpa install/runtime.
- [x] Jelaskan konflik metadata pgx/TypeScript lewat sumber primer; hasil/404/provenance dan kandidat dicatat pada matrix, bukan bukti install/compatibility.
- [x] Catat persetujuan kontrak precision/codec P1: uang16integer/4scale, quantity14integer/6scale; numeric tanpa typmod+CHECK, pgx text exact, JSON ketat/fixedscale dan fingerprint canonical. Closure desain saja, bukan bukti test/operasional.
- [x] Catat pilihan lisensi Redis-dev AGPLv3 tanpa modifikasi/proses terpisah untuk development/test lokal P1 sintetis; review ulang sebelum modifikasi/distribusi/bundling/deployment nyata/SaaS. Bukan legal clearance produksi atau izin install.
- [x] Susun [scope smoke disposable C00](p1-journey/c00-smoke-plan.md), PROPOSED: workspace/file/download/service/anggaran/guard/cleanup dan pemisahan compatibility probes dari full application acceptance; belum izin pelaksanaan.
- [ ] Setujui scope/gate smoke lalu tuntaskan verifikasi artefak/notices/license graph kandidat dan compatibility smoke C00 termasuk precision/codec sebelum ready C01. Review child plan/schema tetap diperlukan. Implementasi/red-green hanya setelah izin terpisah; isolasi normal build/fail-closed/provenance/replay belum dibuktikan.
- [ ] Sertakan kasus gagal: pasien/episode salah, allergy/safety unavailable, stale update, stok kurang, approval paralel, error charge yang rollback seluruh transaksi, retry bayar setelah respons hilang, invoice belum final/sudah dibayar, dan reversal berulang. Supply safety stub dilabeli eksplisit; unavailable tidak menjadi passed.

Semua pengembangan/journey awal di bawah memakai data sintetis/disposable. Pilihan workflow uji wajib diberi sumber/status; policy domain yang belum tersedia tetap blocked atau boundary stub berlabel, tanpa klaim validasi klinis/finansial. Item kontrak nyata/UAT/operator/integrasi remote/migrasi nyata adalah persiapan gate operasional, **bukan prasyarat melanjutkan P2** bila gate teknis sintetis telah terpenuhi. Batas ini juga berlaku untuk P2/P3.

- [ ] Pisahkan keputusan teknis yang ready dari blocker domain D01–D10. Tetapkan kontrak/tes sintetis untuk pekerjaan independen; aturan klinis/keuangan belum ada tetap blocked, contoh fixture/stub diberi label bukan policy nyata. Metadata aktual/otorisasi migrasi nyata, UAT domain dan policy produksi tidak dipalsukan sebagai selesai demi prototipe.
- [ ] Verifikasi versi resmi/compatibility dan siapkan foundation reproducible setelah izin implementasi; synthetic/disposable test harness, auth/audit, transaksi/idempotency/version, Redis fallback — T00/T02/T03/T17.
- [ ] Pasien/master minimum, MRN, pencarian/koreksi dan kebijakan merge; registrasi/jadwal/antrean internal, pembatalan serta guard dependency — T04/T05.
- [ ] Asesmen, alergi, SOAP/diagnosis, sign immutable dan addendum; status pending/saved/failed/conflict nyata — T06.
- [ ] Resep, telaah farmasi, dispensing, stok batch/expiry, penerimaan/adjustment dan retur/reversal berizin; uji rollback/retry/concurrency — T07/T10/T08, dengan dependency billing T09 siap sebelum T08.
- [ ] Tarif, charge, invoice/finalize, pembayaran sesuai metode disahkan, reversal dan rekonsiliasi harian — T09. Urutan kunjungan pasien aktual (misalnya bayar sebelum/sesudah layanan) ditetapkan owner, bukan ditebak checklist.
- [ ] Dokumen klinis/resep, slip/kwitansi serta laporan wajib dengan golden dataset sintetis; integrasi wajib layanan termasuk SATUSEHAT jika applicable — T11/T12, D06/D08.
- [ ] Migrasi/arsip berizin, E2E operator, denial akses, kegagalan dependency, keyboard, restore/PITR, rollback setelah write baru dan prosedur dukungan — T13/T14. Demo W1 bukan izin pilot produksi.
- [ ] Jalankan journey sintetis P1 dan catat penerimaan teknis pengguna, bukan UAT rumah sakit. Fixture teknis tidak menjadi approval domain atau izin pilot G3.
- [ ] Buktikan stabil teknis P1 dengan gate di bawah; catat hasil dan keputusan pengguna untuk mulai pengembangan P2. UAT/observasi operasional dipisahkan ke gate penggunaan nyata, tidak menjadi prasyarat perluasan prototipe.

##### P2 — asuransi/perusahaan, hanya setelah P1 stabil teknis

Pengembangan awal memakai skenario kontrak sintetis berlabel; kontrak nyata/approval penjamin tetap belum tersedia. Jangan mengklaim parity finansial atau dukungan penjamin aktif berdasarkan fixture.

- [ ] Pilih penjamin/kontrak pertama dan owner; inventaris eligibility, surat jaminan, masa berlaku, plafon, benefit/exclusion, tarif kontrak, split/co-pay, approval dan dokumen wajib — D01/D05/D06.
- [ ] Susun child spec/plan untuk alur kontrak yang aktif: registrasi penjamin, otorisasi, perhitungan tanggungan, invoice/klaim/piutang, dispute/penolakan, settlement dan reversal; API vendor hanya jika diperlukan dan diotorisasi.
- [ ] Uji batas plafon, benefit tidak ditanggung, share/reconciliation, perubahan kontrak tidak mengubah histori, duplikasi/retry dan kegagalan remote; golden output dan UAT penjamin/keuangan. Aturan angka dari kontrak approved, bukan default agent.
- [ ] Jalankan seluruh regresi sintetis P1 dan dependency P2; catat penerimaan teknis pengguna. UAT penjamin/keuangan dan pilot nyata menunggu owner/kontrak serta gate operasional, bukan disimulasikan sebagai approved.
- [ ] Buktikan P1 dan P2 stabil teknis; catat hasil dan keputusan pengguna untuk mulai pengembangan P3.

##### P3 — BPJS, hanya setelah P1 dan P2 stabil teknis

Pengembangan awal offline memakai fixture sintetis dan kontrak resmi yang terverifikasi; outcome stub bukan keberhasilan BPJS. Jika versi/aturan belum diketahui, bagian terkait tetap blocked; tidak menciptakan kontrak sendiri.

- [ ] Konfirmasi tipe layanan/kontrak BPJS rumah sakit dan adapter yang applicable: VClaim/SEP, Antrol, e-Klaim/IDRG serta lainnya. Jangan memasukkan PCare hanya karena source tersedia — D06.
- [ ] Sahkan versi/envelope/signature, eligibility/rujukan/SEP, kuota/booking/task ordering, tarif/plafon/kronis, berkas/coding dan state klaim/final/reedit sesuai kontrak aktif — D04/D05/D06.
- [ ] Buat child spec dan fixture offline sintetis per adapter; uji metadata gagal pada HTTP 200, duplicate, UNKNOWN, timeout ambigu, dua worker/urutan booking, outage dan rekonsiliasi; sandbox hanya atas izin terpisah — T11 dan child claims terkait T15.
- [ ] Jalankan journey sintetis P3, rekonsiliasi transaksi lokal dengan outcome stub dan seluruh regresi P1/P2; catat penerimaan teknis pengguna. UAT admisi/klinis/farmasi/casemix/keuangan serta rekonsiliasi remote nyata menunggu owner/kontrak dan izin terpisah.
- [ ] Pilot P3 hanya setelah semua dependency BPJS dan release gate terbukti; persetujuan produksi/cutover terpisah.

##### Gate stabil teknis sintetis — keputusan pengguna, belum ada bukti lulus

Gate ini menentukan boleh mulai pengembangan tahap penjamin berikutnya, bukan izin produksi. Tidak membutuhkan hitungan hari observasi layanan nyata; membutuhkan bukti executable pada scope uji yang didefinisikan.

- [ ] Dokumentasikan scope AC/NFR teknis, fixture/oracle beserta sumber/status, dependency stub dan gap domain; angka/tarif contoh sintetis tidak disebut kontrak riil. Kasus yang memerlukan policy belum disahkan tetap blocked/tidak dinilai, bukan diam-diam lulus. Pengguna menilai apakah gap tersebut menghalangi scope prototipe; tidak boleh mengabaikan invariant keselamatan/keamanan/integritas.
- [ ] Journey lengkap sintetis pasien–registrasi–alergi–catatan/sign–resep–receipt/dispense–invoice/payment dijalankan, beserta koreksi/addendum, cancel, retur/reversal yang applicable; resource bisnis dibuat melalui workflow API/UI, bukan seed yang menyembunyikan fungsi hilang.
- [ ] Semua tes dalam scope teknis lulus: denial akses/salah pasien–episode, signed immutability, retry/idempotency/concurrency, rollback lokal, audit dan rekonsiliasi. Tidak ada duplicate payment/stock movement, kehilangan signed note atau selisih uang/stok tak terjelaskan pada dataset uji.
- [ ] Uji kegagalan PostgreSQL/Redis/vendor stub, Redis fallback, restart worker, recovery serta backup/restore environment disposable; tidak ada sukses palsu. Stub tidak menggantikan integration test engine PostgreSQL/Redis. Migrasi/cutover bila disimulasikan memakai sumber sintetis dan menjaga committed writes.
- [ ] Build/test reproducible dengan versi terverifikasi; unit/integration/race/frontend/E2E yang sudah diimplementasikan benar-benar dijalankan sesuai plan. Flow kritis diuji keyboard dan status pending/saved/failed/conflict; ketiadaan tooling/environment dilaporkan gagal/belum teruji, bukan silent skip atau lulus.
- [ ] Tidak ada defect keselamatan/keamanan high/critical terbuka; gap lain tercatat dengan dampak dan keputusan teknis. Catat commit/snapshot bila tersedia, dataset/cakupan, perintah/exit code/hasil dan penerimaan teknis pengguna; approval domain/release tetap kosong jika belum ada.
- [ ] P2 mensyaratkan regresi teknis P1 lulus; P3 mensyaratkan regresi teknis P1/P2 lulus. Regresi penghambat menunda perluasan sampai diperbaiki dan gate dinilai ulang.

##### Gate operasional — terpisah, BLOCKED menunggu mitra/owner rumah sakit

- [ ] Tetapkan rumah sakit/poli nyata, seluruh owner domain berwenang, aturan/kontrak, scope release dan approval; validasi ulang asumsi prototipe terhadap praktik rumah sakit.
- [ ] Selesaikan UAT operator/domain dan seluruh AC/NFR release, integrasi/laporan wajib, retensi/legal, keamanan, migrasi/arsip serta recovery/rollback; retained/deferred harus approved dan dependency tertutup.
- [ ] Owner menyetujui periode observasi, volume/cakupan kasus, ambang insiden/performance, dukungan dan stop/rollback; nilai operasional masih UNKNOWN. Pilot/produksi/cutover memerlukan otorisasi terpisah; tidak memproses pasien nyata sebelum gate terkait terpenuhi.

**Verifikasi T01.1:** scope pengembangan solo/sintetis dan owner produk/teknis dikonfirmasi pengguna; gate teknis dipisahkan dari operasional. Owner domain, kontrak/ambang operasional tetap belum tersedia. Dokumentasi selesai tidak berarti T01.1/G0 atau gate teknis lulus. Pekerjaan teknis independen boleh direncanakan tanpa tim rumah sakit; implementasi tetap perlu permintaan terpisah dan child task ready. Keputusan domain yang pemblokir tidak ditebak. Tidak menjalankan test aplikasi untuk TODO dokumen.

### T02 — OIDC/BFF, session, authorization dan audit

**Requirements:** FR-01, NFR-01/06. **Dependensi:** T00/T01; D03 production policy.

**Files:** `internal/access/handler.go`, `oidc.go`, `session.go`, `policy.go`, `authorization_test.go`, `internal/audit/audit.go`, `audit_test.go`, SQL migrations terkait, `web/src/features/access/Session.tsx`.

**Interfaces:** `/api/v1/session`, backend login/callback/logout; `audit.Append(ctx context.Context, tx pgx.Tx, entry Entry) error` tidak commit; `audit.RecordRead(ctx context.Context, entry ReadEntry) error` commit audit pendek terpisah sebelum response sensitif. Actor/time dari server. `SessionStore` concrete PostgreSQL ber-ID acak opaque (hash di DB), expiry/revocation/token AEAD terenkripsi dengan key ID; browser cookie HttpOnly/Secure/SameSite sesuai OIDC callback. Kunci shared versioned KMS/secret store, bukan local disk ephemeral/Redis.

- [ ] Tulis `TestAnonymous401`, `TestCrossFacilityHidden`, `TestMissingPermission403`, `TestForgedActorIgnored`, `TestCookieMutationNeedsCSRF`, `TestSensitiveReadHasDurableAudit`, `TestReadAuditFailure503WithoutData`, `TestSessionRevocationAcrossInstances`, `TestOIDCRejectsStateNonceIssuerAudienceMismatch`.
- [ ] Jalankan `go test ./internal/access ./internal/audit` untuk local policy/issuer stub dan `go test -tags=integration ./internal/access ./internal/audit` untuk session/read audit durable; buktikan red sesuai assertion.
- [ ] Implementasikan go-oidc + oauth2 authorization-code/PKCE S256, state/nonce, issuer/audience/signature/expiry validation, redirect allowlist, CSRF, session rotation/revocation. Session lost fail closed; key rotation mendekripsi sesi lama selama masa yang disahkan. Admin teknis tidak otomatis dapat EMR.
- [ ] Green + E2E login/logout dua instance, clear memory PHI, token tidak masuk cookie/browser/log. Read-audit gagal memblokir response 503; audit mutation rollback bersama command T03.

### T03 — Command transaction, idempotency dan concurrency

**Requirements:** FR-07/08/10, NFR-06. **Dependensi:** T02.

**Files:** `internal/platform/command/executor.go`, `receipt.go`, `executor_test.go`, `internal/integrations/outbox.go`, migrations receipt/outbox/versions.

**Interfaces:** refinement CONFIRMED pengguna2026-12-21 melalui child [C03a](p1-journey/c03-atomic-receipts.md): `command.NewExecutor(pool *pgxpool.Pool, keys map[string][]byte, activeKey string) (*Executor,error)` dan `(*Executor).Execute(ctx context.Context, scope Scope, key string, request Request, authorize func(context.Context,pgx.Tx) error, action func(context.Context, pgx.Tx) (Result, error)) (Result, error)`. C03b [request/recovery](p1-journey/c03-request-recovery.md) mengganti fingerprint string bebas dengan Request hasil `NewRequest(method,normalizedRoute,contractVersion,body,ifMatch)`, fingerprint internal dan origin If-Match terpisah. Menggantikan top-level Execute(pool,...) agar keyring+authorization replay eksplisit, tanpa global/context dependency. `Result` memuat HTTP status, ETag dan JSON bytes (safe headers tambahan hanya bila contract dibutuhkan), bukan framework generic workflow. Scope facility + actor/client + command; fingerprint method + normalized route/target ID + canonical body + contract version, origin If-Match terpisah. Auth/CSRF/authorization terkini sebelum receipt; replay valid sebelum version check baru. Callback wajib memakai tx yang diberikan untuk domain/audit/outbox/receipt.

- [ ] Tulis `TestSameKeyReplays`, `TestSameKeyDifferentBody409`, `TestSameKeyDifferentTarget409`, `TestRevokedPermissionBlocksReplay`, `TestCommittedRetryWithOldETagReplays`, `TestConcurrentKeyCommitsOnce`, `TestRollbackClearsAllWrites`, `TestStaleETag412`, `TestMissingETag428`, `TestCancellationRollsBack`, `TestAmbiguousCommitReconcilesReceipt`.
- [ ] Jalankan `go test -tags=integration ./internal/platform/command`; buktikan red. Implementasikan uniqueness, version bigint atomic, `pgconn.PgError` mapping 23505/40001/40P01; duplicate handling memakai transaksi baru setelah rollback.
- [ ] Cleanup rollback memakai context baru berbatas jika request context sudah cancelled. Commit error ambigu tidak dibalas sukses tanpa bukti; lookup receipt via koneksi baru, jika belum dapat dipastikan beri outcome retryable/unknown dengan key sama. Whole-transaction bounded retry hanya DB, tanpa HTTP.
- [ ] Uji dua koneksi, crash/response hilang setelah commit, rollback dan retry; satu domain/audit/outbox/receipt sukses, nol saat rollback. Body replay terenkripsi/minimized sesuai retensi; business uniqueness tetap setelah payload purge.

### T04 — Master data dan pasien

**Requirements:** FR-02/03. **Dependensi:** T02/T03 dan keputusan master/MRN T01.

**Files:** `internal/masterdata/model.go`, `handler.go`, `internal/patients/model.go`, `handler.go`, `service.go`, `query.sql`, `patient_test.go`, `web/src/features/patients/PatientSearch.tsx`, `PatientForm.tsx`.

**Interfaces:** POST `/patients/search`, POST `/patients`, GET/PATCH `/patients/{id}` di `/api/v1`; `(*patients.Service).Create(ctx context.Context, tx pgx.Tx, req CreateRequest) (DTO, error)` menghasilkan UUID/MRN/version. Merge preview/command `/patient-merges/preview` dan `/patient-merges` memakai source/survivor, versions, reason, permission dan idempotency; alias menjaga signed history/original references, cycle ditolak. Retain merge untuk pilot hanya dengan approval/prosedur ownership eksplisit.

- [ ] Tulis `TestMissingNIKAllowed`, `TestSameNameDoesNotMerge`, `TestDuplicateMRNConstraint`, `TestLeadingZeroPreserved`, `TestStalePatientUpdate412`, `TestCorrectionAudited`, `TestMergePermissionAndReason`, `TestMergePreservesHistory`, `TestMergeRejectsCycle`, `TestInactiveItem`, `TestHistoricalTariffStable`.
- [ ] Jalankan `go test -tags=integration ./internal/patients ./internal/masterdata`; buktikan red. Implementasikan MRN allocation atomic dan search page default25/max100, filter/sort whitelist. Date-only valid, Unicode/nama tidak diubah jadi identifier asumsi.
- [ ] Terapkan `decimal.Decimal`/numeric exact mapping, nullable flags typed, uuid/version JSON sesuai OpenAPI. Test round-trip `0.1 + 0.2 = 0.3` exact, scale/overflow, leading zero, tanggal lahir tidak bergeser zona.
- [ ] Green + keyboard E2E; response no-store, search body redacted, read audit durable T02.

### T05 — Registrasi dan antrean internal

**Requirements:** FR-04, NFR-04. **Dependensi:** T04 dan kuota T01.

**Files:** `internal/encounters/model.go`, `service.go`, `handler.go`, `encounter_test.go`, `internal/queueing/handler.go`, `projection.go`, `web/src/features/encounters/RegistrationForm.tsx`, `web/src/features/queueing/QueueDisplay.tsx`.

**Interfaces:** POST `/encounters` menerima patient/unit/practitioner/guarantor/appointment?/serviceDate, menghasilkan encounter/ticket/version. `/encounters/{id}/start|complete|cancel` permission + version/idempotency/reason/guard, bukan cascade delete/financial close. GET `/queue/snapshot` dan `/queue/events` projection terotorisasi, cursor/replay/reset PostgreSQL; SSE Go ResponseController/flush dengan timeout dan disconnect cleanup, bukan busy loop/goroutine leak.

- [ ] Tulis `TestLastSlotAcceptsOnce`, `TestCreateReplayOneTicket`, `TestPatientScopeRejected`, `TestNoOrphanOnFailure`, `TestQueueReplayAndReset`, `TestDisplayNoPatientIdentifiers`, `TestEncounterTransitionPermissionAndVersion`, `TestCancelDependencyRejected`, `TestClinicalCompleteNotFinancialClose`.
- [ ] Jalankan `go test -tags=integration ./internal/encounters ./internal/queueing`; buktikan red untuk kontrak yang siap. Guard yang bergantung T08/T09 menjadi child lintas fitur sebelum G2, bukan menambah dependency cycle T05/T09.
- [ ] Implementasikan kapasitas/nomor constraints dan registered state. Antrol bukan dianggap sukses remote saat hanya outbox/pending. Redis wakeup T17 opsional untuk latency; replay/poll tetap DB.
- [ ] Green + SSE reconnect/disconnect/slow consumer dan concurrent allocation; tidak ada nama/NIK/MRN pada display publik.

### T06 — Asesmen, SOAP, alergi, sign/addendum

**Requirements:** FR-05/01. **Dependensi:** T05; D04 untuk clinical policy.

**Files:** `internal/clinical/note.go`, `service.go`, `handler.go`, `allergy.go`, `allergy_handler.go`, `clinical_test.go`, `web/src/features/clinical/EncounterWorkspace.tsx`, `NoteEditor.tsx`, `web/e2e/encounter-note.spec.ts`.

**Interfaces:** POST encounter notes, PATCH note, POST note sign/addenda sesuai spec; `(*clinical.Service).Sign(ctx context.Context, tx pgx.Tx, noteID uuid.UUID, expectedVersion int64) (NoteDTO, error)` memakai command wrapper T03. Allergy GET/POST patient allergies, verify/corrections dan PUT allergy-assessment; unknown/no_known_allergies/allergies_recorded berbeda, koreksi bukan delete.

- [ ] Tulis `TestPatientEpisodeMismatch`, `TestSingleEntryConcurrent`, `TestSignedNoteImmutable`, `TestSignReplayOnce`, `TestAddendumPreservesOriginal`, `TestAllergyPermission`, `TestAllergyCorrectionHistory`, `TestStaleAllergy412`, `TestNoKnownCannotHideActiveAllergy`; UI `NetworkFailureDoesNotShowSaved`.
- [ ] Jalankan `go test -tags=integration ./internal/clinical` dan unit UI; buktikan red. Implementasikan draft server-side, SOAP + fields versioned, sign evidence dan addendum, allergy lifecycle concurrency/audit.
- [ ] Header pasien/episode/alergi persisten, pending/saved/failed/conflict terlihat; tidak ada PHI persisten browser. Signature aplikasi bukan otomatis tanda tangan tersertifikasi BSRE/Tilaka.
- [ ] Green + E2E sign/addendum, restart/refresh, keyboard dan correction history; G1 tetap demonstrasi sintetis.

### T07 — Resep dan safety guards

**Requirements:** FR-06/02. **Dependensi:** T04/T06, D04/D05.

**Files:** `internal/medication/prescription.go`, `prescription_service.go`, `handler.go`, `safety.go`, `prescription_test.go`, `web/src/features/medication/PrescriptionEditor.tsx`.

**Interfaces:** POST encounter prescriptions, POST prescription sign; `SafetyResult` passed/warning/blocked/unavailable + rule/version/evidence/reason/overridable. Decimal doses/unit, route/frequency/duration, allergy/safety evidence; sumber clinical database disahkan, bukan rules karangan agent.

- [ ] Tulis `TestInactiveDrugRejected`, `TestDoseNeedsUnit`, `TestUnknownAllergyNotNone`, `TestSafetyUnavailableNotPassed`, `TestNonOverridableBlocked`, `TestOverrideNeedsReason`; plafon exact boundary/over-boundary, kronis/nonkronis, merged/null/false/true memakai oracle D05.
- [ ] Jalankan `go test -tags=integration ./internal/medication`; buktikan semua kasus di atas benar-benar dieksekusi, bukan filter 0 tests.
- [ ] Implementasikan guard dan policy version/evidence sign; current safety state dibaca otoritatif. Jika sumber interaksi unavailable, status dan blocking/override mengikuti kebijakan disahkan, tidak menyebut pemeriksaan lengkap.
- [ ] Green UI/backend + review farmasi; partial/racikan/substitusi ditandai unsupported/retained berizin sampai child spec siap.

### T08 — Draft dan approval dispensing atomik

**Requirements:** FR-07/08. **Dependensi:** T03/T07/T09/T10.

**Files:** `internal/medication/dispense.go`, `dispense_service.go`, `dispense_handler.go`, `dispense_test.go`, `web/src/features/medication/DispenseReview.tsx`.

**Interfaces:** POST `/prescriptions/{id}/dispenses` membuat draft dari signed order, business uniqueness satu active fulfillment penuh; GET dispense, POST approve/reverse dengan version/key. `(*medication.Service).ApproveDispense(ctx context.Context, tx pgx.Tx, id uuid.UUID, expectedVersion int64) (DispenseDTO, error)` memanggil `inventory.Apply` T10 dan `billing.AppendCharge` T09 pada tx yang sama, tanpa commit anak.

- [ ] Tulis `TestSignedOrderCreatesOneDraft`, `TestUnsignedOrderCannotDispense`, `TestApproveThreeFromTenLeavesSeven`, `TestReplayStillSeven`, `TestDifferentKeysSameDispenseOnce`, `TestParallelTwoFromThreeOnce`, `TestChargeFailureRollsBackAll`, `TestReversalCompensatesOnce`.
- [ ] Jalankan `go test -tags=integration ./internal/medication`; buktikan red. Implementasikan stock conditional update/row lock, business uniqueness source action, status/charge/audit/outbox/receipt atomic.
- [ ] Uji dua koneksi dan crash commit-before-response; tidak ada double deduction. Negative default rejected; partial support hanya mini-spec disahkan.
- [ ] Green + operator draft–review–approve–reverse; inventory dan billing service menerima tx explicit, bukan diam-diam pool terpisah.

### T09 — Charges, invoice, pembayaran/reversal

**Requirements:** FR-08. **Dependensi:** T03/T04/T05, D05.

**Files:** `internal/billing/charge.go`, `service.go`, `handler.go`, `billing_test.go`, `internal/payments/ledger.go`, `handler.go`, `payment_test.go`, `web/src/features/billing/InvoiceView.tsx`, `PaymentForm.tsx`.

**Interfaces:** `billing.AppendCharge(ctx context.Context, tx pgx.Tx, input ChargeInput) (uuid.UUID, error)` tanpa commit; input source-action unique, encounter/group, tariff version, exact quantity/share. POST billing-groups; POST group invoices dari unbilled charges; GET invoice dan POST finalize; POST invoice payments dan payment reverse. Hold/release/close/reopen exact endpoints dan state/guard ditetapkan mini-spec; semua perubahan version/key/reason/permission, tidak hanya seed invoice.

- [ ] Tulis `TestChargesCreateOneInvoice`, `TestFinalizeLocksSnapshot`, `TestUnfinalizedCannotPay`, `TestSharesEqualApprovedRounding`, `TestTariffHistory`, `TestMergedGroupHold`, `TestPaymentReplayOnce`, `TestCallbackDedup`, `TestReversalPreservesLedger`, `TestConcurrentPaymentNoOverpay`.
- [ ] Jalankan `go test -tags=integration ./internal/billing ./internal/payments`; buktikan red. Callback test applicable jika gateway pilot; jika retained, approval + dependency closure dicatat.
- [ ] Implementasikan exact decimal arithmetic/rounding oracle, allocation invoice/charge dan immutable payment/reversal ledger. Clinical completed tidak otomatis paid/closed.
- [ ] Green + rekonsiliasi keuangan atas pajak/diskon/split; integrasikan charge T08 dan future-dependency guard T05 sebelum G2.

### T10 — Stok awal, receipt/adjustment dan batch/expiry

**Requirements:** FR-09. **Dependensi:** T03/T04 dan policy konversi/valuation T01.

**Files:** `internal/inventory/receipt.go`, `adjustment.go`, `ledger.go`, `service.go`, `handler.go`, `inventory_test.go`, `web/src/features/inventory/StockReceiptForm.tsx`.

**Interfaces:** POST stock-receipts + approve; POST stock-adjustments + approve, semua reviewable draft, reason/permission/version/key. `inventory.Apply(ctx context.Context, tx pgx.Tx, change StockChange) error` dipakai T08; StockChange source-action, location/item/batch/expiry, `decimal.Decimal` base quantity/reason. Nullable key uniqueness explicit; receipt/adjustment bukan direct set saldo.

- [ ] Tulis `TestBaseQuantityEqualsBatchSum`, `TestConversionPositive`, `TestReceiptReplayOnce`, `TestLegacyNoExpirySemantic`, `TestAdjustmentPermissionReason`, `TestNullBatchBalanceUnique`, `TestLedgerBalanceReconciles`.
- [ ] Jalankan `go test -tags=integration ./internal/inventory`; buktikan red. Implementasikan ledger/conditional balance update dan quantity conversions exact.
- [ ] Green receipt–approve–adjustment multi-batch/satuan; sum movements = perubahan saldo. Dispense–reverse journey baru setelah T08, bukan dependency cycle.
- [ ] Procurement penuh/konsinyasi/average cost lanjut W4 jika tidak pilot; retained path dan valuation requirement harus disahkan, bukan dihapus diam-diam.

### T11 — Durable delivery dan adapter vendor

**Requirements:** FR-10/15. **Dependensi:** T03; adapter konkret D06/domain terkait.

**Files:** `internal/integrations/dispatcher.go`, `delivery.go`, `handler.go`, `dispatcher_test.go`, `internal/integrations/<provider>/adapter.go`, `contract_test.go`, `testdata/`, `ops/integration-reconciliation.md`. Placeholder provider wajib diganti nama/versi konkret pada mini-spec.

**Interfaces:** `Adapter.Deliver(ctx context.Context, msg Message) (DeliveryResult, error)` hanya interface boundary beberapa provider; result delivered/retryable/permanent_failure/unknown_remote + safe code/reference/retry delay. Dispatcher mencatat remote mapping; adapter bukan penulis domain. Retry usulan 1m/5m/15m/1h/4h/12h + bounded jitter, enam retry otomatis kecuali kontrak vendor lain disahkan.

- [ ] Tulis `TestTwoWorkersClaimOnce`, `TestBookingOrder`, `TestCrashLeaseExpiry`, `TestExpiredWorkerCannotComplete`, `TestRemoteAcceptedTimeoutUnknown`, `TestMetadataErrorUnderHTTP200`, `TestExpectedResourcesIncomplete`, `TestSecretRedaction`, `TestShutdownBoundsRequests`.
- [ ] Jalankan `go test -tags=integration ./internal/integrations/...`; buktikan red. PostgreSQL short claim SKIP LOCKED/RETURNING + predecessor guard/lease/fencing; commit claim sebelum HTTP. Completion conditional lease, lease hilang/timeout ambigu tidak blind resend. Redis wakeup saja, bounded polling tetap ada.
- [ ] Gunakan net/http client timeout/body limit, connection reuse, context dan error parsing explicit. Signing/encoding/compression/decrypt/status tested fixture sintetis per versi; tidak copy silent catch C#. Library kompresi/vendor dipin setelah fixture compatibility.
- [ ] Green dua worker/restart; sandbox tests `vendorsandbox` hanya dengan izin. SATUSEHAT lengkap berarti expected resource set + dependencies + per-resource outcomes, bukan data lokal ada.

### T12 — Reporting dan dokumen tanpa dependency backend .NET

**Requirements:** FR-11, NFR-05. **Dependensi:** T09/T11, D08.

**Files:** `research/report-engine-spike.md`, `internal/reporting/handler.go`, `service.go`, `renderer.go`, `report_test.go`, `templates/`, `testdata/`, `ops/reporting-compatibility.md`.

**Interfaces:** POST report render dengan reportCode/parameter whitelist, menghasilkan job/document ID; GET download authorized/audited. Go membentuk dataset PostgreSQL, HTML template terkontrol, renderer privat Chromium/Gotenberg HTTP. Binary Go tidak memuat Telerik/.NET. Renderer pilihan belum final sampai spike D08.

- [ ] Spike report kritis: font/barcode/page breaks/signature evidence dan PDF, format ekspor yang wajib, licensing, resource/time limits. Renderer hanya menerima HTML/assets allowlist; egress/file access dibatasi untuk mencegah SSRF/local-file read. Jangan kirim HTML/script/URL arbitrary dari user ke browser renderer.
- [ ] Tulis `TestDatasetTotalsMatch`, `TestNullServiceDateFilters`, `TestFacilityOverrideExplicit`, `TestUnauthorizedExport`, `TestPDFTextPagesBarcode`, `TestRendererBlocksExternalFetch`; golden dataset/output disahkan owner. Unit renderer stub default; engine test lokal bertag integration.
- [ ] Jalankan `go test -tags=integration ./internal/reporting`; red lalu implementasi minimum query/dataset/HTML/render contract. Rewrite SP T-SQL, report transaksi target tidak bergantung DB legacy yang tidak menerima write baru.
- [ ] Green golden PDF/export, visual tolerance approved bukan hash PDF tunggal. Jika report lama retained, service terisolasi disetujui dan ada exit plan; tidak menjadi jalan pintas klaim semua template kompatibel.

### T13 — Migrator Go lintas engine dan legacy archive

**Requirements:** FR-14. **Dependensi:** T01 + model dimigrasikan stabil; dataset pilot penuh T04–T12; D02/D07/D10 untuk data nyata.

**Files:** `cmd/migrate/main.go`, `internal/migration/runner.go`, `checkpoint.go`, `identity_map.go`, `migration_test.go`, `internal/legacyarchive/handler.go`, `ops/migration.md`.

**Interfaces:** `go run ./cmd/migrate --mode=validate --batch-id=<id> --mapping=<file>`; mode lain dry-run/apply. Koneksi dari secret store bukan CLI/log; SQL Server `go-mssqldb` database/sql read-only, PostgreSQL pgx. Dry-run tidak menulis source/target business/checkpoint; apply checkpoint target dan stable ID map unique.

- [ ] Tulis `TestBatchRerunNoDuplicate`, `TestLeadingZeroMapping`, `TestNullableFlagPreserved`, `TestBrokenRelationQuarantined`, `TestMoneyStockReconcile`, `TestDocumentChecksum`, `TestCrashResumesCheckpoint`.
- [ ] Jalankan `go test -tags=crossengine ./internal/migration`; red di SQL Server sumber sintetis + PostgreSQL target. Fixture collation/case/accent/trailing spaces/null uniqueness, identity, rowversion, numeric overflow/scale, dates/timezone, binary/signature dan SP/trigger/report semantics.
- [ ] Implementasikan deterministic batch dependency order/checkpoint/mapping; exact numeric scan tidak melalui float. Row counts + checksum canonical lintas engine, totals uang/stok dan relasi diuji, bukan hash byte raw yang berbeda serialisasi dianggap salah/benar otomatis.
- [ ] Green rerun dua kali dan crash; accepted/quarantined/excluded beserta owner. Quarantine belum parity; arsip read-only tetap authorized + durable read audit.

### T14 — Hardening, lifecycle, UAT dan recovery/cutover

**Requirements:** FR-14/15, seluruh NFR. **Dependensi:** T02–T13 + T17 dan policy pilot resolved.

**Files:** `web/e2e/pilot-journey.spec.ts`, `internal/recovery/recovery_test.go`, `internal/governance/lifecycle.go`, `lifecycle_test.go`, `ops/data-lifecycle.md`, `ops/pilot-acceptance.md`, `ops/cutover.md`, `ops/rollback.md`, `ops/backup-restore.md`, `ops/load-profile.md`, `ops/security-review.md`, `ops/write-ownership.csv`.

**Interfaces:** ownership matrix capability/dataset/source-of-truth before/during/after, freeze, replay/reconciliation/owner. Runbook abort criteria/time budget/PIC. Retention class/trigger/legal hold/approval/purge evidence; secrets/keys tidak dipurge sembarang.

- [ ] E2E operator pasien–registrasi–alergi–note/sign–resep–receipt/dispense–billing group/invoice/finalize/payment–report. Seed hanya identitas/master minimum; resource bisnis perantara dibentuk via API/UI, bukan fixtures yang menyembunyikan workflow hilang.
- [ ] Uji NFR-02 load envelope dengan hardware/distribusi/cache cold/Redis outage tercatat; NFR-04 keyboard/screen reader/zoom/manual; threat model + dependency/secret scan, go vet/vuln/race seluruh kategori lokal. Target bukan hasil yang boleh diklaim tanpa run.
- [ ] Lifecycle D07: `TestLegalHoldBlocksPurge`, `TestReceiptCleanupKeepsUniqueness`, `TestOutboxCleanupPreservesRemoteMap`, `TestPurgeAuthorizedAudited`, `TestSignedReferenceResolvable`. Default tidak purge sebelum policy approved; key retention/decryptability mengikuti retensi data terenkripsi.
- [ ] Restore PostgreSQL base+WAL/PITR, dokumen/config/KMS key versions, ukur RPO/RTO. Revoke/expire session restore sesuai policy agar sesi logout tidak hidup kembali. Redis rebuild kosong. Uji API/worker crash/shutdown/commit/failover/remote timeout dengan signed/financial records tetap terhitung.
- [ ] Jalankan inventorycheck mode release; included AC/NFR tanpa evidence/approval/dependency closure gagal. Simulasi cutover disposable: legacy freeze/final delta/reconcile/switch ownership, tulis data target, abort; buktikan replay/preservation semua write baru. Jika reverse mapping tidak terbukti, abort/recovery alternatif harus disahkan sebelum pilot.
- [ ] UAT klinis/farmasi/keuangan/security/ops dan G3; produksi hanya otorisasi terpisah, unit/fasilitas terbatas dan dukungan operator. Dokumen bukan izin cutover.

### T15 — Mini-spec/plan klinis W3

**Requirements:** FR-12 + FR-10/11/14 terkait. **Dependensi:** T01; child implementasi memakai foundation verified.

**Files:** `specs/inpatient-adt/spec.md`, `specs/nursing-medication-administration/spec.md`, `specs/diagnostics/spec.md`, `specs/surgery-blood-nutrition/spec.md`, `specs/claims/spec.md`, masing-masing plan/fixtures/test map. Pecah per owner/protokol, tidak placeholder kosong.

**Interfaces:** Go package/API exact, entity ownership/state/guard, legacy mapping, clinical policy source, permission, report/vendor/retention dependency dan cutover ownership. Definisi ADT/order/result/administration/claim final-reedit terlebih dahulu, bukan generic status.

- [ ] Telusuri capability aktif bersama owner, classify retained/retired/replaced dan approval.
- [ ] Tetapkan acceptance bed concurrency, critical result acknowledgement/escalation, medication administration, correction history, discharge versus financial close dan claim state.
- [ ] Susun child tasks kecil Go/SQL/UI dengan exact signatures/tests/evidence AC/NFR; semua requirement FR-12 punya disposition.
- [ ] Approval mini-spec/plan sebelum implementasi; T15 selesai dokumen bukan W3 selesai produk.

### T16 — Mini-spec enterprise/operasional W4 dan retirement

**Requirements:** FR-09 lanjut/13/11/14. **Dependensi:** T01 dan ledger/master contracts relevan.

**Files:** `specs/procurement-inventory/spec.md`, `specs/finance/spec.md`, `specs/hr-payroll/spec.md`, `specs/hospital-operations/spec.md`, masing-masing plan; `ops/legacy-retirement.md`.

**Interfaces:** Go/API/SQL contracts jurnal/AP/AR, valuation/consignment, payroll period/master workforce, segregation of duties, initial balance/history/report. Pecah operations per domain bila owner berbeda; fungsi PA dikonfirmasi bukan ditebak.

- [ ] Semua modul aktif FR-13 punya owner replace/retain/retire dan oracle.
- [ ] Child spec/test tutup buku, saldo awal, valuation, procurement approvals, payroll retroactive dan domain operasi.
- [ ] Review scope HR/payroll versus PHI klinis, retensi dan UAT; approval sebelum child implementation.
- [ ] Retirement hanya setelah semua capability aktif replaced/retained/retired berizin, arsip usable, legal hold/retensi, vendor credentials dan restore verified. G4 butuh seluruh child implementation selesai; decommission memerlukan izin khusus.

### T17 — Redis cache/fan-out dan degraded mode

**Requirements:** FR-15, NFR-01/02/03/05. **Dependensi:** T00/T01, integrasi T03/T05/T11 sebelum done; wajib sebelum G3.

**Files:** `internal/platform/cache/redis.go`, `reference.go`, `redis_test.go`, `internal/queueing/wakeup.go`, `ops/redis.md`.

**Interfaces:** `cache.LoadReference(ctx context.Context, facilityID uuid.UUID, versionedKey string, load func(context.Context) ([]byte, error)) ([]byte, error)` hanya allowlisted non-PHI DTO, tanpa generic method C#. TTL 300s jitter negatif0–30s (270–300s), namespace environment/facility/capability/version/id. Go-redis shared pooled client, Pub/Sub scope/version opaque tanpa patient IDs. Wakeup membaca PostgreSQL replay/projection, bukan allocator cursor atau lock bisnis.

- [ ] Tulis `TestCacheMissLoadsPostgres`, `TestExpiryReloads`, `TestPostCommitVersionedInvalidation`, `TestLostInvalidationCannotChangeSafety`, `TestRedisOutageBoundedFallback`, `TestRestartNoBusinessLoss`, `TestLostPubSubReplaysPostgres`, `TestNoPHIKeysValues`, `TestReadyDegradedWithFallback`.
- [ ] Jalankan `go test -tags=redisintegration ./internal/platform/cache ./internal/queueing`; red lalu implementasi timeout/context/circuit-breaker/bounded fallback dan invalidation setelah commit. Permission/stock/final price/safety selalu source, tidak memakai Redis Streams/lock/transaction queue yang belum dibutuhkan.
- [ ] Dua instance, disconnect/restart/eviction/drop Pub/Sub; SSE converge via bounded polling/replay. Auth/ledger/receipt/audit tetap benar; canceled consumer/shutdown tidak leak goroutine.
- [ ] Catat TLS/ACL/private network, memory/eviction budget, pool/timeouts, latency/hit/miss/error/fallback metrics dan rebuild setelah restore; tidak ada identifier pasien pada metrics. Lisensi/client support disahkan sebelum deploy.

## 4. Traceability ringkas

| Requirement | Pemilik | Bukti minimum |
|---|---|---|
| FR-01 | T02, lintas fitur | Auth denial/session/CSRF/read audit durable |
| FR-02 | T04/T07/T09/T10 | Versioned master, tariff, exact decimal/conversion |
| FR-03 | T04/T13 | MRN, correction/merge/version/history/identity map |
| FR-04 | T05/T11 | Slot concurrency, replay/privacy, remote order |
| FR-05 | T06/T13 | Note/sign/addendum, allergy lifecycle, legacy mapping |
| FR-06 | T07 | Safety unavailable/override, plafon/null fixtures |
| FR-07 | T03/T08/T10 | Same pgx.Tx, rollback/concurrency/no double stock |
| FR-08 | T09/T08/T14 | Invoice/payment/reversal exact totals/reconciliation |
| FR-09 | T10/T16 | Receipt/adjustment ledger; procurement child specs |
| FR-10 | T11/T15 | Per-version fixture/sandbox/lease/order/unknown remote |
| FR-11 | T12/T15/T16 | Go dataset + renderer golden/output/auth |
| FR-12 | T15 | Mini-spec + child implementation/UAT gates |
| FR-13 | T16 | Active module dispositions + child implementation |
| FR-14 | T13/T14 | Cross-engine mapping/checkpoint/quarantine/recovery |
| FR-15 | T00/T11/T14/T17 | Lifecycle host/data, PITR, degraded Redis, ops |
| NFR-01 | T02/T03/T11/T12/T14/T17 | Auth, crypto/OIDC, SQL/renderer boundary, scans |
| NFR-02 | T14/T17 | Recorded envelope/hardware/cold cache/fallback |
| NFR-03 | T14/T17 | PITR, key retention, session restore/cache rebuild |
| NFR-04 | T04/T05/T06/T14 | Keyboard/focus/reader/zoom/persistent alert |
| NFR-05 | T00/T12/T17 | Pinned Go/SQL/Redis/tooling, clean build/race/vet |
| NFR-06 | T01/T02/T03/T14 | AC/test/evidence/owner map, audit/correlation |
| NFR-07 | T04/T06/T09/T13 | Bahasa Indonesia, date/zone/currency exact |
| NFR-08 | T11/T12/T15 | Versioned adapter contract/sandbox/renderer |

## 5. Handoff

Tidak ada estimasi kalender sebelum inventory/owner/kualitas data/vendor/lisensi diketahui. Task blocked tidak diberi centang dengan mock happy-path sebagai pengganti kontrak bisnis. Setelah task: file/AC IDs, bukti red/green aktual, batas pengujian, blocker dan next dependency; setelah wave: review lintas fitur. W3/W4 belum fully specified sampai child specs disahkan. Tiga dokumen ini tetap perencanaan, bukan aplikasi yang sudah dibangun atau diuji.
