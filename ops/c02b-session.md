# C02b session handoff

Task FR-01/NFR-01/06, master diotorisasi pengguna khusus C02b; no commit/push. C02a dirty changes dipertahankan, tidak mengubah README/user commit. [Kontrak](../specs/p1-journey/c02-session.md).

## Perubahan

internal/access/session.go/session_test.go/session_integration_test.go dan migrations/00002_sessions.sql. PostgreSQL SessionStore concrete, ID random32byte canonical base64url, DB hashSHA256 bukan rawID. Provider token/CSRF encrypted AES256-GCM nonce acak, keyID versioned dan AAD identity/hash/expiry. Keyring disalin dari constructor injected trusted config; tidak ada runtime key auto-generation atau source key. Token/server Session tidak di-serialize ke HTTP pada child ini.

Load memeriksa expiry/revoked dengan clock DB tiap request, unknown key/tamper fail closed. Rotate row lock, ID/CSRF baru dan revoke lama dalam tx sama. Cookie __Host-clinixera-session Secure/HttpOnly/Path=/,SameSiteLax tanpa domain. CSRF primitive exact HTTPS origin+constant-time session-bound token, GET/HEAD/OPTIONS tidak diterima sebagai mutation. Belum handler/session-cookie route atau token endpoint yang dapat dipakai browser.

Prototype lifetime constructor1detik–24jam merupakan ceiling teknis, bukan policy rumah sakit. Production IdP/KMS, key sourcing/deployment permission/hydration domain D03 masih OPEN. Tidak membuat secrets baru di source/config/log; test keys/tokens synthetic random saat run.

## Bukti actual

RED unit: stub menyimpan plaintext, key invalid diterima dan wrong CSRF token lolos. Minimum implementation kemudian GREEN. Constructor key copy, AEAD tamper/AAD mismatch, cookie flags dan CSRF token/Origin mismatch tests PASS.

PostgreSQL disposable integration PASS: create/load dua store, ciphertext bukan plaintext, DB hash32byte, rotation oldID invalid/newCSRF berbeda, revoke terlihat store lain, retained/missing key version, expiry DB. Tes awal dua store memakai satu connection sehingga bukan multi-process proof. Tambahan TestSessionConcurrentRotation memakai dua guarded connections/dua store goroutine: tepat1rotate sukses,1ErrUnauthenticated,1active session. Ini real DB concurrency, bukan HTTP/multi-process stress test.

Commands `go test -count=1 ./...`, `go test -tags=integration -count=1 ./...` exit0, `go vet ./...` dan go mod verify exit0. Final specific rotation/revocation integration rerun PASS. Linux cached Go1.27.5 runner1536MiB2CPU/networknone: full unit race, vet, build cmd/simrs dan module verify PASS. DB integration berjalan Windows host Docker; Linux integration race/remote CI belum dijalankan untuk dirty C02 changes.

Security scoped review tidak menemukan bug terkonfirmasi pada session code/schema/test; review static, results berasal controller, tidak approval produksi. Reviewer menegaskan shared-connection limit tes awal; tambahan parallel DB test dijalankan sesudah review. Tidak ada deferred findings/code fix dari review.

## Belum selesai

C02/T02 belum done. C02c harus memverifikasi OIDC provider+state/nonce/PKCE, verified callback-only Create, current permission hydration, safe HTTP DTO/session/logout/revocation audit, CSRF middleware mutation dan HTTPS local fixture. Tidak wire session creation/static actor ke runtime health app demi demo login. Tidak mengklaim E2E dua backend instances atau break-glass/IdP rumah sakit.

Migration hanya dijalankan fresh disposable integration fixture via guarded helper, bukan pada startup runtime/DB pengguna/legacy. No goose application migration runner atau production app-role grants dijalankan; recovery/retention/logging keys masih gate. Tidak commit/push/deploy/vendor call/data pasien. Resource fixture dibersihkan setelah tests.
