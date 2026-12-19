# C02 session contract/UI Implementation Plan

> **For agentic workers:** gunakan superpowers:executing-plans. Satu child; checkbox hanya bukti aktual.

**Goal:** kontrak session BFF dan UI terpisah yang dapat diuji tanpa aktivasi auth runtime.
**Architecture:** OpenAPI 3.1 dalam JSON valid di `contracts/openapi.yaml` agar tooling stdlib dapat membaca tanpa dependency YAML baru. TypeScript checked types/parser, native fetch, React state in-memory. UI hanya path frontend `/session`; halaman health `/` tetap sama, backend tidak menambah route/wiring.
**Tech Stack:** Go testing/httptest; React19/TypeScript/Vite/Vitest/Playwright yang sudah dipin. Tidak dependency baru.
**Spec:** constitution§6/7, parent FR-01/NFR-01/04/05/06 dan T02, `c02-oidc-bff.md`; desain percakapan disetujui pengguna2026-12-19, branch baru. Bukan D03/activation approval.

## Desain disetujui

Alternatif kontrak-saja menunda manfaat UI. Pilihan pengguna: kontrak + komponen session terpisah, tanpa merombak health atau mengaktifkan auth. Branch `feat/c02-session-contract-ui`, tanpa commit/push otomatis.

GET session hanya401 berarti belum login;404 berarti route belum aktif,503/network/malformed berarti status tidak tersedia. UI berbahasa Indonesia menampilkan loading/anonymous/active/logging-out/error, link login fixed `/auth/login`, logout POST dengan X-CSRF-Token. Browser menghasilkan Origin same-origin; tidak membuat credential form/claim identity sendiri. Sukses logout204 atau401 membersihkan state, failure tidak mengklaim berhasil dan menyembunyikan session lama sampai refresh. Token provider/cookie opaque tidak dibaca JS. Session/CSRF/grants hanya state memory; tidak storage/analytics/log. Permissions backend tetap otoritatif; UI tidak membuat policy dari tuple terpisah.

Penyesuaian implementer: halaman `/session` terpisah dalam frontend yang ada; bukan pemasangan auth backend. Tidak menampilkan grant patientId/token/CSRF ke DOM; status aktif bukan bukti akses klinis. Preserve CSS/native affordances, pending action keyboard-focusable dengan aria-disabled. Timeout5detik dan AbortController, cegah double submit/stale result, cleanup unmount. Browser cases memakai route fixtures sintetis; bukan login OIDC E2E/two-process proof.

## Global Constraints
- Tidak IdP nyata, secret/PHI, deployment, migrasi, instalasi dependency atau aktivasi AUTH_CONFIG_FILE.
- Blokir aktivasi karena konflik kontrak/wiring lama tetap tercatat, tidak disahkan child ini.
- No token/session persistence browser; API request credentials same-origin/cache no-store/redirect error, no raw response/error logging.
- OpenAPI mendokumentasikan aktual status/code, headers/cookies, tuple DTO dan anonymous binding callback; default wrong-method plain405 dicatat jujur.

## Review Focus
1.404 tidak menjadi anonymous/login link;503 tidak membocorkan data lama.
2.Logout gagal/ambigu tidak menjadi sukses;401 clear,403 tidak auto retry.
3.Malformed DTO/extra provider token tidak masuk state; tuple utuh dan UUID/CSRF tervalidasi.
4.Async timeout/unmount/double action tidak mengubah session yang sudah invalid.
5.Kontrak drift antara OpenAPI, actual backend dan TS; browser testing fixture bukan live IdP acceptance.

### Task 1: Contract, client, UI terpisah
**Files:** create `contracts/openapi.yaml`, `internal/access/contract_test.go`; modify actual OIDC integration test untuk validasi DTO sukses; create `web/src/api/types.ts`, `web/src/features/access/api.ts`, `session.test.ts`, `Session.tsx`, `web/e2e/session.spec.ts`; modify `web/src/App.tsx`, CSS minimum dan parent/handoff.
**Interfaces:** `parseSession(value: unknown): SessionDTO`; `loadSession(signal: AbortSignal): Promise<SessionDTO | null>` null hanya401; `logoutSession(csrfToken: string, signal: AbortSignal): Promise<void>`204/401 sukses, lainnya typed safe error. `SessionPanel()` React component.
- [x] Tulis contract assertion + parser/client/browser tests dahulu. RED harus assertion perilaku; stub/file compile sementara hanya persiapan.
- [x] OpenAPI schemas/status/headers berlandaskan actual handler; Go stdlib schema subset test untuk actual response fields/types/formats/extra fields, bukan pencarian teks source. JSON-in-YAML valid OpenAPI, metadata version3.1.0.
- [x] Minimum parser rejects missing/unknown/noncanonical refs/CSRF/bad grants/provider fields. Fetch no persistence/manual bearer. Vitest fixtures test401/404/503/redirect/malformed/204/logout403.
- [x] Komponen memakai API helper dan state5s, explicit preview route, no existing health changes. Playwright keyboard/anonymous/active/logout, duplicate/timeout/error/redaction, mobile layout.
- [x] Go unit/full disposable integration, frontend unit/typecheck/build/browser, review. Tooling runner/download perlu izin jika artefak belum tersedia. No commit otomatis.

## Handoff
Catat requirement/file/perintah/exit code dan batas tes di `ops/c02-session-ui.md`; parent C02 tetap parsial. Tidak mengklaim successful HTTPS IdP browser atau produksi dari mocked UI.
