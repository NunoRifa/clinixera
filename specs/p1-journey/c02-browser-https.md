# C02 local HTTPS browser harness Implementation Plan

> **For agentic workers:** gunakan superpowers:executing-plans; satu child, tidak C03.

**Goal:** nilai gap autentikasi browser memakai UI aktual, issuer lokal dan shared-session dua BFF dalam satu origin HTTPS.
**Architecture:** Go test bertag `integration && browserintegration` memiliki PostgreSQL disposable, issuer TLS test-only, dua BFF dengan pool app-role terpisah dan gateway HTTPS loopback. Gateway menyajikan web/dist serta meneruskan auth/session ke BFF terpilih melalui reverse proxy; browser tidak memalsukan respons API. Node Playwright child-process berkomunikasi fault/revocation/routing melalui stdin/stdout JSON, bukan endpoint control publik.
**Tech Stack:** Go stdlib/testing/httptest/ReverseProxy, pgxpool dan Playwright1.66.0 existing; tidak dependency baru.
**Spec:** constitution§2/6/7, FR-01/NFR-01/04/05/06, T02 dan AC-P1-01 subset; c02-oidc-bff.md, c02-session-ui.md.

## Desain/izin — CONFIRMED2026-12-20

Pengguna meminta child disusun, izin diselaraskan dan implementasi; memilih master serta menyetujui loopback server sementara, PostgreSQL disposable, browser lokal dan download browser pinned bila diperlukan. Tanpa commit/push otomatis, upgrade Node/instal CA host, PHI, IdP nyata, produksi atau C03.

Pilihan: harness test-only dengan real UI/BFF lebih kecil dan tidak membuka jalur dev-login pada binary normal. Alternatif aktivasi cmd produksi ditolak karena mencampur izin runtime. Semua helper browser hanya *_test.go dan .mjs pada e2e, explicit test tags; binary normal tidak mengimpor harness.

Pengecualian terbatas terhadap larangan wiring di c02-oidc-bff§12/19: BFF boleh dipasang **hanya dalam test process milik harness ini**, provider localhost sintetis dan app-role disposable. Tidak mengesahkan opt-in cmd AUTH_CONFIG_FILE, KMS/IdP produksi, deploy atau koneksi DB arbitrary. Blokir produksi tetap berlaku. Konfigurasi berasal test fixture, bukan caller DSN. Resource dimiliki harness dibersihkan, tidak membunuh proses milik pengguna.

TLS: sertifikat/key ephemeral in-memory; Chromium menerima exception SPKI sertifikat fixture saja, tidak ignoreHTTPSErrors/global certificate-error bypass atau trust-store host. Go transport RootCAs fixture eksplisit, no InsecureSkipVerify. BrowserContext route allowlist hanya mengizinkan origin gateway/issuer untuk request yang diintersep; fixture tidak merujuk vendor. Ini bukan firewall egress seluruh browser/host atau bukti redirect-chain eksternal selalu dicegat; pengujian redirect eksternal belum dilakukan. UI aktual build web/dist; tidak endpoint runtime synthetic login. Callback fixed `/` memuat halaman health; browser menuju `/session` setelah callback untuk memeriksa sesi, tanpa ubah redirect runtime.

## Global constraints
- Frontend build/test pada dependency Windows saat ini; container Linux tidak menulis web/node_modules host. Browser pinned download di cache pengguna diotorisasi; tidak package/lock drift.
- Tidak screenshot/trace/HAR/log token/cookie/CSRF; browser error output generik. Evidence mencatat assertion/count/status saja.
- Gateway route selector/fault/revoke hanya IPC parent-child; listen loopback HTTPS, random ports, timeout, cleanup. Owner DB hanya setup/fault/assert, BFF app-role pool terpisah.
- Dua BFF satu proses dengan reverse proxy; bukan dua binary production. Batas ini wajib dilaporkan, browser same-origin proof tidak disamakan deployment acceptance.

## Review Focus
1.Browser tidak melewati callback/sesi via mock atau cookie injection; validasi issuer PKCE/nonce/signature tetap library existing.
2.Cookie HttpOnly tidak terbaca document.cookie; state/nonce auth params bukan provider bearer tokens; tidak body/token dalam log/storage.
3.Revocation saat UI aktif diikuti reload dokumen menghasilkan401 tanpa identitas; audit read failure503 tidak melepas DTO pada dokumen baru. Logout dalam dokumen sama menghapus identitas. UI belum memiliki tombol refresh ketika aktif/auto-revalidation, sehingga invalidasi state aktif tanpa reload belum dibuktikan dan tidak dianggap acceptance terpenuhi.
4.CSRF salah403 tidak revoke; valid logout204 menghilangkan cookie dan state, cookie lama ditolak lintas BFF.
5.No test-only control/login routes di cmd runtime; fault/pool/proxy/browser dibersihkan; egress terbatas fixture.

### Task1 — harness dan browser acceptance
**Files:** create `internal/access/browser_integration_test.go`, `web/e2e/oidc-browser.mjs`; extend `newIssuerFixture` test-only agar menerima cert ephemeral; spec izin/status/handoff terkait. Production hanya berubah bila bug terkonfirmasi dengan red test.
**Interfaces:** `TestOIDCBrowserHTTPS` membaca built web/dist dari root repo, menjalankan Node Playwright script. JSON IPC initial baseURL/issuerURL/SPKI, action select-first/select-second/audit-off/audit-on/revoke/done. No credential/protected data on IPC or stdout.
- [x] Browser test assertions dahulu: anonymous401, click login actual issuer navigation, callback/active, refresh shared-session lintas instance, secure/HttpOnly/SameSite/Path/noDomain; no DOM/storage/provider token.
- [x] CSRF invalid403 session remains; audit fault503/new request recovery200/count; revoke refresh401 clears UI; fresh login then logout through other BFF204+401 both.
- [x] Implement minimum fixture; startup environment/compile failures bukan RED perilaku. Existing backend yang langsung PASS diberi label coverage, tidak mengarang fix.
- [x] Run `go test -tags=integration,browserintegration -run TestOIDCBrowserHTTPS -count=1 -v ./internal/access`; wajib browser pinned actual, bukan skip. Full unit/integration/vet/build/frontend regresi; review fresh context; catat boundaries. No commit/push.

## Handoff
`ops/c02-browser-https.md`: actual commands/exit, browser version/trust, SQL counts, errors/fixes, cleanup, AC verdict dan gap. CI2/2 dilaporkan pengguna, bukan run baru harness. Parent C02 technical acceptance dinilai eksplisit; D03 produksi tetap terbuka. Tidak lanjut C03 tanpa penilaian ini.
