# C02b: sesi PostgreSQL dan boundary cookie/CSRF

Scope sintetis C02b di master diotorisasi pengguna, no commit/push. Parent [T02](../plan.md#t02--oidcbff-session-authorization-dan-audit), [C02](plan.md#c02--akses-dan-audit-t02-ac-p1-01), constitution §6. D03/IdP/KMS produksi belum tersedia; bukan approval autentikasi produksi.

## Kontrak child

- Concrete SessionStore PostgreSQL, bukan Redis. Create hanya dipanggil trusted verified callback kelak, tidak route yang menerima actor dari body. Identitas actor/facility UUID, issuer+subject dari provider terverifikasi. Grant/permission tidak dicache di sesi; hydration policy authoritative kelak.
- ID sesi random32byte base64url canonical43char. Browser hanya menerima cookie opaque, DB menyimpan SHA256 ID, tidak rawID. CSRF token random terikat sesi, disimpan dalam payload encrypted bersama access/refresh tokens; kelak BFF mengirim CSRF token hanya dalam response authorized no-store, tidak bearer token.
- AES256-GCM stdlib, nonce fresh per payload, keyID versioned dan keyring injected constructor dari trusted secret-store adapter kelak. Tidak membuat key otomatis pada runtime atau menyimpan key di DB/source. Constructor menyalin keyring; key32byte dan keyID bounded valid. AAD mengikat IDhash,identity,expiry,keyID. Ciphertext gagal auth/unknown key fail closed503 tanpa detail/secret.
- Lifetime parameter explicit constructor untuk prototipe,1detik sampai24jam (ceiling teknis, bukan policy rumah sakit); DB clock menjadi oracle expiry. Payload/identity bounded. Tokens tak punya field JSON publik/DTO.
- Load memeriksa revoked/expiry tiap permintaan dari PostgreSQL, tidak cache local. Revoke lintas store segera terlihat setelah commit. Rotate mengunci sesi aktif, membuat ID/CSRF baru dan revoke lama dalam satu tx; failure rollback. Unknown/deleted/expired/revoked ID→ErrUnauthenticated; DB/crypto error→ErrSessionUnavailable. Tidak melakukan blind retry ambiguous commit.
- Cookie fixed __Host-clinixera-session: Secure, HttpOnly, Path=/, SameSite=Lax, tanpa Domain. Tidak ada insecure cookie switch. Development callback memerlukan HTTPS fixture kelak; halaman health tetap tidak login.
- Primitive CSRF membandingkan token constant-time setelah memvalidasi session-bound expected value dan Origin exact trusted config HTTPS; safe GET/HEAD tidak boleh digunakan untuk mutation. Token tidak diambil dari cookie/GET URL; mutation header X-CSRF-Token kelak. Missing/mismatch/foreign origin denied. C02b belum memasang middleware mutation endpoint.

## Files dan tests

internal/access/session.go/session_test.go/session_integration_test.go; migrations/00002_sessions.sql. Tes: keyring validation/copy, AEAD roundtrip/tamper/AAD binding, opaque cookie/CSRF mismatch; PostgreSQL durable load/revoke dua store/expiry/rotate dan DB hashedID+ciphertext. Helper guarded WithConn dipakai sehingga no arbitrary DB/migration produksi. Semua test fixtures random key/token saat run, tidak di-log.

OIDC state/nonce/PKCE callback, provider verification, permission persistence/current hydration, audit login/logout, web session endpoint/UI login, two-instance HTTP E2E masih C02c. Tidak wire SessionStore Create atau static identity resolver ke app runtime tanpa verified login. Migration role/app grant deployment belum otomatis; perubahan schema bukan startup app. Handoff actual ops/c02-progress.md.
