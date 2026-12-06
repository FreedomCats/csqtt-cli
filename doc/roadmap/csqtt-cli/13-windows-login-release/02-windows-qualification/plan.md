---
kind: stage
status: in-progress
base: f1f4587
depends: [01-login-fix]
---

# Qualify the release revision on native Windows

Establish whether the complete `main` candidate can ship, not just whether the
login package passes. Use `.github/workflows/windows.yml` as the baseline for
both jobs; supplement it where ordinary CI leaves native tests disabled.

## Children

1. [Resolve the Rust peer counter failure](01-peer-counter/plan.md) — establish
   what happened to the second datagram before asserting bytes and reply ownership.
2. [Make the real-core supervisor check independent of VK](02-offline-supervisor/plan.md)
   — prove controlled shutdown of the real process and hash exhaustion separately.
3. [Qualify the final `main` SHA](03-final-matrix/plan.md) — after both fixes,
   run the complete native matrix below. Earlier runs are diagnostic evidence,
   not qualification of the release SHA.

The first two changes can be reviewed and verified locally and do not depend
on each other or on access to the Windows runner.

## Native matrix for the final candidate

1. **Freeze the input.** Have `lead` commit all intended pre-tag changes to `main`,
   including these steps and any remaining pre-release documentation. Record the
   resulting full SHA privately. Start from a clean checkout of that SHA, or transfer
   its verified source snapshot to a fresh directory on native Windows. Do not copy
   build output. The [login fix](../01-login-fix/plan.md) is in scope, but its earlier
   48 focused passes are not qualification of this revision.
2. **Prepare the runner and evidence.** Use an isolated Windows amd64 system with
   console access independent of its network. Check Go against `go.mod`, set
   `CGO_ENABLED=0`, and confirm stable Rust for `x86_64-pc-windows-msvc`, the MSVC
   tools, an interactive WebView2 Runtime, elevation for network tests, Node.js and
   curl. Stage the pinned upstream checkout, locked dependencies and Wintun archive
   before tests that can interrupt networking. Record the initial adapter, route,
   DNS and WFP state privately. Keep command exit codes and per-test output with
   the SHA outside Git; do not let an output pipeline mask a failed command.
3. **Run the `test` job.** From the module root, with opt-ins unset, run in order:
   `go build ./...`, `go vet ./...`, `go mod download`, `go test -count=1 -json ./...`.
   Do not use `-short` or exclude tests. Verify named results for `TestAutoSolveAccepted`,
   `TestAutoSolveFailures`, `TestAutoSolveHangs`, `TestAutoSolveCancel`, `TestAutoRun`
   and `TestAutoRunDiagnostics`, including their subtests. The earlier filtered run
   did **not run** those families. Run elevated so `internal/winsys` exercises the WFP sessions,
   DNS changes, lockdown and route notifications. Check individual results, notably
   `TestDNSGuardPermitsPrograms` and `TestWatchNetworkSeesRouteChange`: both can
   skip even in a green package. Do not run other workloads on this system while
   filters are active. If network-dependent cases skipped during the full suite,
   check their prerequisites and rerun the affected packages separately, uncached.
4. **Run the `core` job.** Verify the clean upstream checkout's `HEAD` equals
   `commit` in `core/CORE_VERSION` (not the latest upstream branch). Run
   `go run ./scripts/vendorcore -check -upstream <upstream-checkout>`, then
   `go run ./scripts/buildcore` and `go run ./scripts/buildcore -test`. Set
   `CSQTT_TEST_CORE` to the absolute path of **this build's** `build/out/csqtt-core.exe`;
   run `go test -count=1 -v -run TestRealCore ./internal/coreproc ./internal/supervisor`.
   Verify Windows-applicable real-core tests ran in both packages. List Rust
   `ignored` cases by name and reason. Distinguish tests not compiled for Windows
   from those the Windows harness lists as ignored. Using the test executable
   produced by `buildcore -test`, run `--ignored deterministic_replay_chaos_soak`
   at its defaults and verify one named pass. Leave cases requiring a separate
   server explicitly untested; do not run the whole ignored set or use live accounts.
5. **Cover the opt-ins explicitly.** Scope each variable to its indicated run.
   - On the interactive desktop, set `CSQTT_WEBVIEW2=1` and run
     `go test -count=1 -v ./internal/captcha`. Require actual login (including
     `late-fragment`), captcha and autoclick stand results, not just shared logic
     tests. Inspect proxy, DPI, fallback, close and deadline cases for skips.
     Use only the suite's synthetic responses.
   - Run `go run ./scripts/wintun` (or supply `-archive <pinned-archive>`); retain
     the project's hash and signature checks. Run
     `go test -c -o build/out/datapath.test.exe ./internal/datapath`. With the DLL
     beside that binary and `CSQTT_TEST_WINTUN=1`, run elevated:
     `.\build\out\datapath.test.exe -test.run '^TestWintunAdapter(Disabled)?$' -test.v`
     (PowerShell). Require both adapter cases to pass, not just the binary to exit zero.
   - With Rust dependencies available and no active WFP test, set `CSQTT_TEST_NOTICES=1`
     and run `go test -count=1 -v -run '^TestRealModule$' ./scripts/notices`.
     Without this opt-in the Go licence checks run but the crate checks do not.
6. **Reconcile results and clean up, including on failure.** For every skip in
   the baseline, link the same-SHA supplemental result or give the test name,
   condition and remaining coverage gap. Separate Windows-inapplicable cases
   (e.g. `TestRealCoreAutoJSBootstrap`) from unavailable prerequisites (e.g. an
   external DNS probe or 8.3 names); neither is a pass. Compare network state to
   the baseline: no test adapter, routes, DNS overrides or WFP filters left.
   Check for leftover test/core processes and temporary WebView2 profiles. Export
   private evidence, then remove only run-owned files, processes and temporary
   resources; report anything not restored.
7. **Decide on this SHA.** Report any failure, unexplained skip or cleanup defect
   to `lead` with the affected command and evidence. Investigate before retrying;
   if a repair needs its own task, hand it to `lead` and keep qualification open.
   Identify the affected checks after a change. Qualify the final release code;
   do not repeat unrelated suites for a journal or documentation edit. Hand the tested SHA and
   results privately to `lead` for [publication](../03-publish-release/plan.md).
   That task checks Linux and Windows CI for the same SHA before tagging it.
   Commit outcome-only roadmap updates after the tag; do not advance the candidate
   just to record that it passed.

## Done when

- On a clean checkout of the candidate SHA, native Windows passes `go build ./...`,
  `go vet ./...`, `go mod download` before network-sensitive tests, and an uncached
  `go test -count=1 ./...` with `CGO_ENABLED=0`. Capture per-test outcomes.
- The core job is covered on Windows: `vendorcore -check` against the exact upstream
  pin in `core/CORE_VERSION`, `go run ./scripts/buildcore`, `go run ./scripts/buildcore -test`,
  then uncached `TestRealCore` in **both** `internal/coreproc` and `internal/supervisor`
  with `CSQTT_TEST_CORE` pointing to that built executable. Record Rust ignored tests
  separately. Keep the existing patched 2.5.0 pin.
- The interactive `internal/captcha` WebView2 suites (login, captcha and autoclick)
  actually run with `CSQTT_WEBVIEW2=1`; neither a green default Go suite nor a
  cross-build substitutes for them. Exercise privileged WFP, DNS and route checks
  with elevation in an isolated test system. Run the opt-in Wintun adapter tests
  with `CSQTT_TEST_WINTUN=1` and the project's verified DLL beside the test binary
  (`internal/datapath/tun_wintun_windows_test.go`). Verify cleanup of test network
  state. No live VK account or CSQTT service is needed.
- The qualification summary ties each suite to the SHA and distinguishes pass,
  fail, skip/ignored and not run, with reasons and coverage limits. Investigate
  failures, including apparent flakes; a passing retry alone does not resolve a
  failure. Fix release blockers, review and commit repairs, and repeat the matrix
  on the resulting SHA. If a required check cannot run, qualification is blocked;
  for an unavailable optional case, record the missing evidence and reason, not a pass.
  Raw logs and setup details stay outside Git.
