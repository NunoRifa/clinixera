# Clinixera — kontrak integrasi source T01

Tanggal: 2026-12-13. E11–E15 direvalidasi lewat Read/Grep source workspace lokal oleh pembacaan terpisah sesi ini. **OBSERVED** bukan kontrak remote aktif atau hasil test. Seluruh path relatif `D:/Source/avicenna-emr`. Tidak membaca nilai kredensial/rekaman pasien; tidak menjalankan util/test/network/DB. D06 dan D08 tetap **UNKNOWN/BLOCKED**.

## E11 — PCare, VClaim dan Antrol

| Adapter | Fakta source + anchor | Gap / oracle diperlukan |
|---|---|---|
| PCare | `Temiang.Avicenna.Bridging.PCare/Utils.cs:133-179` GetXSignature: HMAC-SHA256 atas consumerID & timestamp UTC detik, Base64; header signing + Basic authorization + user_key. `:55-126,261-281`: AES key dari SHA256 konsumen/secret/request timestamp, IV awal hash, Base64 decrypt dan LZString. `Common/GetResponseDecrypted.cs:9-20`: IsOk menerima metadata 200/201. | Version/endpoint aktif UNKNOWN. Fixture sintetis signature/envelope/decrypt dengan metadata failure di HTTP 200. Error decrypt yang ditelan source bukan perilaku target yang disetujui. |
| VClaim | `Temiang.Avicenna.Common/BPJS/VClaim/v1.1/Service.cs:81-138,141-179,851-885`: signing, mutable URL, AES/decompress + metadata. `:888-948` overload SEP/1.1/insert dan SEP/2.0/insert dalam folder v1.1. | Nama folder bukan versi kontrak. Konfirmasi pemilihan overload/deployment dan arti success/duplicate. Reuse service mutable perlu oracle path. |
| TLS legacy | `Temiang.Avicenna.Common/BPJS/Helper.cs:54-64` callback global menerima certificate; dipanggil VClaim `Service.cs:83,127`. | Jangan salin bypass. Target validasi TLS wajib; ini bukti source, bukan audit konfigurasi produksi. |
| Antrol Add | `Temiang.Avicenna.Common/BPJS/Antrian/AntrolTaskQueueHelper.cs:25-68`: offline simpan aptNo/task; online kirim sebelum menyimpan hasil log. | Crash antara remote sukses dan local save ambigu; bukan durable outbox target. |
| Antrol replay | File sama `:93-140` SendPending mengurut booking/task dan dapat mengikutkan UNKNOWN pada run berikutnya; `:144-224` SendSelectedPending melewati UNKNOWN, memblokir task normal bila task 99 ada dan menaruh 99 terakhir. Static SendLock `:23,96,151` hanya in-process. | Dua path tidak ekuivalen; dua instance tidak terbukti aman. Perlu fixture ordering, predecessor gagal, lease hilang, remote accepted/timeout, reconciliation sebelum replay berisiko. |
| Antrol success | `Temiang.Avicenna.Common/BPJS/Metadata.cs:28-34` menerima code 200 atau 1; queue menandai selesai hanya 200. | Arti code 1 UNKNOWN; jangan menyimpulkan retry aman. D06 harus menetapkan success/duplicate dan policy UNKNOWN. |

## E12 — e-Klaim / INA-CBG / iDRG

`Temiang.Avicenna.Common/Inacbg/v510/Service.cs:16-79,83-202` mencakup new_claim2/update/delete/set_claim_data2; `:225-325` diagnosis/prosedur, `:335-558` grouper tahap/final/reedit/import iDRG, `:567-636` print/final/reedit/send individual. Ini stateful workflow, bukan generic upload.

`Temiang.Avicenna.Common/Inacbg/Helper.cs:13-20,45-82` memakai base URL konfigurabel + method dan form POST UTF-8. Boundary dapat berupa gateway lokal; protokol upstream dan versi aktif **UNKNOWN**. Service menyusun form dengan concat string (`:18-26,42-49,85-192`); target harus encoding benar untuk `&`, `+`, `=`. Tidak memanggil endpoint untuk mengonfirmasi. Final/send memerlukan reconciliation oracle sebelum retry.

## E13 — SATUSEHAT

- `Temiang.Avicenna.Bridging.SatuSehat/BusinessObject/BaseUtil.cs:24-69`: konfigurasi fallback dapat menulis AppParameter pada non-debug. Menjalankan constructor/util bukan discovery read-only.
- `:73-113` GetToken: OAuth client_credentials, cache static dengan expiry lebih awal; `:155-184` HTTP bearer/JSON/JSON Patch dan timeout memakai PCareTimeOutInSecond. Tidak mengklaim cache thread-safe atau refresh/retry teruji.
- `:208-248` RestClientPostAndSaveLog: simpan remote ID saat HTTP 200/201, request/error; duplicate RuleNumber 20002 menarik ulang hanya ServiceRequest/Condition. Source logging dapat mengandung PHI; target wajib redaksi/minimization/retensi, bukan menyalin log raw.
- `Temiang.Avicenna.Bridging.SatuSehat/Utils.cs:103-180` EncounterPost memerlukan bridging patient/performer/location dan menolak IPR pada method tersebut. Tidak menggeneralisasi penolakan ke seluruh modul. `:192-262` orchestrator memanggil CreateEncounterAndEpisodeOfCare; resource lain terlihat di source.
- Expected resource set/profil/terminologi/dependency per fasilitas dan keberhasilan remote **UNKNOWN**. Keberadaan ResultID atau daftar resource tidak membuktikan SATUSEHAT lengkap.

## E14 — reporting dan boundary data

`Temiang.Avicenna/Module/Reports/ReportViewer.aspx.cs:75-140,142-241` parameter dan entry dengan jalur Word/SSRS/pivot; `:266-309` reflection/Activator; `:902-975` override AppProgramHealthcare atas AppProgram, assembly RPT/RSLIP/BOOK atau XML; `:978-1022` dapat mengambil definisi remote dan memasang SQL datasource. Tidak dieksekusi.

`Temiang.Avicenna.BusinessObject/Util/ReportDataSource.cs:20-70,130-179` SqlConnection/StoredProcedure/DataTable, VarChar/Decimal/DateTime. Mengganti connection string bukan port query PostgreSQL. Contoh simbol di report-catalog.csv bukan daftar report aktif; semua mapping template/SP/owner/oracle produksi tetap UNKNOWN D08.

## E15 — suite legacy tidak dijalankan

- `Temiang.Avicenna.UnitTest/Handono/Crud/InsertUpdateTest.cs:16-33,38-49,58-127`: MSTest memakai DAL nyata dan LoadByPrimaryKey/Save. Literal identifier/data tidak dimuat. Bukan bukti fixture sintetis/disposable atau suite aman.
- `Temiang.Avicenna.UnitTest/Handono/Bridging/Apotek/ServiceTests.cs:13-22,38-53`: real Service, test assert result/metadata non-null. `Temiang.Avicenna.Common/BPJS/Apotek/Service.cs:236-240,346-350` memanggil HttpWebRequest.GetResponse. Tidak menjalankan suite sebagai regression otomatis.

## Gate target yang masih proposed

FR-10 (AC-FR-10-01–06), FR-11 (AC-FR-11-01–04), FR-15 dan NFR-01/08 tetap belum accepted. Setelah D01/D06/D08 disahkan, susun fixture offline sintetis per adapter versi: bytes signing, envelope error, decrypt failure, success/duplicate, date/time, timeout ambiguity dan booking order. Sandbox memerlukan izin terpisah; tidak menyimpan token/payload pasien dalam fixture atau prompt. Reporting memerlukan dataset/golden output disahkan serta lisensi/renderer spike, bukan retained .NET tanpa izin.
