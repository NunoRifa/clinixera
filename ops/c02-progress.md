# C02 progress

Child C02a / FR-01, NFR-01/06, AC-P1-01 dan AC-FR-01-01/02/03/05/06/07 subset. Master diotorisasi pengguna khusus task C02; no commit/push. HEAD awal369e328 README user commit dipertahankan. [Kontrak child](../specs/p1-journey/c02-access-audit.md).

## Implementasi C02a

- internal/access/policy.go + tests: deny default explicit permission/facility/unit/patient scope, valid opaque UUID refs, admin tidak implicit grant. Field scope resource kosong juga denied, bukan wildcard.
- internal/access/read.go + tests: trusted resolver dependency (bukan HTTP identity input), GET-only/read-action-only, no-store/Problem Details aman, audit recorder harus sukses sebelum handler. Session/resource dependency failure503, unauthenticated401, forbidden403, cross/missing scope404. Correlation random server UUID, body/query/header actor tidak digunakan.
- internal/audit/audit.go + unit/integration: metadata typed references/action allowlist tanpa payload/free text, Append tx caller tanpa commit, RecordRead transaksi pendek synchronous_commit on sebelum data dilepas; bounded timeout/cleanup dan safe errors.
- migrations/00001_access_audit.sql: events server clock/identity, UUID/action constraints, UPDATE/DELETE/TRUNCATE ditolak trigger, PUBLIC revoked; Down menolak drop evidence tanpa retention approval terpisah. Schema tidak diterapkan pada app startup.
- helper disposable WithConn menambah guarded connection callback untuk tes read-commit terpisah; no arbitrary DSN/export pool. Semua integration fresh owned container, no production/legacy.

## TDD dan hasil aktual

RED: stub policy menerima anonymous/cross-scope/missing permission;6 invalid audit metadata cases diterima; read middleware melepas data sebelum audit, gagal menghalangi audit error/resolver/mutation. Minimum implementations kemudian GREEN.

Review security terpisah menemukan missing resource scope fail-open dan GET middleware menerima action mutation. Kedua repro tests RED, policy mewajibkan scoped refs dan read action allowlist dipakai middleware/store, kemudian GREEN. Tambahan audit mutation-before-begin test PASS. Tidak ada minor deferred; review tidak menjalankan suite controller.

Perintah aktual seluruh unit `go test -count=1 ./...` exit0; PostgreSQL disposable `go test -tags=integration -count=1 ./...` exit0; `go vet ./...`, `go mod verify` exit0. Integration membuktikan mutation audit rollback0 event, read audit committed visible pada subsequent transaction1 event, SQLSTATE42501 immutable update/delete/truncate, SQLSTATE23514 invalid action/nil UUID, cancelled audit tidak sukses. Fixture memakai bootstrap role pada fresh owned container; separate runtime app-role grants belum dibuktikan. Migration parsed Up SQL di test, **bukan goose version runner aplikasi**, meski syntax goose disediakan.

Final Linux cached Go1.27.5 container memory1536MiB/2CPU, network none: `go test -p1 -race -count=1 ./...`, `go vet -p1 ./...`, build cmd/simrs dan module verify exit0. Linux race unit tidak sama PostgreSQL integration race; actual integration run Windows host Docker. UI/build sebelumnya tidak diulang karena tidak ada UI/source frontend perubahan.

Test middleware bernama SensitiveReadHasDurableAudit membuktikan urutan recorder-before-handler dengan stub; durability PostgreSQL dibuktikan terpisah integration test. Belum end-to-end route dengan authenticated session+DB audit. Tidak mengklaim storage hardware/PITR guarantees di luar PostgreSQL synchronous commit transaction.

## Batas dan next task

C02a primitive selesai scope prototipe, **C02/T02 belum selesai**. C02b berikutnya sudah membuat session opaque/token-AEAD storage, expiry/revoke/rotation serta cookie/CSRF primitives ([handoff C02b](c02b-session.md)); belum wire HTTP. Belum ada OIDC login/callback/state/nonce/PKCE handler, HTTP logout/CSRF middleware, permission DB persistence atau frontend login. Tidak ada dev login/synthetic identity endpoint, header grant atau route pasien dipasang; app tetap health routes saja. D03 produksi dan legal/domain policy belum disahkan.

Berikutnya C02c: verified local OIDC flow, HTTP BFF routes/denial tests, current permission hydration dan revocation audit; storage primitive C02b tidak menjadi fake login. Tetapkan config callback/key-version/source trusted scope sebelum implementasi; jangan menambahkan secret di docs. AC-P1-01/parent AC belum accepted penuh, traceability release evidence/approval tidak otomatis diisi dari child ini. No commit/push/deploy/vendor/PHI.
