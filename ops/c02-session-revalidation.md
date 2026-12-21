# C02 revalidation and closure assessment

2026-12-21 · baseline41cd6bb · branch feat/c02-session-revalidation. Desain disetujui pengguna: manual/focus/visibility revalidation, CI harness, review penutupan lalu PR master. Commit/push branch/openPR diizinkan; **bukan merge master, aktivasi produksi atau implementasi C03**.

## Perubahan

- `web/src/features/access/Session.tsx`: tombol Periksa sesi selalu tersedia kecuali logout pending; GET manual membatalkan GET lama, event otomatis menggabungkan request pending. Awal pemeriksaan langsung mengganti state sehingga actor/facility/CSRF/grants lama tidak dipertahankan di state render.401 menjadi anonymous;503/network/timeout menjadi unavailable, tanpa klaim logout sukses. Ref identity+aborted flag menghalangi stale success/catch.
- Focus ketika visible serta visibilitychange visible membaca ulang sesi. Hidden membatalkan GET dan membuang DTO; logout POST tetap berjalan dan tidak diinterupsi event. Listener/requests dibersihkan saat unmount. Tidak polling, BroadcastChannel, push revocation atau timeout sesi baru.
- `web/e2e/session.spec.ts`: manual active→503 dan active→401 tanpa reload (keduanya mulai dengan identity positif); pending state tidak memperlihatkan identity; focus dengan late200/GET baru401; hidden/visible clear/revalidate; focus saat logout tidak membuat GET; marker dokumen sama. Delayed stale route ditunggu completion sebelum negative assertion. Total suite session10cases, foundation5cases.
- `web/e2e/oidc-browser.mjs`: actual OIDC HTTPS harness menggunakan tombol tanpa reload untuk shared-session/audit503/revocation401; marker dokumen bertahan. Actor/facility positif sebelum kegagalan dan negatif setelahnya, statusHTTP aktual, logout204 dan token privacy oracle lama tetap.
- `web/src/styles.css`: heading wrap untuk320px/zoom200%; tidak overflow hidden. Tidak redesign/dependency baru.
- `.github/workflows/verify.yml`: dedicated browser-https job Ubuntu24.04, Go1.27.5, Node26.15.0, npm ci/build current UI, Chromium milik Playwright1.66.0, PG digest tetap, `go test -race -p 1 -tags=integration,browserintegration -count=1 -v ./...`. Existing frontend container memakai tmpfs node_modules agar Linux install tidak merusak dependency host Windows. Permissions tetap contents:read, checkout credentials disabled. Tmpfs memakai `:exec` karena npm native tooling harus executable; run awal tanpa opsi itu gagal vitest Permission denied, setelah perbaikan actual container CI-equivalent PASS.

## Bukti dan kegagalan aktual

RED manual refresh: browser tidak menemukan tombol Periksa sesi saat active. Minimum implementation kemudian GREEN. Satu test focus mengasumsikan call index2 padahal browser bisa emit focus awal; oracle diperbaiki menjadi phase-based hold/revoke, bukan melemahkan expected stale response. Mobile zoom200% gagal scroll342px: computed scroll menunjukkan H1 client288/scroll326; wrap judul diperbaiki dan tes PASS. Syntax error sementara pada diagnostic assertion tidak dihitung RED perilaku.

Final lokal: frontend34unit PASS; typecheck+Vite build PASS; session10browser PASS; whole browser15/15 PASS dengan backend health aktual environment child DB/auth/TLS kosong. Actual fresh-build HTTPS TestOIDCBrowserHTTPS PASS dokumen sama; full Go unit/full integration+browserintegration/tagged vet/modules PASS. Build backend PASS. CI-equivalent frontend runner Node26.15.0 resmi dengan bind source+tmpfs exec node_modules: npm ci/34unit/build/15browser PASS; output log scratch dibaca lengkap. Tidak dependency/lockfile/platform drift; host Windows Vite tetapwin32. Local Go browser-integration masih Node22host, sedangkan exact pinned Node26 harness job menunggu remote CI.

Run whole browser pertama gagal `real backend readiness without database`: host DATABASE_URL terisi dan child backend mewarisinya sehingga readiness200. Tidak ada query bisnis oleh run tersebut; proses milik tes dihentikan. Run final child env DB/auth/TLS dihapus sementara saat spawn dan restored host, seluruh15PASS. Error environment ini bukan regression auth/RED sah. Hindari mewariskan DSN host untuk test health berikut.

Review fresh-context React/CI tidak menemukan bug runtime baru konkret atau kesalahan job. Dua test-oracle gaps diperkuat (active setup tiap error, completion barrier stale route). Missing ESLint Hooks baseline tidak disebut PASS: tanpa dependency baru, owner USER_TECHNICAL/follow-up tooling; reviewer label HIGH konfigurasi bukan defect runtime terkonfirmasi. Minor deferred: cancellation-ignoring mocked completion/StrictMode/unmount/combined auto-event matrix tidak seluruhnya dibuktikan independen; transport abort+late route dan source identity guard sudah diperiksa. Tidak menambah abstraksi state machine hanya demi tes.

## Matriks penilaian C02

| Scope | Bukti aktual | Verdict |
|---|---|---|
| Deny-by-default/action+facility/unit/patient/admin | policy_test TestMissingPermission403/TestCrossFacilityHidden/TestPatientAndUnitScope/TestAdminHasNoImplicitGrant | Lokal primitive terverifikasi; bukan domain resource yang belum dibuat |
| Actor server-derived/read-before-data/failure503 | read_test TestForgedActorIgnored/TestSensitiveReadHasDurableAudit/TestReadAuditFailure503WithoutData; audit PostgreSQL durable/rollback integration | Terverifikasi terpisah middleware/order dan DB; jangan sebut full pasien route E2E |
| OIDC/state/nonce/PKCE/issuer/audience/signature/expiry | TestOIDCBFFLoginSessionLogout + actual browser issuer/callback | Terverifikasi issuer sintetis lokal |
| Session encryption/keyring/expiry/revoke/rotation/cookie/CSRF | session unit/integration, TestOIDCHTTPSTwoInstances, TestOIDCBrowserHTTPS | Terverifikasi scope prototipe; bukan KMS/IdP operasi |
| Audit failure login/logout rollback/session503 | actual BFF PG non-owner integration/browser | Terverifikasi |
| App-role restriction | separate LOGIN +27denials+effective audit ACL | Terverifikasi grant fixture, bukan provisioning produksi |
| Active same-document revalidation/clear-state |10session fixtures + actual HTTPS harness marker/503/401/logout204 | Terverifikasi trigger manual/focus/visible; idle tab tanpa trigger tidak real-time |
| OpenAPI/TS contracts | schema subset actual responses + parser tests | Terverifikasi vocabulary saat ini; bukan full OpenAPI validator |
| Remote browser+PG race job baru | configured, belum ada run PR saat penulisan | PENDING, tidak disamakan CI2/2 lama |
| Release/operator/domain/D03, production TLS/KMS/IdP | belum approved | BLOCKED produksi, tidak mengubah keputusan prototipe |
| Future clinical/patient/export read/write endpoints dan PHI query cache | belum dibuat | Gate pada child pemilik/C15; tidak dipalsukan accepted penuh |

AC-P1-01 traceability diperbarui ke simbol/evidence aktual, approval tetap kosong. Parent FR-01 untuk seluruh SIMRS dan AC-P1-01 end-to-end future journey tidak otomatis fully accepted. Tidak mengarang TestP1AccessAndReadAudit yang belum ada.

## Keputusan penutupan dan langkah berikut

**Revalidasi lokal selesai; CI harness dikonfigurasi; C02 technical closure bersyarat menunggu hasil job browser-https pada PR dan penerimaan teknis pengguna.** Tidak ada defect runtime high/critical terkonfirmasi baru pada scope ini. Deployment dua binary/cross-site IdP/enterprise PKI dan legal/domain tetap produksi gate, bukan scope implementation child ini. Future resource enforcement dipertahankan sebagai gate integrasi feature/C15, bukan dipalsukan selesai atau alasan mengulang foundation tanpa batas.

C03 tidak dimulai dalam pekerjaan ini. Setelah remote job baru lulus dan penilaian ini diterima, pengguna dapat memutuskan kesiapan C03 prototipe; bukan izin go-live. Tidak merge PR otomatis.

## PR/tooling status

GitHub CLI sistem tidak tersedia. Pengguna menyetujui CLI resmi portable2.108.0; asset digest diverifikasi terhadap GitHub release API, diekstrak di folder scratch khusus, tidak PATH/install sistem. `gh auth status` belum login pada saat catatan dibuat. PR memerlukan login pengguna; jangan mengambil token dari credential helper atau mencetak secret. Commit/push/PR/CI aktual dicatat setelah langkahnya benar-benar berhasil.
