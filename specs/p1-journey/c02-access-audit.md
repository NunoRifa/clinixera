# C02a: policy akses dan audit durable

Status: child prototipe sintetis, implementasi di master diotorisasi pengguna untuk C02. Parent: [spec](../spec.md#fr-01--akses-identitas-dan-audit), [C02 plan](plan.md#c02--akses-dan-audit-t02-ac-p1-01). C02a bukan C02/T02 selesai, login produksi atau policy D03 disahkan.

## Kontrak minimum

- Principal berasal resolver sesi server kelak; tidak dibuat dari body, query atau header aktor. C02a hanya tipe/policy internal dan middleware reusable; belum dipasang pada route data pasien nyata. HTTP request tanpa resolver trusted gagal401; resolver error503, principal kosong401.
- Periksa permission exact + scope fasilitas/unit/pasien. Semua identifier opaque UUID; field actor/facility kosong/invalid ditolak. Cross-scope404, missing permission403, tidak ada grant khusus role admin. Slice kosong untuk unit/pasien berarti tidak ada akses, bukan wildcard. Policy fixture hanya test, bukan konfigurasi hak produksi. Pada child scoped ini UnitID dan PatientID resource wajib terisi valid; missing resource scope juga404, tidak berubah menjadi akses facility-wide. Resource facility-only/search lintas pasien memerlukan kontrak eksplisit child berikut, bukan wildcard kosong.
- Middleware sensitive-read khusus GET: resolve principal → load resource reference server-side → authorize → audit durable commit → baru jalankan handler. Route/request body tidak menentukan actor/scope/audit action. Gagal resolve resource503; resource tak ada404; audit gagal503 tanpa data. Response no-store dan Problem Details JSON aman. Tidak menerima body untuk mengatur grant/aktor. Mutation/CSRF belum didukung middleware ini; method lain405. Read action allowlist hanya patients.read/patients.search/clinical.notes.read/reports.export; mutation action pada middleware/read store ditolak sebelum handler/begin tx, meskipun principal memiliki permission mutation tersebut.
- Audit event hanya action code allowlist, actor/facility/unit/resource UUID, correlation UUID, outcome. Tidak ada payload PHI/secret/filter raw/reason text bebas. Time database server, ID identity database, actor dari principal melalui service trusted. Audit bisnis mutation Append(ctx,tx,entry) memakai tx caller dan tidak commit; read Store.RecordRead(ctx,entry) commit transaksi pendek sebelum data dilepas. PostgreSQL durable synchronous commit diwajibkan pada read transaction; error commit menyebabkan503, bukan retry action sensitif secara buta.
- Migration goose00001 membuat schema audit dan events dengan constraint referensi/codes, INSERT/SELECT hanya melalui role yang di-grant oleh deployment. App role tidak boleh UPDATE/DELETE audit, migration role terpisah. Role grant spesifik environment belum otomatis dilakukan aplikasi startup. Constraint/migration trigger mencegah perubahan event biasa, termasuk app role; destructive DDL oleh owner tetap kewenangan operator terpisah.
- Read store memakai koneksi pool normal di runtime kelak; fixture integration meminjam koneksi fresh owned container melalui helper guarded, tidak menerima DSN arbitrary. Tidak mengambil konfigurasi legacy/produksi. Tidak mengubah schema pada app startup.

## Files dan tes

- `internal/access/policy.go`, `policy_test.go`: TestAnonymous401, TestCrossFacilityHidden, TestMissingPermission403, TestPatientAndUnitScope, TestAdminHasNoImplicitGrant.
- `internal/access/read.go`, `read_test.go`: TestSensitiveReadHasDurableAudit, TestReadAuditFailure503WithoutData, TestForgedActorIgnored, TestReadResolverFailure, TestReadOnlyGet. Fixture resolver internal test saja, tidak developer-login endpoint.
- `internal/audit/audit.go`, `audit_test.go`, `audit_integration_test.go`, `migrations/00001_access_audit.sql`: TestAuditRejectsInvalidEntry; integration Append rollback, durable read visible dari transaksi berikut, immutable event, unknown action/references rejected.
- `internal/testsupport/disposable/guard.go`: guarded WithConn untuk fixture audit yang harus commit transaksi pendek sendiri; validasi ownership/marker sebelum callback. Callback internal test tidak boleh menyimpan connection di luar lifecycle. Unit/race, real PostgreSQL disposable integration dan review security wajib; tidak menandai audit durability terbukti oleh mock.

## Ruling dan gap

Aktor/permission input tipe internal bukan authentication. Middleware belum wired ke cmd/simrs, jadi endpoint aplikasi tetap health saja. OIDC PKCE/state/nonce/callback, encrypted session/revocation, CSRF mutation, frontend login/logout dan permission persistence masih C02b/c; tidak melompat ke C03 sebagai C02 lengkap. D03 produksi tetap BLOCKED. Parent AC-P1-01/AC-FR-01-01/02/03/05/06/07 baru sebagian scope assertions.

Pelaksanaan: tes gagal assertion → implementasi minimum → green/regression, PostgreSQL disposable integration, review. Tidak commit/push, tidak akses vendor/produksi atau install host. Handoff actual ada pada ops/c02-progress.md setelah eksekusi.
