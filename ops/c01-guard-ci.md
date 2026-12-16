# C01 disposable guard dan CI

Task C01/T00, FR-15/NFR-05. Master sesuai izin pengguna untuk C01, tanpa commit/push. Scope: test infrastructure dan workflow, tidak menambah clinical/financial logic atau mengubah production.

## Guard yang dibuat

Files: internal/testsupport/disposable/guard.go, guard_test.go, guard_integration_test.go. API fixture Start(ctx) membuat sendiri fresh container; Verify(ctx,allowlist) dan WithTx(ctx,action) memeriksa flag, Docker local engine, ownership ID+label run random, actual binding loopback, endpoint/database pool dan marker actual. Tidak menerima DSN caller atau memakai DSN legacy. Bootstrap hanya container baru milik Start. Image PG19 exact digest sudah tersedia, --pull=never, memory512MiB1CPU, tmpfs dan ephemeral loopback port.

Dengan cara ini independent evidence bukan bool hardcoded dari caller. API helper tidak dipakai cmd/simrs atau runtime. DB marker tidak bisa dipasang ke arbitrary DB untuk mengizinkan reset; tidak ada endpoint reset generik. Raw pool tetap private. Bootstrap role privileged hanya fixture disposable; TLS off dibatasi loopback/credential run sendiri, bukan aturan aplikasi.

## TDD dan review

- RED unit7 unsafe target branches accepted oleh stub, lalu minimum validation GREEN.
- Real PostgreSQL integration PASS: Verify benar, wrong allowlist denied, missing flag callback tidak dipanggil, transaksi error rollback, marker corruption callback tidak dipanggil, wrong container identity denied. Docker unavailable/image missing menghasilkan FAIL, bukan skip.
- Security scoped review menemukan cleanup leak jika daemon membuat container tetapi respons ID hilang/cancel. Reproducer TestCleanupAfterLostProvisioningResponse RED (container leaked), fix nama container generated sebelum run, deferred bounded cleanup dipasang sebelum provisioning dan recovery name+label→inspect exact ID→remove. Reproducer dan seluruh guard integration GREEN. Tidak menaikkan scope ke global prune atau rm arbitrary container.
- Unit regression untuk Start tanpa flag dan Docker remote environment override juga PASS. Compile diagnostics editor host soal module/build tags tidak dianggap actual test failure; actual go test/vet menggunakan module terpin PASS.

## CI yang dibuat

.github/workflows/verify.yml: push master/pull_request/workflow_dispatch, permissions contents:read, no pull_request_target, checkout persist-credentials:false. SHA checkout v4 dan setup-go v5 di-resolve dari GitHub tag API dan dipin; tooling Go1.27.5, govulncheck1.11.0. PG19 dan Playwright1.66 runner exact digest.

Backend job: gofmt empty, module download/verify, vet, race unit, build, explicit pull PG then race integration. Frontend job: Go backend binary process milik job, loopback8080, official runner network host pada ephemeral Linux CI host (bukan container privileged/socket), npm ci --ignore-scripts, unit/build/browser; always stop hanya PID backend job. Tidak menggunakan production secrets atau artifacts PHI. Full pipeline remote belum dijalankan (belum commit/push), jadi tidak disebut CI green.

## Bukti lokal aktual

- Windows host Go1.27.5 sudah tersedia (tidak diinstal): go test ./..., go test -tags=integration ./..., go vet ./..., go mod verify exit0.
- Integration terbaru:2 top-level cases cleanup/integration + unit validation/denial cases PASS. Container ownership label filter sesudah run tanpa row; temporary env file dihapus defer. Password hanya private temp file/runtime, tidak source/log.
- Linux cached Go container: go test -p1 -race -count=1 ./..., go vet -p1 ./..., gofmt empty, build cmd/simrs dan go mod verify exit0 setelah cleanup fix. Linux unit/race bukan Linux Docker integration: integration actual dijalankan host Windows Docker API; remote Linux integration masih CI gate.
- Workflow static invariants contents read, pinned actions, integration command, lifecycle disabled dan browser step diperiksa. YAML remote validation/execution dan clean checkout belum diverifikasi.
- Frontend4unit/build/5browser PASS dari task sebelumnya; tidak diklaim baru diulang pada guard-only perubahan.

## Batas dan langkah berikut

C01 guard+workflow implementasi selesai pada scope lokal; **C01 full acceptance menunggu remote CI/clean-checkout** dan future streaming/timeout acceptance yang belum ada route. C00 full numeric/business edge/production prerequisites tidak dianggap resolved. Tidak commit/push. Sebelum menambah schema/tes bisnis, gunakan WithTx dan constraints/test oracle terkait, jangan membuka raw pool/write/reset bypass.
