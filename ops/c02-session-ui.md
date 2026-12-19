# C02 session contract/UI handoff

2026-12-19, baseline430d9a1; branch `feat/c02-session-contract-ui` dipilih pengguna. Desain kontrak + komponen terpisah disetujui; tanpa commit/push, IdP nyata, konfigurasi AUTH_CONFIG_FILE, atau aktivasi runtime. Requirements FR-01/NFR-01/04/05/06, subset AC-P1-01. Parent C02/T02 tetap parsial.

## Perubahan

- `contracts/openapi.yaml`: OpenAPI3.1 JSON (valid YAML1.2), login/callback/session/logout, exact Session/Grant/Problem DTO, cookie/CSRF/status/no-store dan batas method/error aktual. Tidak menambah API backend. Login state/nonce dikirim provider, verifier hanya server; bukan token browser bearer.
- `internal/access/contract_test.go`: test-only schema vocabulary yang dipakai body contract (object/array/string/integer/ref/not/length/pattern), bukan validator OpenAPI penuh. Memeriksa actual anonymous/error responses dan actual authenticated session200/audit503 dari suite PostgreSQL melalui tiga pemanggilan baru di `oidc_integration_test.go`.
- `web/src/api/types.ts`, `features/access/api.ts`, `session.test.ts`: checked DTO/parser exact fields+tuple, canonical nonnil UUID/43char opaque CSRF, native fetch same-origin/no-store/redirect:error.401 read saja anonymous;404/503/malformed tidak login. Logout204/401 clear;403/503/ambiguous bukan sukses. Error aman tanpa raw provider/DB message.
- `features/access/Session.tsx`, `App.tsx`, CSS minimum: frontend `/session` terpisah, `/` health tetap. Initial loading, anonymous link fixed/auth/login, active status, pending/logout failure/unavailable; hanya memori, tidak persist token/PHI/CSRF/grants, patientId dan token tidak dirender. Timeout5s/AbortController/controller identity+unmount cleanup/double-submit guard. Logout failure menyembunyikan identitas lama dan meminta refresh.
- `web/e2e/session.spec.ts`:7browser synthetic cases keyboard/login link, logout+CSRF POST,404/503, failure403, duplicate pending/focus, timeout/late GET,320px/200%/focus/44px. Foundation5cases tetap dijalankan, termasuk health backend aktual.

## Bukti aktual

RED: Go contract kosong menolak missing/auth/login; client stub16assertion failed; browser anonymous masih healthpage sehingga expected Belum masuk gagal. Minimal contract/client/UI kemudian GREEN. Build awal TS1192/TS1149 karena Session.tsx/session.ts bentrok case lintas Windows/Linux; client diganti api.ts, bukan menonaktifkan typecheck. Contract import relative sempat ENOENT; jalur diperbaiki; itu environment/test-path error, bukan RED perilaku.

Review Go menemukan helper menerima body200 kosong dan len byte salah untuk Unicode: dua regression tests RED lalu minimum body requirement/rune count GREEN. Deskripsi nonce corrected. React review tidak menemukan bug runtime; TS reviewer dugaan trailing-newline regex tidak terulang pada runner Node26.15 (dua regression cases langsung GREEN), tidak ada klaim runtime fix untuk dugaan itu. Import contract kini digunakan test required keys/missing fields, bukan unused. Review outputs bukan hasil tes independen.

Perintah host `go test -count=1 ./...`, `go test -p 1 -tags=integration -count=1 ./...`, `go vet -tags=integration ./...`, `go mod verify`, backend build Windows dan Linux exit0. Actual PostgreSQL/BFF integration memakai non-owner app-role fixture, tidak DB pengguna/legacy.

Runner resmi Playwright1.66.0 digest53d5d5e3cd8179ce4918b00797931f5bc2c4ea4963349bef423e6d43628308e9 (izin download/npm ci dari pengguna), Node26.15.0, memory1536MiB/2CPU: npm ci --ignore-scripts --no-audit --no-fund; final npm test34/34, npm run build (tsc+Vite) PASS; npm run test:e2e12/12 PASS, termasuk backend Linux health-only yang dimiliki script. Tidak host install/toolchain upgrade/dependency baru/lockfile drift. Screenshot desktop1280x900/mobile320x720 diperiksa satu batch; design detector [] pada file UI berubah. Screenshots hanya synthetic anonymous state, di scratch tidak dipublikasikan.

Linux unit race/vet-tagged/build/modules runner offline selesai exit0, seluruh package PASS; output dibaca setelah notifikasi selesai. Ini unit race, bukan PostgreSQL integration-under-race. Remote CI/production/actual IdP HTTPS browser dua proses tidak diuji.

## Keputusan dan batas

- JSON-in-YAML agar stdlib test membaca tanpa dependency; helper hanya subset schema body, bukan validation seluruh spec/header/security/parameters. TypeScript checked types bukan generated code; required-key drift test ditambah.
- `/session` preview path in frontend existing, bukan runtime auth activation; tidak menambah proxy Vite ke auth backend, backend route/config gate tetap terbuka. Login sesungguhnya butuh deployment same-origin HTTPS yang disetujui.
- Reuse incumbent CSS, tidak redesign/brand asset/dependency baru. Header health tidak ditambah link agar foundation keyboard contract tetap.
- Tidak menambah Hooks ESLint dependency di child ini; lint Hooks belum gate baseline. Review menyebut HIGH tooling gap tetapi tanpa bug konkret, ditetapkan follow-up tooling, bukan blocker correctness child yang melarang dependency baru.
- Minor deferred: browser POST timeout/logout401/unmount/retry race coverage belum lengkap (client status401 dan GET timeout sudah diuji); general schema unknown-keyword fail-fast belum dibuat. Fokus pending benar-benar diasertkan setelah review.
- C02/T02/AC-P1-01 belum accepted penuh. Konflik larangan wiring versus opt-in wiring baseline masih blocker aktivasi; child tidak menyelesaikan izin tersebut. D03 produksi, actual HTTPS two-instance/browser OIDC, cache/PHI clearing across future features tetap gate berikutnya.
