# C02 session revalidation Implementation Plan

> **For agentic workers:** gunakan superpowers:executing-plans; kerjakan berurutan, bukan C03.

**Goal:** revalidasi sesi aktif tanpa reload, masukkan harness HTTPS ke CI, nilai penutupan teknis C02.
**Architecture:** native React state/ref/AbortController; tombol Periksa sesi dan focus/visibility handlers, tanpa polling. Mulai revalidasi menghapus DTO lama; response yang dibatalkan tidak boleh memulihkannya. Harness BFF/browser existing menguji dokumen sama. CI job disposable memakai Node26.15.0/Go1.27.5 dan Chromium yang diminta Playwright pinned.
**Tech Stack:** existing React19/TypeScript/Vitest/Playwright1.66.0, Go/pgx/PostgreSQL; tidak dependency runtime baru.
**Spec:** constitution§2/6/7; FR-01, NFR-01/04/05/06; T02, AC-P1-01 subset; c02-browser-https.md dan c02-session-ui.md.

## Desain dan kewenangan

CONFIRMED pengguna2026-12-21: desain manual + focus/visible revalidation disetujui, branch baru `feat/c02-session-revalidation`, setelah selesai buat PR ke master. Ini izin commit/push branch/openPR scoped; bukan merge master, aktivasi auth produksi atau C03. Izin fixture loopback/PG disposable/browser/sertifikat SPKI tetap seperti child browser. C03 tidak dimulai sebelum penilaian penutupan.

Alternatif polling ditolak: menambah policy interval/beban audit yang belum diperlukan. Manual saja tidak memeriksa saat kembali dari tab lain. Pilihan: manual + event focus/visibility; no new package. No UI redesign.

Revalidation tidak menginterupsi POST logout aktif dan event focus/visible tidak menggandakan GET yang sedang berjalan. Manual refresh boleh mengganti GET lama; abort+controller identity mencegah stale result. Hidden event membatalkan GET, membuang DTO, dan state loading; visible memeriksa ulang. Event focus selama dokumen hidden diabaikan. Timeout5s lama dipertahankan, logout tetap fail-closed. Tidak cross-tab push/poll; inactive idle visible tab bukan revocation real-time. Current permission backend tetap otoritatif.

## Global Constraints
- Input/output/session/key hanya sintetis; no storage/PHI/log token, no IdP nyata/prod.
- Node_modules Windows tidak dipakai Linux container. CI environment disposable boleh memasang dependencies OS/browser locked tooling; host dev tidak diupgrade.
- Remote CI PASS hanya setelah actual run; bila belum run, status configured/pending, bukan accepted penuh.
- Accepted subset C02 tidak sama D03/KMS/production/clinical/financial acceptance.

## Review Focus
1. Stale200 sesudah aborted refresh/401/logout tidak memulihkan identitas.
2. Hidden/focus/visible/unmount tidak duplicate request atau bocorkan data lama.
3. Refresh503/network membuang actor/facility/CSRF/grants sejak request mulai; auth401 bukan sukses request lain.
4. Logout tidak dibatalkan event revalidate, doublePOST tetap dibatasi.
5. CI menjalankan kedua tags dari UI build baru, bukan dist lama/mock/skip; cache browser dan host dependency platform tidak tercampur.

### Task1 — revalidation/clear state
**Files:** web/src/features/access/Session.tsx, web/e2e/session.spec.ts, web/e2e/oidc-browser.mjs. Tests first manual refresh button missing RED, focus/revoke/audit failure same document, delayed GET+logout guard/no stale identity. Minimal implementation then full frontend and actual HTTPS harness.
- [x] Browser tests RED, lalu implementasi minimum GREEN; session10/foundation5cases PASS.
- [x] Actual HTTPS harness memeriksa positive actor/facility lalu manual revalidate audit503/revoke401 tanpa reload; marker dokumen sama dan logout204 PASS.

### Task2 — CI harness
**Files:** .github/workflows/verify.yml; toolchain action pinned full SHA resmi, Go1.27.5/Node26.15.0/package-lock/Chromium Playwright pinned. Dedicated browser-https job build web/dist lalu go test -race -p1 -tags=integration,browserintegration ./...; exact PG image dipull. No vendor data. Existing frontend Linux container tmpfs node_modules, bukan bind host directory install.
- [x] Review workflow dan verifikasi lokal unit/integration/browser/typecheck/build PASS; CI-equivalent Node26 frontend tmpfs exec34unit/15browser/build PASS. Konfigurasi CI bukan remote PASS; catat actual hasil setelah push.

### Task3 — penilaian penutupan/PR
**Files:** ops/c02-session-revalidation.md, specs/p1-journey/plan.md, research/requirements-traceability.csv hanya bila evidence mapping dapat diisi tanpa approval fiktif.
- [x] Review fresh context React/CI, no new runtime important defect; oracle gaps diperkuat, baseline Hooks lint/future matrix dicatat.
- [x] AC-P1-01/FR-01 mapping: primitive scoped denial/audit, session/protocol, real browser, CI job status. Pisahkan future-feature read/clinical/export scope dan produksi. Jangan parent full DONE hanya karena harness.
- [x] Commit3aac031/push feature branch berhasil. Agent tidak membuat/merge PR karena auth CLI belum ada; pengguna melaporkan membuat/menerima/merge PR dan menghapus branch. Lokal master disinkronkan fd5ebd9. [CI50718536777](https://github.com/NunoRifa/clinixera/actions/runs/50718536777) exact master attempt1 diverifikasi API2026-12-21: backend/frontend/browser-https completed success3/3, step browser+database race success. Pengguna menerima eksplisit2026-12-21 foundation C02 untuk prototipe sintetis, bukan produksi; status ACCEPTED_SYNTHETIC_FOUNDATION untuk dependency teknis saja. Full AC-P1-01/C15/release/domain approval tidak diberikan; no C03.
