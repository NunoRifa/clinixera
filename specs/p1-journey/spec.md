# Mini-spec P1 — resep uji dan tunai simulasi

Versi 0.2 · 2026-12-13 · **DITERIMA SECARA TEKNIS oleh pengguna; desain SYN-01 CLOSED; implementasi dan tes SYN-01 NOT STARTED**.

Perubahan v0.2: pengguna menyetujui kontrak harness terisolasi SYN-01 dan meminta pencatatan/TODO. Closure hanya keputusan desain sintetis; tidak memberi izin implementasi atau menyatakan gate P1 lulus.

Persetujuan: pengguna menjawab “ya sudah sesuai” atas review mini-spec, termasuk fixture invoice 90000 dan batas reversal sebelum charge dialokasikan. Ini penerimaan desain prototipe sintetis, bukan bukti tes lulus atau approval klinis/keuangan/legal/produksi.

Parent: [constitution](../constitution.md), [spec](../spec.md), [plan T01.1](../plan.md#t011--todo-cakupan-pilot-dan-owner). Dokumen ini child spec, bukan baseline tandingan. Konflik tunduk pada parent. Owner produk/teknis: pengguna; owner klinis/farmasi/keuangan/legal rumah sakit belum tersedia.

## 1. Keputusan, tujuan dan batas

**CONFIRMED pengguna:** pengembangan solo; sasaran rumah sakit/satu poli rawat jalan; pasien umum/bayar sendiri; journey **dengan resep uji fiktif dan tunai simulasi terlebih dahulu**. P1 stabil teknis sintetis sebelum pengembangan P2 asuransi/perusahaan, lalu P1/P2 stabil sebelum P3 BPJS. Bukan izin produksi atau pengiriman eksternal.

**CONFIRMED untuk desain teknis sintetis:** rincian mini-spec v0.1 diterima pengguna, termasuk fixture, urutan layanan, permission, error code dan pembatasan pembayaran. Kontrak desain SYN-01 disetujui terpisah pada v0.2 (§3); implementasi/tes belum dimulai. Keputusan lain yang belum ditentukan tetap OPEN; persetujuan bukan closure otomatis seluruh blocker. Untuk kebijakan operasional rincian tersebut tetap PROPOSED/UNKNOWN; D04/D05 tidak dianggap resolved oleh persetujuan developer. Child implementation perlu dependensi ready dan permintaan implementasi terpisah.

Tujuan: satu journey yang membuktikan relasi pasien/episode, signed history, transaksi stok/charge atomik, invoice dan receipt tepat satu kali, serta rekonsiliasi exact pada PostgreSQL disposable. Redis nonotoritatif. Tidak memerlukan gateway, DB legacy atau layanan vendor.

Alternatif yang dipilih pengguna: journey dengan resep + tunai simulasi; bukan journey tanpa resep atau tunai + transfer simulasi. Bayar penuh dengan nominal tepat diusulkan untuk menghindari cicilan/deposit/kembalian dalam kontrak awal; belum persetujuan policy rumah sakit.

Di luar happy path awal: terapi/dosis nyata, validasi diagnosis klinis, pediatrik, racikan/substitusi/partial dispense, lab/radiologi/tindakan spesialis, asuransi/BPJS, transfer/EDC/QRIS, split metode, deposit/cicilan/kembalian, refund parsial, jurnal/valuation lengkap dan migrasi pasien nyata. Batas ini bukan retirement modul atau bukti seluruh AC parent sudah tercakup. Diagnosis berkode/versioned parent tetap obligation terbuka sampai sumber terminologi/fixture ditetapkan; kode dummy tidak disebut ICD.

Semua halaman, fixture dan keluaran dokumen: **DATA UJI — BUKAN UNTUK PELAYANAN**. Tanpa nama rumah sakit nyata, data pasien, kredensial, nomor rekening atau dokumen pembayaran yang disajikan sebagai asli. Tidak membuat artefak kwitansi yang menyerupai bukti transaksi nyata.

## 2. Fixture dan oracle sintetis

Alias bukan ID API: ID runtime UUID; MRN/reference string mempertahankan leading zero. Fixtures memakai clock tetap, bukan waktu kalender host.

| Data | Nilai usulan / makna |
|---|---|
| Fasilitas/poli/lokasi | `RS-UJI-01` / `POLI-UJI-01` / `FARMASI-UJI-01` |
| Zona/tanggal uji | `Asia/Jakarta`, serviceDate `2026-12-14`, clock `2026-12-14T09:00:00+07:00`; hanya konfigurasi fixture, bukan asumsi semua fasilitas |
| Pasien | `PASIEN-SINTETIS-001`, lahir `1990-01-01`, NIK kosong, MRN dialokasikan server; fixture prefix `UJI-000001` bila allocator uji disetujui |
| Dokter/aktor | Identitas akun uji terpisah admisi, klinis, farmasi, kasir, supervisor kasir dan admin master; tidak ada credential di spec |
| Penjamin | `SELF-PAY-TEST`, tanggungan pasien 100%, penjamin 0; fixture bukan kontrak |
| Item | `ITEM-UJI-001`, label `ITEM FIKTIF — BUKAN OBAT`, unit stok `UNIT_UJI`, faktor konversi `1.000000`, aktif |
| Batch | `BATCH-UJI-001`, expiry `2027-12-31`; tidak memakai sentinel no-expiry yang semantiknya belum disahkan |
| Stok awal | Approve receipt `10.000000` unit dari saldo nol; bukan direct set balance |
| Kebutuhan order | Full fulfillment `3.000000` unit; ini kuantitas inventori, **bukan dosis terapi** |
| Currency | `IDR`; seluruh uang JSON string desimal, arithmetic eksak tanpa float |
| Charge konsultasi uji | `75000.0000`, quantity `1.000000`, versi tarif fixture `p1-fixture-v1` |
| Harga item uji | `5000.0000` per unit; `3 × 5000 = 15000.0000` |
| Invoice/receipt | `90000.0000`, dibayar tepat `90000.0000`, metode `cash_simulated`; tidak ada uang nyata |

Pajak, diskon dan rounding adjustment fixture bernilai `0.0000`; ini **bukan kebijakan bebas pajak atau rumus pembulatan rumah sakit**. Seluruh hasil perkalian fixture exact pada scale empat; presisi berlebih ditolak, tidak dibulatkan diam-diam. Precision produksi/migrasi tetap D02/D05; jangan menganggap fixture kecil menyelesaikan gap numeric legacy. **Desain codec prototipe diterima pada C00:** [kontrak precision/codec](../../research/p1-compatibility.md#5-kontrak-precision-dan-codec-prototipe--confirmed-desain-teknis): uang16integer/4scale, quantity14integer/6scale, numeric tanpa typmod+CHECK finite/range/scale; JSON string ketat, pgx text cast numeric/scan text tanpa float, output/fingerprint fixed4/6. Input excess scale ditolak termasuk nol tambahan; arithmetic tidak membulatkan hasil nonzero berlebih. Belum ada implementasi/smoke; bukan policy finansial rumah sakit.

Oracle happy path: receipt stok +10, dispense -3, saldo 7; satu charge konsultasi 75000 dan satu charge item 15000; total invoice 90000; patient share 90000, guarantor share 0; satu receipt pembayaran 90000; outstanding 0. Initial balance + sum movement = current balance. Invoice total = sum snapshot charge; net payment = receipts - reversals; outstanding = invoice total - net payment. Tidak menyamakan paid dengan clinical completed.

## 3. Kontrak SYN-01 — harness sintetis terisolasi

**CONFIRMED desain teknis:** pengguna menyetujui kontrak harness terisolasi pada percakapan SYN-01. **BLOCKER-SYN-01 CLOSED pada level desain saja**; implementasi dan seluruh tes di bawah **NOT STARTED**. D04/D05, validasi terapi dan penggunaan nyata tetap tidak disahkan.

### 3.1 Instruksi fiktif

Field order tetap mengikuti parent: `itemId`, `dose`, `doseUnit`, `routeCode`, `frequencyCode`, `quantity`, `quantityUnit`; quantity dipakai pada alternatif duration/quantity. Nilai berikut hanya fixture untuk item fiktif, bukan dosis/rute/frekuensi obat atau protokol perawatan.

| Field | Nilai fixture SYN-01 |
|---|---|
| Item alias | `ITEM-UJI-001`; API tetap UUID dari master fixture |
| `dose` | `1.000000` (string JSON) |
| `doseUnit` | `UNIT_INSTRUKSI_UJI` |
| `routeCode` | `ROUTE_UJI_TIDAK_DIBERIKAN` |
| `frequencyCode` | `FREQUENCY_UJI_TIDAK_DIBERIKAN` |
| `quantity` | `3.000000` (string JSON) |
| `quantityUnit` | `UNIT_UJI` |
| Teks instruksi | `SIMULASI STRUKTUR ORDER — BUKAN INSTRUKSI PENGGUNAAN` |

Nilai dose hanya menguji field numerik/satuan; tidak mempunyai makna terapi atau konversi ke mg/ml. Tidak menghitung quantity 3 menjadi dose. Kode uji bukan terminologi klinis; aplikasi normal tidak menerima kode/item sintetis sebagai resep nyata.

Status alergi awal `unknown`. Catat/verifikasi/koreksi hanya melalui akun berwenang, version dan audit; `unknown`, `no_known_allergies`, `allergies_recorded` tetap berbeda. Test double tidak mengubah unknown menjadi tidak ada alergi.

### 3.2 Dua hasil terpisah, tidak ada clinical passed palsu

Hasil membawa `status`, `ruleId`, `ruleVersion`, `source`, `overridable`, `reason`; status tetap `passed|warning|blocked|unavailable`. Fixture valid menghasilkan dua entry, bukan satu aggregate clinical passed:

| Pemeriksaan | Status dan provenance |
|---|---|
| Kesesuaian struktur fixture | `passed`, ruleId `SYN-ORDER-STRUCTURE-01`, ruleVersion `syn-01-v1`, source `synthetic_stub`, overridable false; artinya hanya fixture sesuai kontrak |
| Pemeriksaan klinis | `unavailable`, source `clinical_source_unconfigured`, overridable false; reason sumber/kebijakan klinis belum tersedia |

Tidak merangkum dua entry sebagai “aman”, “resep lolos klinis” atau safety passed. UI/audit/dokumen selalu menampilkan **SIMULASI — PEMERIKSAAN KLINIS TIDAK TERSEDIA** serta watermark uji §1. Safety unavailable tetap tersimpan sebagai unavailable pada sign/dispense simulasi dan replay.

### 3.3 Pemisahan harness dari runtime normal

- Entry point/wiring harness khusus pengujian terpisah dan **tidak disertakan dalam build aplikasi normal**. Fixture/test double hanya terpasang lewat wiring internal harness; bukan flag `allowUnsafe`, environment switch pada binary normal, body/header/query atau pilihan akun admin.
- Sebelum berjalan, harness memverifikasi `SIMRS_TEST_DISPOSABLE=1`, identity/marker DB disposable, allowlist endpoint DB dan dataset sintetis. Marker/flag saja tidak cukup; sumber data hanya fixture harness, bukan jalur import pasien nyata. Item/unit/route/frequency harus exact allowlist fixture SYN-01, relasi facility/patient/episode sesuai dataset terverifikasi.
- Klien tidak dapat memilih evaluator, mengirim hasil safety, mengatur provenance atau menjadikan resource biasa sebagai sintetis. Identity/membership dataset dan provenance diturunkan dari server/harness, disimpan immutable pada resource dan dicatat di audit.
- Kebijakan harness mengizinkan **transisi simulasi** bila pemeriksaan fixture passed, dataset/guard di atas valid, permission/author/patient–episode/version terpenuhi. Clinical unavailable tidak dianggap di-override; receipt transisi menyebut konteks simulasi. Review farmasi, transaksi atomik, audit, idempotency dan concurrency tetap wajib.
- Test double error, timeout, hasil hilang atau fixture mismatch **menghentikan transisi**; tidak fallback ke passed/signed. Struktur invalid memberi 400 `invalid_input`; dependency evaluator gagal memberi 503 `dependency_unavailable`; tidak ada domain/audit-sukses/receipt-sukses parsial.
- Runtime normal tidak memuat kebijakan transisi simulasi. Pemeriksaan klinis unavailable tetap memblokir sign/approval 409 `safety_unavailable`. Resource/provenance sintetis dari harness tidak boleh diimpor atau dipakai runtime normal; identitas pasien yang tampak seperti nama uji tidak menjadi izin bypass.
- Tes unit stok/billing boleh memakai signed-order fixture sintetis untuk isolasi invariant; itu bukan pengganti journey draft/sign/dispense melalui API/UI pada harness. Tes harness tidak membuktikan clinical policy/produksi.

### 3.4 Acceptance tambahan SYN-01

Semua tes berikut **NOT RUN**. Tambahan ID mempertahankan AC-P1-01–16; pemetaan implementasi/file exact dibuat pada child plan setelah izin terpisah.

| ID | Test target / assertion |
|---|---|
| AC-SYN-01-01 | `TestSyntheticOrderStructure`: exact fixture diterima evaluator struktur; unit hilang/kode atau item lain ditolak; tidak ada konversi ke unit klinis |
| AC-SYN-01-02 | `TestSeparateSyntheticAndClinicalEvidence`: structure passed source synthetic_stub, clinical unavailable tetap dua entry; UI/audit/document/replay tidak menyebut clinical passed |
| AC-SYN-01-03 | `TestSyntheticHarnessIsolation`: flag saja, marker saja, endpoint di luar allowlist, dataset tidak cocok atau wiring normal tidak dapat menjalankan simulasi; client tidak bisa memilih stub/provenance |
| AC-SYN-01-04 | `TestNormalRuntimeRejectsSyntheticOrder`: kode/resource/provenance harness ditolak normal; clinical unavailable tetap 409 safety_unavailable tanpa override generik |
| AC-SYN-01-05 | `TestSyntheticSignDispenseReplay`: signed transition dibuat melalui workflow, sign/dispense replay satu kali, saldo10 menjadi7, satu movement/charge; wrong permission/episode/stale version tetap ditolak |
| AC-SYN-01-06 | `TestSyntheticEvaluatorFailureClosed`: error/timeout/hilang evidence/mismatch tidak menghasilkan signed/approved atau write parsial; clinical status tidak berubah passed |
| AC-SYN-01-07 | `TestNormalBuildExcludesHarness`: verifikasi dependency/build artifact aplikasi normal tidak memasukkan wiring/policy/test-double harness; sekadar flag default false bukan bukti isolasi |

Closure desain SYN-01 mengizinkan penyusunan child plan teknis terkait, **bukan bukti implementasi siap pakai/stabil atau izin scaffold**. E2E lengkap belum dibuktikan sampai tes diimplementasikan/dijalankan dan seluruh dependensi parent siap.

## 4. Aktor, permission dan data wajib

Semua scope facility/unit/patient divalidasi server. Admin master bukan akses klinis otomatis. Akun dapat dijalankan satu developer secara bergantian, bukan satu akun superuser untuk seluruh E2E.

| Akun uji | Permission usulan |
|---|---|
| Admisi | `patients.search`, `patients.create`, `patients.update`, `encounters.create`, `encounters.start`, `queue.read` |
| Klinis | `clinical.notes.create`, `clinical.notes.update`, `clinical.notes.sign`, `clinical.notes.addendum`, `clinical.allergies.manage`, `medication.prescriptions.create`, `medication.prescriptions.sign`, `encounters.complete` |
| Farmasi | `inventory.receipts.create`, `inventory.receipts.approve`, `medication.dispense.create`, `medication.dispense.review`, `medication.dispense.approve`, `medication.dispense.reverse` |
| Kasir | `billing.groups.create`, `billing.charges.post`, `billing.invoices.create`, `billing.invoices.finalize`, `payments.create`, `reports.render` |
| Supervisor kasir | `payments.reverse`, authorized invoice/payment read; tidak otomatis akses note |
| Admin master | `masterdata.manage`; tanpa sign, dispense approve atau payment reversal |

Read permission resource diberikan hanya bila diperlukan alur akun terkait. Read catatan penuh tidak diwariskan ke kasir/farmasi; projection terbatas sesuai tugas. Nama permission adalah proposed contract, bukan grant produksi.

Field minimum di trust boundary:
- Patient create: `displayName`, `dateOfBirth`; NIK opsional. UUID/MRN/version server-generated; identitas sintetis saja.
- Encounter create: `patientId`, `unitId`, `practitionerId`, `guarantorId`, `serviceDate`, `scheduleId`; facility/actor dari sesi. Kapasitas fixture satu slot untuk tes paralel terpisah, bukan kuota klinis universal.
- Note create/update: `patientId`, encounter path, `templateVersion`, structured fields dan SOAP S/O/A/P nonempty untuk fixture; konten placeholder nonklinis. Sign tidak menerima author/time palsu. Addendum: `text`, `reason` nonempty, relasi original.
- Receipt draft: `locationId`, `reason`, lines item/batch/expiry/unit/quantity/conversionFactor positif. Approval satu kali; sum detail base quantity harus sama header.
- Prescription: pasien/episode dari konteks, lines sesuai §3, versi policy/evidence server-derived; body tidak menentukan signed/safety passed.
- Dispense draft: signed prescription path, location dan alokasi batch full quantity. Review menyimpan expected prescription/version dan evidence; approval mengecek ulang authoritative state, stock dan review.
- Invoice: billing group satu encounter di fixture, charge IDs unbilled. Payment: `method=cash_simulated`, `currency=IDR`, `amount` positif exact sama outstanding. Reversal: `reason` nonempty; nilai reversal berasal transaksi asli, bukan body.
- DTO tidak mengizinkan client mengisi actor, facility, MRN, final price, total invoice, audit time atau approval state. Nilai display/form yang dikirim ulang bukan sumber kebenaran.

## 5. State, command dan transaksi

| Resource | Transition / guard |
|---|---|
| Encounter | registered → in_progress → completed; cancellation hanya jika dependency aman. Completed tidak mengubah invoice/payment |
| Note | draft → signed; signed immutable. Addendum record baru dengan reason, author/time, original ID; bukan overwrite |
| Prescription | draft → signed; cancelled terpisah, signed content tidak diedit. Fulfillment unfulfilled/fulfilled; partial belum didukung |
| Receipt stok | draft → approved; movement + balance + audit + receipt command + outbox satu commit |
| Dispense | draft → approved → reversed; review tersimpan sebagai evidence/version, bukan approval. Maksimum satu fulfillment aktif per order; approve/reverse sekali secara bisnis meski key berbeda |
| Charge | posted, belum dialokasikan → allocated ke satu invoice; amount/tariff snapshot tidak ditimpa; original disimpan saat kompensasi |
| Invoice | draft → finalized, total/lines immutable setelah final. Settlement axis unpaid/paid dihitung dari payment ledger, bukan edit flag oleh klien |
| Payment | posted → reversed; reversal baru append-only dan referensi asli. Full reversal saja dalam fixture; outstanding invoice kembali 90000, original invoice tidak dihapus/diubah |

Konsultasi diposting lewat command billing dengan source business key `(encounterId, consultation)` unik untuk satu konsultasi fixture; tariffVersion adalah snapshot immutable, bukan identitas kejadian. Perubahan versi tarif tidak mengizinkan charge konsultasi kedua. Dispense approval memposting movement, saldo, status fulfillment, charge obat, audit, idempotency receipt dan outbox **satu pgx.Tx**; consultation charge bukan diposting lagi saat dispense. Invoice creation mengunci/mengalokasikan unbilled charges; concurrent invoices tidak boleh memakai charge sama. Finalize menolak empty/nonpositive invoice dan mengunci snapshot.

Payment hanya untuk finalized invoice dengan outstanding >0; full payment exact sekali di fixture. Invoice version/row lock dan business uniqueness aktif menolak dua pembayaran baru paralel meski idempotency key berbeda. Payment + audit + receipt command + outbox atomik; HTTP vendor tidak dipanggil. Setelah full reversal, pembayaran pengganti dapat dibuat dengan key baru atas outstanding versi terbaru; histori receipt/reversal tetap lengkap.

**Reversal terpisah, bukan satu tombol rollback seluruh kunjungan:**
- Cabang uji A: reverse dispense **sebelum charge dialokasikan**; satu movement +3, saldo kembali 10, satu kompensasi charge -15000, original/fulfillment history tetap. Replay/key lain tidak menggandakan kompensasi. Original charge dan kompensasinya dipertahankan sebagai histori tetapi keduanya tidak eligible untuk invoice baru; memilih salah satunya ditolak 409 `charge_not_billable`. Update eligibility, stock, fulfillment dan kompensasi atomik; reverse dan invoice allocation mengambil lock charge yang sama sehingga hanya salah satu dapat menang. Setelah reversal, invoice konsultasi saja tetap 75000, bukan 90000 atau 60000. Receipt stok yang sudah dikonsumsi tidak dibatalkan lewat delete.
- Cabang uji B: reverse pembayaran sesudah paid; satu reversal -90000, net payment 0, outstanding 90000; stok tetap 7, invoice tetap final 90000, note tetap signed.
- Reverse dispense yang charge-nya sudah dialokasikan/finalized invoice ditolak 409 `invoiced_dispense_requires_credit_workflow`. Credit note/refund terpadu belum ditetapkan; **bukan** otomatis dianggap didukung. Cabang A/B memakai dataset terpisah. Full retur pascainvoice tetap gap D05 sebelum parity operasional.

Tidak ada physical delete note/ledger/payment. Retry/ETag, business uniqueness dan failure injection wajib membuktikan aturan, bukan mengandalkan tombol UI nonaktif.

## 6. Kontrak HTTP minimum yang diusulkan

Prefix `/api/v1`; path di bawah relatif prefix. JSON IDs UUID, uang/quantity string, date `YYYY-MM-DD`. Error Problem Details `code`, `correlationId`, field errors tanpa payload klinis. Response sensitif `Cache-Control: no-store`; audit baca durable sebelum data dilepas, gagal audit 503 tanpa data.

| Endpoint | Hasil sukses / input khusus |
|---|---|
| `POST /patients`, `POST /patients/search`, `GET/PATCH /patients/{id}` | 201 create; 200 read/search/update, ETag resource; search default25/max100 |
| `POST /encounters`, `POST /encounters/{id}/start|complete|cancel` | 201 create ticket; 200 transition, reason untuk cancel |
| `GET /queue/snapshot`, `GET /queue/events` | 200 projection tanpa identitas pasien; cursor/replay PostgreSQL |
| `PUT /patients/{id}/allergy-assessment` | 200 state/version/history; creation-versus-update If-Match mengikuti resource assessment yang sudah dibuat bersama Patient |
| `POST /encounters/{id}/notes`, `PATCH /notes/{id}`, `POST /notes/{id}/sign|addenda` | 201 create note/addendum; 200 update/sign; sign expected version, addenda reason |
| `POST /encounters/{id}/prescriptions`, `POST /prescriptions/{id}/sign` | 201 draft, 200 sign; §3 tetap blocker sign path |
| `POST /stock-receipts`, `POST /stock-receipts/{id}/approve` | 201 draft, 200 approve; tanpa endpoint set saldo |
| `POST /prescriptions/{id}/dispenses`, `POST /dispenses/{id}/review|approve|reverse` | 201 draft, 200 command; business uniqueness satu fulfillment |
| `POST /billing-groups`, `POST /billing-groups/{id}/charges` | 201; satu encounter fixture, consultation source key unik |
| `POST /billing-groups/{id}/invoices`, `POST /invoices/{id}/finalize` | 201 invoice, 200 finalize; allocate charges lalu immutable snapshot |
| `POST /invoices/{id}/payments`, `POST /payments/{id}/reverse` | 201 receipt/reversal; ETag terbaru aggregate yang ditarget command |
| `POST /reports/render`, `GET /reports/{id}/download` | 202 document job, 200 authorized result; reportCode/parameter allowlist, watermark uji; bukan URL/HTML arbitrary |

Setiap resource di workflow juga memiliki GET authorized untuk reload setelah response hilang, termasuk notes/prescriptions/dispenses/stock-receipts/billing-groups/invoices/payments, dengan ETag dan audit. Report job poll `GET /reports/{id}` memberi pending/ready/failed; download hanya ready. Tidak menganggap semua job langsung sukses.

Concurrency: If-Match pada mutasi existing resource; missing 428, stale 412. Create yang belum punya target resource tidak perlu ETag baru; command child yang memutasi aggregate existing (misalnya payment pada invoice, review/approve dispense) membawa ETag target tersebut. Addendum membawa ETag note induk dan menaikkan versi metadata parent tanpa mengubah signed content. Creation draft dispense memvalidasi signed order authoritative; versi/uniqueness source diperiksa transaksi, tidak bergantung stale UI.

Idempotency-Key wajib pada mutasi POST workflow termasuk create draft, review, addendum, billing group/charge dan report job; PATCH/PUT memakai version; receipt lookup untuk POST mengikuti parent: auth/CSRF/authorization terkini → fingerprint/receipt replay → version check eksekusi baru. Scope facility + actor/client + command + key; fingerprint method, normalized path/target, canonical body, contract version. Key/body atau target berbeda 409. Replay sah setelah response hilang tetap mengembalikan hasil asli dengan ETag asal meski state kini maju; current GET untuk versi terbaru. Permission dicabut tetap ditolak sebelum replay.

Untuk fixture, receipt payload disimpan selama dataset uji hidup (tanpa auto-purge); tidak menetapkan retensi produksi. Business uniqueness bertahan walau kelak payload replay dipurge. Reversal/payment receipt berbeda dari idempotency receipt command. Ambiguous commit tidak dijawab sukses tanpa receipt otoritatif atau diulang dengan key baru.

Error stabil: 400 `invalid_input` (termasuk nominal tidak cocok, nonpositive quantity, unit hilang); 401 unauthenticated; 403 forbidden/CSRF; 404 resource tidak ada/di luar scope; 409 `invalid_state`, `insufficient_stock`, `safety_unavailable`, `already_fulfilled`, `already_paid`, `already_reversed`, `idempotency_conflict`, `charge_not_billable`, `invoiced_dispense_requires_credit_workflow`; 412/428 version; 503 `dependency_unavailable` atau `read_audit_unavailable`. Pemeriksaan replay mendahului guard already_* untuk key yang sama. Dua key baru dengan ETag sama bisa mendapat 412 setelah command pertama; uji business guard key berbeda juga dengan ETag terbaru, bukan mengharuskan semua race menghasilkan 409.

## 7. Acceptance teknis child dan test oracle

ID berikut menambah detail child, tidak mengganti AC parent. Semua **NOT RUN / belum implementasi**. Owner teknis usulan: pengguna; bukan approval domain/release. Test names target, bukan file/perintah yang sudah runnable.

| ID | Parent AC utama | Test target / assertion |
|---|---|---|
| AC-P1-01 | AC-FR-01-01/02/03/06/07 | `TestP1AccessAndReadAudit`: akun salah 403, scope lain 404, forged actor ditolak, read-audit gagal 503 tanpa data; akun admin tidak otomatis klinis |
| AC-P1-02 | AC-FR-03-02/03/04/05 | `TestP1PatientIdentity`: NIK kosong, MRN unik/leading zero, dua patient sama nama tidak auto-merge, stale PATCH 412 |
| AC-P1-03 | AC-FR-04-01/02/03/04 | `TestP1RegistrationReplayAndCapacity`: satu slot dua request hanya satu lolos; key sama satu encounter/ticket; gagal tanpa orphan; display tanpa identifier |
| AC-P1-04 | AC-FR-05-01/03/04/05/06/07 | `TestP1NoteAllergyHistory`: wrong patient/episode ditolak, tri-state/history, sign replay satu, immutable note, addendum reason, network failure tidak saved |
| AC-P1-05 | AC-FR-06-01/02/03 | `TestP1PrescriptionBoundary`: inactive item/unit hilang ditolak; safety absent tetap unavailable/sign ditolak; synthetic evidence tak dapat disuplai client. Kontrak SYN-01 §3 diterima; full sign oracle harness belum diimplementasikan/diuji |
| AC-P1-06 | AC-FR-09-01/02/03 | `TestP1ReceiptTen`: approve receipt +10 sekali; invalid factor/sum ditolak; ledger=balance |
| AC-P1-07 | AC-FR-07-01/02/03/04/05 | `TestP1DispenseAtomic`: approve3 dari10 saldo7, satu charge15000; same/different keys tidak double; failure charge rollback status/stok/audit/outbox/receipt; dua order masing-masing2 berebut3 hanya satu lolos |
| AC-P1-08 | AC-FR-02-01, AC-FR-08-01/06 | `TestP1InvoiceSnapshot`: consultation75000 + item15000 =90000, shares90000/0; invoice tak mengubah tarif histori; charge tidak dialokasikan dua invoice; tariffVersion baru tidak membuat konsultasi kedua; original/kompensasi reversal tidak eligible invoice |
| AC-P1-09 | AC-FR-08-02/06 | `TestP1CashReplayAndRace`: cash_simulated90000 outstanding0; response hilang replay satu receipt; key berbeda/concurrent no-overpay; nonfinal/nominal salah ditolak |
| AC-P1-10 | AC-FR-08-04/06 | `TestP1PaymentReversal`: reverse90000 sekali, outstanding90000; original receipt/invoice/note utuh, stock7; akun kasir tanpa reverse ditolak |
| AC-P1-11 | AC-FR-07-06, AC-FR-09-03 | `TestP1UnbilledDispenseReversal`: saldo7 kembali10 sekali dan kompensasi-15000; allocated dispense ditolak, tidak mengubah final invoice; race reverse/allocation terserialisasi dan pemilihan salah satu charge reversed ditolak charge_not_billable |
| AC-P1-12 | AC-FR-11-01/03 | `TestP1Documents`: label uji, dataset total90000, receipt/reversal tepat, unauthorized download ditolak/diaudit; render failed tidak disebut ready |
| AC-P1-13 | AC-FR-15-01/03/06/07 | `TestP1FailureRecovery`: worker restart, Redis lost notification/outage, PostgreSQL unavailable; transaksi/signed note tidak hilang dan UI status jujur |
| AC-P1-14 | AC-FR-14-06, NFR-05 | `TestP1DisposableRestore`: restore dataset + metadata dokumen/keys yang dipakai, stock7 invoice90000 receipt90000, build/test reproducible. Bukan klaim RPO/RTO produksi |
| AC-P1-15 | AC-FR-15-04/05, NFR-04 | `P1KeyboardJourney`: keyboard/focus, header pasien/episode/alergi, critical alert persisten; status pending/saved/failed/conflict |
| AC-P1-16 | FR-03–FR-09, NFR-06 | `P1PrescriptionCashJourney`: seluruh resource perantara dibuat API/UI; saldo7 invoice90000 outstanding0; workflow SYN-01 harness dijalankan tanpa seed signed order yang menyembunyikan sign; clinical unavailable tetap eksplisit |

Tetap wajib pengujian platform parent: auth/OIDC/CSRF, single-entry concurrency, ETag/idempotency payload berbeda/permission revoked, cancellation/ambiguous commit, log redaction, race, Redis bounded fallback, retention uniqueness dan renderer boundary. Tabel ini hanya subset journey, bukan bukti 85 AC/8 NFR seluruh program tercakup. PDF font/barcode/signature, legal retention, migration nyata, merged billing/hold, rounding komprehensif dan kontrak vendor tetap task parent/gap tersendiri.

## 8. Ready, gate dan langkah berikut

- [x] Pilihan pengguna direkam: resep uji + tunai simulasi, solo/sintetis. Ini keputusan scope, bukan tes lulus.
- [x] Pengguna menerima desain teknis mini-spec 0.1: fixture tarif/quantity, full exact payment, urutan workflow, batas reversal dan batas prototipe melalui jawaban “ya sudah sesuai”. Tidak memberi approval domain/produksi atau menutup item OPEN.
- [x] Selesaikan keputusan desain **SYN-01**: pengguna menyetujui instruksi fiktif, hasil struktur/klinis terpisah, harness terisolasi dan tujuh AC tambahan pada §3. Bukan closure D04/D05 atau izin implementasi.
- [x] Susun [child plan/file/test mapping](plan.md) untuk 16 AC-P1 dan 7 AC-SYN; 23 row child ditambahkan ke traceability dengan approval/evidence kosong. C00–C15 adalah pemetaan PROPOSED, bukan bukti ready/done.
- [ ] Review child plan, verifikasi compatibility/precision C00, bakukan schema/interface child sebelum implementation ready; implementasi/test hanya setelah izin terpisah. Fail-closed, build normal tanpa harness, provenance, replay/atomicity dan gate stabil belum dibuktikan.
- [ ] Setelah permintaan implementasi terpisah: red test, minimum code, green/regression, review; catat perintah/exit/hasil. Default vendor sandbox excluded, DB/test reset wajib disposable guard parent.
- [ ] Gate stabil teknis P1 hanya setelah scope teknis applicable terbukti dan pengguna menerima hasil; tes komponen dengan signed fixture tidak menggantikan E2E sign/dispense. Tidak perlu observasi pasien nyata untuk lanjut develop P2.
- [ ] Gate operasional tetap BLOCKED: belum ada tim rumah sakit, persetujuan klinis/farmasi/keuangan/legal, kontrak/integrasi aktif, UAT dan recovery/observasi produksi. Tidak ada PHI/uang nyata, vendor call atau cutover dalam scope ini.

**Handoff:** dokumen saja; requirement FR-01–FR-09/FR-11/FR-15 dan NFR terkait. Tidak ada aplikasi/test dibuat atau dieksekusi. Fixture arithmetic dapat dicek stdlib decimal tanpa dependency. State/permission/API diterima sebagai desain teknis sintetis, bukan policy operasional. Langkah berikut: child plan teknis dengan pemetaan AC-P1/AC-SYN dan dependensi compatibility/foundation yang ready; jangan menyebut T01/G0 atau P1 stabil selesai.
