---
kind: task
status: todo
depends: [01-login-fix]
---

# Qualify the release revision on native Windows

## Task

Establish whether the complete `main` candidate can ship, not just whether the
login package passes. Use `.github/workflows/windows.yml` as the baseline for
both jobs; supplement it where ordinary CI leaves native tests disabled.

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
