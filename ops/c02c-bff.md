# C02c BFF handoff

Branch master sesuai izin pengguna, no commit/push. Seluruh perubahan C02a/b sebelumnya dipertahankan. Contract: [C02c](../specs/p1-journey/c02-oidc-bff.md), FR-01/NFR-01/06. Status **IMPLEMENTED PARTIAL / LOCAL INTEGRATION-RACE-BUILD VERIFIED**. Update2026-12-17: Docker aktif, seluruh integration sesudah review fixes serta Linux unit/race/vet/build/module verification diulang PASS; detail §Verifikasi ulang. Tidak berarti runtime activation/production atau seluruh C02 selesai.

## Source yang dibuat

internal/access/oidc.go: reusable BFF bundle login/callback/session/logout. Maintained go-oidc3.22.0/oauth2v0.38.0 dipakai, go.mod/go.sum dipin termasuk transitive. Konfigurasi HTTPS fixed callback/origin, no arbitrary return URL; state/nonce/PKCE durable single-use flow+browser-binding, encrypted verifier/nonce dan opaque cookies. Mapping verified issuer/subject ke principal enabled dari DB, tidak auto-provision atau grant dari claims/header/body. Session DTO tidak menyertakan provider token; logout session revoke dan audit satu tx. Migration00003 membuat mappings/grants/login flows dan memperluas constraint audit action tanpa mengubah00001. Runtime cmd/simrs **belum memasang bundle**, jadi health-only tetap; tidak ada dev login/stub issuer endpoint ke publik.

## Verifikasi sebelum review fixes

Unit unsafe config test RED pada stub lalu GREEN. Full unit/PG disposable integration/vet/module verify PASS pada run awal2026-12-16. TestOIDCBFFLoginSessionLogout dengan local TLS issuer dan actual DB: valid signature/code/PKCE+nonce login, missing mapping403, issuer/audience/expiry/signature/nonce mismatch401, binding missing400, callback replay400, safe session DTO/current grant revocation, CSRF logout denied/valid dan audit auth events visible. Dua BFF instances berbagi satu store/koneksi dalam test: bukti cross-handler/sequential shared DB, **bukan dua HTTP proses/concurrency atau browser end-to-end**. Tidak ada remote IdP calls/data nyata.

Unsafe configuration unit memakai nil store sehingga belum memisahkan semua failure reason; tidak disebut exhaustive client config acceptance. Provider error metadata, expired/tampered flow, audit failure E2E dan HTTP rate-limit belum lengkap. Tidak ada klaim C02/T02 selesai.

## Security review dan fix pass2026-12-17

Review static menemukan2bugs:

1. HIGH: hydration memisah permission/unit/patient arrays sehingga membentuk Cartesian product grant yang tidak pernah diberi. Unit TestGrantTuplesCannotBeCombined RED (invented permission/scope tuple), kemudian Principal diubah menjadi Grants[]Grant tuple exact saja (tanpa fallback independent arrays); DB hydration JSON tuple dan safe DTO diselaraskan. Unit GREEN termasuk mixed permission maupun mixed unit/patient negative.
2. MEDIUM: principal disabled tidak bisa logout karena handler memanggil enabled principal hydration sebelum revoke. Unit TestDisabledPrincipalCanAuthenticateLogout RED melalui actual session decrypt dan mapping-disabled DB fixture, kemudian logoutSession hanya load stored valid session; logout audit memakai identity sesi. CSRF/expiry/revoked checks tetap wajib. Unit GREEN. Tambahan DB integration disable→logout→reenable lama tetap401 dan mixed hydrated grant assertions dibuat, belum dijalankan setelah fix karena engine Docker tidak tersedia.

Saat integration test attempted, fixture Start gagal sebelum assertion. Diagnosis `docker info`: named pipe dockerDesktopLinuxEngine tidak ditemukan, bukan assertion RED dan bukan bukti regression PostgreSQL/code. Tidak menyalakan Docker/install host secara otomatis. No fixture berhasil dibuat pada run gagal ini; query cleanup Docker juga tidak dapat diverifikasi ketika daemon absent. Tidak mengarang hasil cleanup.

Final setelah kedua fixes: `go test -count=1 ./...`, `go vet ./...`, `go mod verify` exit0. Integration terbaru dan Linux race/build setelah fixes **BELUM DIJALANKAN**, harus diulang saat Docker aktif. Editor build-tag diagnostics bukan bukti actual suite gagal/lulus.

## Verifikasi ulang2026-12-17

Docker29.7.2 local named pipe/Linux aktif. `go test -p 1 -tags=integration -count=1 -v ./...` exit0 seluruh package; khusus TestOIDCBFFLoginSessionLogout kini mencakup hydrated mixed tuple ditolak serta disable→logout→reenable session lama tetap401. Unit TestGrantTuplesCannotBeCombined dan TestDisabledPrincipalCanAuthenticateLogout juga PASS. PostgreSQL session rotation/revocation, audit durable/rollback dan disposable guard/cleanup integration PASS. `go vet ./...`, `go mod verify` exit0.

Cached official Go1.27.5 Linux runner networknone/memory1536MiB2CPU: `go test -p 1 -race -count=1 ./...`, `go vet -p 1 ./...`, `go build -o /tmp/clinixera ./cmd/simrs`, `go mod verify` semua exit0. Race ini **unit tanpa integration tag**, bukan klaim DB integration race/Linux concurrency test. Integration actual memakai host Go Windows dan disposable Docker PostgreSQL. Tidak install host/dependency baru atau mengaktifkan runtime routes.

## Resume2026-12-18: child budget/cleanup

Master disetujui ulang pengguna sesi ini; tidak commit/push. Target FR-01, NFR-01/06, subset AC-P1-01; **parent C02/T02 belum selesai**. Pernyataan health-only di atas adalah snapshot sebelum tail sesi lama: source sekarang sudah punya opt-in AUTH_CONFIG_FILE + DATABASE_URL + TLS_CERT_FILE/TLS_KEY_FILE. Tanpa auth config tetap health-only. Wiring/config/TLS tersebut berasal sesi sebelumnya, dipertahankan, bukan dibuat ulang.

Perubahan child sesi ini:
- `internal/access/oidc.go`, `limit.go`, `limit_test.go`: budget global per BFF/proses, login20 dan callback60 per menit terpisah; Handler() berulang tidak reset budget.429 + Retry-After60/no-store tanpa cookie/redirect/akses dependency. Session/logout tidak ikut diblokir. Mutex/counter memori konstan,100 goroutine hanya20 diterima pada test.
- Login membersihkan maksimal100 expired pending flows dengan urutan expiry/hash dan SKIP LOCKED sebelum INSERT; error cleanup503 tanpa cookie/redirect. Lazy per admitted login, bukan background retention SLA. Sessions/audit tidak dihapus.
- `oidc_integration_test.go`: real PostgreSQL101 expired menjadi1, login berikut menjadi0, flow aktif tetap dapat diverifikasi; expired400/tampered503 tanpa cookie. Ini tambahan regresi perilaku yang sudah fail-closed, bukan klaim semua failure paths lengkap.
- Review menemukan HEAD dapat menjalankan handler GET tanpa budget. Test RED HEAD login503 bukan405; explicit HEAD login/callback sekarang405 + Allow GET, sebelum DB/provider. Regresi mencakup sebelum/sesudah exhaustion.
- Kontrak child diperbarui di `specs/p1-journey/c02-oidc-bff.md`. Tidak membuat UI/endpoint identitas sintetis, tidak aktivasi runtime/IdP nyata.

Bukti TDD: HTTP exhausted RED503 bukan429 lalu GREEN; cleanup actual DB RED expired101/live1 bukan1/1 lalu GREEN. Kegagalan fixture pertama karena pinned image absent bukan RED perilaku. Pengguna mengizinkan pull exact pinned PostgreSQL; Docker lokal29.7.2, integration memakai fresh container ber-guard, tanpa DSN pengguna/legacy. Fixture berlabel milik suite tidak tersisa setelah run.

Verifikasi host terakhir sesudah fix HEAD: `go test -count=1 ./...`, `go test -p 1 -tags=integration -count=1 ./...`, `go vet ./...`, `go mod verify`, `go build -o .superpowers/sdd/c02-oidc-bff/simrs.exe ./cmd/simrs` semua exit0. `git diff --check` exit0. `go test -race -count=1 ./...` host exit2: CGO_ENABLED0, tidak dihitung PASS. Linux runner resmi Go1.27.5 digest `sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb`, bind source read-only,1536MiB/2CPU/CGO1: `go test -p 1 -race -count=1 ./...`, `go vet -p 1 ./...`, `go build -o /tmp/clinixera ./cmd/simrs`, `go mod verify` semua exit0. Container sementara --rm. Race ini unit tanpa integration tag, bukan DB integration-under-race. Tidak menjalankan frontend/browser atau remote CI sesi ini.

Review fresh-context child Go menemukan satu HIGH HEAD bypass, diperbaiki dan diuji ulang; gap HTTP-boundary/cleanup-error tests juga ditutup. Review sempit konfigurasi/TLS tidak menemukan blocker kode konkret. Namun kontrak C02c§12/19 melarang runtime wiring sebelum gate operator, sedangkan wiring opt-in sudah ada dari sesi sebelumnya: **konflik status tetap blocker aktivasi**, bukan dianggap terselesaikan oleh review/tes. AUTH_CONFIG_FILE tidak diaktifkan sesi ini; jangan deploy/aktifkan sebelum kontrak dan izin diselaraskan. Tidak menghapus atau melegitimasi wiring lama secara diam-diam.

Batas keputusan: budget bukan per-user/per-IP/distributed; satu sumber dapat menghabiskan budget bersama. Cleanup berhenti ketika idle. Ini ceiling prototipe; sebelum deployment perlu batas upstream/multi-instance, abuse policy dan cleanup lifecycle disahkan. HEAD GET-only sengaja ditolak agar tidak ada side effect token/flow pada HEAD.

## Langkah berikut

- Lengkapi audit-failure end-to-end/role app privilege tests, config/TLS startup denial dan local HTTPS two-instance/browser verification sebelum activation ready. Old sessions/sensitive reads tetap fail closed; jangan bypass scope untuk demo.
- UI login/session/logout, OpenAPI/TypeScript session contract, trusted permission control-plane/policy D03, protected config/keyring operational validation dan remote IdP sign-off masih gate. File config bukan secret-store production acceptance.
- No commit/push sampai diminta; belum remote CI untuk dirty C02. Tidak mengisi116traceability release evidence/approval dari child parsial ini.
