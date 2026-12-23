# P1 synthetic journey Implementation Plan

> **For agentic workers:** gunakan superpowers:executing-plans atau superpowers:subagent-driven-development hanya setelah permintaan implementasi. Checkbox mencatat bukti aktual, bukan estimasi.

**Goal:** petakan 16 AC-P1 dan 7 AC-SYN ke child task, file dan tes tanpa mengimplementasikan aplikasi.

**Architecture:** Go modular monolith, same-origin BFF/API; satu pgx.Tx untuk aksi domain/audit/receipt/outbox. Harness sintetis adalah build/entry point terpisah, bukan mode unsafe pada binary normal. PostgreSQL otoritatif, Redis best-effort.

**Tech Stack:** Go net/http, pgx/v5, decimal, UUID, React 19/TypeScript, PostgreSQL, Redis; versi exact menunggu C00, tidak menyalin angka versi baseline tanpa verifikasi resmi/compatibility.

**Spec:** [mini-spec v0.2](spec.md), [parent spec](../spec.md), [constitution](../constitution.md), [program plan](../plan.md).

Status: **PROPOSED mapping / NOT STARTED**. Permintaan pengguna hanya dokumen. Seluruh path implementasi relatif `D:/Nuno/clinixera`, bukan folder specs. Semua file aplikasi/tes di bawah **target yang akan dibuat**, bukan klaim sudah ada. Owner teknis: pengguna; approval domain/produksi belum tersedia. Perencanaan ini tidak menutup T01/G0.

## Global Constraints

- Tidak scaffold, install, menjalankan DB/vendor/produksi, commit atau push pada pekerjaan pemetaan ini. Tidak mengubah legacy atau perubahan pengguna.
- Synthetic/disposable saja. Harness memverifikasi flag + DB identity/marker + endpoint allowlist + dataset membership. Tidak ada jalur import PHI; environment flag saja bukan authorization.
- Runtime normal tidak memuat wiring/policy synthetic harness; clinical unavailable tetap memblokir sign/approval. Structure passed source synthetic_stub berbeda dari clinical unavailable, tidak digabung menjadi aman.
- Fixture exact dari mini-spec: stok10, dispense3, saldo7, konsultasi75000, item15000, invoice/payment90000. Nilai decimal string, tidak melalui float. Instruksi fiktif SYN-01 bukan terapi.
- Aktor/facility/provenance dari server; deny-by-default, CSRF, read audit durable/no-store, version/ETag dan replay mengikuti parent. Satu developer menjalankan akun berbeda, bukan satu superuser E2E.
- Consultation source key `(encounterId, consultation)`; tariff version snapshot. Charge reversal asli/kompensasi tidak billable. Serialize allocation/reversal dengan lock charge yang sama.
- Tidak menambah policy rumah sakit. Unknown domain/operasional tetap blocked. Fixture/release teknis bukan approval klinis/keuangan/legal.
- Satu unit perubahan: tes → run RED karena assertion perilaku, bukan environment/tool hilang → minimum implementasi → GREEN/regression → review. Perintah target baru berlaku setelah C00/C01/tooling/file tersedia. Tidak ada commit otomatis.

## Review Focus

1. Build normal tersisipi simulator atau client memilih provenance: C07/C08, AC-SYN-01-03/04/07.
2. Retry response hilang dengan ETag lama, permission dicabut atau key baru target sama: C03/C11/C12, AC-P1-07/09/10 dan AC-SYN-01-05.
3. Reversal dan invoice allocation berlomba, atau tarif baru menimbulkan konsultasi kedua: C10/C11, AC-P1-08/11.
4. Clinical unavailable tersembunyi oleh structure passed, UI/document/replay: C07/C08/C13/C15, AC-SYN-01-02/06.
5. Tes tampak hijau karena signed order/payment di-seed atau service wajib silently skipped: C01/C15, AC-P1-16 dan AC-SYN-01-05.

## 1. Dependency dan status ready

| Child | Parent | Bergantung pada | Deliverable |
|---|---|---|---|
| C00 | T01/T00 | Izin lookup resmi; smoke/install perlu izin terpisah | Compatibility record dan gate precision; **belum verified** |
| C01 | T00 | C00 lolos + izin implementasi | Lifecycle, contract skeleton yang digunakan, disposable tooling |
| C02 | T02 | C01 | OIDC/session/policy + audit |
| C03 | T03 | C02 | Command receipt, version, atomicity/outbox storage |
| C04 | T04 | C03 | Master fixture dan pasien |
| C05 | T05 | C04 | Encounter, jadwal/slot/ticket, projection |
| C06 | T06 | C05 | Note/sign/addendum dan allergy lifecycle |
| C07 | SYN-01 | C06 | Harness boundary/fixture evaluator dan isolasi build |
| C08 | T07 | C07 | Prescription normal fail-closed dan synthetic sign |
| C09 | T10 | C04/C03 | Receipt/adjustment ledger dan saldo |
| C10 | T09 | C05/C03 | Charge, invoice/finalize dan allocation |
| C11 | T08 | C08/C09/C10 | Dispense/review/approve/reverse, billing integration |
| C12 | T09 | C11 | Cash/payment/reversal journey |
| C13 | T11/T12 | C12; local dispatcher child T11 + renderer spike | Report job/dataset/download dan watermark |
| C14 | T14/T17 | C11/C12/C13; worker/outbox dan Redis child contracts | Failure/recovery/restore + Redis fallback |
| C15 | T14 | C01–C14 | UI journeys, regression dan bukti gate teknis |

C09 dapat dikerjakan sebelum C08; **C10 mendahului C11**, tidak membuat cycle dispensing/billing. C10 menguji invoice dengan charge fixture untuk isolasi; integrasi charge hasil dispense baru dituntaskan C11/C12. C05 future dependency cancel guard ditutup C11/C12 sebelum C15; bukan klaim tuntas sejak model dependent belum ada.

Parent T11/T12/T17 tetap wajib child spesifik (lease/order/fencing, renderer/license, bounded Redis fallback); tabel ini tidak mengganti kontrak rinci parent atau menganggapnya selesai. Tidak ada vendor calls; worker sink lokal hanya stub berlabel. T13 cross-engine/migrasi nyata bukan dependency gate teknis sintetis ini; AC-P1-14 hanya restore disposable, bukan migrasi/rollback produksi.

**Belum READY untuk implementasi:** C00 compatibility/precision belum lolos, izin implementasi belum ada, API/DTO lengkap belum ditulis sebagai OpenAPI. Mapping ini menentukan pemilik/file/tes; DTO/request response tiap command dari mini-spec §4–6 harus dibakukan di contracts/openapi.yaml pada child terkait, bukan diganti tebakan implementer. C00 adalah langkah discovery berikut yang dapat diusulkan, bukan perintah menjalankannya sekarang.

## 2. Matriks AC → child → file → tes

Satu row per AC; semua assertions di mini-spec dipertahankan. Kolom tes menyebut top-level test dan subtest tambahan; seluruhnya NOT RUN. Secondary file penting ditulis eksplisit, bukan disembunyikan dalam satu test bernama besar.

| AC | Child pemilik / pengujian lanjutan | File tes exact dan simbol |
|---|---|---|
| AC-P1-01 | C02 + C15 | `internal/access/p1_access_test.go::TestP1AccessAndReadAudit` |
| AC-P1-02 | C04 | `internal/patients/p1_patient_test.go::TestP1PatientIdentity` |
| AC-P1-03 | C05 | `internal/encounters/p1_encounter_test.go::TestP1RegistrationReplayAndCapacity` |
| AC-P1-04 | C06 + C15 | `internal/clinical/p1_clinical_test.go::TestP1NoteAllergyHistory`; `web/e2e/p1-clinical.spec.ts::NetworkFailureDoesNotShowSaved` |
| AC-P1-05 | C08 | `internal/medication/p1_prescription_test.go::TestP1PrescriptionBoundary` |
| AC-P1-06 | C09 | `internal/inventory/p1_receipt_test.go::TestP1ReceiptTen` |
| AC-P1-07 | C11 | `internal/medication/p1_dispense_test.go::TestP1DispenseAtomic` |
| AC-P1-08 | C10 + C11 | `internal/billing/p1_invoice_test.go::TestP1InvoiceSnapshot` |
| AC-P1-09 | C12 | `internal/payments/p1_payment_test.go::TestP1CashReplayAndRace` |
| AC-P1-10 | C12 | `internal/payments/p1_payment_test.go::TestP1PaymentReversal` |
| AC-P1-11 | C11 | `internal/medication/p1_dispense_test.go::TestP1UnbilledDispenseReversal` |
| AC-P1-12 | C13 | `internal/reporting/p1_report_test.go::TestP1Documents` |
| AC-P1-13 | C14 + C15 | `internal/recovery/p1_recovery_test.go::TestP1FailureRecovery`; `web/e2e/p1-clinical.spec.ts::DependencyFailureDoesNotShowSaved` |
| AC-P1-14 | C14 | `internal/recovery/p1_restore_test.go::TestP1DisposableRestore` |
| AC-P1-15 | C15 | `web/e2e/p1-accessibility.spec.ts::P1KeyboardJourney` |
| AC-P1-16 | C15 | `web/e2e/p1-journey.spec.ts::P1PrescriptionCashJourney` |
| AC-SYN-01-01 | C07 | `internal/testsupport/synthetic/order_test.go::TestSyntheticOrderStructure` |
| AC-SYN-01-02 | C07 + C08/C13/C15 | `internal/testsupport/synthetic/evidence_test.go::TestSeparateSyntheticAndClinicalEvidence`; `internal/reporting/p1_report_test.go::TestP1Documents/SyntheticEvidence`; `web/e2e/p1-journey.spec.ts::SyntheticEvidenceRemainsUnavailable` |
| AC-SYN-01-03 | C07 | `internal/testsupport/synthetic/guard_test.go::TestSyntheticHarnessIsolation` |
| AC-SYN-01-04 | C08 | `internal/medication/p1_prescription_test.go::TestNormalRuntimeRejectsSyntheticOrder` |
| AC-SYN-01-05 | C11 + C15 | `internal/testsupport/synthetic/journey_test.go::TestSyntheticSignDispenseReplay`; `web/e2e/p1-journey.spec.ts::P1PrescriptionCashJourney` |
| AC-SYN-01-06 | C08 + C11 | `internal/testsupport/synthetic/failure_test.go::TestSyntheticEvaluatorFailureClosed` |
| AC-SYN-01-07 | C07 + C15 | `internal/app/build_boundary_test.go::TestNormalBuildExcludesHarness` |

23 row ini ditambahkan ke [traceability](../../research/requirements-traceability.csv) dengan `release=unassigned`, `disposition=included` hanya kandidat scope teknis, owner `USER_TECHNICAL`, evidence/approval kosong. Acceptance desain di spec bukan release approval. 93 row parent tidak diberi status accepted karena child terpetakan. Detailed evidence hanya diisi setelah actual run. Tag/build deps unfinished tetap BLOCKED.

## 3. Konvensi file dan interface

Seluruh path berikut **proposed layout**, bukan file yang sudah dibuat. Tidak membuat package kosong. Handler/service/query/model digabung per feature bila kecil; nama file di bawah menunjuk tempat tanggung jawab nyata, bukan alasan scaffold semuanya sekaligus.

- Setiap child C02–C13 memperbarui `contracts/openapi.yaml` dan `web/src/api/types.ts` untuk route/DTO-nya; type money/quantity adalah string. Unknown fields actor/facility/provenance ditolak pada trust boundary.
- Handler Go: `(http.ResponseWriter, *http.Request)`; business mutations menerima `context.Context, pgx.Tx`, actor/facility server-derived, input DTO, error explicit. Domain type UUID, decimal.Decimal, version int64. Types mengikuti schema child sebelum implementation ready, bukan placeholder `any`.
- Refinement signature parent CONFIRMED2026-12-21: `command.NewExecutor(pool,keys,activeKey)` lalu `(*Executor).Execute(ctx,scope,key,request,authorize,action)`; signature typed lengkap pada parent T03/[C03a](c03-atomic-receipts.md). authorize membaca current scope/grants sebelum receipt dan sesudah claim wait; action memakai tx yang sama, tidak commit anak.
- `audit.Append(ctx context.Context, tx pgx.Tx, entry Entry) error`; `audit.RecordRead(ctx context.Context, entry ReadEntry) error` commit pendek sebelum data dilepas; actor tidak dari body.
- Kontrak internal lintas C09/C10/C11: `inventory.Apply(ctx context.Context, tx pgx.Tx, change StockChange) error`; `billing.AppendCharge(ctx context.Context, tx pgx.Tx, input ChargeInput) (uuid.UUID, error)`. StockChange mencakup source-action/item/location/batch/expiry, base quantity decimal/reason; ChargeInput source-action/encounter/group, tariff snapshot, quantity/share/currency. Isi exact typed struct dibakukan schema/mini-spec child, bukan generic map.
- `(*medication.Service).ApproveDispense(ctx context.Context, tx pgx.Tx, id uuid.UUID, expectedVersion int64) (DispenseDTO, error)` memakai kontrak di atas; reversal memakai lock charge yang juga dipakai invoice allocation.
- Harness-only layout `cmd/synthetic/main.go`, `internal/testsupport/synthetic/*.go` semuanya build constraint `synthetic`. Tests package synthetic juga `synthetic`; DB cases tambahan `integration`. Normal cmd/simrs hanya mengimpor app/domain/platform, **tidak mengimpor testsupport/synthetic**. Bounded server test-only entry membuat app dengan adapter/kebijakan simulasi; shared domain tidak mengimpor paket harness.
- Titik extension minimum `medication.TransitionPolicy.Check(ctx context.Context, input TransitionInput) (TransitionEvidence, error)`; normal concrete policy fail-closed pada clinical unavailable, synthetic implementation hanya di paket harness. Interface beralasan dua implementasi beda trust boundary; tidak membuat plugin registry/env-selected policy. Evidence punya dua entry hasil §3 spec; policy mengambil identity/provenance authoritative, bukan client assertion. `TransitionInput` mencakup command/resource ID/version dan konteks server, bukan bool allowUnsafe.
- Synthetic guard: `synthetic.VerifyDataset(ctx context.Context, pool *pgxpool.Pool, allowedEndpoints []string) error`, verifikasi marker/flag/server identity/endpoint/dataset membership sebelum write; tidak menaruh secret connection string di argumen CLI/log. Client tidak dapat mengganti daftar endpoint/dataset.

## 4. Child tasks dan assertions

Tiap child implementation wajib empat langkah berikut: **(1)** tulis tes bernama di bawah beserta semua subcase; **(2)** jalankan command target dan buktikan RED pada assertion perilaku (compile/tool/service hilang tidak cukup); **(3)** implementasi minimum dan contract/migration terkait; **(4)** ulang command GREEN + regression dependensi dan update evidence. Review code/security/healthcare terkait sebelum mengklaim selesai. Tidak commit kecuali diminta. SQL memakai satu numbered migration berikutnya; nama exact di bawah merupakan proposed numbering yang harus dicek ulang bila sesi lain menambah migration.

### C00 — Compatibility dan precision sebelum bootstrap

**Files:** `research/p1-compatibility.md` (buat hanya saat task diotorisasi), `research/decisions.md` (D02), `specs/p1-journey/plan.md` status. Tanpa AC bisnis dianggap lulus.

**Status C00:** lookup dokumen parsial pada branch `docs/p1-compatibility`; [matrix sumber/kandidat/blocker](../../research/p1-compatibility.md) tersedia. Full C00 belum lolos; pengguna menerima compatibility gate terbatas untuk mulai C01 awal tanpa persistence bisnis/reset, dengan gap ownership/numeric/auth/worker tetap gated pada child terkait. Detail C01 dan handoff di bawah. [Run smoke terbaru](../../research/c00-smoke-results.md) parsial: enam backend tests normal/race serial PASS, Redis TLS/ACL/TTL serta restart terpisah PASS, vet/module verify PASS. Root cause gosu missing fixed lewat official entrypoint; expected SQLSTATE/x509/error-prefix assertions diperkuat. Follow-up2026-12-16 OIDC lokal/race, goose up/down/up, typed persisted values, govulncheck (no vulnerabilities found), frontend typecheck/build/Vitest1 PASS. Node image gagal OS deps, lalu official MCR Playwright1.66.0 runner setelah izin explicit berhasil LocalPageSmoke1 PASS (heading/decimal/counter); ownership/full numeric/error-cause coverage masih gap. Frontend unit bukan actual-page test. Resource run/secret dibersihkan. Kandidat belum dipromosikan sebagai pin aplikasi. Konflik metadata pgx/TypeScript dijelaskan oleh Go tags versus GitHub Release objects dan source-root versus npm published package; kandidat app pgx5.13.0, TS7.0.2. Desain precision/codec prototipe diterima pengguna, belum diuji. Pilihan lisensi Redis-dev diterima: AGPLv3 tanpa modifikasi, proses terpisah, lokal/sintetis P1 saja; distribusi/produksi perlu review ulang. Verifikasi artefak/notices/graph dan seluruh smoke tetap terbuka.

- [x] Catat lookup resmi awal, range requirement, lisensi yang terlihat dan konflik sumber; scope dokumentasi saja, tanpa kirim metadata privat atau install/service.
- [x] Jelaskan konflik metadata pgx/TypeScript melalui registry/npm, Go proxy dan GitHub tag/release JSON; catat HTTP404/commit/SRI metadata tanpa mengklaim artefak diverifikasi.
- [x] Catat pilihan pengguna AGPLv3 untuk Redis tanpa modifikasi, proses/container terpisah khusus development/test lokal P1 sintetis; bukan lisensi source Clinixera atau izin install/legal clearance produksi. Review ulang sebelum modifikasi/distribusi/bundling/deployment rumah sakit/SaaS/pihak ketiga.
- [ ] Verifikasi exact artefak/notices/dependency license graph/build dan tooling yang belum lengkap; jangan menganggap seluruh stack verified atau production compliant dari keputusan Redis-dev.
- [x] Catat persetujuan desain [precision/codec prototipe](../../research/p1-compatibility.md#5-kontrak-precision-dan-codec-prototipe--confirmed-desain-teknis): numeric tanpa typmod + finite/range/scale CHECK, uang16integer/4scale, quantity14integer/6scale, pgx text cast numeric/scan text, input string ketat, fixedscale output/fingerprint. Excess input scale ditolak termasuk tambahan nol; bukan D02/D05 operasional resolved.
- [ ] Buat/implementasikan constraint dan codec setelah izin terpisah, lalu buktikan COMP-03/04: max/overflow/scale, nonfinite, null/tanda per field, roundtrip, canonical replay, arithmetic tanpa rounding dan rejection division tanpa policy. Belum ada smoke/test lulus.
- [x] Susun [scope smoke disposable C00](c00-smoke-plan.md): file/workspace terpisah, download/service/guard/cleanup/anggaran dan SMK-00–08. Usulan membedakan compatibility probes dari full BFF/worker/SSE/normal SYN acceptance C02–C15 untuk menghindari dependency cycle; belum diterima/dijalankan.
- [ ] Dapatkan persetujuan scope/gate minimum dan pelaksanaan A–D; lalu verifikasi actual smoke. Tidak menandai C00 lolos dari dokumen; instalasi Docker/WSL/host, perubahan versi besar atau scope tambahan meminta izin tersendiri.

### C01 — Foundation dan disposable harness utilities (T00)

**Status2026-12-16:** pengguna menerima gate C00 terbatas untuk foundation dan secara eksplisit meminta implementasi di master kali ini; full C00/G0/P1 tidak dianggap lulus. Backend entry point/HTTP lifecycle/health/pool dibuat dengan red→green; final16 tests/race, vet/build/module verify PASS setelah dua temuan review diperbaiki. [Handoff](../../ops/c01-progress.md). Frontend health draft selesai scope awal:4 unit/build/5 browser cases PASS termasuk backend actual; disposable guard+scoped PostgreSQL integration lokal selesai, cleanup lost-response diperbaiki red→green, workflow CI dibuat ([guard/CI handoff](../../ops/c01-guard-ci.md)). Actual integration hanya fresh fixture milik helper; tidak ada write/reset DB pengguna/legacy. Remote GitHub Actions/clean-checkout belum dijalankan, tidak disebut CI green. C01 awal IN PROGRESS, bukan parent T00 DONE.

**Files:** `go.mod`, `go.sum`, `cmd/simrs/main.go`, `internal/app/server.go`, `internal/app/server_test.go`, `internal/platform/postgres/pool.go`, `internal/testsupport/disposable/guard.go`, `internal/testsupport/disposable/guard_test.go`, `web/package.json`, `web/package-lock.json`, `web/tsconfig.json`, `web/vite.config.ts`, `web/playwright.config.ts`, `.github/workflows/verify.yml`, `ops/development.md`.

**Interface:** parent app.NewHandler/Run; disposable.Start(ctx) memiliki fresh container sendiri dan menghasilkan Database private ownership. Database.Verify(ctx,allowlist)/WithTx(ctx,action) memeriksa actual container binding/label/ID+DB marker sebelum callback write. Pool/DSN arbitrary tidak diterima, bukan production bypass. Pool aplikasi hanya bounded/health, belum schema business. Ini memperketat signature usulan pool-caller karena pool/marker saja tidak membuktikan ownership.

- [ ] RED→GREEN `TestLiveWithoutDatabase` 200, `TestReadyWithoutDatabase` 503, worker shutdown bounded, request size ditolak, SSE route timeout tidak terputus global; `TestDisposableGuard` menolak flag/marker saja, endpoint salah dan DB service hilang tanpa silently skip.
- [x] Target lokal unit/guard integration, vet/build/modules dan race Linux unit PASS; frontend build/4unit/5browser PASS. Independent fixture guard mencakup flag/ownership/binding/marker denial dan scoped cleanup. Tidak menerima caller DB/legacy.
- [x] Workflow CI pinned actions/toolchains/images dibuat dengan least privilege dan kategori wajib fail bukan silently skip.
- [ ] Jalankan remote CI/clean-checkout setelah commit/push diotorisasi; pipeline green belum dibuktikan. Actual SSE streaming route belum ada, config test tidak disebut streaming acceptance.

### C02 — Akses dan audit (T02; AC-P1-01)

**Status:** IN PROGRESS, master sesuai otorisasi task. Child [C02a policy/read-audit](c02-access-audit.md) dibuat; unit/PG disposable integration dan Linux race/vet/build/module verify PASS, dua security findings diperbaiki red→green. [Handoff](../../ops/c02-progress.md). Primitive belum wired patient routes, tidak ada fake login; child [C02b sesi](c02-session.md) membuat PostgreSQL hashedID/AEAD token/expiry/revoke/rotate, cookie/CSRF primitives dan integration parallel rotation PASS ([handoff](../../ops/c02b-session.md)). Child [C02c BFF](c02-oidc-bff.md) reusable routes/verified local issuer dibuat; initial PG integration PASS, review menemukan Cartesian grant/disabled-principal logout dan keduanya red→green unit diperbaiki. Update2026-12-17 integration sesudah fixes dan Linux unit/race/vet/build/module verify diulang PASS setelah Docker aktif ([handoff](../../ops/c02c-bff.md)); bukan klaim DB integration race/remote CI; Update2026-12-18 resume: source tail sesi lama sudah punya protected-file config + opt-in cmd auth/TLS wiring, default tanpa auth config tetap health-only; belum runtime acceptance. Child budget global per proses login20/callback60 per menit dan lazy cleanup100 expired flows/login diimplementasikan RED→GREEN; HIGH HEAD bypass hasil review diperbaiki RED→GREEN dengan405. Unit/seluruh disposable PG integration/vet/build/modules host PASS; host race terblokir CGO0, Linux unit race/vet/build/modules resmi Go1.27.5 PASS. Ini bukan DB integration race. Kontrak larangan activation/wiring C02c§12/19 versus source opt-in wiring sesi sebelumnya masih konflik status; blocker aktivasi, tidak disahkan diam-diam. Child berikut audit-failure HTTP+DB login/session/logout menambah regresi yang langsung GREEN pada baseline: failed audit503 tanpa data/cookie, login/logout rollback, single-use flow dan recovery audit tepat sekali; host unit/full integration/vet-tagged/build/modules PASS, lihat handoff untuk review/race. Child startup config/TLS menambah tes7prerequisite/config/malformed cert dan menemukan app.Run auth dapat plaintext; guard host RED→GREEN diperketat, host unit/full integration/vet/build/modules PASS; detail race/review di handoff. Child app-role fixture memakai actual login non-owner terpisah untuk seluruh BFF, minimal column grants dan27 denial SQLSTATE42501 PASS; host unit/full integration/vet/build/modules PASS, review tidak ada CRITICAL/HIGH, oracle ACL efektif audit diperkuat dan final seluruh regresi host PASS; minor database-owner assertion tercatat handoff. Bukan provisioning/grant produksi/row isolation. Update2026-12-19 child [session contract/UI](c02-session-ui.md) pada branch feat/c02-session-contract-ui: OpenAPI3.1 DTO/routes dan checked TS/native fetch + frontend/session terpisah, unit34/browser12/build PASS; Go unit/full PG integration/vet/modules PASS dan actual DTO diuji schema subset. [Handoff](../../ops/c02-session-ui.md). Bukan actual IdP/browser acceptance atau full OpenAPI validator. Child HTTPS lokal dua listener/store/koneksi app-role terpisah menambah callback concurrent one-success dan shared-session/revocation;3targeted/full integration PASS, [handoff](../../ops/c02-https-instances.md). Satu proses, dua port loopback, bukan browser same-origin proxy/dua proses. Update2026-12-20 [child browser HTTPS](c02-browser-https.md) dengan izin fixture test-only disetujui pengguna: UI build aktual/issuer sintetis/callback/session/logout real Chromium lewat gateway same-origin dan2BFF app-role pool, audit503/CSRF403/revoke401/logout204/privacy oracle PASS; final Go unit/integration+browser/vet/build/modules+frontend34/build PASS. [Penilaian gap](../../ops/c02-browser-https.md): active-session tanpa reload/CI harness/two-process deployment/D03 produksi masih OPEN; C03 tidak dibuka oleh run ini. Update2026-12-21 [revalidation/CI/closure](c02-session-revalidation.md) branch feat/c02-session-revalidation: manual/focus/visible revalidasi membuang DTO tanpa reload, actual HTTPS audit503/revoke401 marker dokumen sama PASS; whole15browser/frontend34/build serta Go integration+browser/vet/modules lokal PASS. Evidence remote diperbarui2026-12-21: master fd5ebd9/run[50718536777](https://github.com/NunoRifa/clinixera/actions/runs/50718536777) attempt1 backend/frontend/browser-https completed success3/3, termasuk step HTTPS browser+database race setelah build UI pinned. [Penilaian penutupan](../../ops/c02-session-revalidation.md): scope foundation sintetis ACCEPTED_SYNTHETIC_FOUNDATION, blocker CI ditutup; pengguna menerima eksplisit2026-12-21 “foundation C02 untuk prototipe sintetis, bukan produksi”. Dependency teknis foundation C02 ditutup; future resource/C15 dan produksi tetap gate, bukan seluruh T02/FR-01 release DONE. C03 tidak dimulai/diotorisasi oleh penerimaan ini. Tidak mengklaim seluruh FR-01/T02/AC-P1-01 release accepted.

**Files:** `internal/access/oidc.go`, `internal/access/session.go`, `internal/access/policy.go`, `internal/access/handler.go`, `internal/access/p1_access_test.go`, `internal/audit/audit.go`, `migrations/00001_access_audit.sql`, `web/src/features/access/Session.tsx`.

**Interface:** parent audit signatures §3; SessionStore authoritative PostgreSQL, normal auth memakai OIDC test issuer lokal dalam tes, bukan bypass login. Role/action/scope fixture mini-spec §4.

- [ ] RED→GREEN `TestP1AccessAndReadAudit`: 401/403/404 sesuai scope, forged actor ditolak, admin tidak sign, no-store, read-audit failure503 tanpa body; subtests CSRF/state/nonce/issuer/audience, session revoke antar instance, redaction.
- [ ] Target: `go test -tags=integration ./internal/access ./internal/audit`; unit issuer/policy stub `go test ./internal/access ./internal/audit`. DB durable audit tidak dibuktikan unit saja.

### C03 — Atomic command, ETag dan outbox storage (T03)

**Files:** `internal/platform/command/executor.go`, `request.go`, unit/integration/recovery/upgrade tests co-located; `internal/integrations/outbox.go`, `migrations/00004_command_receipts.sql`, `00005_command_origin_version.sql` (00002 dipakai sesi).

**Status2026-12-21:** C03a lokal implemented/verified pada branch feat/c03a-atomic-receipts, tanpa commit/push. Receipt encrypted/replay, domain+audit+reference-only outbox atomic, concurrent key once, authorization after claim wait serta non-owner SQL invariant tests PASS; final unit/full PG integration/vet/build/modules PASS, Linux unit race kategori unit PASS (bukan DBintegration race). Satu transient Docker cleanup failure kemudian targeted/full rerun PASS, dicatat [handoff](../../ops/c03a-atomic-receipts.md). C03/T03 belum selesai; no HTTP business wiring atau production approval. Update2026-12-22 C03a+b committed5235a5a dan merged master984e3a2 via PR#2; CI[50760130383](https://github.com/NunoRifa/clinixera/actions/runs/50760130383) API verified3/3success. [C03c hardening](c03-verification-hardening.md) pada branch yang sama (di-fast-forward mergedmaster) menutup lokal tiga gap fault atomiccounts/non-owner read-only recovery/populated upgrade; full unit/integration/vet/build/modules PASS, review no CRITICAL/HIGH/MEDIUM. [Handoff/assessment](../../ops/c03c-verification-hardening.md). Belum commit/push/CI C03c atau penerimaan teknis C03; no C04.

**Interface:** refinement parent Executor/keyring + authorize callback disetujui pengguna2026-12-21, lihat [C03a atomic receipts](c03-atomic-receipts.md). Branch feat/c03a-atomic-receipts; migration berikutnya00004 (00002 sudah sesi), receipt/replay/atomic audit+reference-only outbox dahulu. C03b [request/recovery](c03-request-recovery.md) menyusul pada branch sama: Request constructor, origin IfMatch terpisah/ETag, bounded knownrollback retry dan genericcommit receiptproof telah diuji lokal; review/final evidence lihat [handoff](../../ops/c03b-request-recovery.md). C03 tetap belum accepted/wired bisnis sampai assessment seluruh gate; belum dispatcher vendor.

- [ ] RED→GREEN parent tests `TestSameKeyReplays`, `TestSameKeyDifferentBody409`, `TestSameKeyDifferentTarget409`, `TestRevokedPermissionBlocksReplay`, `TestCommittedRetryWithOldETagReplays`, `TestConcurrentKeyCommitsOnce`, `TestRollbackClearsAllWrites`, `TestStaleETag412`, `TestMissingETag428`, `TestCancellationRollsBack`, `TestAmbiguousCommitReconcilesReceipt`.
- [ ] Assert satu domain/audit/outbox/receipt pada commit, nol pada rollback; ambiguous outcome dicari lewat receipt koneksi baru, bukan blind retry. Target: `go test -tags=integration ./internal/platform/command`.

### C04 — Master fixture dan identitas (T04; AC-P1-02)

**Files:** `internal/masterdata/service.go`, `internal/masterdata/p1_master_test.go`, `internal/patients/service.go`, `internal/patients/handler.go`, `internal/patients/p1_patient_test.go`, `migrations/00003_master_patients.sql`, `web/src/features/patients/PatientSearch.tsx`, `web/src/features/patients/PatientForm.tsx`.

**Interface:** Patient Create/PATCH/search mini-spec; allergy-assessment awal unknown/version dibuat bersama patient; DTO server UUID/MRN/ETag. Master reference minimum saja, tidak menambah policy clinical.

- [ ] RED→GREEN `TestP1PatientIdentity`: NIK kosong, unique MRN/leading zero, same name tidak merge, stale412; `TestP1MasterExactValues`: decimal roundtrip exact, date-only tanpa pergeseran, item inactive dan invalid factor ditolak.
- [ ] Target: `go test -tags=integration ./internal/patients ./internal/masterdata`. Real merge/terminologi/legacy import tetap parent gap, bukan dilabeli selesai.

### C05 — Encounter, kapasitas dan projection (T05; AC-P1-03)

**Files:** `internal/encounters/service.go`, `internal/encounters/handler.go`, `internal/encounters/p1_encounter_test.go`, `internal/queueing/handler.go`, `internal/queueing/projection.go`, `migrations/00004_encounters_queue.sql`, `web/src/features/encounters/RegistrationForm.tsx`, `web/src/features/queueing/QueueDisplay.tsx`.

**Interface:** mini-spec Encounter POST/start/complete/cancel, queue snapshot/SSE; ticket/cursor PostgreSQL. Cancel guard future invoice/dispense closed C11/C12.

- [ ] RED→GREEN `TestP1RegistrationReplayAndCapacity`: satu slot dua koneksi satu keberhasilan, key sama satu ticket, gagal tanpa orphan, display tanpa nama/NIK/MRN, patient/facility scope checked, cursor reconnect/reset.
- [ ] Target: `go test -tags=integration ./internal/encounters ./internal/queueing`.

### C06 — Note, alergi dan sign history (T06; AC-P1-04)

**Files:** `internal/clinical/service.go`, `internal/clinical/handler.go`, `internal/clinical/allergy.go`, `internal/clinical/p1_clinical_test.go`, `migrations/00005_clinical.sql`, `web/src/features/clinical/EncounterWorkspace.tsx`, `web/src/features/clinical/NoteEditor.tsx`.

**Interface:** note/allergy endpoints mini-spec, actor/time authoritative; addendum metadata version naik tanpa ubah signed bytes. Ini note sign, bukan obat safety policy.

- [ ] RED→GREEN `TestP1NoteAllergyHistory`: mismatch ditolak, tri-state permission/history/stale412, concurrent single-entry satu, sign replay satu, immutable dan addendum reason. UI failure assertion dipenuhi C15, belum complete seluruh AC sebelum itu.
- [ ] Target: `go test -tags=integration ./internal/clinical`; future UI `NetworkFailureDoesNotShowSaved` C15.

### C07 — SYN-01 evaluator, guard dan build boundary

**Files:** `cmd/synthetic/main.go`, `internal/testsupport/synthetic/guard.go`, `internal/testsupport/synthetic/order.go`, `internal/testsupport/synthetic/policy.go`, `internal/testsupport/synthetic/guard_test.go`, `internal/testsupport/synthetic/order_test.go`, `internal/testsupport/synthetic/evidence_test.go`, `internal/app/build_boundary_test.go`, `internal/medication/policy.go`.

**Interface:** TransitionPolicy/VerifyDataset §3; synthetic-only files tag synthetic, normal concrete policy no simulator. Harness entry calls shared app wiring, domain tidak import harness. Marker/dataset/provenance schema dibuat dalam disposable fixture setup milik harness, bukan production grant.

- [ ] RED→GREEN `TestSyntheticOrderStructure`: exact dose1 UNIT_INSTRUKSI_UJI, quantity3 UNIT_UJI, kode nonterapi; hilang unit/kode salah ditolak, tidak ada konversi mg/ml.
- [ ] `TestSeparateSyntheticAndClinicalEvidence`: structure passed synthetic_stub + clinical unavailable dua entry; clinical source tetap clinical_source_unconfigured. Document/UI assertions baru complete C13/C15.
- [ ] `TestSyntheticHarnessIsolation`: kombinasi flag/marker/allowlist/dataset harus lengkap, client evidence/provenance ditolak. Target: `go test -tags=synthetic,integration ./internal/testsupport/synthetic`.
- [ ] `TestNormalBuildExcludesHarness`: build normal tanpa tag; jalankan `go list -deps ./cmd/simrs`, inspect graph tidak mengandung cmd/synthetic atau testsupport/synthetic, build artifact/probe tidak memiliki jalur simulator. Cek graph/negative runtime keduanya, bukan string-scan binary saja. Target: `go test ./internal/app -run '^TestNormalBuildExcludesHarness$'`; `go build ./cmd/simrs`; `go build -tags=synthetic ./cmd/synthetic`. Simulator test-only build bukan artifact deploy.

### C08 — Prescription draft/sign, normal denial (T07; AC-P1-05, SYN-04/06)

**Files:** `internal/medication/prescription.go`, `internal/medication/prescription_service.go`, `internal/medication/handler.go`, `internal/medication/p1_prescription_test.go`, `internal/testsupport/synthetic/failure_test.go`, `migrations/00006_prescriptions.sql`, `web/src/features/medication/PrescriptionEditor.tsx`.

**Interface:** service memakai TransitionPolicy.Check dari C07; evidence/provenance berasal authoritative wiring/dataset, bukan DTO body. Sign normal no override clinical unavailable; synthetic sign tercatat simulasi.

- [ ] RED→GREEN `TestP1PrescriptionBoundary` inactive/unit missing400, forged evidence ditolak; `TestNormalRuntimeRejectsSyntheticOrder` dengan shared disposable DB harness memastikan normal menolak resource sintetis, clinical unavailable409.
- [ ] `TestSyntheticEvaluatorFailureClosed` error/timeout/hilang evidence/mismatch: no signed/approved writes, no audit/receipt sukses parsial. Tahap dispense subcase diperluas C11, bukan seluruh test dianggap selesai di C08.
- [ ] Target normal: `go test -tags=integration ./internal/medication`; harness: `go test -tags=synthetic,integration ./internal/testsupport/synthetic`.

### C09 — Stok receipt/ledger (T10; AC-P1-06)

**Files:** `internal/inventory/receipt.go`, `internal/inventory/ledger.go`, `internal/inventory/service.go`, `internal/inventory/handler.go`, `internal/inventory/p1_receipt_test.go`, `migrations/00007_inventory.sql`, `web/src/features/inventory/StockReceiptForm.tsx`.

**Interface:** inventory.Apply §3, exact base quantity; receipt draft/approve API, source-action uniqueness, nullable batch key explicit.

- [ ] RED→GREEN `TestP1ReceiptTen`: receipt10 dari0, replay tetap10, detail base sum10, zero/negative factor ditolak, saldo=ledger; negative stock tidak diizinkan. Alokasi fixture expiry nyata uji2027-12-31, sentinel mapping belum disahkan.
- [ ] Target: `go test -tags=integration ./internal/inventory`.

### C10 — Consultation charge dan invoice snapshot (T09; AC-P1-08 parsial)

**Files:** `internal/billing/charge.go`, `internal/billing/service.go`, `internal/billing/handler.go`, `internal/billing/p1_invoice_test.go`, `migrations/00008_billing.sql`, `web/src/features/billing/InvoiceView.tsx`.

**Interface:** billing.AppendCharge §3; billing-group satu encounter, invoice allocation lock; stable source key consultation tanpa tariffVersion. Menyediakan lock/eligibility bagi reversal C11.

- [ ] RED→GREEN `TestP1InvoiceSnapshot`: consultation75000 + isolated charge fixture15000 =90000, share90000/0, tariff snapshot immutable, versi tarif baru tidak charge kedua; concurrent allocation satu owner; finalized snapshot tak diedit. Integrated dispense/reversed charge assertions lengkap C11.
- [ ] Target: `go test -tags=integration ./internal/billing`. Menyusun invoice via API dari charge fixture sah untuk integration isolasi, bukan E2E resource seed.

### C11 — Dispense dan reversal terintegrasi (T08; AC-P1-07/11, SYN-05/06)

**Files:** `internal/medication/dispense_service.go`, `internal/medication/dispense_handler.go`, `internal/medication/p1_dispense_test.go`, `internal/testsupport/synthetic/journey_test.go`, `internal/testsupport/synthetic/failure_test.go`, `internal/billing/p1_invoice_test.go`, `internal/encounters/p1_encounter_test.go`, `migrations/00009_dispenses.sql`, `web/src/features/medication/DispenseReview.tsx`.

**Interface:** ApproveDispense + inventory.Apply + billing.AppendCharge di tx sama; reverse compensation memperbarui eligibility dengan lock charge yang sama seperti allocation C10. Review expected order version dicek ulang saat approve.

- [ ] RED→GREEN `TestP1DispenseAtomic`: stock10 approve3=7 satu charge15000, replay/different key/parallel tidak duplikat; charge failure rollback semua; dua order2 berebut3 satu berhasil.
- [ ] `TestP1UnbilledDispenseReversal`: +3 sekali saldo10, -15000 compensation historical; original/compensation sama-sama nonbillable; invoice memilih keduanya/salah satu409; consultation-only75000. Race allocation/reverse hanya satu menang; allocated dispense409 credit-workflow required.
- [ ] Lengkapi `TestP1InvoiceSnapshot` dengan charge dari real approval; `TestSyntheticSignDispenseReplay` via draft/sign API dengan unavailable tetap eksplisit; `TestSyntheticEvaluatorFailureClosed` pada approval no writes; complete/cancel encounter tidak menghapus dependency atau melunasi invoice.
- [ ] Target: `go test -tags=synthetic,integration ./internal/medication ./internal/billing ./internal/encounters ./internal/testsupport/synthetic`.

### C12 — Cash receipt, full reversal dan no overpay (T09; AC-P1-09/10)

**Files:** `internal/payments/service.go`, `internal/payments/handler.go`, `internal/payments/p1_payment_test.go`, `internal/encounters/p1_encounter_test.go`, `migrations/00010_payments.sql`, `web/src/features/billing/PaymentForm.tsx`.

**Interface:** payment/reverse routes mini-spec, exact amount90000 IDR/cash_simulated, authoritative invoice outstanding/version. Payment reversal amount dari original, bukan body; create aggregate invoice ETag, reversal payment ETag ditulis OpenAPI.

- [ ] RED→GREEN `TestP1CashReplayAndRace`: nonfinal/nominal salah ditolak, exact paid/outstanding0; response hilang replay original key/ETag, concurrent keys satu active payment; receipt/business uniqueness; retry tidak blind key baru.
- [ ] `TestP1PaymentReversal`: supervisor saja, reason mandatory, satu -90000 receipt asli utuh, invoice final90000/outstanding90000/stock7/note signed; replay dan fresh key tidak double. Payment pengganti versi baru boleh atas outstanding90000, bukan invoice baru.
- [ ] Target: `go test -tags=synthetic,integration ./internal/payments ./internal/encounters`. C05 future guard pembayaran ditutup tanpa mengubah clinical complete jadi paid.

### C13 — Dokumen uji dan report jobs (T11/T12; AC-P1-12, SYN-02)

**Files:** `internal/reporting/service.go`, `internal/reporting/handler.go`, `internal/reporting/renderer.go`, `internal/reporting/p1_report_test.go`, `templates/p1-summary.html`, `internal/integrations/dispatcher.go`, `internal/integrations/dispatcher_test.go`, `migrations/00011_report_jobs.sql`, `ops/reporting-compatibility.md`.

**Interface:** report render job/poll/download mini-spec; controlled dataset + HTML template; renderer private per parent T12, implementation-ready hanya setelah spike font/barcode/resources/license dan SSRF boundary. Dispatcher parent lease/fencing/predecessor tetap tests parent T11; sink sintetis lokal tidak mengirim vendor.

- [ ] RED→GREEN `TestP1Documents`: dataset90000/receipt/reversal exact, watermark dan clinical unavailable, source synthetic_stub tidak ditulis clinical passed; permission/audit no-store; failed job bukan ready, duplicate request satu job.
- [ ] Subtest `SyntheticEvidence` memeriksa dua entry pada output. `TestRendererBlocksExternalFetch` dan input reportCode allowlist menolak URL/HTML arbitrary. Real renderer integration tidak diganti stub lalu disebut PDF passed.
- [ ] Target: `go test ./internal/reporting`; renderer/job engine: `go test -tags=synthetic,integration ./internal/reporting ./internal/integrations`. PDF font/layout/signature penuh parent tetap evidence terpisah, bukan terselesaikan dataset test saja.

### C14 — Redis degraded, worker recovery dan restore disposable (T14/T17; AC-P1-13/14)

**Files:** `internal/platform/cache/redis.go`, `internal/platform/cache/redis_test.go`, `internal/queueing/wakeup.go`, `internal/recovery/p1_recovery_test.go`, `internal/recovery/p1_restore_test.go`, `ops/p1-synthetic-recovery.md`.

**Interface:** parent cache.LoadReference; queue replay PostgreSQL, fan-out Redis best-effort. Recovery tests memakai actual engine, worker local sink, object/key/config fixture yang dipakai; tidak menyentuh produksi.

- [ ] RED→GREEN `TestP1FailureRecovery`: pending worker restart selesai tanpa duplicate efek, lost Pub/Sub/outage Redis converge DB cursor, fallback bounded; PostgreSQL outage tidak saved/sukses palsu. Signed note/receipt/movement tetap counted.
- [ ] `TestP1DisposableRestore`: recreate target disposable dari backup fixture, dokumen/keys/config yang diperlukan pulih; stock7 invoice90000 receipt90000 dan provenance/evidence utuh; tidak mengklaim RPO/RTO produksi. Buktikan isolation guard sebelum reset/restore.
- [ ] Target: `go test -tags=synthetic,integration,redisintegration ./internal/recovery ./internal/platform/cache ./internal/queueing ./internal/integrations`. UI dependency status diselesaikan C15.

### C15 — Frontend journey, aksesibilitas dan gate teknis

**Files:** `web/src/App.tsx`, `web/src/features/clinical/EncounterWorkspace.tsx`, `web/src/features/clinical/NoteEditor.tsx`, `web/src/features/medication/PrescriptionEditor.tsx`, `web/src/features/medication/DispenseReview.tsx`, `web/src/features/billing/InvoiceView.tsx`, `web/src/features/billing/PaymentForm.tsx`, `web/e2e/p1-clinical.spec.ts`, `web/e2e/p1-accessibility.spec.ts`, `web/e2e/p1-journey.spec.ts`, `ops/p1-technical-acceptance.md`, `.github/workflows/verify.yml`.

**Interface:** frontend konsumsi checked API types dari setiap child. E2E same-origin server **cmd/synthetic** build synthetic pada disposable DB; normal runtime diuji terpisah C07/C08. OIDC test issuer lokal, bukan production bypass. Seed hanya identity/master minimum; pasien/encounter/note/resep/receipt/dispense/invoice/payment dibentuk API/UI.

- [ ] RED→GREEN `NetworkFailureDoesNotShowSaved`, `DependencyFailureDoesNotShowSaved`: pending/failed/conflict jelas, tidak hilang draft server-side, clinical state tidak tersimpan di browser storage.
- [ ] `P1KeyboardJourney`: keyboard/focus/labels, header pasien–episode–alergi, alert kritis persisten, zoom200% tindakan tetap tersedia. Pembaca layar/manual WCAG parent bukan digantikan automated test.
- [ ] `SyntheticEvidenceRemainsUnavailable`: dua entry/provenance pada UI, reload dan receipt replay, bukan label aman.
- [ ] `P1PrescriptionCashJourney`: real draft/sign SYN, receipt10, dispense3, invoice90000, cash90000, saldo7/outstanding0, dokumen watermark. Jalankan cabang reversal unbilled/payment pada dataset terpisah; tidak seed signed/payment state.
- [ ] Target: `npm --prefix web run test -- --run`; `npm --prefix web run build`; `npm --prefix web run test:e2e -- p1-clinical.spec.ts p1-accessibility.spec.ts p1-journey.spec.ts` setelah scripts/tooling tersedia. Vitest/Playwright nama tests sama persis matriks.
- [ ] Jalankan regresi Go/engines/race Linux dan normal-build check §5, record actual exit/results; pengguna menerima gate teknis, bukan owner domain. Jangan lanjut P2 jika P1 scope teknis gagal atau belum teruji.

## 5. Verifikasi target dan handoff

**Belum dijalankan:** semua perintah aplikasi di atas. Full target setelah file/tooling tersedia:

```text
go test ./...
go test -tags=synthetic ./...
go test -tags=synthetic,integration,redisintegration ./...
go test -race -tags=synthetic,integration,redisintegration ./...   (Linux CI)
go vet ./...
gofmt -l .                    (harus kosong)
go mod verify
go build ./cmd/simrs
go build -tags=synthetic ./cmd/synthetic
```

Pinned govulncheck/frontend/normal-build graph check dari parent/C07 juga wajib. Crossengine tests baru applicable setelah T13; jangan menyebut suite lintas engine lulus sebelum implementasi/disposable SQL Server fixture ada. Go tests tidak boleh silently skip kategori wajib yang servicenya unavailable. Tag vendorsandbox tidak digunakan. Build synthetic tidak pernah dipublikasikan sebagai image normal.

Completion child: seluruh test/subcase primary dan secondary milik AC sudah ada/ran/passed; dependencies done dengan bukti; tidak cukup top-level test dengan satu subcase happy path. File exact/test IDs di tabel dan CSV diperbarui bersama jika berubah. Test baru yang tidak cukup spec harus berhenti di child mini-spec, bukan mengarang policy.

**Langkah berikut diusulkan:** C00 discovery compatibility/precision dan dekomposisi child pertama sebelum bootstrap. Tidak menjanjikan implementasi seluruh C01–C15 hanya berdasarkan tabel ini. Keputusan domain, full reporting/retention/migration dan release operational tetap parent blockers; complete mapping 23 AC bukan G0, seluruh program selesai, atau P1 stabil.
