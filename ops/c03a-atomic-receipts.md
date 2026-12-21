# C03a atomic receipts handoff

2026-12-21 · baseline ca4b94a · branch feat/c03a-atomic-receipts. User menyetujui scope C03a dan refinement concrete Executor/keyring+authorize callback; parent plan diperbarui eksplisit. Requirements FR-07/08/10, NFR-01/06 technical subset. No commit/push, HTTP bisnis, IdP/produksi/vendor atau perubahan policy finansial/klinis.

## Perubahan

- `internal/platform/command/executor.go`: NewExecutor menerima pool bounded caller dan copy keyring32byte/versioned, Execute menerima server scope/key/fingerprint, mandatory authorize dan action. Validasi canonical nonnil UUID refs/command/key/fingerprint/result2xx+JSON<=64KiB+opaque ETag. Begin ReadCommitted, bounded5s, authorize sebelum claim dan sesudah claim wait, uniqueness INSERT ON CONFLICT DO NOTHING; separate SELECT setelah conflict melihat committed snapshot. Fingerprint beda sentinel conflict (mapping409 kelak), replay tidak action. Hasil status/body/ETag disimpan envelope AEAD stdlib, keyID+AAD mengikat receipt scope/key/fingerprint. Tidak arbitrary headers/cookie atau payload raw log.
- Callback action/domain/audit/outbox/completed receipt commit bersama. Error/cancel/invalid result rollback cleanup context baru1s. Commit error selalu outcome-unconfirmed, tidak blind retry atau sukses palsu; reconciliation/retry C03b.
- `internal/integrations/outbox.go`: reference-only Event ID/kind/resource, AppendOutbox menerima tx+scope/key yang sama, no pool/commit/dispatcher/vendor/free JSON.
- `migrations/00004_command_receipts.sql`: receipt composite PK/fingerprint/checks, immutable completed receipt/identity, deferred completion constraint tidak boleh commit placeholder, PUBLIC schema/tables revoked; outbox reference FK/source uniqueness. Down menolak drop evidence tanpa approval retention. Tidak aplikasi startup migration.
- `executor_test.go`: constructor/input validation, stored-result roundtrip/keyring copy/old-key rotation, result invalid rejection. `executor_integration_test.go`: owner guarded membentuk fixture schema/domain/grant; Executor memakai actual c03_app LOGIN non-owner bounded pool dengan column grants minimum, bukan owner executor. Domain fixture hanya dalam test.

## Evidence RED/GREEN

- Constructor/scope stub menerima invalid input: dua unit assertions RED; minimum validation GREEN.
- Outbox stub tidak menulis: actual PG replay assertion RED outbox0 bukan1; append tx minimum GREEN.
- Concurrency bug ditemukan lewat repro: waiting request authorize saat grant true, pemilik claim rollback sesudah grant dicabut; request baru sempat sukses karena authorize ulang hanya replay. Test RED stale authorization accepted nil; authorize dipindah menjadi wajib sesudah claim acquisition untuk **kedua jalur**, GREEN. Tidak mengklaim source lama aman hanya karena reviewer tidak melihat bug.
- Existing direct DB/invalid result checks ditambah sebagai regression coverage, sebagian langsung GREEN; bukan mengarang TDD fitur.

## Assertions aktual

Same key replay exact status/body/ETag, ciphertext tidak plaintext marker; body/target fingerprint beda conflict; permission revoked blocks replay; dua request paralel berbeda pooled connections hanya satu domain/audit/outbox/receipt; error setelah semua write/cancel/invalid-result nol write. Current authorization sesudah wait+owner rollback ditolak. Final audit rows2 untuk first+parallel saja.

App-role direct DELETE/TRUNCATE/DDL/fingerprint edit/completed-result edit/SET ROLE owner ditolak42501; deferred incomplete claim commit ditolak23514 dan nol row. Completed-result immutability menggunakan trigger, privilege UPDATE key_id/result memang diperlukan untuk complete pending receipt. Tidak klaim semua denied42501 berasal ACL. Role fixture bukan grant/provisioning produksi.

## Verifikasi dan batas

Go unit dan seluruh PG integration sempat PASS sebelum invalid-result case; final run berikutnya command package PASS tetapi TestDisposableGuardIntegration gagal cleanup Docker operation di guard_integration_test.go:49. Docker29.7.2 aktif, query fixture label tidak menyisakan container, targeted guard ulang PASS. Ini failure cleanup environmental operation, bukan RED command; jangan hilangkan dari laporan. Final full ulang sesudah semua penambahan regression: `go test -count=1 ./...`, `go test -p 1 -tags=integration -count=1 ./...`, `go vet -tags=integration ./...`, `go mod verify`, build cmd/simrs dan git diff --check semuanya exit0. Label fixture tidak menyisakan container. Kegagalan cleanup run sebelumnya tetap dicatat, bukan disembunyikan oleh hasil ulang.

Linux runner resmi Go1.27.5 pinned digest69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb offline/source+modulecache read-only1536MiB2CPU: unit race/tagged vet/build/modules exit0 (output dibaca). Run ini sebelum penambahan regression invalid-result test-only terakhir; bukan DB integration-under-race. Review Go dan DB fresh-context tidak menemukan CRITICAL/HIGH konkret setelah perubahan yang dibaca; controller wait-auth bug tetap diperbaiki lewat test. Review staticcheck isolated baseline gagal unsupported export version5, bukan actual-main verification/PASS.

## Trusted caller dan gates tersisa

- HTTP authentication/CSRF sebelum Execute; scope/fingerprint server-derived. C03a belum canonical fingerprint builder method/normalized target/body/version. Prefix/hash fixtures hanya oracle sintetis, bukan API canonicalization proof.
- authorize harus membaca source terkini pada tx, boleh dipanggil ulang; race revocation setelah pemeriksaan terakhir butuh policy/locking domain bila diperlukan. Callback tidak commit sendiri, tidak pool lain/HTTP; pgx.Tx type tidak secara teknis melarang caller melanggar. Typed callback domain errors harus aman; only pgconn.PgError automatically sanitized, arbitrary caller error tidak otomatis aman untuk HTTP.
- Reference-only outbox FK memastikan receipt exists, **bukan** membuktikan append selalu dilakukan tx pembentuk receipt; trusted action discipline tetap wajib. Tidak menjanjikan exactly-once delivery remote.
- Minor deferred: owner commit/replay-wait authorization variant belum regression khusus (jalur shared check yang sama ada); direct scope-isolation combinations/unknown key/tamper replay failure integration belum lengkap. Roundtrip/key copy/rotation bukan cryptographic hardness analysis atau bukti seluruh security failure coverage.
- Belum goose actual runner upgrade/rollback suite, app-role provisioning deployment, production retention/purge policy dan key lifecycle/secret-store config. Constraint Down intentionally refuses evidence drop.
- **C03/T03 belum selesai**: ETag/If-Match428/412, origin If-Match receipt, builder canonical fingerprint, retry40001/40P01 dan ambiguous commit receipt reconciliation harus C03b sebelum wiring business HTTP. Tidak ada route cmd atau OpenAPI baru karena executor internal belum pemakai HTTP bisnis.

Next: final regression/handoff lalu C03b contract setelah request pengguna. Tidak commit/push otomatis.
