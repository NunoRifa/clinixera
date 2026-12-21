# C03a atomic receipts — child contract and plan

> **For agentic workers:** gunakan superpowers:executing-plans setelah keputusan interface diterima. Satu child C03a, bukan seluruh C03/T03.

**Goal:** buktikan receipt/replay dan atomic domain+audit+outbox pada PostgreSQL disposable.
**Architecture:** concrete executor dengan trusted bounded PostgreSQL pool dan injected versioned AEAD keyring, SQL berparameter, explicit pgx.Tx. Unique scope+key menyerialkan request bersamaan; hanya callback eksekusi baru mengubah domain. Tidak HTTP/vendor di transaksi.
**Tech Stack:** Go stdlib/testing/httptest bila perlu, pgx/v5 existing, PostgreSQL target disposable. Tidak library/protokol kripto baru; pola AES256-GCM stdlib yang sudah dipakai C02.
**Spec:** constitution§2/5/6/7, parent spec§5 API command order, plan T03/C03; C02 foundation sintetis diterima2026-12-21.
**Status:** implementasi C03a lokal IN PROGRESS; interface refinement CONFIRMED pengguna2026-12-21 melalui pilihan Setujui Executor; implementasi diminta pada branch feat/c03a-atomic-receipts. Bukan commit/push/production approval. Parent interface diperbarui eksplisit, C03b tetap gate.

## Pendekatan dan keputusan pemblokir

Top-level signature parent menerima pool tetapi tidak memiliki keyring dependency. Menyembunyikan kunci pada global/context atau memasukkan service/callback dalam Scope mencampur trust dan menyulitkan audit. Usulan minimum: concrete Executor constructor lalu method Execute; tidak generic repository/framework atau compatibility wrapper tanpa pemakai.

Interface CONFIRMED:
```go
NewExecutor(pool *pgxpool.Pool, keys map[string][]byte, activeKey string) (*Executor, error)
(*Executor).Execute(ctx context.Context, scope Scope, key string, fingerprint string,
    authorize func(context.Context, pgx.Tx) error,
    action func(context.Context, pgx.Tx) (Result, error)) (Result, error)
```
Scope hanya FacilityID/ActorID/Command server-derived (UUID refs string canonical seperti boundary C02 sampai typed UUID dependency child berikut disepakati). Result{Status int, ETag string, Body []byte}; error sentinel ErrInvalid/ErrConflict/ErrUnavailable/ErrOutcomeUnconfirmed tidak mengekspos SQL. Enkripsi/JSON envelope internal bukan kontrak HTTP baru. Keys32byte, keyID bounded canonical, keyring dicopy. Tidak generate runtime key, load secret store, atau konfigurasi cmd pada child ini. Constructor tidak menerima nil pool. Key rotation replay lama memakai keyID existing; tidak purge key/data otomatis.

Perubahan signature terhadap parent disetujui pengguna2026-12-21 dan interface T03/C03 diperbarui sebelum implementasi. Ini tidak mengubah urutan autentikasi/CSRF: HTTP caller wajib menyelesaikannya sebelum Execute; authorize callback wajib membaca current resource/scope grants sebelum receipt lookup di setiap transaksi termasuk replay. Tidak boleh authorize dari body/claim grant yang belum diverifikasi. Test-only authorization fixture bukan production identity endpoint.

## Scope/invariant C03a

1. Scope uniqueness facility+actor/client+command+Idempotency-Key. Refs UUID canonical nonnil; command/key ASCII bounded, fingerprint hexSHA256 canonical64char dari request builder tepercaya. Builder canonical HTTP body/method/normalized target/contractVersion masuk C03b; C03a tidak mengklaim hashing builder sudah tersedia atau menerima fingerprint dari browser.
2. Begin transaksi dengan context berbatas; authorize dahulu. Claim receipt via unique INSERT ON CONFLICT DO NOTHING. Sesudah conflict, query baru dalam ReadCommitted membaca receipt yang committed. Fingerprint berbeda (termasuk body/target beda dari fixture) menghasilkan typed conflict409. Tidak menelan error/serialization/deadlock.
3. Claim placeholder tidak pernah committed terpisah. Pemilik claim menjalankan action satu kali; Result sukses tervalidasi, ciphertext replay dan outbox/domain/audit semua commit bersamaan. Callback tidak commit sendiri/tidak mengambil pool lain/tidak HTTP. Gagal pada titik mana pun rollback cleanup context baru1detik. Jika callback/context gagal, tidak ada success/receipt/outbox parsial.
4. Result minimum: HTTP status2xx, JSON body<=64KiB, optional strong opaque ETag; tidak arbitrary headers/Set-Cookie. Envelope result dienkripsi AES256-GCM fresh nonce; AAD mengikat scope+key+fingerprint+keyID. Keyring server-only; token/PHI tidak di-log. Replay decrypt/auth failure/unknown key fail closed503 safe code tanpa menjalankan action.
5. Migration berikutnya `migrations/00004_command_receipts.sql`, bukan planned00002 yang sudah dipakai sesi. Tabel receipts dengan unique composite scope/key, fingerprint, keyID/ciphertext dan timestamp server. App tidak mengubah fingerprint/result receipt completed; future purge/retention belum ada. Tombstone/business uniqueness tidak dihapus/diberi TTL prototype arbitrer.
6. Minimal outbox append menerima tx caller dan metadata synthetic non-sensitive event; tidak dispatcher/lease/vendor endpoint. Tabel mengikat receipt composite scope/key dan event source uniqueness, append dalam transaksi sama. `integrations.AppendOutbox(ctx,tx,scope,key,event Event) error`, Event{ID,Kind,ResourceID string}; ID/ref UUID canonical nonnil, Kind lowercase dotted bounded128. Event reference-only, tanpa arbitrary JSON/free text/PHI. ID dibuat caller tepercaya; uniqueness scope/receipt+kind+resource, FK receipt pada transaksi sama. Tidak membuat generic integration framework. Fixture domain table hanya *_test.go, bukan migrasi produk pasien palsu.
7. Commit error mengembalikan typed outcome-unconfirmed; tidak blind retry/action ulang atau mengklaim sukses. Reconciliation via koneksi baru, retry40001/40P01, response-loss drill adalah C03b gate sebelum C03 DONE atau wiring business endpoint.

## Non-goals dan gate C03b

Tidak ETag/If-Match428/412 enforcement, canonical fingerprint builder, saved-origin If-Match, ambiguous-commit receipt reconciliation, deadlock/serialization retry, replay retention policy atau domain business-key lifecycle final pada child ini. Field origin If-Match dipertahankan sebagai requirement C03b, bukan dianggap selesai. Idempotency satu key tidak menggantikan business uniqueness lintas key; itu diuji dengan domain child masing-masing. C03a belum siap dipasang ke HTTP bisnis sampai gate tersebut ditutup. Tidak klinis/finansial/stok produksi atau migration otomatis.

## Files/test plan setelah interface diterima

Create `internal/platform/command/executor.go`, `executor_test.go`, `executor_integration_test.go`, minimal `internal/integrations/outbox.go` hanya jika interface append dibakukan; `migrations/00004_command_receipts.sql`; `ops/c03a-atomic-receipts.md`. Update parent interface dan status/traceability setelah izin refinemen diterima. Jangan scaffolding files yang belum digunakan.

- [x] Interface dan reference-only outbox dibakukan; migration00004 dan Result/Scope/typed errors tersedia.
- [x] TestAtomicReceipts subtests replay/body-target conflict/revoked permission/concurrent once/rollback/cancel PASS, plus claim-wait revocation bug RED→GREEN. Nama parent assertions dipertahankan sebagai mapping semantik subtest, bukan klaim simbol top-level semuanya ada;409 hanya sentinel internal belum HTTP handler.
- [x] Unit storage roundtrip/key copy/rotation/AAD key-fingerprint mismatch/unknown key/truncated payload fail-closed; invalid scope/key/result dan invalid-result-after-writes rollback PASS. Direct integration payload-corruption/mapping HTTP error gate belum lengkap, lihat handoff.
- [x] Final Go unit/full disposable integration/vet/module/build PASS, Linux unit race PASS sebelum final test-only additions; review Go+DB selesai, limits/failure cleanup rerun dicatat [handoff](../../ops/c03a-atomic-receipts.md). Bukan DB integration-under-race, no commit/push.

## Review Focus

Unauthorized replay tidak melepas body; duplicate wait tidak menggunakan transaksi aborted; callback tidak terulang setelah ambiguous commit; tampered receipt tidak menjalankan action; nil/error/oversize result tidak meninggalkan write parsial. Tidak mengurangi boundary keamanan/validasi untuk memperpendek prototype.
