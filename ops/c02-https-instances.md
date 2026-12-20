# C02 HTTPS two-instance handoff

2026-12-19. Baseline60ecaf9 pada branch feat/c02-session-contract-ui. Child FR-01/NFR-01/06, AC-P1-01 parsial, T02 revocation lintas instance. Tidak commit/push, aktivasi AUTH_CONFIG_FILE, IdP nyata atau browser/proxy deployment. Source production tidak berubah.

## File dan bukti

`internal/access/https_integration_test.go::TestOIDCHTTPSTwoInstances` membuat PostgreSQL disposable milik guarded helper, schema Up fixture yang sama, issuer TLS lokal bertanda tangan, dan dua server httptest TLS. Setiap BFF memiliki store dan actual PostgreSQL c02_app login connection sendiri (pg_backend_pid berbeda), keyring bersama, DB sama. Owner hanya seed/assertion. HTTP transport mempercayai CA fixture eksplisit tanpa InsecureSkipVerify, client punya timeout5s/context90s dan redirect manual.

Dua callback paralel memakai binding-cookie snapshot identik, masing-masing diarahkan ke server terpisah, agar respons pemenang yang menghapus binding pada jar tidak membuat loser gagal karena missing cookie. Assert tepat satu302/satu400 invalid_login_state tanpa cookie, satu sessions row dan satu auth.login committed. Client membaca sesi/CSRF identik dari kedua server melalui HTTPS/no-store dan tanpa provider token. Invalid CSRF logout403 tidak revoke; valid204 mencatat tepat satu auth.logout. Old opaque cookie dikirim ulang eksplisit ke keduanya, tetap401: bukan sekadar cookie jar dihapus. Replay memakai binding asli dan harus400 invalid_login_state tanpa cookie/session/audit tambahan.

Cookie response login/session diperiksa Secure/HttpOnly/Path=/,SameSiteLax,noDomain,43char. Pemeriksaan jar menolak Secure cookie pada HTTP synthetic.invalid menggunakan cookie sesi aktual. Run awal gagal pada check HTTP loopback karena Go1.27 cookiejar sengaja menganggap localhost/loopback secure (source stdlib jar.go secureMatch); fixture assertion dibetulkan, bukan bug runtime/cookie security dilonggarkan. Tidak mengarang RED fitur baru; ini coverage perilaku lama. Early3run targeted PASS, lalu full regression setelah penguatan replay/cookie PASS.

## Verifikasi aktual

- `go test -tags=integration -count=3 -run TestOIDCHTTPSTwoInstances -v ./internal/access` exit0 sebelum penguatan replay/cookie.
- Final `go test -count=1 ./...`, `go test -p 1 -tags=integration -count=1 ./...`, `go vet -tags=integration ./...`, `go mod verify`, `go build -o .superpowers/sdd/c02-session-ui/simrs.exe ./cmd/simrs`, `git diff --check` exit0 setelah penguatan.
- Semua fixture container berlabel sudah bersih setelah full run. App DB connections/server/idle transport ditutup test cleanup sebelum container dihapus.
- Review fresh-context tidak menemukan CRITICAL/HIGH. Dua catatan minor dokumentasi batas host/port dan jar-only HTTP lookup diperjelas di kontrak/handoff; bukan defect runtime. Reviewer staticcheck pada isolated baseline gagal unsupported version5, bukan actual changed-workspace verification/PASS. Race child ini belum dijalankan; Linux unit race child sebelumnya bukan DB integration race.
- Tidak menjalankan npm/container frontend; node_modules Windows tidak diubah. Browser34unit/12cases dari child sebelumnya bukan hasil baru untuk HTTPS ini.

## Batas dan berikutnya

Dua listener dalam satu proses, bukan dua proses/deployment. Port berbeda pada loopback host yang sama; cookie jar membagi cookie berdasarkan host, tidak port. Origin callback/CSRF logis server pertama, test mengarahkan request instance kedua eksplisit; bukan bukti load balancer/same-origin proxy/CORS/SameSite browser. Stdlib cookiejar bukan browser dan tidak membuktikan HttpOnly/SameSite enforcement browser; attributes diperiksa response.

Parent C02/T02 tetap parsial. Actual HTTPS browser OIDC termasuk UI melalui same-origin topology, clear-memory saat scope/logout lintas future fitur, remote CI/integration race dan penyelarasan izin aktivasi masih gate. Jangan aktivasi baseline opt-in runtime sebelum konflik kontrak wiring/izin diselesaikan.
