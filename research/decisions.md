# Clinixera — keputusan dan blocker T01

Tanggal: 2026-12-13. Status: discovery parsial; G0 **BLOCKED**. Baseline: [spec §8](../specs/spec.md#8-matriks-validasi-yang-masih-terbuka). Owner di bawah peran yang dibutuhkan, **bukan owner bernama yang sudah menerima tanggung jawab**.

## Keputusan yang sudah confirmed

| Keputusan | Status / referensi |
|---|---|
| Clinixera; TARGET_ROOT `D:/Nuno/clinixera`; LEGACY_ROOT `D:/Source/avicenna-emr` read-only | **CONFIRMED**, permintaan pengguna sesi 2026-12-13; baseline v1.3 |
| Go + React 19/TypeScript + PostgreSQL + Redis; bukan .NET/Hono backend baru | **CONFIRMED**, permintaan pengguna dan spec ADR-001/002 |
| Scope sesi: verifikasi dokumen + discovery source + T01.1/TODO | **CONFIRMED**, permintaan pengguna. Bukan izin scaffold/instalasi/produksi/vendor/migrasi/commit/push |
| Fasilitas rumah sakit; satu poli rawat jalan | **CONFIRMED**, jawaban pengguna pada percakapan T01.1; nama fasilitas/poli belum diberikan |
| P1 umum/bayar sendiri stabil teknis, kemudian develop P2 asuransi/perusahaan; setelah P1 dan P2 stabil teknis, develop P3 BPJS | **CONFIRMED**, percakapan T01.1 dan persetujuan terbaru pengguna untuk memakai stabilitas teknis dengan data sintetis. Bukan bukti gate lulus, persetujuan domain atau izin produksi. Lihat [spec](../specs/spec.md#urutan-pilot-yang-dikonfirmasi-pengguna--t011) dan [TODO](../specs/plan.md#t011--todo-cakupan-pilot-dan-owner) |
| Pengembangan solo, belum ada tim rumah sakit; pengguna owner produk/teknis prototipe sintetis | **CONFIRMED**, pernyataan pengguna dan persetujuan memperbarui TODO. Owner domain rumah sakit belum tersedia; keputusan klinis/keuangan/legal dan penerimaan operasional tidak diambil alih oleh developer. Gate operasional terpisah sebelum penggunaan nyata |
| Journey utama P1 dengan resep uji fiktif; tunai simulasi terlebih dahulu | **CONFIRMED**, pilihan eksplisit pengguna pada percakapan T01.1. Bukan resep/terapi atau pembayaran nyata. Rincian field/nilai fixture, urutan workflow, invoice/receipt/reversal dan oracle masih mini-spec; belum ada implementasi/bukti stabil. Transfer/EDC/QRIS/gateway bukan pilihan pengembangan pertama |

## Register D01–D10

Keputusan domain yang belum disahkan tetap **UNKNOWN / OPEN**; task yang bergantung keputusan tersebut **BLOCKED**. Pengguna solo menjadi owner produk/teknis; pekerjaan teknis sintetis yang independen boleh dipersiapkan tanpa tim rumah sakit. Source/fixture/stub bukan approval klinis/keuangan/legal; G0 dan penggunaan nyata tidak dinyatakan lolos.

| ID | Hasil discovery / gap | Owner yang dibutuhkan | Gate dan cara menutup |
|---|---|---|---|
| D01 | PARTIAL: rumah sakit/satu poli; pengembangan solo, owner produk/teknis pengguna. P1 umum/bayar sendiri stabil teknis sintetis lalu P2 asuransi/perusahaan; P1/P2 stabil teknis lalu P3 BPJS. Identitas fasilitas/poli nyata, owner domain dan dependency/kontrak aktif belum ada | Pengguna untuk prototipe; sponsor + kepala operasional belum tersedia untuk operasional | Gate teknis untuk perluasan pengembangan terpisah dari gate operasional. D01/G0 belum resolved; TODO di plan T01.1 |
| D02 | Metadata generated bukan schema aktual. Contoh uang precision 18/scale 2 memiliki 16 digit integer; target usulan numeric(19,4) hanya 15. Version/collation/SP/view/trigger/constraint/server dan compatibility Go/pgx/PostgreSQL/Redis belum diverifikasi | DBA + pemilik sistem | Mapping persistence/migrasi dan T00 ready terblokir. Minta export metadata-only tanpa row/secret, hash/version/collation; audit seluruh precision/range dan query; verifikasi sumber resmi lalu smoke disposable setelah izin implementasi |
| D03 | Obsolete BasePage memuat permission per program/aksi; tidak membuktikan seluruh endpoint terproteksi. IdP, patient scope, unit/fasilitas, segregation, break-glass dan audit belum disahkan | Keamanan + klinis + IT | Login/akses pasien produksi terblokir. Tetapkan matriks aksi × scope dan denial oracle, IdP serta review akses |
| D04 | Single-entry query sebelum transaksi, signature parameterized; belum membuktikan constraint/sign immutable/legal signature. Allergy mandatory di resep hanya memeriksa row DrugAllergen | Komite medis/farmasi | Sign/resep produksi terblokir. Sahkan mandatory field, signature/addendum, tri-state allergy, sumber safety/override dan fixture sintetis |
| D05 | Lock resep null berbeda dari false; plafon resep memakai `>`, lock umum `>=` dengan kondisi berbeda. Shares mengambil CostCalculation approved/nonvoid. Split/rounding/tax/negative stock/retur/partial/racikan belum disahkan | Keuangan + farmasi/casemix | Parity billing/dispense terblokir. Matriks null/false/true, merge, batas exact/over, reversal, pricing dan oracle approved |
| D06 | PCare encrypted envelope, VClaim folder v1.1 juga memuat SEP 2.0, dua replay Antrol berbeda, INA-CBG kemungkinan gateway; SATUSEHAT resource inventory bukan expected resource set aktif | Pemilik integrasi + vendor | Pilot penjamin/integrasi terblokir. Konfirmasi endpoint/version/profile aktif tanpa menyalin secret, success/duplicate/UNKNOWN/retry/order dan sandbox sign-off pada izin terpisah |
| D07 | Source bukan bukti dasar hukum, retensi/consent/residensi/tanda tangan; discovery tidak melakukan kajian hukum | Legal/compliance + klinis | Pemrosesan produksi terblokir. Sahkan aturan berlaku dan lifecycle per kelas data, legal hold, archive/purge serta audit |
| D08 | Reflection/compiled report/XML dan override fasilitas + SP SQL Server terlihat; contoh Kwitansi/NotaResep/SlipPendaftaran bukan katalog aktif atau golden output | Pengguna laporan + IT/pengadaan | Report parity/renderer terblokir. Metadata mapping program/fasilitas, prioritas pilot, oracle sintetis, layout/font/barcode/sign/export/lisensi |
| D09 | Tidak ada pengukuran beban/availability/RPO/RTO/restore/rollback baru | Operasional + IT/DBA | Go-live terblokir. Sahkan envelope dan ownership cutover, lalu drill disposable dengan committed writes dipertahankan |
| D10 | Patient/Registration terpisah; metadata string/nullable/date, foto dan sign ada; arsip aktual/kualitas/relasi/binary/checksum belum diprofil | Rekam medis + DBA | Migrasi final terblokir. Export metadata berizin, mapping identifier/relasi/storage dan oracle checksum; data nyata tidak masuk fixture/log/prompt |

## Temuan teknis yang tidak boleh dianggap resolved

- **OBSERVED D02:** `Temiang.Avicenna.BusinessObject/Generated/Registration.cs:8310-8317` dan `Generated/TransPrescriptionItem.cs:3923-3927`: precision 18, scale 2. Nilai sintetis `9999999999999999.99` valid pada rentang itu, tidak muat numeric(19,4). Seluruh precision target tetap provisional; tidak mengganti spec diam-diam. **PROPOSED:** setidaknya numeric(20,4) untuk contoh tersebut, atau unconstrained numeric + domain constraint setelah full range/scale review. Tidak mengklaim data produksi memiliki nilai tersebut.
- **OBSERVED D05:** `PrescriptionEntry.aspx.cs:503-531` membuat null lock berbeda dari false. Mapping bool nonnullable ditolak sebagai asumsi.
- **OBSERVED D06:** VClaim mengabaikan validasi certificate melalui helper; target wajib validasi TLS. Jangan memport bypass. Antrol success code 1 vs 200 dan UNKNOWN replay perlu keputusan kontrak, bukan blind retry.
- **UNKNOWN compatibility:** angka Go 1.27.x / PostgreSQL 19.x / Redis 8.12.x dalam baseline bukan hasil compatibility sesi ini. Tidak menganggap lookup historis benar tanpa cek resmi terbaru.

## Rulings pelaksanaan sesi

1. **Ruling:** baseline nama/path sudah benar, tidak melakukan rename/version bump konstitusi — mencegah perubahan normatif tanpa kebutuhan; biaya jika salah: referensi salah yang luput masih harus diperbaiki setelah verifikasi.
2. **Ruling:** target bukan Git repo; tidak membuat Git/worktree/ledger framework, tidak menjalankan seluruh plan — instruksi pengguna membatasi ke discovery/dokumen; biaya: tidak ada diff/history target sampai Git diotorisasi.
3. **Ruling:** temuan numeric dicatat blocker, tidak memilih precision final atau aturan uang — perlu schema/range/owner; biaya: implementasi finansial menunggu D02/D05.
4. **Ruling:** traceability memuat 85 AC eksplisit + 8 NFR sebagai inventaris provisional, bukan approval release. `release=unassigned`, `disposition=included` hanya kandidat kontrak program; evidence/approval kosong dan dependency BLOCKED sengaja menggagalkan release. Tidak memberi label retained/deferred seolah sudah disetujui. Biaya: belum ada release scope final, pemecahan NFR dan AC tambahan normatif masih child berikutnya.
5. **Ruling:** tidak membuat `cmd/inventorycheck`, go.mod, test atau scaffold — itu perubahan kode di luar izin sesi; biaya: CSV belum diverifikasi oleh CLI target dan T01 induk tidak selesai.

## T01.1 — cakupan pilot dan owner, dokumen saja

**Status saat ini:** IN PROGRESS. Pengguna mengonfirmasi prototipe solo dengan data sintetis, owner produk/teknis pengguna dan urutan P1/P2/P3 berdasarkan stabilitas teknis; belum ada bukti stabil. TODO/gate di [plan T01.1](../specs/plan.md#t011--todo-cakupan-pilot-dan-owner). Owner domain belum tersedia; UAT, kontrak, periode observasi/volume/ambang operasional tetap blocker penggunaan nyata. Penerimaan teknis developer tidak menggantikan approval domain. Ketiadaan mitra tidak memblokir pekerjaan teknis independen, tetapi keputusan klinis/keuangan yang belum ada tidak ditebak untuk melengkapi prototipe.

**Tujuan:** tutup D01 untuk scope discovery pilot, bukan menyetujui go-live. **Requirement:** inventory FR-01–FR-15, NFR-06; AC-FR-12-01 dan AC-FR-13-01 relevan.

**File exact:** `research/legacy-inventory.md`, `research/decisions.md`, `research/requirements-traceability.csv`.

**Input manusia:** sponsor/pemilik proses menetapkan fasilitas, layanan rawat jalan, tipe pasien/penjamin, integrasi/laporan wajib, owner bernama dan capability replace/retain/retire. Owner bernama tidak boleh dikarang agent.

**Acceptance:** tiap capability/dependency pilot memiliki owner yang menerima, disposition dan persetujuan bertanggal; tiap UNKNOWN memiliki dampak/gate/cara menutup; scope W1/demo dibedakan dari pilot W2/G3; excluded/nonaktif hanya dengan persetujuan, bukan karena tidak terlihat foldernya. Cek dokumen/CSV lokal tanpa aplikasi atau external call. Oracle: matriks keputusan yang disahkan pemilik proses.

**Mini-spec tersedia:** [P1 v0.2](../specs/p1-journey/spec.md), 16 AC-P1 + 7 AC-SYN, fixture arithmetic, permission/state/API dan batas reversal. Pengguna menerima desain v0.1 serta kontrak SYN-01 secara eksplisit pada percakapan berikutnya. **SYN-01 CLOSED pada level keputusan desain**: instruksi item fiktif memakai unit/kode nonterapi, evaluator struktur passed source synthetic_stub terpisah dari clinical unavailable, wiring harness tidak masuk build normal, disposable DB allowlist/dataset dan provenance server-derived, evaluator failure menghentikan transisi. Clinical unavailable runtime normal tetap memblokir sign/approval; bukan override klinis atau closure D04/D05. **Implementasi dan tes SYN-01 NOT STARTED**. Penerimaan bukan approval domain/produksi atau izin implementasi. **Mapping tersedia:** [child plan P1](../specs/p1-journey/plan.md) C00–C15 memetakan seluruh 23 AC child ke file/test/assertion/dependency; 23 row ditambahkan ke traceability (total 116), evidence/approval kosong. Mapping masih PROPOSED dan tidak menutup readiness parent. **Belum selesai:** review child plan, compatibility/precision C00, kontrak schema child; implementasi/bukti gate stabil teknis. Untuk operasional: identitas poli/fasilitas, dependency nyata, owner domain/penerimaan, kontrak, approval dan ambang observasi belum tersedia. Traceability tetap inventaris provisional tanpa release/evidence/approval; penetapan urutan penjamin bukan alasan menyetujui atau menunda seluruh FR secara massal. Setelah D01, usulkan T01.2 export metadata-only dan audit mapping numeric D02/D10, lalu verifikasi compatibility sebelum permintaan scaffold.
