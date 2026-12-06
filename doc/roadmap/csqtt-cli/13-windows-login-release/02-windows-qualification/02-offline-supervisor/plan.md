---
kind: task
status: todo
---

# Separate offline real-core shutdown from hash exhaustion

## Task

`internal/supervisor/real_core_test.go` expects VK to reject a made-up hash.
Without that answer its watchdog expires; `Tunnel.Run` returns `nil` on
context cancellation by contract (`internal/supervisor/lifecycle.go:523–534`).
Replace the external dependency, not the supervisor contract. This repair can
be verified locally, independently of the peer counter and the Windows runner.

## Done when

- With `CSQTT_TEST_CORE` pointing to the locally built core, the uncached
  `TestRealCore` supervisor test observes real `PROCESS` and `LISTEN` events,
  explicitly requests shutdown after both, and checks the stopping transition,
  process exit and link port reset. No VK response or live credentials are
  required. Premature exit, a missing event or watchdog expiry fails even if
  `Run` returns `nil`.
- Separately, `TestAllHashesDead` in `internal/supervisor/lifecycle_test.go`
  drives synthetic `CALL_UNAVAILABLE` events and asserts `*HashesExhaustedError`,
  the redacted diagnostic, one attempt and a stopped core. Retain the distinct
  across-attempts case; a cancellation test is not a substitute for either.
- The Go build, uncached supervisor suite and the targeted real-core checks in
  `internal/coreproc` and `internal/supervisor` pass locally for applicable
  cases. No product behaviour is changed merely to satisfy the old expectation.
