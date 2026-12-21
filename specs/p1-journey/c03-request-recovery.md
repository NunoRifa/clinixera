# C03b request identity and recovery plan

**Status:** desain disetujui pengguna2026-12-21; lanjut branch feat/c03a-atomic-receipts dengan C03a dirty dipertahankan. No commit/push/HTTP bisnis/produksi.
**Goal:** request identity/ETag, retry DB rollback terkonfirmasi, dan rekonsiliasi receipt commit ambigu.
**Spec:** constitution§5/7, parent API order spec§5, T03/C03, c03-atomic-receipts.md. Executor/keyring/authorize refinement tetap; fingerprint string bebas diganti value Request hasil constructor, tanpa global/wrapper kompatibilitas tanpa pemakai.

## Interfaces dan kontrak

`NewRequest(method, normalizedRoute, contractVersion string, body []byte, ifMatch string) (Request,error)`; Request fields private. `(*Executor).Execute(ctx,scope,key,request Request,authorize,action)` mengganti argumen fingerprint string. Caller tetap router/DTO tepercaya; constructor tidak membuat authorization atau endpoint. Constructor menghitung SHA256 framing JSON array method/path/version/canonicalBody. Valid method POST/PUT/PATCH/DELETE, path ASCII absolute normalized tanpa query/fragment/percent/backslash/dot segments/double slash/trailing slash; contract version bounded ASCII. Body JSON object <=64KiB, depth<=32, duplicate decoded keys/invalid UTF8/unpaired Unicode surrogate/trailing JSON ditolak. Object key order/whitespace/string escaping dikanonisasi stdlib; array order dipertahankan, numeric token exact lexical (1 dan1.0 **berbeda**, bukan RFC8785/JCS). Uang/quantity tetap string tervalidasi domain, tidak float conversion.

If-Match tidak di-fingerprint; raw origin bounded256 disimpan terpisah di receipt, bukan raw header dipantulkan. `ETag(version int64)(string,error)` versi positif encoded base64url 8byte big-endian dan strong quoted tag. `Request.CheckVersion(current int64) error`: hilang ErrPreconditionRequired428, malformed/weak/list/star/mismatch ErrPreconditionFailed412, current invalid ErrInvalid. Dipanggil **dalam action saja** untuk command update baru; create tidak memanggilnya. Domain conditional UPDATE version tetap penjaga final, bukan CheckVersion sendiri anti-race. Replay mendahului action sehingga IfMatch lama boleh replay, authorization current tetap wajib.

Migration00005 menambah origin_if_match (default kosong untuk compatibility00004), bounded256. Receipt AAD baru belum diubah: origin header bukan fingerprint/identity secret; immutable completed receipt tetap guard, replay tidak bergantung current header. Tidak purge receipt/kunci.

## Retry/recovery

Maksimal3attempt total dalam timeout5s executor. Retry hanya SQLSTATE40001/40P01 yang menyatakan transaksi rollback; whole transaction baru dengan authorize dan callbacks ulang, rollback cleanup fresh context. Tidak retry context cancel/validation/conflict/generic errors atau efek remote. Callback harus bebas HTTP/side-effect di luar tx. Error SQL disanitasi sesudah klasifikasi, bukan sebelum.

Commit generic error/connection lost/context outcome ambigu: jangan action ulang. Fresh bounded cleanup-independent context2s BeginTx read-only lewat pool, authorize current lagi sebelum receipt lookup/decrypt, pastikan scope/key/fingerprint sama. Result hanya sukses bila completed receipt terbukti visible; absent/unavailable/deny menghasilkan outcome unconfirmed atau domain authorization error tanpa body. Retry hanya receipt lookup sekali, bukan polling/resend. Recovery memakai transaksi baru/pool acquire; koneksi asli bisa invalid dan tidak dipakai lagi. Commit40001/40P01 aman retry sebab known aborted. Tidak menjanjikan exactly-once remote.

## Tasks/tests

1. request.go/request_test.go RED→GREEN whitespace/order equality, method/target/contract/body change mismatch, duplicate/number exact/unicode/depth rejection; ETag428/412/bounds. Adapt C03a fixtures NewRequest, preserve actual tests.
2. request origin persistence and replay-oldETag integration; conditional UPDATE version fixture, stale/missing rollback no audit/outbox, revocation replay denied; actual caller action CheckVersion, no fake HTTP endpoint.
3. executor retry/recovery; test-only db/tx wrappers inject PgError before commit or drop commit acknowledgement **after real PG commit**, never production flags/hooks. Assertions action count for retries, domain/audit/outbox/receipt exact, replay auth denial, no receipt generic error unknown and action not retried. Unit/migration/integration/race available, fresh code/database review, handoff actual limits.

**Completion:** child tests plus full unit/integration/vet/build/modules; current C03a transient cleanup failure remains historical evidence. C03 technical readiness must be assessed, not full production acceptance. No commit/push automatically.
