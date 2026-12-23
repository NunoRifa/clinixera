# C03c verification hardening

**Scope:** FR-07/08/10, NFR-01/06, T03 atomicity/recovery; tests dan evidence saja kecuali bug runtime terbukti. Pengguna2026-12-21 meminta child ini serta pemeriksaan ulang CI master, memilih memakai kembali branch `feat/c03a-atomic-receipts`. Branch di-fast-forward dari5235a5a ke merged master984e3a2; tanpa commit/push atau C04.

## Kontrak dan oracle

1. Perluas TestRequestVersionAndRecovery: setiap action fault menulis domain fixture, audit.Append, reference-only outbox dan receipt pada tx sama.40001/40P01 dan lost acknowledgement tepat satu dari keempatnya; absent serta tiga retry rollback tepat nol. Denial/unavailable recovery tidak melepas body tetapi transaksi yang sudah committed tetap satu record tiap tabel, bukan di-rollback secara fiktif.
2. Executor/reconcile memakai actual LOGIN non-owner dengan column grants fixture minimum; authorizer SELECT current grant dari DB, bukan boolean callback lokal. Observasi current_user dan transaction_read_only dari PostgreSQL dalam authorizer; recovery lost/absent harus readonly=on. Revoke grant via owner setelah commit nyata sebelum acknowledgement error: authorizer recovery menolak tanpa body/action ulang. Owner hanya setup/revoke/assert.
3. TestPopulatedReceiptUpgrade: buat completed encrypted receipt menggunakan schema00004, snapshot ciphertext/keyID/identity/timestamp. Terapkan Up00005 pada DB berisi data, periksa origin defaultempty dan snapshot tetap; replay melalui public Executor berhasil tanpa action. Direct origin UPDATE completed receipt ditolak42501; pending receipt origin mutation juga ditolak dan rollback. Tidak mengeklaim goose runner apabila Up SQL di-load oleh harness.

Tests memakai PostgreSQL disposable yang dimiliki helper, key/password random per run, tanpa DB pengguna/legacy/produksi. Tidak mengubah migrasi/algoritme enkripsi demi tes. Initial GREEN adalah coverage behavior lama, bukan fitur RED→GREEN; bila bug ditemukan tulis repro dan minimum fix.

## Files dan verifikasi

- Modify internal/platform/command/recovery_integration_test.go.
- Create internal/platform/command/upgrade_integration_test.go.
- Handoff ops/c03c-verification-hardening.md dan status child plan/evidence terkait.
- Target `go test -tags=integration -run 'Test(RequestVersionAndRecovery|PopulatedReceiptUpgrade)' -count=1 -v ./internal/platform/command`.
- Full unit/integration/tagged vet/build/modules, existing browserintegration bila tooling tersedia; fresh review tests. Tidak install tooling/upgrade host atau commit/push otomatis.

## CI

Baseline CI exact master984e3a20f22367d412d1fc1f7b9b6e71c1c467e9ce56a2856e2caa52e549ab86, [run50760130383](https://github.com/NunoRifa/clinixera/actions/runs/50760130383): awal browser-https in_progress; pemeriksaan ulang API kemudian menunjukkan completed/success untuk backend/frontend/browser-https3/3 dan workflow success. Ini bukti baseline C03a+b merged; bukan C03c yang belum dipush.

## Hasil lokal2026-12-22

TestRequestVersionAndRecovery dan TestPopulatedReceiptUpgrade langsung GREEN karena menguji perilaku yang sudah ada; tidak ada perubahan source production/migration atau klaim RED fitur. Seluruh unit/integration PostgreSQL, tagged vet, module verify, build backend dan diff check PASS; tidak ada fixture berlabel tersisa. Review fresh-context Go/DB test tidak menemukan CRITICAL/HIGH/MEDIUM. Detail evidence/batas/penilaian pada [handoff](../../ops/c03c-verification-hardening.md). Belum commit/push/remote CI C03c atau penerimaan teknis pengguna.

## Batas penutupan

C03c menutup tiga gap evidence, bukan production approval atau bukti actual network failover/deadlock. Sentinel mapping HTTP tetap pada future business caller; retention/business uniqueness/cutover pada capability/lifecycle. C03 acceptance teknis memerlukan penilaian hasil dan penerimaan pengguna, tidak otomatis melanjutkan C04.
