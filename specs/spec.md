# Specification — Clinixera SIMRS

Versi: 1.3 · Tanggal: 2026-12-13 · Status: Go + React 19/TypeScript + PostgreSQL + Redis **CONFIRMED** pengguna; spesifikasi bisnis dan keputusan teknis lain tetap **PROPOSED** berbasis eksplorasi source selektif.

Dokumen pengatur: [`constitution.md`](constitution.md). Rencana: [`plan.md`](plan.md).

Nama produk: **Clinixera**. `TARGET_ROOT`: `D:/Nuno/clinixera`; dokumen aktif: `TARGET_ROOT/specs/`. `LEGACY_ROOT`: `D:/Source/avicenna-emr`, read-only. Link antardokumen relatif folder specs; path implementasi relatif TARGET_ROOT. Referensi E01–E16 memakai path absolut legacy atau relatif LEGACY_ROOT, tidak relatif proyek baru.

## 1. Tujuan, batas, dan cara membaca

Membangun ulang SIMRS sebagai aplikasi web modern yang dapat dipelihara, diuji, dan dioperasikan secara bertahap. Perilaku klinis, finansial, stok, pelaporan, dan integrasi yang disahkan menjadi kontrak; struktur UI serta DAL lama tidak harus dipertahankan.

Pengguna mengotorisasi analisis dan dokumen, bukan implementasi atau go-live. Keputusan Go + React 19/TypeScript + PostgreSQL + Redis **CONFIRMED** melalui permintaan pengguna pada 2026-12-13; rekomendasi backend .NET ditarik, Hono tidak dipilih. Modular monolith satu deployment dikonfirmasi pengguna pada 2026-12-16 melalui ADR-003. Kebutuhan target lain **PROPOSED**, kecuali bukti lama **OBSERVED** atau keputusan yang disahkan eksplisit. Persetujuan stack tidak sama dengan validasi pemilik proses.

Ini spesifikasi induk seluruh SIMRS dan spesifikasi awal vertical slice pertama. Modul lanjutan harus memiliki kontrak rinci sebelum dikerjakan: state/guard, permission, data mapping, API, contoh sintetis, serta acceptance tests. Dokumen ini tidak mengklaim mengekstrak seluruh aturan dari puluhan ribu file.

### Hasil yang dituju

1. Alur pasien–kunjungan–catatan klinis–resep–farmasi–stok–tagihan dapat diuji end-to-end.
2. Setiap data penting punya sumber, versi, pemilik, serta audit yang dapat ditelusuri.
3. Perubahan modul baru tidak mengharuskan menyalin aturan ke banyak code-behind.
4. Build dan deployment dapat direproduksi tanpa direktori DLL pribadi developer.
5. Penggantian legacy memiliki pembuktian parity, pemulihan, dan batas write ownership.

### Bukan tujuan baseline

- Menyalin semua layar atau semua varian fasilitas tanpa memeriksa penggunaan.
- Big-bang cutover seluruh layanan, microservices sejak awal, atau replikasi bug legacy. Migrasi SQL Server ke PostgreSQL termasuk lingkup, tetapi dilakukan per capability dengan parity dan write ownership yang jelas.
- Aplikasi mobile native, operasi klinis offline, portal pasien, dan SaaS multi-tenant sebelum ada kebutuhan terkonfirmasi.
- Membuat PACS/LIS, engine klaim, penyedia identitas, atau sertifikasi tanda tangan sendiri.
- Diagnosis/dosis otomatis berbasis AI generatif. AI agent adalah alat pengembangan, bukan fitur klinis wajib.

## 2. Baseline legacy dan bukti

**OBSERVED:** solution berisi 14 proyek. Inventaris Git awal menemukan sekitar 16.249 file di aplikasi utama, 2.395 di BusinessObject, 5.573 di ReportLibrary, dan 1.107 di ReportLibrary.Custom; termasuk resource/generated/designer, bukan hitungan fitur atau source C# murni. Snapshot angka bukan target ukuran rebuild.

| ID bukti | Fakta source yang relevan | Rujukan source LEGACY_ROOT (path absolut) |
|---|---|---|
| E01 | Aplikasi utama menargetkan .NET Framework 4.6.2; MVC 5.2.7; Telerik Web UI | `D:/Source/avicenna-emr/Temiang.Avicenna/Temiang.Avicenna.csproj:26,433,469` |
| E02 | Provider DAL diinisialisasi; Web API didaftarkan sebelum MVC | `D:/Source/avicenna-emr/Temiang.Avicenna/Global.asax.cs:31,50-61` |
| E03 | Permission terkait user/program dan tindakan tambah, ubah, approval, unapproval | `D:/Source/avicenna-emr/Temiang.Avicenna.Common/BaseControl/Obsolete/BasePage.cs:60-125` |
| E04 | SQL Server provider memakai SqlClient, query dan SP; DAL internal, bukan EF Core | `D:/Source/avicenna-emr/Temiang.Dal.SqlClientProvider/DataProvider.cs:20-21,263-281,489-606` |
| E05 | Registrasi menyimpan banyak objek dalam scope transaksi; pasien dan episode terpisah | `D:/Source/avicenna-emr/Temiang.Avicenna/Module/RADT/Registration/RegistrationDetail.aspx.cs:5434,7190-7282,7491-7553` |
| E06 | Asesmen memiliki single-entry bersyarat, signature wajib bersyarat; menyimpan assessment, SOAP, extra fields | `D:/Source/avicenna-emr/Temiang.Avicenna/Module/RADT/Cpoe/EmrCommon/Assessment/AssessmentEntry.aspx.cs:216-319` |
| E07 | Guard resep mencakup item nonaktif, plafon, kronis/nonkronis, dan beberapa jenis lock | `D:/Source/avicenna-emr/Temiang.Avicenna/Module/RADT/Cpoe/EmrCommon/Medication/PrescriptionEntry.aspx.cs:398-550`; `D:/Source/avicenna-emr/Temiang.Avicenna.BusinessObject/Custom/Registration.cs:304-317` |
| E08 | Approval resep memotong stok dalam satu scope; komentar mencatat risiko double deduction jika transaksi dipisah | `D:/Source/avicenna-emr/Temiang.Avicenna/Module/Charges/Dispensary/PrescriptionSales/PrescriptionSalesDetail.aspx.cs:3886-3936` |
| E09 | Penerimaan barang memeriksa konversi kuantitas dan detail batch/expiry | `D:/Source/avicenna-emr/Temiang.Avicenna/Module/Inventory/Warehouse/PurchaseOrderReceive/PurchaseOrderReceiveDetail.aspx.cs:299-434,549-565` |
| E10 | Hold/close billing berlaku pada kelompok registrasi merge, dengan histori; bukan satu flag klinis | `D:/Source/avicenna-emr/Temiang.Avicenna/Module/Charges/Billing/FinalizeBilling/FinalizeBillingVerification.aspx.cs:4599-4669` |
| E11 | PCare/VClaim/Antrol memiliki signing, envelope, kompresi/dekripsi atau task ordering spesifik | `D:/Source/avicenna-emr/Temiang.Avicenna.Bridging.PCare/Utils.cs:136-177,386-410`; `D:/Source/avicenna-emr/Temiang.Avicenna.Common/BPJS/VClaim/v1.1/Service.cs:81-94,141-158`; `D:/Source/avicenna-emr/Temiang.Avicenna.Common/BPJS/Antrian/AntrolTaskQueueHelper.cs:25-68,144-220` |
| E12 | Adapter e-Klaim/IDRG mempunyai state/method spesifik dan kemungkinan gateway lokal | `D:/Source/avicenna-emr/Temiang.Avicenna.Common/Inacbg/v510/Service.cs:83-197,335-441`; `D:/Source/avicenna-emr/Temiang.Avicenna.Common/Inacbg/Helper.cs:66-82` |
| E13 | SATUSEHAT memakai OAuth, resource REST, menyimpan ResultID, request/error; orkestrasi terkait business object | `D:/Source/avicenna-emr/Temiang.Avicenna.Bridging.SatuSehat/BusinessObject/BaseUtil.cs:75-90,126-184,208-233`; `D:/Source/avicenna-emr/Temiang.Avicenna.Bridging.SatuSehat/Utils.cs` |
| E14 | Report compiled class/TRDX, SP konfigurabel dan override fasilitas | `D:/Source/avicenna-emr/Temiang.Avicenna/Module/Reports/ReportViewer.aspx.cs:285-308,924-934,1011-1020`; `D:/Source/avicenna-emr/Temiang.Avicenna.BusinessObject/Util/ReportDataSource.cs:20-60,130-160` |
| E15 | Test lama mencakup integrasi yang dapat menulis DB/memanggil remote; bukan suite unit terisolasi | `D:/Source/avicenna-emr/Temiang.Avicenna.UnitTest/Handono/Crud/InsertUpdateTest.cs:26-33,49`; `D:/Source/avicenna-emr/Temiang.Avicenna.UnitTest/Handono/Bridging/Apotek/ServiceTests.cs:21-44` |
| E16 | Workspace memiliki perubahan realtime queue dan route fallback `legacy=1`; belum menjadi bukti deploy | `D:/Source/avicenna-emr/Temiang.Avicenna/RouteConfig.cs:8-35`; `D:/Source/avicenna-emr/docs/superpowers/plans/2026-12-07-queueing-realtime-progress.md` |

Rujukan baris adalah snapshot eksplorasi; agent wajib memverifikasi ulang saat bekerja. E05–E15 sebagian diperoleh dari pembacaan agent terpisah atas snapshot Git. Perubahan lokal yang belum committed tidak otomatis tercakup; E16 diperiksa di workspace asli. Laporan agent adalah petunjuk bukti, bukan pengganti pembacaan untuk task implementasi.

**UNKNOWN:** skema/constraint/trigger produksi, versi SQL Server, fasilitas serta modul aktif, volume/beban, kontrak vendor aktif, konfigurasi penjamin, kebijakan pembulatan, cakupan audit dan tanda tangan, hasil tes aktual. MCP DB gagal tersambung saat analisis. Build, test legacy, dan panggilan layanan tidak dijalankan.

## 3. Aktor dan cakupan capability

| Aktor usulan | Kebutuhan pokok | Batas akses |
|---|---|---|
| Admisi/pendaftaran | Identitas, appointment, registrasi, antrean, penjamin | Fasilitas/unit dan tindakan yang diizinkan |
| Dokter/tenaga klinis | Asesmen, SOAP, diagnosis, order, sign/addendum | Episode/pasien dalam cakupan pelayanan |
| Perawat/bidan | Asesmen dan observasi, care plan, pelaksanaan tindakan | Kewenangan profesi dan unit |
| Apoteker/operator farmasi | Telaah, dispensing, retur, mutasi terkait | Lokasi stok dan kewenangan approval |
| Kasir/billing | Tarif, split penjamin, pembayaran, tutup/reversal | Segregation of duties dan batas nilai |
| Gudang/pengadaan | PO, penerimaan, distribusi, batch/expiry, opname | Gudang, approval, dan dokumen |
| Penunjang | Order, hasil, validasi dan koreksi hasil | Jenis layanan dan verifikator |
| Casemix/klaim | Eligibility, SEP, coding, grouping/finalisasi klaim | Kontrak penjamin dan state klaim |
| HR/keuangan/operasional | Workflow nonklinis sesuai modul aktif | Domain masing-masing; tidak otomatis boleh membaca EMR |
| Administrator/auditor | Konfigurasi, permission, audit, rekonsiliasi | Admin teknis bukan akses klinis tanpa batas |

Role di atas bukan grant otomatis. Matriks permission aksi × unit × fasilitas × konteks pasien harus disahkan pada discovery.

### Peta cakupan dan release gate

| Wave | Capability | Batas deliverable |
|---|---|---|
| W0 | Discovery, risk register, kontrak, skema aktual, daftar laporan, pemilik proses | Tanpa perubahan produksi |
| W1 | Identitas/permission, master minimum, pasien, registrasi rawat jalan, antrean internal, asesmen bertanda tangan | Demonstrasi sintetis; belum go-live layanan lengkap |
| W2 | Resep, dispensing, stok batch/expiry, biaya/tagihan rawat jalan, pembayaran/reversal minimum, integrasi wajib fasilitas, laporan kritis | Kandidat pilot rawat jalan setelah seluruh dependency layanan aktif siap |
| W3 | Rawat inap/IGD, ADT/bed transfer, nursing, administration obat, penunjang, operasi, darah, gizi, discharge, klaim lanjut | Spec dan UAT tersendiri sebelum cutover layanan terkait |
| W4 | Pengadaan/inventory lanjut, GL/AP/AR/asset, HR/payroll, CSSD/laundry, ambulance, CRM/incident/PA dan laporan lanjut | Diprioritaskan menurut inventaris aktif; bukan dihapus dari cakupan tanpa persetujuan |

### Urutan pilot yang dikonfirmasi pengguna — T01.1

**CONFIRMED** melalui percakapan T01.1: sasaran produk berupa **rumah sakit**, mulai **satu poli rawat jalan**. Pengguna masih mengembangkan sendiri, belum ada tim rumah sakit; pengguna menjadi owner produk/teknis pengembangan, bukan pengganti owner klinis, farmasi, keuangan atau legal. Target sekarang **prototipe pengembangan dengan data sintetis dan environment disposable**, bukan pilot operasional.

**CONFIRMED:** urutan pengembangan memakai **stabilitas teknis sintetis**: **P1 umum/bayar sendiri**, setelah P1 stabil teknis baru mengembangkan **P2 asuransi/perusahaan**, setelah P1 dan P2 stabil teknis baru mengembangkan **P3 BPJS**. P2 mempertahankan regresi P1; P3 mempertahankan regresi P1/P2. P1–P3 bukan pengganti wave W0–W4 atau gate G0–G4. Nama rumah sakit/poli nyata, owner domain, kontrak penjamin dan jadwal belum tersedia. **CONFIRMED** melalui pilihan pengguna: journey utama P1 **dengan resep uji fiktif** dan **tunai simulasi terlebih dahulu**; transfer/EDC/QRIS/gateway belum masuk pilihan pengembangan pertama. Seluruhnya data sintetis, tanpa pembayaran atau terapi nyata. Ini tidak menetapkan metode pembayaran rumah sakit kelak.

Gate teknis: alur sintetis lengkap dan skenario koreksi/rollback teruji; permission, relasi pasien–episode, retry/idempotency/concurrency, audit, gangguan dependency, Redis fallback dan backup/restore disposable terbukti; tidak ada defect keselamatan/keamanan high/critical terbuka atau kehilangan signed note/transaksi ganda/selisih uang-stok tak terjelaskan pada dataset uji. Scope test, oracle, hasil perintah dan penerimaan teknis pengguna dicatat; belum ada klaim gate lulus saat ini. Aturan bisnis belum disahkan tetap **PROPOSED/UNKNOWN**; fixture hanya contoh sintetis eksplisit dengan asal/status, bukan policy klinis/kontrak nyata. Fungsi yang memerlukan keputusan klinis/keuangan belum ada tetap blocked; dapat menguji boundary/invariant dengan stub yang dilabeli tanpa mengklaim parity atau safety validation lengkap. Tidak menciptakan dosis/ambang klinis/aturan pembayaran riil untuk melengkapi demo.

Gate operasional tetap terpisah: memerlukan mitra rumah sakit, owner domain berwenang, policy/kontrak disahkan, UAT operator, seluruh acceptance release, dependency wajib, keamanan/legal dan recovery, serta observasi layanan dengan durasi/volume/ambang yang disahkan. Semua ini **belum terpenuhi**; stabil teknis tidak memberi izin pemrosesan pasien nyata, pilot produksi atau go-live. Tidak perlu menunggu periode observasi layanan nyata untuk menilai gate teknis sintetis.

P1 tetap memerlukan integrasi, laporan, privasi/retensi dan dependency klinis yang wajib untuk layanan terpilih, termasuk SATUSEHAT bila diwajibkan hasil verifikasi D06/D07. Integrasi khusus asuransi/perusahaan dan BPJS tidak masuk pengembangan P1; ini bukan keputusan menonaktifkan atau memensiunkan layanan legacy. Detail TODO dan calon peran owner: [plan T01.1](plan.md#t011--todo-cakupan-pilot-dan-owner). Kontrak journey: [mini-spec P1 v0.2](p1-journey/spec.md), diterima pengguna sebagai desain teknis sintetis, termasuk fixture invoice 90000, batas reversal dan kontrak SYN-01; bukan policy operasional. Keputusan desain SYN-01 CLOSED: instruksi fiktif dan harness terisolasi dengan struktur passed terpisah dari clinical unavailable. Harness tidak masuk build normal; clinical unavailable pada runtime normal tetap memblokir sign/approval. Implementasi/tes SYN-01 belum dimulai; penerimaan bukan izin implementasi, approval domain atau bukti stabil.

W1 tidak boleh dipakai untuk menjanjikan penggantian SIMRS penuh. Rawat jalan BPJS tidak boleh dipilotkan hanya dengan antrean internal dan billing tunai bila kontrak BPJS aktif belum siap.

## 4. Arsitektur dan stack target

### Alternatif yang dipertimbangkan

| Alternatif | Kelebihan | Alasan bukan baseline |
|---|---|---|
| Upgrade in-place Web Forms ke framework lama yang lebih baru | Perubahan awal lebih kecil | Tidak memenuhi tujuan rebuild UI/runtime dan pemisahan aturan |
| Rewrite sekaligus dengan microservices dan cutover penuh | Kebebasan desain/deployment | Risiko parity serta operasi terlalu besar; PostgreSQL bukan alasan menambah big-bang |
| Modular monolith dengan SQL Server target | Mengurangi perubahan engine awal | Rekomendasi v1.0 digantikan keputusan pengguna memilih PostgreSQL dan Redis |
| Aplikasi baru modular monolith, PostgreSQL + Redis, penggantian bertahap | Stack target sesuai keputusan pengguna; transaksi lokal tetap satu DB | **Baseline v1.2** dengan backend Go; stack confirmed; bentuk modular monolith satu deployment kemudian confirmed pada ADR-003 (2026-12-16) |

### Baseline teknis

| Lapisan | Pilihan target (status mengikuti §1) | Ketentuan |
|---|---|---|
| Backend | Go 1.27.x + stdlib `net/http`/`http.ServeMux` | Pin supported patch/toolchain di `go.mod` dan CI image; tidak perlu Gin/Echo/Hono pada baseline |
| Persistence | `github.com/jackc/pgx/v5` + `pgxpool`, SQL berparameter | Transaksi `pgx.Tx` eksplisit, tanpa ORM; sqlc opsional setelah kebutuhan typed query terbukti. `github.com/microsoft/go-mssqldb` + `database/sql` hanya untuk sumber legacy/migrator |
| SQL migrations | `github.com/pressly/goose/v3` sebagai release CLI | SQL versioned di `migrations/`, satu migration job dengan role terpisah; binary/version dipin; forward-fix lebih aman untuk perubahan data irreversible |
| Decimal | `github.com/shopspring/decimal` dipin | Arithmetic exact; scan/encode PostgreSQL numeric lewat string desimal eksak atau `pgtype.Numeric` dengan mapping eksplisit; tidak melalui float |
| Database | PostgreSQL 19.x target terpisah | Major stabil terbaru yang tercantum di policy resmi saat review; pin patch/image digest setelah compatibility gate pgx, migration CLI, backup, extension dan reporting. PostgreSQL 18.x hanya fallback dengan ADR jika dependency 19 belum didukung |
| Cache/fan-out | Redis 8.12.x + `github.com/redis/go-redis/v9` supported | Seri stabil dari release resmi saat review; pin patch/digest dan lisensi. Cache non-PHI yang dapat dibangun ulang + Pub/Sub invalidation/wakeup best-effort, bukan transactional store |
| Frontend | React 19 + TypeScript strict + Vite | SPA same-origin, tanpa SSR yang belum dibutuhkan; pin patch/versi tooling supported saat bootstrap |
| Server state | TanStack Query | Cache in-memory, clear saat logout/pergantian scope; PHI tidak dipersistenkan di browser |
| UI | HTML semantik + CSS; primitive aksesibel bila perlu | Pilih satu library setelah spike keyboard/grid/datepicker; jangan campur suite besar |
| Auth | OIDC provider existing bila tersedia; Keycloak sebagai opsi bila belum ada | `github.com/coreos/go-oidc/v3/oidc` + `golang.org/x/oauth2`; BFF opaque cookie, PostgreSQL session/token terenkripsi dengan shared versioned KMS/secret-store keys, revocation/expiry; tidak membuat authorization server sendiri |
| API | REST JSON `/api/v1`, OpenAPI, Problem Details | DTO tervalidasi, optimistic concurrency dan idempotency untuk command berisiko |
| Background/realtime | Go worker loop dengan context + PostgreSQL durable outbox; Redis Pub/Sub wakeup + SSE | Replay/cursor dan urutan tetap PostgreSQL; polling bounded bila pesan Redis hilang. Tidak perlu broker tambahan/SignalR pada baseline |
| Dokumen | Metadata DB + object storage privat/S3-compatible atau storage existing terproteksi | URL akses pendek dan terotorisasi; uji checksum dan restore |
| Reporting | Template HTML terkontrol + Chromium headless/Gotenberg via HTTP privat, serta dataset Go/PostgreSQL | Spike font/barcode/pagination/signature/export dan lisensi sebelum final D08. Tidak menanam Telerik/.NET pada backend baru; report legacy dapat retained terisolasi dengan exit plan dan persetujuan eksplisit |
| Observability | Go `log/slog` dan OpenTelemetry Go | Redaksi PHI; metrics, traces, audit dipisahkan |
| Tests | Go `testing`/`httptest`, `go test -race`, PostgreSQL + Redis disposable, Vitest, Playwright | Cross-engine migration tests menambah SQL Server sumber sintetis; tooling dipin; test vendor opt-in dan sandbox |
| Delivery | Container image reproducible bila dependency mendukung; CI build/test/scan | Linux untuk core baru; legacy/report Windows tetap terisolasi bila dibutuhkan. Tidak wajib Kubernetes |

Lookup resmi 2026-12-13 mencantumkan Go 1.27.5; Go mendukung satu major sampai dua major lebih baru tersedia. Policy PostgreSQL mencantumkan 19.0 (rilis 2026-11-19, dukungan sampai 2031-11-19); release Redis yang terbaca 8.12.2. Lookup C00 terbaru beserta requirement library/frontend dan konflik sumber dicatat pada [compatibility matrix](../research/p1-compatibility.md). Kandidat belum dipin. Follow-up metadata menjelaskan pgx latest Release5.11 versus Go tag/proxy5.13 dan TypeScript source-root manifest versus published npm7.0.2 (release merujuk repo typescript-go). Kandidat app pgx5.13.0 dan TS7.0.2 masih perlu artefak/graph/build/smoke; pengguna memilih AGPLv3 untuk Redis tanpa modifikasi/proses terpisah khusus development/test lokal P1 sintetis. Redis-dev license decision bukan izin install atau legal clearance produksi; review ulang sebelum modifikasi/distribusi/bundling/deployment rumah sakit/SaaS/pihak ketiga. Artifact/notices/license graph belum selesai, smoke belum diotorisasi/dijalankan. Ini hasil lookup, bukan compatibility test atau C00 lulus. Go/pgx/PostgreSQL, go-redis, OIDC dan renderer wajib dibuktikan T00/T02/T12. Pin supported patch/toolchain/package/image digest yang lolos gate, bukan tag `latest` atau pre-release.

Referensi resmi: [Go releases](https://go.dev/doc/devel/release), [pgx v5](https://pkg.go.dev/github.com/jackc/pgx/v5), [PostgreSQL versioning](https://www.postgresql.org/support/versioning/), [Redis releases](https://github.com/redis/redis/releases). React/tooling tetap major 19; patch stable, TypeScript/Vite dan Node.js LTS untuk build/test frontend dipin T00. Node.js bukan runtime backend bisnis.

### Batas modul dan ownership

Modul logis: Access, MasterData, Patients, Encounters, Queueing, Clinical, Medication, Inventory, Billing, Payments, Diagnostics, Claims, Integrations, Reporting, Audit; modul lanjut ditambah sesuai W3/W4. Ini bukan perintah membuat satu project/class kosong per nama.

Satu binary Go host API + worker awal, satu DB target, dan satu frontend. Satu Go module; package feature di `internal/`, query/migration SQL eksplisit dan tes co-located. Ekstrak deployment worker terpisah hanya saat kebutuhan scaling/isolation terbukti; worker boleh memakai binary yang sama dengan mode berbeda.

```text
Browser / display
  Go net/http same-origin BFF + API
    Feature application services
      pgx.Tx / PostgreSQL target
        Business data + audit + idempotency + outbox + replay (satu commit)
      Redis: cache non-PHI + best-effort invalidation/wakeup
    Background dispatcher (PostgreSQL claim/lease, Redis bukan lock otoritatif)
      Adapter versi spesifik ke vendor
Legacy read adapter / migrator
  SQL Server legacy read-only + arsip dokumen berizin
```

DB target tidak menulis tabel legacy secara default. External consumer/provider dan report legacy dianggap trust boundary tersendiri.

### ADR-001 — PostgreSQL dan Redis (2026-12-13)

**Keputusan confirmed:** frontend React 19/TypeScript, database target PostgreSQL, Redis disertakan atas permintaan pengguna. **Konsekuensi:** baseline SQL Server target v1.0 ditarik; SQL Server tetap source legacy. Backend saat ADR-001 masih rekomendasi .NET; keputusan tersebut digantikan ADR-002 di bawah. Upgrade major berikutnya memerlukan ADR dan regression; latest bukan alasan melewati compatibility gate.

### ADR-002 — Backend Go (2026-12-13)

**Keputusan confirmed:** pengguna memilih Go dan menolak .NET untuk backend baru. Hono/TypeScript backend tidak dipilih. **Konsekuensi:** kontrak implementasi berganti menjadi Go net/http + pgx/go-redis, SQL migrations dan Go testing; EF Core, Npgsql, xUnit, ASP.NET session/Data Protection dan C# signatures bukan target. Report compiled Telerik/TRDX tidak diport otomatis: dataset + template/render contract harus dibangun ulang dan golden-tested. Sistem legacy dapat retained sementara dengan persetujuan/exit plan; backend Go tidak memerlukan runtime .NET.

### ADR-003 — Modular monolith dan batas domain (2026-12-16)

**CONFIRMED pengguna:** backend tetap **satu deployment/binary Go**, kode dipisah menurut domain. Core mengelompokkan akses/master/pasien/registrasi; RME mengelompokkan asesmen/alergi/catatan-sign/order klinis; antrian memiliki tiket/pemanggilan/display/realtime projection. Ini kelompok capability, bukan izin membuat satu package core raksasa: feature package parent dan pemilik tabel/write path tetap terpisah. Farmasi/inventory/billing/payments tidak ditumpuk ke core. PostgreSQL dan Redis adalah service/container terpisah dari backend, bukan setiap domain diberi deployment sendiri.

**Alasan:** pengembangan solo P1; transaksi lokal stok/biaya/audit/outbox tetap satu pgx.Tx, operasi/deployment lebih sederhana. **Trade-off:** backend dirilis bersama dan kegagalan proses berdampak bersama. HTTP antar-modul tidak ditambahkan hanya demi pemisahan folder. Ekstraksi deployment antrian/worker/report baru setelah kebutuhan scaling/ownership/isolation terukur dan ADR berikutnya, dengan kontrak data/transaksi/kegagalan yang eksplisit. Keputusan ini mengonfirmasi rekomendasi modular monolith sebelumnya; tidak mengubah stack, grant permission atau memberi izin scaffold di luar task yang ready.

### Kontrak runtime Go

- Baseline `net/http.ServeMux`, middleware terfokus dan `http.Server` dengan header/body limits, ReadHeaderTimeout/IdleTimeout, explicit route validation, recovery redacted dan context propagation. Request/SSE/report/vendor memiliki timeout masing-masing; global WriteTimeout tidak boleh memutus SSE yang sah tanpa desain reconnect.
- `pgxpool.Pool` shared bounded; satu `pgx.Tx` per command dan diteruskan eksplisit ke audit/charge/ledger/outbox. `defer Rollback` dengan cleanup context berbatas, commit error diperiksa; cancellation `BeginTx` tidak otomatis rollback. Dilarang melakukan query lewat pool ketika operasi wajib berada di transaksi yang sama.
- Semua goroutine dimiliki lifecycle host: cancellation, bounded concurrency, wait/shutdown dengan deadline. Tidak ada fire-and-forget efek bisnis dari HTTP handler. Shutdown menghentikan claim baru, menyelesaikan/menandai pekerjaan aktif dan menutup pool/client setelah worker selesai.
- Nilai eksak memakai `decimal.Decimal`; JSON uang/kuantitas/faktor konversi adalah string desimal tervalidasi, `numeric` round-trip exact. UUID memakai `github.com/google/uuid` (UUIDv7); versi resource `int64`; null business flags memakai pointer/nullable typed value, bukan zero-value collapse. Tanggal murni memakai `pgtype.Date` pada DB dan string `YYYY-MM-DD` tervalidasi pada kontrak, bukan instant midnight UTC.
- OIDC menggunakan state/nonce/PKCE S256, issuer/audience/signature/expiry validation dari library, redirect allowlist dan logout/session rotation. Cookie berisi random opaque ID, DB menyimpan hash ID dan token terenkripsi AEAD dengan key ID, expiry/revocation; kunci versioned shared dari KMS/secret store, tidak membuat pengganti ASP.NET crypto protocol sendiri.
- `go test`, `go vet`, `gofmt`, `govulncheck` pinned dan race detector Linux CI menjadi gate; schema OpenAPI diverifikasi terhadap handler/DTO dan tipe TypeScript. Error mapping menggunakan `errors.Is`/`errors.As`/`pgconn.PgError`, tanpa menelan error atau mengirim pesan SQL ke klien.

### Kontrak PostgreSQL dan migrasi lintas engine

- ID memakai `uuid` (UUIDv7 app-generated); kejadian `timestamptz`, tanggal klinis murni `date`, boolean nullable dipertahankan sesuai mapping. `timestamptz` menyimpan instant, bukan zona asli; zona fasilitas/offset asal yang dibutuhkan disimpan terpisah.
- Uang memakai `numeric(19,4)`, kuantitas/faktor konversi `numeric(20,6)` sebagai usulan awal; T01 wajib membuktikan seluruh rentang/scale sumber dapat direpresentasikan. **Temuan discovery 2026-12-13:** metadata generated `Registration.PlavonAmount` dan `TransPrescriptionItem.Price` memakai precision 18/scale 2 (16 digit integer), sedangkan `numeric(19,4)` hanya 15 digit integer. Usulan ini bukan superset rentang sumber dan **belum ready untuk implementasi**; precision final tetap blocker D02/D05, lihat [decisions](../research/decisions.md). Tidak menyimpulkan rentang data produksi dari metadata. Nilai overflow atau presisi berlebih masuk quarantine, bukan rounding/truncation diam-diam. Pembulatan ke minor currency dilakukan pada boundary yang disahkan D05. **Kontrak prototipe P1 diterima pengguna pada C00:** numeric tanpa typmod dengan constraint finite/range/scale; uang16 digit integer/scale<=4, quantity/factor14 digit integer/scale<=6; JSON string ketat, codec pgx parameter text cast numeric dan scan numeric::text, tanpa float. Excess input scale ditolak termasuk trailing zero; output/fingerprint fixed4/6 sesudah validasi. Kontrak lengkap [precision/codec P1](../research/p1-compatibility.md#5-kontrak-precision-dan-codec-prototipe--confirmed-desain-teknis) menggantikan usulan typmod lama **untuk prototipe saja**. Implementasi/roundtrip/smoke belum diuji; bukan precision final migrasi atau aturan finansial rumah sakit.
- Concurrency memakai kolom `version bigint` yang bertambah atomik pada setiap update; ETag opaque dari versi tersebut. Jangan menyalin SQL Server `rowversion` atau memakai `xmin` sebagai versi bisnis lintas migrasi/restore.
- `jsonb` hanya untuk field fleksibel/versioned; identitas, relasi, uang, state dan guard utama tetap typed relational. Simpan raw clinical/import payload bila diperlukan untuk mempertahankan representasi asli.
- Gunakan constraint per fasilitas, index foreign key sesuai akses, partial unique index untuk single-entry aktif, serta `NULLS NOT DISTINCT`/key normalisasi bila null batch/expiry harus satu saldo. Default PostgreSQL membolehkan banyak null pada unique index; oracle wajib menguji kasus tersebut.
- Read Committed bukan jaminan bebas race. Gunakan conditional update/version check, row lock atau isolation lebih tinggi untuk invariant multi-row; deadlock/serialization failure (`40P01`/`40001`) memerlukan retry seluruh transaksi terbatas dan idempotent. Hindari retry efek remote.
- Outbox claim memakai transaksi pendek `FOR UPDATE SKIP LOCKED` + `UPDATE ... RETURNING`, lease/fencing dan predecessor guard per ordering key. `SKIP LOCKED` sendiri tidak menjamin urutan per booking. HTTP berjalan setelah claim commit; outcome ditulis dengan lease token yang masih valid.
- T01/T13 memetakan T-SQL/SP/view/trigger, identity/sequence, `TOP`/pagination, `ISNULL`, computed columns, collation/case/accent, trailing spaces, uniqueness null, decimal, `datetime`/timezone, binary/signature dan query report. SP T-SQL tidak dapat dijalankan di PostgreSQL; rewrite query/function/logic target dengan oracle sintetis, atau pertahankan adapter read-only legacy yang eksplisit.
- DDL/data migration terpisah dan dapat diulang. App role bukan owner/migration role, search path eksplisit, extension allowlist; migrasi/DDL dijalankan satu release job terkontrol, bukan setiap replica startup.

### Kontrak Redis dan degraded mode

- Baseline hanya cache referensi non-PHI nonkritis dan notifikasi invalidation/wakeup. Session/token, hasil authorization, saldo, signed note, receipt idempotency, outbox dan replay tetap di penyimpanan otoritatif server/PostgreSQL; Redis bukan satu-satunya penyimpan state tersebut.
- Key namespace `environment:facility:capability:version:id`, tanpa nama/NIK/MRN. TTL cache default 300 detik dengan jitter negatif 0–30 detik (TTL efektif 270–300 detik); key versioned dan invalidation setelah commit. Guard kritis membaca PostgreSQL meskipun cache masih berisi referensi lama.
- Redis TLS/ACL/private network; satu client go-redis dengan bounded connection pool per proses, timeout/bounded retry, `maxmemory` dan eviction policy cache ditetapkan dari pengukuran. Jangan memakai `KEYS`, global flush, atau distributed lock Redis untuk correctness bisnis.
- Pub/Sub tidak durable. Semua instance melakukan polling fallback PostgreSQL; setelah reconnect ambil replay/snapshot, bukan menganggap semua notifikasi diterima. Hasil cache invalidation tidak berada dalam commit SQL; dropped event dibatasi TTL/versioning dan tidak mengubah safety guard.
- Outage/flush/eviction Redis membuat cache miss dan degraded performance, bukan kehilangan data/otorisasi baru. `/health/live` tetap hidup; `/health/ready` bergantung PostgreSQL dan dependency kritis yang disetujui, Redis dilaporkan degraded jika fallback terbukti. Batas beban fallback diuji agar tidak membanjiri DB.
- Backup PostgreSQL memakai base backup + arsip WAL/PITR dengan restore tervalidasi, termasuk object storage/keys/configuration. Redis cache dibangun ulang setelah restore; backup Redis bukan bukti RPO bisnis. Failover PostgreSQL tidak boleh menghilangkan committed data di luar RPO yang disahkan.

## 5. Model data dan kontrak bersama

### Entitas inti

| Entitas | Identitas/relasi dan invariant |
|---|---|
| Patient | UUID internal; MRN unik dalam scope fasilitas penerbit; external identifiers mencakup sistem penerbit, nilai, periode dan verifikasi. NIK boleh kosong; tidak diasumsikan unique sebelum kebijakan disahkan |
| LegacyIdentityMap | `(sourceSystem, entityType, legacyId)` unik ke target ID; menyimpan sumber serta batch migrasi; nomor lama tidak diregenerasi |
| Encounter | UUID, PatientId, fasilitas, unit, dokter, tipe layanan, nomor kunjungan; relasi pasien immutable setelah data klinis dibuat kecuali workflow koreksi berwenang |
| Appointment / QueueTicket | Jadwal, unit, tanggal layanan lokal, nomor dan status antrean; antrean internal terpisah dari task remote Antrol |
| ClinicalNote / NoteRevision | EncounterId, PatientId, template/version, structured fields dan naratif, penulis, sign metadata; signed revision immutable dan addendum terhubung |
| AllergyRecord | Substansi, reaksi, severity bila diketahui, status verifikasi, sumber dan waktu; status assessment alergi tersendiri |
| Prescription / PrescriptionItem | EncounterId, orderedBy, rincian obat dan instruksi; state order terpisah dari fulfillment dan void/return |
| Dispense / StockMovement | Referensi order, lokasi, batch/expiry, kuantitas base unit; approval menghasilkan ledger dan biaya atomik |
| Charge / Invoice / Payment | Referensi sumber klinis/dispense, tarif versi, tanggungan pasien/penjamin, currency, nilai decimal; payment ledger dan reversal tidak menimpa histori |
| BillingGroup | Anggota registrasi yang digabung serta periode berlaku; close/hold memperhitungkan seluruh anggota relevan |
| OutboxMessage / InboxReceipt | Idempotency, ordering key, payload schema/version, status, attempts, nextAttemptAt, lease, correlation; data sensitif dibatasi |
| AuditEvent | Aktor, aksi, resource, versi, waktu server, alasan dan correlation; append-only untuk aplikasi, dengan retensi serta akses terkontrol |

### Kontrak API bersama

- Semua ID internal UUID; legacy ID string dengan leading zero dipertahankan.
- Timestamp kejadian memakai ISO-8601 dengan offset, disimpan sebagai instant UTC. Tanggal lahir dan tanggal layanan berupa date-only (`date` di PostgreSQL, string `YYYY-MM-DD` tervalidasi di API); zona fasilitas menggunakan IANA ID yang dikonfigurasi, bukan asumsi seluruh Indonesia `Asia/Jakarta`.
- Update resource versioned (pasien, alergi, clinical/financial, master dan inventory) membawa `If-Match`; create tidak membutuhkan ETag resource yang belum ada. Server mengembalikan ETag opaque; versi hilang pada update menghasilkan 428, mismatch 412. Command replay mengikuti urutan khusus di bawah, bukan ditolak karena ETag asal sudah usang.
- `Idempotency-Key` wajib untuk create encounter, sign, create/approve/reverse dispense, receipt/adjustment approval, invoice creation/finalization, charge posting, payment/reversal dan command integrasi. Scope uniqueness: facility + actor/client + command + key. Fingerprint mengikat HTTP method, normalized route termasuk target resource ID, canonical body dan versi kontrak; `If-Match` asal disimpan terpisah. Key sama/fingerprint sama replay hasil; target/body berbeda 409.
- Urutan command: autentikasi, CSRF dan authorization terkini terhadap resource/scope; lookup receipt dan verifikasi fingerprint; replay sah; baru cek `If-Match` untuk eksekusi baru. Retry setelah commit boleh memakai ETag lama tanpa gagal 412 bila receipt cocok; permission dicabut tetap ditolak. Replay tidak membocorkan body yang sudah di luar scope. Rekaman finansial/stok tetap terhubung ke ledger selama retensi; business uniqueness bertahan setelah payload replay dipurge.
- 400 untuk input/guard yang tidak valid, 401 tidak terautentikasi, 403 tidak berwenang, 404 untuk resource tidak ditemukan/di luar scope sesuai policy anti-enumerasi, 409 untuk konflik bisnis, 412/428 untuk versi. Problem Details memiliki `code`, `correlationId`, dan field errors tanpa PHI.
- Endpoint list default 25, maksimum 100; filter dan sort whitelist. Pencarian pasien memakai POST agar identifier tidak masuk query URL/log; request body tetap harus direduksi dari telemetry.
- Realtime display hanya memakai projection nomor antrean/loket/unit yang diizinkan. Identitas pasien tidak ditampilkan secara default. SSE menggunakan cursor opaque, replay terbatas, dan reset snapshot jika cursor kedaluwarsa; heartbeat bukan bukti transaksi baru.

### Workflow/API minimum pilot

Seluruh resource bisnis perantara harus dapat dibuat operator melalui API/UI, bukan hanya seed:
- T06 mencatat/verifikasi/koreksi alergi dan allergy-assessment pasien dengan history/permission/versi.
- T07 membuat dan sign prescription; T08 `POST /api/v1/prescriptions/{id}/dispenses` membentuk draft hanya dari signed order; review, approve dan reverse memiliki guard terpisah.
- T09 membuat billing group dari encounter berizin, membentuk invoice dari unbilled charges, finalize snapshot, lalu menerima payment/reversal. Hold/release/close/reopen memiliki state matrix dan reason; finalize invoice bukan clinical discharge.
- T10 membuat receipt dan adjustment draft, lalu approval memposting ledger; tidak menyediakan endpoint direct set saldo.

Mini-spec tiap task menetapkan field, permission, uniqueness, response/error dan transition table sebelum ready. E2E pilot harus membuat dispense/invoice/payment melalui workflow tersebut. Unit test boleh memakai fixture perantara untuk mengisolasi satu invariant.

### State target awal

| Aggregate | State/axis target | Guard dan catatan |
|---|---|---|
| Encounter rawat jalan | `registered`, `in_progress`, `completed`, `cancelled` | Registrasi cancelled hanya jika dependency memenuhi aturan; completed klinis bukan invoice paid |
| ClinicalNote | `draft`, `signed`; addendum sebagai record baru | Sign membutuhkan author berwenang, expected version, episode/pasien cocok dan field wajib |
| Prescription order | `draft`, `signed`, `cancelled`; fulfillment axis `unfulfilled`, `partial`, `fulfilled` | Dispensing partial hanya dibuka bila kontrak rinci tersedia; baseline satu fulfillment penuh |
| Dispense | `draft`, `approved`, `reversed` | Approval satu kali, stok cukup, order valid; reversal memakai transaksi kompensasi dan guard retur |
| Billing | Entry hold, invoice status, financial settlement sebagai axis terpisah | Nilai/status target rinci ditetapkan sebelum task billing; jangan menerjemahkan flags legacy satu-ke-satu tanpa matriks |
| Integration delivery | `pending`, `processing`, `delivered`, `retry_wait`, `dead_letter`, `unknown_remote` | Timeout setelah remote menerima adalah unknown, bukan gagal pasti; rekonsiliasi sebelum replay yang berisiko |

Flags legacy seperti `IsClosed`, `IsClosedBilling`, `IsHoldTransactionEntry`, `IsLockAllTransaction`, dan `IsPrescriptionTransactionLocked` masuk matriks mapping tersendiri, termasuk `null`, dan referensi aturan yang menggunakannya.

## 6. Requirements dan acceptance criteria

Semua requirement di bagian ini normatif untuk target setelah disahkan. Acceptance menggunakan data sintetis dan role fixture, bukan data pasien asli. Setiap klausa yang dipisahkan titik koma pada **AC** mendapat ID stabil `AC-FR-nn-xx` sesuai urutan (mulai 01); child spec boleh menambah ID, bukan mengganti makna ID lama. NFR memiliki subtest ID jika lebih dari satu assertion. Traceability wajib per AC/NFR dan setiap kewajiban pada paragraf normatif FR, bukan cukup satu row per FR. T01 membentuk acceptance ID tambahan untuk kewajiban yang belum punya klausa AC, misalnya preview/otorisasi merge pasien, sebelum capability dinyatakan ready.

### FR-01 — Akses, identitas, dan audit

OIDC/BFF, permission per tindakan, scope unit/fasilitas dan policy konteks pasien diterapkan di server. Role dan permission dapat diaudit. Break-glass, bila dibutuhkan, memiliki alasan, batas waktu, notifikasi dan review.

**AC:** pengguna tanpa `medication.dispense.approve` tidak dapat approve melalui request langsung; pengguna fasilitas A tidak mendapat data B; aktor palsu di body diabaikan/ditolak; perubahan klinis dan ekspor menghasilkan audit; event audit tidak berisi secret; GET/search/arsip sensitif menghasilkan audit durable sebelum data dilepas, mencatat actor/scope/action/resource reference atau filter teredaksi, bukan PHI payload; jika audit baca gagal, respons sensitif diblokir 503 dan audit request gagal diulang melalui permintaan baru, bukan kehilangan event diam-diam.

### FR-02 — Master data dan kebijakan fasilitas

Versikan unit, tenaga layanan, jadwal, penjamin, tarif, item, satuan/konversi, terminologi dan parameter yang memengaruhi perilaku. Perubahan tidak mengubah histori harga/dosis yang telah ditandatangani.

**AC:** perubahan tarif efektif besok tidak mengubah invoice kemarin; item nonaktif tidak bisa diorder baru; konversi nol/negatif ditolak; kebijakan yang belum dikonfigurasi menghasilkan error eksplisit, bukan default klinis tersembunyi.

### FR-03 — Pasien dan deduplikasi

Buat, cari, koreksi dan lihat identitas dengan validasi field dan audit. Tampilkan kandidat duplikasi; merge pasien hanya melalui workflow berwenang dengan mapping yang dapat ditelusuri, bukan hard-delete.

**AC:** dua pasien bernama/tanggal lahir sama tidak otomatis digabung; NIK kosong didukung; MRN duplicate dalam scope ditolak oleh DB; external ID dan nomor legacy ber-leading-zero utuh; update versi lama mendapat 412.

### FR-04 — Registrasi, appointment dan antrean

Rawat jalan mencatat pasien, fasilitas, unit, dokter, penjamin dan jadwal. Kapasitas serta pemisahan kuota mengikuti policy terverifikasi; kuota tidak di-hardcode sebagai BPJS/non-BPJS universal. Nomor dialokasikan atomik.

**AC:** dua request paralel berebut satu slot menghasilkan satu keberhasilan; replay create encounter tidak membuat kunjungan/nomor antrean baru; registrasi invalid tidak meninggalkan orphan charges; antrean display tidak membocorkan identitas; gangguan Antrol terlihat sebagai pending, bukan sukses remote.

### FR-05 — Catatan klinis, asesmen dan tanda tangan

Draft server-side, SOAP dan field terstruktur, diagnosis berkode/versioned, allergy assessment, author, time dan sign. Lifecycle alergi mencakup pencatatan, verifikasi dan koreksi dengan permission/versi/audit; `unknown`, `no_known_allergies`, dan `allergies_recorded` berbeda. Koreksi mempertahankan riwayat, tidak menghapus allergy evidence lama. Migrasi mempertahankan asesmen, representasi SOAP, extra fields, signature evidence, dan hubungan histori.

**AC:** note pasien A tidak dapat disimpan ke episode B; dua single-entry assessment paralel tidak menggandakan record; sign ulang idempotent; signed content tidak dapat diubah; addendum menyimpan alasan dan relasi asli; putus jaringan menunjukkan status simpan yang benar dan tidak mengklaim saved sebelum konfirmasi server; perubahan/verifikasi status alergi hanya oleh peran berwenang, stale update ditolak dan correction history tetap tersedia.

### FR-06 — Resep dan keselamatan obat

Resep lengkap, alergi terverifikasi/unknown eksplisit, guard lock dan status episode, pengecekan stok informatif, serta telaah farmasi. Kebijakan plafon/nonkronis, obat racikan, substitusi, retur dan resep ulang memerlukan kontrak fasilitas; tidak dihilangkan diam-diam.

**AC:** item nonaktif ditolak; dosis tanpa satuan ditolak; policy alergi/interaction tidak tersedia menghasilkan `unavailable`, bukan `passed`; override tersimpan jika diizinkan; nilai plafon tepat batas dan di atas batas diuji setelah rumus disahkan; flags legacy null/false/true dipetakan lewat fixture terpisah.

### FR-07 — Dispensing dan stok atomik

Approval fulfillment mengubah status, ledger stok, saldo, charge, audit dan outbox dalam satu transaksi lokal. Saldo base unit, lokasi, batch dan expiry konsisten. Negative stock default ditolak; pengecualian harus policy eksplisit.

**AC:** stok 10 dan approve 3 menghasilkan saldo 7 dan satu movement; replay command sama tetap 7; dua command berbeda untuk dispense sama hanya satu berhasil; error setelah persiapan charge membatalkan semua perubahan; dua approval paralel berebut stok 3 untuk kebutuhan masing-masing 2 tidak menghasilkan saldo negatif; reversal mengembalikan efek tepat satu kali.

### FR-08 — Billing, pembayaran dan rekonsiliasi

Tarif effective-dated, split pasien/penjamin, pajak/diskon/pembulatan, merge registration, invoice, pembayaran, hold/close, void dan reversal disahkan sebelum implementasi. Baseline W2 minimal mencakup satu skenario pembayaran yang dibutuhkan pilot; gateway bank hanya bila aktif.

**AC:** jumlah patient/guarantor share sama dengan nilai charge pada aturan pembulatan yang disahkan; retry pembayaran tidak menggandakan penerimaan; hold billing group mengunci anggota sesuai matriks; pembayaran tidak dapat dibatalkan dengan menghapus baris; duplicate callback tidak menggandakan posting; rekonsiliasi ledger–invoice–payment tidak memiliki selisih tak terjelaskan.

### FR-09 — Inventory dan pengadaan

Penerimaan awal/PO, transfer, retur, stock opname/adjustment, batch/expiry, konsinyasi dan average cost sesuai inventaris aktif. W2 memerlukan setidaknya penerimaan/adjustment terotorisasi untuk menyediakan stok pilot; W4 memperluas pengadaan.

**AC:** kuantitas base unit sama dengan total detail batch; faktor konversi invalid ditolak; movement dan saldo konsisten setelah retry/reversal; sentinel expiry legacy `2999-01-01` dipetakan menjadi semantik no-expiry yang disahkan, bukan dianggap tanggal kedaluwarsa obat sungguhan; perubahan harga tidak mengubah valuation historis.

### FR-10 — Integrasi versi spesifik

Inventaris PCare, VClaim/SEP, Antrol, e-Klaim/IDRG, SATUSEHAT dan adapter fasilitas. Kontrak mencakup auth/signature, timestamp, encoding, kompresi/dekripsi, tanggal, error envelope, remote ID, ordering dan retry. Kewajiban regulasi ditentukan dari kontrak resmi aktif, bukan nama folder.

**AC:** fixture signature/envelope lulus; error HTTP 200 dengan metadata gagal tidak disebut sukses; timeout ambigu masuk `unknown_remote`; SATUSEHAT hanya menyebut lengkap bila expected resource set, dependency dan hasil tiap resource terpenuhi; task Antrol per booking tetap berurutan dengan dua worker; token/secret tidak masuk log.

### FR-11 — Laporan dan dokumen

Inventaris report aktif meliputi template/class, SP/dataset, parameter, varian fasilitas, pihak pengguna, kewajiban, format ekspor dan print. Dahulukan resep, billing/receipt, rekonsiliasi, dokumen klinis dan laporan wajib pilot.

**AC:** golden dataset sintetis membuktikan nilai, split, total, null dan date range sama dengan oracle disahkan; PDF diuji page break, font, barcode, signature evidence dan layout penting; ekspor dibatasi permission dan diaudit; fallback reporting legacy tidak membuka endpoint publik atau menyalin secret ke aplikasi baru.

### FR-12 — Modul klinis lanjutan

W3 mencakup ADT/bed transfer/rawat inap/IGD, nursing, medication administration, lab/radiologi, hasil kritis, tindakan/operasi, darah, gizi dan discharge menurut inventaris aktif. Integrasi LIS/RIS/PACS ditentukan discovery; folder lama tidak cukup untuk menentukan protokol.

**AC:** setiap capability memiliki spec rinci dan owner; bed tidak double-occupied pada concurrency; hasil terverifikasi memiliki verifikator dan correction history; hasil kritis punya workflow acknowledgement/escalation; pemberian obat mencatat pasien/order/dosis/rute/waktu/pelaksana; discharge klinis tidak menutup billing secara implisit.

### FR-13 — Modul enterprise dan operasional

W4 mencakup Finance/GL/AP/AR, AssetManagement, HR/Payroll, CSSD/Laundry, Ambulance, BloodBank lanjutan, CRM, IncidentReport, PA dan report terkait sesuai hasil inventaris. Kepanjangan/fungsi `PA` perlu dikonfirmasi, tidak ditebak.

**AC:** setiap modul aktif punya keputusan replace/retain/retire, kontrak saldo awal/history, segregasi tugas dan UAT; payroll/jurnal tidak dipilotkan tanpa rekonsiliasi periode; modul tidak aktif baru dikeluarkan setelah persetujuan tertulis.

### FR-14 — Migrasi dan arsip legacy

Migrasi identitas, episode, klinis, financial/stok, metadata integrasi, konfigurasi dan dokumen memakai mapping serta batch resumable. Data tidak valid masuk quarantine dengan alasan; tidak hilang diam-diam. Arsip legacy read-only tetap dapat diakses operator berwenang selama retensi.

**AC:** rerun batch tidak menggandakan record; row counts/checksums dan total uang/stok cocok menurut oracle; semua relasi critical memiliki target; status nullable dan tanggal lokal diuji; lampiran checksum cocok; failure/restore drill lulus; rollback setelah write baru memulihkan seluruh committed business records atau cutover ditolak.

### FR-15 — Operasi, kegagalan dan aksesibilitas

Monitoring API/worker/PostgreSQL/Redis, audit, backup, restore, deployment health, dashboard rekonsiliasi dan runbook. Semua mutasi klinis memperlihatkan pending/saved/failed/conflict secara nyata. Terapkan lifecycle D07 per kelas data (clinical, finance/stok, audit, dokumen, command receipt, inbox/outbox, payload integrasi): retention trigger, legal hold, akses archive/purge dan evidence deletion. Payload yang boleh dipurge dipisahkan dari tombstone/business uniqueness yang harus tetap tersedia.

**AC:** restart worker mengambil pekerjaan tertunda tanpa duplikasi efek; outage vendor tidak memblokir transaksi lokal yang aman untuk pending; signed note tidak hilang saat restart; halaman klinis dapat dioperasikan keyboard; critical alert tidak hilang otomatis; pengguna mendapat status read-only/degraded saat dependency kritis tidak tersedia; Redis miss/eviction/outage/lost invalidation tidak mengubah hasil permission, harga final, stok atau replay SSE dan fallback bounded diuji; retention cleanup menghormati legal hold, mempertahankan audit/referensi dan business uniqueness, serta tidak membuat payment/dispense yang sudah diproses dapat dieksekusi ulang.

## 7. NFR dan test envelope usulan

Target berikut **PROPOSED**, bukan hasil benchmark atau SLA yang telah disepakati. W0 harus menetapkan volume, hardware, fasilitas dan profiling oracle; perubahan dicatat, bukan membuat tes melemah agar lulus.

| ID | Target/gate awal |
|---|---|
| NFR-01 Security | Threat model, backend authorization tests, CSRF, dependency/secret scan, encrypted transport/storage/backup; tidak ada temuan high/critical yang belum ditangani pada release |
| NFR-02 Performance | Envelope awal 100 sesi autentik aktif, 20 API request/detik selama 30 menit, 10% mutasi, dataset sintetis 100.000 pasien/1.000.000 episode; p95 read inti ≤500 ms, command lokal ≤1.000 ms, HTTP 5xx <0,1%; report dan vendor latency diukur terpisah; hardware dan distribusi endpoint dicatat |
| NFR-03 Availability/recovery | Usulan availability 99,9% bulanan, RPO ≤15 menit, RTO ≤4 jam; harus disetujui dan dibuktikan lewat restore DB, object storage, konfigurasi dan kunci. Kebutuhan IGD/rawat inap bisa lebih ketat |
| NFR-04 Accessibility | WCAG 2.2 AA untuk flow kritis; target kontrol utama 44×44 CSS px, keyboard/focus terlihat, label dan error terbaca, tidak warna saja; zoom 200% tanpa kehilangan tindakan penting |
| NFR-05 Maintainability | Build clean checkout, SDK/package/tool lock, OpenAPI tervalidasi, tests deterministik, dependency supported; tanpa DLL path developer absolut |
| NFR-06 Traceability | Setiap perubahan state kritis punya actor/time/reason/correlation; setiap requirement release punya tes dan owner; metrik coverage tidak menggantikan invariant tests |
| NFR-07 Localization | UI Bahasa Indonesia, identifier kode Inggris, tanggal/satuan eksplisit, currency per transaksi; tidak menyimpan timestamp lokal tanpa timezone |
| NFR-08 Interoperability | Contract fixtures dan sandbox sign-off per adapter versi; perubahan vendor tidak memaksa perubahan domain pasien/episode |

## 8. Matriks validasi yang masih terbuka

| ID | Keputusan/unknown | Owner yang dibutuhkan | Gate yang diblokir |
|---|---|---|---|
| D01 | Fasilitas, modul/varian aktif, prioritas pilot dan tipe pasien | Sponsor + kepala operasional | Penetapan lingkup cutover |
| D02 | Skema/SP/trigger/collation sumber SQL Server; compatibility Go/pgx v5/PostgreSQL 19, mapping tipe/query, Redis/client/lisensi dan backup WAL | DBA + pemilik sistem | Migrasi lintas engine dan persistence/operasi final |
| D03 | Matriks role/permission, patient scope, break-glass, identity provider | Keamanan + klinis + IT | Login produksi dan akses pasien |
| D04 | Mandatory field/signature, addendum, allergy/interaction source, override | Komite medis/farmasi | Sign dan resep produksi |
| D05 | Tarif, split, plafon, kronis/null semantics, pajak/pembulatan, reversal | Keuangan + farmasi/casemix | Billing/dispensing parity |
| D06 | Versi serta sandbox BPJS/e-Klaim/SATUSEHAT/LIS/bank dan penandatanganan | Pemilik integrasi + vendor | Pilot yang memakai kontrak tersebut |
| D07 | UU PDP, aturan rekam medis elektronik/Kemenkes yang berlaku, retensi, consent, residensi dan tanda tangan | Legal/compliance + klinis | Pemrosesan produksi; jangan klaim kepatuhan otomatis atau menerapkan HIPAA tanpa dasar |
| D08 | Laporan wajib, engine/lisensi/font dan oracle output | Pengguna laporan + IT/pengadaan | Parity report dan deploy engine |
| D09 | Beban, availability, RPO/RTO, jendela downtime dan rollback setelah write baru | Operasional + IT/DBA | Persetujuan go-live |
| D10 | Arsip lama, kualitas data, dokumen/foto/signature, mapping identifier | Rekam medis + DBA | Migrasi final |

## 9. Release acceptance

Pilot hanya layak bila seluruh requirement pada lingkup layanan, termasuk dependency penjamin/integrasi, laporan, penerimaan stok, pembayaran/reversal, dan arsip, sudah memiliki bukti. W1/W2 adalah urutan pembangunan, bukan izin menurunkan keselamatan.

Gate minimum:
- Owner klinis, farmasi, keuangan, rekam medis, keamanan dan operasi menandatangani UAT terkait.
- Setiap AC/NFR included pada release memiliki test ID, bukti eksekusi, owner dan acceptance; retained/deferred memiliki persetujuan serta dependency closure. Critical invariant, authorization, concurrency, retry, partial failure, Redis degraded mode dan recovery tests lulus.
- Rekonsiliasi data/uang/stok tidak memiliki selisih yang belum dijelaskan dan diterima owner.
- Backup/restore dan simulasi cutover/rollback setelah target menerima write telah dibuktikan.
- Daftar known gaps, retained legacy capability, escalation dan petugas dukungan tersedia.
- Tidak ada klaim seluruh proyek berhasil dibangun ulang sampai W3/W4 yang dinyatakan aktif sudah ditutup atau resmi retained/retired.
