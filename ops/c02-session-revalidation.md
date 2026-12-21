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

Final lokal: frontend34unit PASS; typecheck+Vite build PASS; session10browser PASS; whole browser15/15 PASS dengan backend health aktual environment child DB/auth/TLS kosong. Actual fresh-build HTTPS TestOIDCBrowserHTTPS PASS dokumen sama; full Go unit/full integration+browserintegration/tagged vet/modules PASS. Build backend PASS. CI-equivalent frontend runner Node26.15.0 resmi dengan bind source+tmpfs exec node_modules: npm ci/34unit/build/15browser PASS; output log scratch dibaca lengkap. Tidak dependency/lockfile/platform drift; host Windows Vite tetapwin32. Local Go browser-integration memakai Node22host. Evidence remote exact-pinned Node26/Go1.27 dan browser/database race kini tersedia pada bagian Evidence CI di bawah; hasil remote tidak mengubah batas hasil lokal tersebut.

Run whole browser pertama gagal `real backend readiness without database`: host DATABASE_URL terisi dan child backend mewarisinya sehingga readiness200. Tidak ada query bisnis oleh run tersebut; proses milik tes dihentikan. Run final child env DB/auth/TLS dihapus sementara saat spawn dan restored host, seluruh15PASS. Error environment ini bukan regression auth/RED sah. Hindari mewariskan DSN host untuk test health berikut.

Review fresh-context React/CI tidak menemukan bug runtime baru konkret atau kesalahan job. Dua test-oracle gaps diperkuat (active setup tiap error, completion barrier stale route). Missing ESLint Hooks baseline tidak disebut PASS: tanpa dependency baru, owner USER_TECHNICAL/follow-up tooling; reviewer label HIGH konfigurasi bukan defect runtime terkonfirmasi. Minor deferred: cancellation-ignoring mocked completion/StrictMode/unmount/combined auto-event matrix tidak seluruhnya dibuktikan independen; transport abort+late route dan source identity guard sudah diperiksa. Tidak menambah abstraksi state machine hanya demi tes.

## Evidence CI — OBSERVED2026-12-21

Verifikasi ulang read-only melalui GitHub Actions REST API, bukan hanya laporan pengguna. Working tree lokal master bersih sebelum dokumentasi; HEAD identik origin/master saat sinkronisasi: `fd5ebd9d7eccba98ef51f6e53f3311e960a25ba3aea9b8c93fe6124c155d7dfc`. Feature commit `3aac031` telah masuk master melalui PR yang pengguna laporkan merged; remote branch fitur telah dihapus. Tidak menganggap merge sebagai release approval.

Run [50718536777](https://github.com/NunoRifa/clinixera/actions/runs/50718536777), attempt1, head_sha exact di atas, status completed/conclusion success. Tiga job latest attempt:

| Job | Conclusion | Evidence |
|---|---|---|
| backend | success | [job156505197686](https://github.com/NunoRifa/clinixera/actions/runs/50718536777/job/156505197686); step Integration guard and lifecycle completed/success |
| frontend | success | [job156505197574](https://github.com/NunoRifa/clinixera/actions/runs/50718536777/job/156505197574); step Frontend install, unit, build and browser completed/success |
| browser-https | success | [job156505197468](https://github.com/NunoRifa/clinixera/actions/runs/50718536777/job/156505197468); Build current UI and install locked Chromium serta Real HTTPS OIDC browser and database integration under race completed/success |

Workflow pada commit ini menetapkan Go1.27.5/Node26.15.0, build UI sebelum harness, Chromium dari Playwright locked dependency dan `go test -race -p 1 -tags=integration,browserintegration -count=1 -v ./...`. Evidence run/job/step sukses membuktikan kategori CI baru dieksekusi, bukan silently skipped atau tertukar run lama. Tidak mengekstrak ulang raw log/body/token atau menyatakan jumlah assertion dari API metadata; angka lokal tetap di bagian sebelumnya. Pemeriksaan dokumentasi ini tidak menjalankan ulang aplikasi atau mengubah kode/CI/DB.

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
| Remote browser+PG race job baru | master fd5ebd9/run50718536777; backend/frontend/browser-https completed success, step harness race success | VERIFIED CI3/3 untuk commit tersebut; bukan acceptance produksi |
| Release/operator/domain/D03, production TLS/KMS/IdP | belum approved | BLOCKED produksi, tidak mengubah keputusan prototipe |
| Future clinical/patient/export read/write endpoints dan PHI query cache | belum dibuat | Gate pada child pemilik/C15; tidak dipalsukan accepted penuh |

AC-P1-01 traceability diperbarui ke simbol/evidence aktual, approval tetap kosong. Parent FR-01 untuk seluruh SIMRS dan AC-P1-01 end-to-end future journey tidak otomatis fully accepted. Tidak mengarang TestP1AccessAndReadAudit yang belum ada.

## Keputusan penutupan dan langkah berikut

**VERDICT TEKNIS: ACCEPTED_SYNTHETIC_FOUNDATION untuk scope foundation sintetis C02 yang tercantum pada matriks.** Implementasi child, verifikasi lokal, review perubahan dan remote CI3/3 termasuk browser+database race memiliki evidence. Blocker CI_PENDING ditutup. Tidak ditemukan defect runtime high/critical baru terkonfirmasi dalam review perubahan yang dicatat; ini bukan audit independen menyeluruh seluruh kode atau jaminan bebas defect.

**Penerimaan teknis pengguna: CONFIRMED2026-12-21.** Pernyataan eksplisit pengguna: “Saya terima foundation C02 untuk prototipe sintetis, bukan produksi.” Foundation C02 ditutup untuk dependency teknis prototipe sintetis dengan scope/batas pada matriks ini. Ini bukan release/domain/production approval; kolom approval AC-P1-01 seluruh journey tetap kosong karena gate future resource/C15 belum selesai. Parent T02/FR-01 seluruh SIMRS dan AC-P1-01 journey masa depan tidak diberi DONE/accepted penuh. Deployment dua binary/cross-site IdP/enterprise PKI dan legal/domain tetap gate produksi, bukan pekerjaan foundation tanpa batas. Future resource enforcement/read audit/clear PHI cache wajib pada child pemilik/C15, mutation audit atomik pada C03; dependency ini dipisahkan, bukan diklaim terbukti sebelum modelnya ada.

Baseline minor/follow-up: Hooks lint belum otomatis; sebagian cancellation-ignoring/StrictMode/unmount event-matrix tests tidak tersedia. Owner tindak lanjut USER_TECHNICAL; penerimaan foundation dengan batas yang didokumentasikan tidak berarti defect masa depan atau risiko keamanan/domain boleh diabaikan. Tidak ada pengecualian keamanan/domain diputuskan melalui penilaian ini.

**C03 tidak dimulai dan tidak otomatis diotorisasi.** Dengan penerimaan pengguna di atas, C02 ditutup untuk dependency teknis prototipe; readiness C03 tetap perlu child contract sendiri (receipt/fingerprint/ETag/atomicity/outbox/ambiguous commit) serta permintaan implementasi terpisah. Tidak perlu mengulang seluruh foundation atau menunggu policy produksi untuk menyusun child C03; implementasinya belum diminta/diizinkan oleh pencatatan ini.

## PR/tooling status

Historis saat implementasi: GitHub CLI sistem tidak tersedia; portable2.108.0 diotorisasi/digest verified pada scratch, auth belum login sehingga agent tidak membuat PR. Commit3aac031 dan push feature branch berhasil; pengguna kemudian melaporkan PR accepted/merged dan branch deleted. Lokal master disinkronkan fast-forward ke fd5ebd9; evidence CI master di atas diverifikasi lewat API publik tanpa credential. PR number/URL tidak ditebak dan approval merge tidak dikonversi menjadi acceptance produksi. Perubahan dokumen evidence/penerimaan ini dikerjakan pada master atas pilihan eksplisit pengguna; commit/push master diminta pengguna bersama penerimaan teknis2026-12-21. Hash hasil commit/push dilaporkan terpisah sesudah perintah berhasil, tidak ditebak dalam dokumen ini.
