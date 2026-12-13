# Clinixera — discovery T01 berbasis source

Tanggal: 2026-12-13. Status: **PARTIAL / G0 BLOCKED**, bukan T01 selesai.

Baseline normatif: [constitution](../specs/constitution.md), [spec](../specs/spec.md), [plan T01](../specs/plan.md#t01--discovery-mapping-dan-parity-contracts). Dokumen ini bukti discovery, bukan spesifikasi pengganti.

## Cakupan dan verifikasi dokumen

- **CONFIRMED:** nama Clinixera; target `D:/Nuno/clinixera`; legacy `D:/Source/avicenna-emr` read-only; Go + React 19/TypeScript + PostgreSQL + Redis. Referensi: permintaan pengguna sesi 2026-12-13 dan baseline v1.3.
- **OBSERVED:** `CLAUDE.md` dan tiga baseline sudah konsisten nama/path; tidak perlu rename atau menyalin dokumen. Referensi .NET/SQL Server/Avicenna yang tersisa menjelaskan legacy/keputusan historis, bukan stack target.
- **OBSERVED:** filesystem target awal hanya empat dokumen tersebut; tidak ada aplikasi, manifest Go/frontend atau repository Git. `git -C D:/Nuno/clinixera rev-parse --show-toplevel` dan `status --porcelain=v1` exit 128. Tidak melakukan `git init` atau membuat worktree.
- **OBSERVED:** HEAD legacy `2866399fae0d66e2a676965957ef47a098b845b5`; workspace kotor, termasuk route/controller/queue, project/report dan binary DAL. Pembacaan memakai workspace aktual, bukan menganggap HEAD mencakup perubahan lokal. Source legacy tidak diubah.
- **UNKNOWN:** klaim versi patch dan lookup resmi dalam spec §4 belum diverifikasi ulang pada discovery ini; compatibility runtime tetap D02/T00. Tidak bootstrap berdasarkan klaim tersebut.

## Inventaris source, bukan daftar modul aktif

Solution `Temiang.Avicenna.sln:5-47` memuat 14 proyek C#. Direktori `Temiang.Avicenna/Module` memiliki 19 domain berikut. Setiap row: **OBSERVED source**, aktivasi fasilitas **UNKNOWN**, owner aktual **UNKNOWN**, keputusan replace/retain/retire **UNKNOWN**. Calon owner di bawah **PROPOSED**, bukan penugasan resmi.

| Domain source | Subcapability terlihat (selektif) | Requirement | Calon owner |
|---|---|---|---|
| RADT | Registration, Cpoe, InPatient, Emergency, MedicalRecord, ESign, SatuSehat, PCare | FR-03/04/05/06/10/12/14 | Admisi, klinis, rekam medis |
| Charges | Billing, Cashier, Dispensary, ServiceUnit | FR-06/07/08 | Keuangan, farmasi |
| Inventory | Master, Procurement, Stock, Warehouse | FR-09 | Gudang, pengadaan |
| Kiosk | QueueingV2, QueuingV3 | FR-04 | Admisi, IT |
| Reports | OptionControl, ESign | FR-11 | Pengguna laporan, IT |
| ControlPanel | Admin, AuditLog, Integration, Setting, PrinterManagement | FR-01/02/10/15 | Keamanan, IT |
| BloodBank | BloodRequest, CrossMatching, TransfusionMonitoring, Stock | FR-12/13 | Bank darah |
| Nutrient | Initialization, Master, Transaction | FR-12 | Gizi |
| Finance | Tariff, Payable, Receivable, Voucher, Budgeting, CashManagement | FR-08/13 | Keuangan |
| AssetManagement | Management, Master, Process | FR-13 | Aset |
| HR | Credential, EmployeeHR, Leave, TrainingHR, appraisal | FR-13 | SDM |
| Payroll | Process, Remun, Remuneration, TaxRegulation, WorkingSchedule | FR-13 | SDM, keuangan |
| Cssd | Master, Transaction | FR-13 | CSSD |
| Laundry | Master, Transaction | FR-13 | Laundry |
| Ambulance | Master, Transaction | FR-13 | Operasional |
| CRM | Membership, MembershipItemRedemption | FR-13 | Operasional |
| IncidentReport | PatientIncident, EmployeeIncident, NaranjoAnalysis | FR-13 | Mutu/keselamatan |
| PA | Master, Result; arti/fungsi belum disahkan | FR-13 | Belum diketahui |
| Dashboard | Direktori tersedia; isi/aktivasi belum dianalisis | FR-15 | Operasional, IT |
| (lintas domain) | Bridging PCare/SatuSehat dan Common/BPJS/Inacbg berada di luar Module | FR-10 | Pemilik integrasi |

Daftar domain direktori berjumlah **19**; row lintas domain bukan direktori Module tambahan. Hitungan diperiksa melalui enumerasi filesystem, bukan jumlah fitur aktif. Tidak menyimpulkan cakupan lengkap dari nama direktori.

## Bukti direvalidasi

Semua path berikut relatif LEGACY_ROOT. Status **OBSERVED** membuktikan source saja; tidak membuktikan runtime, constraint DB, keberhasilan transaksi atau pemakaian produksi.

| Bukti | Hasil pembacaan aktual |
|---|---|
| E01 | `Temiang.Avicenna/Temiang.Avicenna.csproj:26,433`: .NET Framework v4.6.2 dan MVC 5.2.7.0. Tidak menjalankan build. |
| E02 | `Temiang.Avicenna/Global.asax.cs:31,50-61`: provider factory DAL; Web API sebelum MVC. |
| E03 | `Temiang.Avicenna.Common/BaseControl/Obsolete/BasePage.cs:62-125`: user + ProgramID; permission add/edit/approve/unapprove. Ini halaman obsolete, bukan bukti semua endpoint terlindungi. |
| E04 | `Temiang.Dal.SqlClientProvider/DataProvider.cs:3-11,86-100,269-272`: SqlClient dan StoredProcedure. Lokasi aktual berbeda dari rujukan lama; schema server tetap UNKNOWN. |
| E05 | `Temiang.Avicenna/Module/RADT/Registration/RegistrationDetail.aspx.cs:5434,7190-7279,9019`: scope transaksi, simpan Registration, Patient, antrean, guarantor dan relasi. Foto dipanggil di :7241; partisipasi storage foto dalam SQL transaction belum dibuktikan. |
| E06 | `Temiang.Avicenna/Module/RADT/Cpoe/EmrCommon/Assessment/AssessmentEntry.aspx.cs:226-258,260-319`: single-entry query sebelum transaksi, signature parameterized, auto-number disimpan sebelum scope; assessment/SOAP/fields disimpan; UpdateSoapSubjective sesudah Complete. Bukan bukti uniqueness concurrent atau signed immutability. |
| E07 | `Temiang.Avicenna/Module/RADT/Cpoe/EmrCommon/Medication/PrescriptionEntry.aspx.cs:398-534`: inactive/allergen/nonchronic/hold/lock/plafon guards. `IsPrescriptionTransactionLocked=null` membuka hitung plafon; false melewati cabang tersebut. `Temiang.Avicenna.BusinessObject/Custom/Registration.cs:304-317`: total dari approved/nonvoid prescription dan shares CostCalculation. |
| E08 | `Temiang.Avicenna/Module/Charges/Dispensary/PrescriptionSales/PrescriptionSalesDetail.aspx.cs:3886-3936,4143-4145,4442`: satu scope untuk saldo/movement, prescription dan cost calculation; komentar menjelaskan risiko potong stok dua kali jika split. Concurrency/idempotency belum diuji. |
| E09 | `Temiang.Avicenna/Module/Inventory/Warehouse/PurchaseOrderReceive/PurchaseOrderReceiveDetail.aspx.cs:299-434,549-565`: guard approved/void; total detail expiry dikonversi dibanding header; non-expiry membuat batch `-N/A-` + tanggal 2999-01-01 dan menyimpan detail sebelum pemanggilan Approve. Arti target dan atomicity path lengkap belum dibuktikan. |
| E10 | `Temiang.Avicenna/Module/Charges/Billing/FinalizeBilling/FinalizeBillingVerification.aspx.cs:4599-4665`: hold dan close terpisah, diterapkan ke MergeRegistrationList, history H/C dan scope transaksi. Tidak menyamakan close dengan paid atau signed. |
| E11–E15 | Detail kontrak/report/test dicatat di integration-contracts.md dan report-catalog.csv setelah revalidasi source; status tiap bukti di sana. |
| E16 | `Temiang.Avicenna/RouteConfig.cs:8-35`: `legacy=1` melewati realtime queue route. File modified lokal; bukan bukti deploy. Progress doc lama tidak dipakai sebagai hasil test baru. |

## Risiko port yang sudah konkret

1. **D02 numeric:** metadata `Generated/Registration.cs:8310-8317`, `Generated/TransPrescriptionItem.cs:3923-3927`, `Generated/CostCalculation.cs:1516` mendukung precision 18/scale 2 (16 digit integer). Usulan target numeric(19,4) hanya 15 digit integer: tidak superset rentang sumber. Tidak menyatakan nilai produksi melampaui target; profil data belum berizin. `numeric(20,4)` minimal mencakup rentang tersebut, tetapi tetap **PROPOSED** sampai seluruh field/agregasi dan DBA disahkan.
2. **D05 nullable:** lock resep null berbeda dari false; penyamaan nullable ke bool membuang guard. Boundary plafon memakai `>` pada resep, tetapi penguncian umum `Custom/Registration.cs:320-335` memakai `>=` dan kondisi berbeda. Jangan menyatukan rule.
3. **D04 sign/single-entry:** validasi UI/query bukan constraint atau signature legal. Target partial uniqueness, immutable revision dan addendum tetap kontrak baru yang butuh owner.
4. **D02/D10 expiry:** pasangan sentinel tanggal/batch adalah representasi source, bukan tanggal expiry obat riil atau keputusan target otomatis.
5. **D02 SQL:** `git ls-files '*.sql'` menemukan 3.180 path tracked. Tidak membaca/mengeksekusi isi karena dapat memuat data; jumlah bukan export schema lengkap atau bukti deployment. DDL/SP/view/trigger/constraint/collation aktual tetap blocker.

## Progres T01 dan batas klaim

- [x] Baca CLAUDE → constitution → spec → plan; verifikasi nama/path/stack.
- [x] Periksa filesystem/Git; legacy read-only; telusuri E05–E10 dan E16.
- [x] Temukan incompatibility rentang numeric dan perbedaan null/false.
- [ ] Aktivasi modul/fasilitas, owner bernama dan replace/retain/retire disahkan (D01).
- [ ] Export schema metadata berizin, hash/version/collation dan mapping lengkap (D02/D10).
- [ ] Kebijakan klinis/keuangan/integrasi/laporan/retensi disahkan (D03–D09).
- [ ] Acceptance tambahan kewajiban normatif di luar klausa AC dan subtest NFR lengkap.
- [ ] CLI inventorycheck + red/green: sengaja tidak dibuat; pengguna hanya mengotorisasi discovery/dokumen.
- [ ] G0: belum terpenuhi. Semua checkbox induk T01 di plan tetap belum dicentang.

## Verifikasi aktual dan handoff

**Task/IDs:** bagian discovery T01; inventory FR-01–FR-15, NFR-01–NFR-08, D01–D10; bukti per-AC tidak sama dengan acceptance terpenuhi.

**Perintah aktual:** `git -C D:/Nuno/clinixera rev-parse --show-toplevel` / `status --porcelain=v1`: exit 128, bukan Git repo. `git -C D:/Source/avicenna-emr rev-parse HEAD` dan `diff --name-only`: exit 0, HEAD/kondisi dirty di atas. Python stdlib `-I` hanya membaca path/metadata terpilih dan menghitung AC; exit 0: 85 klausa AC, 8 NFR, 3.180 path SQL. Dedicated Read/Grep dipakai untuk bukti source. Tidak ada test aplikasi, build, compatibility smoke, DB connection/export, migrasi atau panggilan vendor dijalankan.

**Verifikasi dokumen akhir:** Python stdlib `-I` inline, exit 0: 93 ID unik (85 AC eksplisit + 8 NFR), tanpa ID hilang/ekstra; CSV valid (behavior 15, data-map 12, report 9, traceability 93 row); tautan file Markdown lokal tersedia (fragment anchor belum diuji); referensi acceptance dan file source behavior tersedia; 19 direktori Module; tidak ada go.mod/web/.git target. Seluruh row traceability provisional, release unassigned, evidence/approval kosong, dependency BLOCKED. Ini pemeriksaan dokumen, bukan CLI inventorycheck target atau acceptance test. Subtest NFR dan kewajiban normatif di luar klausa AC belum lengkap.

Bukti numeric diperiksa ulang langsung pada metadata: Registration.cs SHA256 `53950192c10c1d6a7aab5b0c2255378c09dfd48deaf2b013ec0e07ef5b93ac94`; TransPrescriptionItem.cs SHA256 `6c71decf232253f85641b30f623d567d3a0be33a502930189c1bd442c297fdce`. Assert desimal eksak membuktikan rentang maksimum sumber `9999999999999999.99` melebihi target usulan `999999999999999.9999`. Status legacy akhir tetap 13 tracked changes dan 17 untracked entries; tidak ada write legacy oleh discovery (kesamaan hitungan bukan checksum seluruh workspace).

**File berubah:** tambah tujuh file `research/legacy-inventory.md`, `behavior-matrix.csv`, `data-map.csv`, `integration-contracts.md`, `report-catalog.csv`, `requirements-traceability.csv`, `decisions.md`; update `specs/spec.md` dengan caveat rentang numeric dan `specs/plan.md` dengan status discovery. Constitution dan CLAUDE.md tidak diubah. E11–E15 dibaca terpisah read-only, hasil dicatat di integration-contracts.md; tidak mengeksekusi util/test legacy.

**Keputusan pelaksanaan:** tidak membuat Git/worktree, scaffold, CLI, dependency atau ledger framework; cakupan pengguna lebih sempit daripada keseluruhan plan. Catatan ini menjadi handoff lokal. Tidak menerbitkan source/discovery ke layanan eksternal.

**T01.1 IN PROGRESS:** pengguna solo tanpa tim rumah sakit, owner produk/teknis prototipe sintetis. Sasaran rumah sakit/satu poli; P1 umum/bayar sendiri stabil teknis sintetis lalu P2 asuransi/perusahaan, P1/P2 stabil teknis lalu P3 BPJS. TODO memisahkan [gate teknis dan operasional](../specs/plan.md#t011--todo-cakupan-pilot-dan-owner). Belum ada bukti gate teknis lulus. Nama fasilitas/poli nyata, owner domain dan dependency/kontrak operasional belum tersedia; D01/G0 tetap parsial/blocked untuk gate terkait, bukan larangan seluruh pekerjaan teknis independen. Tidak mengarang policy klinis/keuangan untuk menghilangkan blocker. Traceability belum diberi release/approval. Catatan verifikasi di atas milik discovery sebelumnya, bukan bukti pelaksanaan fitur dalam TODO.

**Kontrak child T01.1:** cakupan pilot dan ownership D01, dokumen saja. Input: matriks domain di atas + sponsor/pemilik proses. File exact: `research/legacy-inventory.md`, `research/decisions.md`, `research/requirements-traceability.csv`. Output: fasilitas/layanan/penjamin pilot, owner bernama per capability/dependency, keputusan replace/retain/retire dan persetujuan bertanggal. Acceptance: tidak ada modul/dependency pilot tanpa owner/status; unresolved tetap UNKNOWN/BLOCKED; tidak menyimpulkan nonaktif dari folder. FR-01–FR-15/NFR-06; AC-FR-12-01 dan AC-FR-13-01 terkait. Tidak membutuhkan T00 atau kode. Setelah itu T01.2 export metadata sumber berizin + resolution numeric D02; jangan scaffold sampai compatibility dan permintaan implementasi siap.
