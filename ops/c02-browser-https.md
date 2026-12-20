# C02 local HTTPS browser assessment

2026-12-20 · baseline d831b7f · master dipilih pengguna untuk child ini. Izin eksplisit: loopback server sementara, PostgreSQL disposable, Chromium pinned/download bila perlu. Tidak commit/push otomatis, C03, IdP/DB nyata, PHI, host trust-store/Node upgrade atau aktivasi cmd AUTH_CONFIG_FILE.

## Deliverable dan requirement

FR-01/NFR-01/04/05/06, subset AC-P1-01. Kontrak/izin: `specs/p1-journey/c02-browser-https.md`, pengecualian test-only di `c02-oidc-bff.md`. Source production/UI tidak berubah.

- `internal/access/browser_integration_test.go` (`integration && browserintegration`): memiliki fixture PG guarded, sertifikat/key ephemeral memory, issuer TLS, dua BFF dengan pool c02_app terpisah dan satu gateway HTTPS yang menyajikan build UI aktual/reverse proxy. Owner hanya seed/fault/revoke/assert. Switch BFF/fault/revoke melalui IPC stdin/stdout parent-child, bukan HTTP endpoint control/login.
- `web/e2e/oidc-browser.mjs`: Chromium Playwright1.66.0 dengan exception SPKI sertifikat fixture saja, tanpa ignoreHTTPSErrors/global certificate bypass atau CA host install. Browser klik link login UI, navigasi issuer/callback aktual, library verifier/signature/nonce/PKCE tetap dipakai; tidak route.fulfill/fake session setup.
- `oidc_integration_test.go` hanya memperluas issuer fixture test-only dengan optional ephemeral certificate; pemanggil lama tetap berfungsi.

## Assertions aktual

1. UI anonymous dengan session401; klik login benar-benar mengunjungi issuer authorize dan callback, lalu /session200 menampilkan actor/facility sintetis.
2. Cookie session Secure/HttpOnly/Path=/,SameSiteLax dan domain host fixture. document.cookie tidak melihat cookie BFF.
3. Gateway dipilih ke BFF kedua, reload UI/session200 tetap actor/facility sama. Invalid CSRF POST403, sesi tetap valid.
4. Fault constraint audit.session.read di owner: actual session503 dan UI unavailable tanpa actor/facility/tombol logout; recovery request baru200. Bukan mocked error/API.
5. Revocation owner: reload actual401/UI anonymous tanpa identitas. Login baru actual kedua, logout lewat BFF lain actual204, cookie dihapus dan identitas UI hilang dalam dokumen sama.
6. Cookie lama diinjeksikan **hanya replay negatif setelah real login+logout**, actual session401 pada kedua pilihan BFF. SQL akhir tepat2auth.login/1auth.logout/0sesi aktif; kedua instance menerima traffic.
7. Checkpoint localStorage/sessionStorage kosong; DOM HTML/atribut/input+textarea dan console diperiksa marker access/refresh fixture serta pola JWT ID token, tanpa mencetak token. Tidak merekam screenshot/trace/HAR/body sensitif; error child hanya stage allowlisted. Browser request route allowlist untuk gateway/issuer; bukan sandbox firewall menyeluruh.

## Perintah dan hasil

Build wajib tepat sebelum harness karena test menyajikan `web/dist`, bukan source TS langsung:

```powershell
npm --prefix web run build
if ($LASTEXITCODE -eq 0) { go test '-tags=integration,browserintegration' -run TestOIDCBrowserHTTPS -count=1 -v ./internal/access }
```

Build pertama PASS; run pertama gagal stage startup karena Chromium revision1259 belum terpasang, bukan RED autentikasi. `npm --prefix web exec -- playwright install chromium` selesai exit0 sesuai izin. Tidak mengganti dependency/lockfile atau menginstal Linux node_modules ke host. Node host22.20.0 masih berbeda dari pin26.15.0; tidak upgrade, tidak mengklaim exact pinned Node run.

Sesudah browser tersedia targeted PASS. Full `go test -count=1 ./...`, `go test -p 1 '-tags=integration,browserintegration' -count=1 ./...`, `go vet '-tags=integration,browserintegration' ./...`, module verify/build backend, frontend34unit/build PASS. Sesudah review penguatan HTTP status/identitas/JWT oracle, fresh UI build dan targeted count2 PASS (dua real browser runs), masing-masing SQL login2/logout1/active0. Final sesudah semua penguatan: fresh frontend build, seluruh Go unit, seluruh integration+browserintegration, tagged vet, module verify, backend build, frontend34unit dan git diff --check semuanya exit0. Tidak ada container fixture berlabel tersisa. Existing12browser fixture UI suite tidak diulang pada child test-only ini; actual browser harness dijalankan pada final full run. Normal binary tetap tidak memakai harness.

Review Go/JS fresh-context tidak menemukan CRITICAL/HIGH konkret. Temuan oracle diperbaiki dengan status HTTP eksplisit, identitas positif/negatif dan JWT/DOM-attribute inspection. Stale-dist gap ditangani urutan build→test dalam perintah/evidence; test standalone tetap dapat menyajikan dist lama, jadi tidak boleh menyebutnya build validator. Reviewer diagnostic staticcheck isolated baseline incompatible export version5; bukan actual main verification/PASS.

## Penilaian gap C02/T02

**TERBUKTI subset teknis:** real browser/UI→issuer sintetis→callback→session, same-origin HTTPS gateway, shared-session lintas dua BFF/pool, csrf denial, audit-failure blocking/recovery, revocation sesudah reload, logout membersihkan state UI dan server revocation.

**BELUM TUNTAS / tidak diklaim:**
- UI tidak auto-revalidate atau menyediakan refresh ketika active. Reload membuang state lama; invalidasi DTO pada tab active tanpa reload belum dibuktikan. Logout same-document teruji; seluruh future PHI feature caches belum ada. Ini gap acceptance active-session lifecycle, bukan disamarkan sebagai selesai.
- Dua BFF/gateway berada satu Go test process; bukan dua binary/proses/deployment. Origin issuer berbeda port pada host loopback yang sama, bukan demonstrasi SameSite cross-site IdP; attribute diperiksa, bukan seluruh cross-site policy.
- Browser allowlist bukan firewall seluruh proses/redirect-chain; external redirect denial tidak diuji. Tidak audit seluruh kemungkinan token leakage/browser HTTP cache/provider egress.
- Harness tagged browserintegration belum dimasukkan CI; laporan pengguna CI2/2 sukses merujuk commit sebelum child ini. DB integration-under-race belum dijalankan lokal, tidak digantikan unit race lama.
- Production activation, IdP/KMS/provisioning/D03/domain approvals tetap blocked. Pengecualian hanya fixture test-only; tidak mengesahkan wiring cmd lama.

**Keputusan:** gap browser authentication dinilai tetapi C02/T02/AC-P1-01 belum accepted penuh. **C03 tidak dikerjakan/dibuka oleh child ini.** Next child: kontrak active-session revalidation/clear-state dan evidence CI harness terisolasi; domain/production gate tetap terpisah.
