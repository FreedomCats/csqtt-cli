---
kind: task
status: done
detailed: true
---

# Separate offline real-core shutdown from hash exhaustion

## Task

`internal/supervisor/real_core_test.go` expects VK to reject a made-up hash.
Without that answer its watchdog expires; `Tunnel.Run` returns `nil` on
context cancellation by contract (`internal/supervisor/lifecycle.go:523–534`).
Replace the external dependency, not the supervisor contract. The timeout is
not evidence of a supervisor regression. Architecture §04 defines `PROCESS`
and `LISTEN`; §09 distinguishes a requested stop from running out of hashes.
Verify both locally. The [parent stage](../plan.md) qualifies Windows separately.

## Steps

1. In `internal/supervisor/real_core_test.go`, retain the `CSQTT_TEST_CORE`
   opt-in, `NewTunnel` with its real process launcher, `datapath.ListenLink()`
   and `fakeDatapath`. Use a numeric loopback peer and synthetic inputs only.
   Keep the test in UDP listen mode, not `auto_js`. Run the process with
   external networking disabled (step 4): a loopback peer confines the peer
   address, **not** the core's independent requests for VK credentials.
2. Observe a positive `coreproc.PIDEvent.PID` and a valid nonzero
   `coreproc.ListenEvent.Port` in `Options.OnMessage`. Cancel explicitly
   once, from the callback that completes the pair, without blocking the
   event loop. Give `Run` a bounded context with a distinct watchdog cause;
   after `Run` require both the event-triggered cancellation cause and a `nil`
   return. A deadline must not be overwritten by a late callback. Keep the
   exact `StateStarting` → `StateStopping` transition sequence, require a
   `coreproc.StoppedEvent` and check `!alive(pid)` after return. This tests the
   core's shutdown acknowledgment as well as process exit, not just a STOP
   request. Do not sleep or wait for credentials or a VK error.
   To test the port reset, wrap the real link in a test-only recorder that
   forwards `SetCorePort` and records its arguments. After `Run`, require the
   observed `LISTEN` port followed by zero. Do not query the port from inside
   `OnMessage`: the callback precedes port installation
   (`internal/supervisor/lifecycle.go:983–996,1025–1028`); reset is deferred
   per attempt (`:665–668`). No production accessor is needed.
3. In `internal/supervisor/lifecycle_test.go`, strengthen `TestAllHashesDead`
   using its existing `newHarness`, `recStart` and two `unavailableLine` inputs
   (951 and 954). Require `errors.As` to `*HashesExhaustedError`, both expected
   `DeadHash` pairs, and the same typed cause on the final stopping transition.
   Keep the count, error codes and profile-edit hint in `err.Error()`. Use
   `h.logLines()` (the `Options.Logf` hook in `fake_test.go:483–487`): require
   the two exclusion diagnostics with matching codes and remaining counts
   one then zero. Neither the error text nor any supervisor log line may
   contain the synthetic hashes or their identifying prefixes. Check the
   formatted diagnostics, not the internal `Dead` data or typed events, which
   carry hashes by design. Check exactly one attempt **before** indexing it,
   then require `wasStopped()`. Keep `TestAllHashesDeadAcrossAttempts`: it
   proves the next core receives only the surviving hash and checks a repeated
   VK code in the diagnostic. Neither test needs a core binary or a network.
4. Verify from the module root, with the local toolchains and cached Go/Rust
   dependencies. Disable dependency downloads (`GOPROXY=off`,
   `CARGO_NET_OFFLINE=true`, `GOTOOLCHAIN=local`). Run `go build ./...`,
   `go run ./scripts/buildcore`, then `go test -count=1 -v ./internal/supervisor`
   with `CSQTT_TEST_CORE` **unset**; check both named exhaustion tests passed.
   Run the opt-ins in a loopback-only process environment with no external
   route or host DNS/proxy forwarding. For example, on Linux start a fresh
   network namespace with `unshare -Urn sh`, bring up `lo` with `ip link set lo up`
   and verify loopback is the only interface. In that isolated environment set
   `CSQTT_TEST_CORE` to the absolute path of this build's `build/out/csqtt-core`
   (`csqtt-core.exe` on Windows) and run
   `go test -count=1 -v -run '^TestRealCore$' ./internal/coreproc ./internal/supervisor`.
   Check for two named passes, not skips. The anchors matter: among the sibling
   cases, `coreproc.TestRealCoreCheckHashes` performs hash validation and
   `supervisor.TestRealCoreTunFD` still expects hash exhaustion
   (`internal/coreproc/real_core_test.go:138–155`,
   `internal/supervisor/real_core_linux_test.go:91–97`). Do not enable the
   whole family on a connected host or change those cases to make this task
   pass. If isolation or cached inputs are unavailable, report the missing
   check instead of allowing egress. No VM, account or live service is needed.

## Done when

- With `CSQTT_TEST_CORE` pointing to the locally built core, the uncached
  `TestRealCore` supervisor test observes real `PROCESS` and `LISTEN` events,
  explicitly requests shutdown after both, and observes `STOPPED`, the stopping
  transition, process exit and the announced link port being reset to zero.
  Premature exit, a missing event or watchdog expiry fails even if `Run`
  returns `nil`.
- Separately, `TestAllHashesDead` in `internal/supervisor/lifecycle_test.go`
  drives synthetic `CALL_UNAVAILABLE` events and asserts `*HashesExhaustedError`,
  both exclusions, useful hash-free error and log text, one attempt and a stopped
  core. Retain the distinct
  across-attempts case; a cancellation test is not a substitute for either.
- The Go build, uncached supervisor suite and the targeted real-core checks in
  `internal/coreproc` and `internal/supervisor` pass locally as specified in
  step 4, without external traffic. No product behaviour is changed merely to
   satisfy the old expectation. A local pass does not qualify the Windows release.

## Outcome

The supervisor's real-core test now stops the process as soon as it has seen
both `PROCESS` and `LISTEN`. A watchdog cancellation cannot stand in for that
request. The test observes `STOPPED`, process exit and the announced link port
being cleared. No production code changed.

The synthetic exhaustion test verifies both excluded hashes and their codes on
the typed error, the same cause on the stopping transition, and one stopped
attempt. The error and exclusion logs identify the failure without revealing
either hash prefix. The across-attempts case still passes separately.

With external networking disabled, the Go and core builds, `go vet ./...`,
the uncached supervisor suite and the full Go race suite passed. Both packages
ran and passed the exact `TestRealCore` opt-in against the newly built core.
This closes the local blocker; the native Windows matrix remains separate.
