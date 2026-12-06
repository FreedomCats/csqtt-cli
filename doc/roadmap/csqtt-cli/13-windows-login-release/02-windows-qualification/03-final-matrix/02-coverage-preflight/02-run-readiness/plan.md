---
kind: task
status: in-progress
detailed: true
depends: [01-test-dispositions]
---

# Make the booking decision

## Task

Turn the private test dispositions into one executable schedule for the
[parent matrix](../../../plan.md#native-matrix-for-the-final-candidate).
Use the same sheet and the previous runner evidence. Do not schedule another
partial rehearsal, repeat the route investigation or build infrastructure.

## Steps

1. Use the runner card in the private `doc/local/windows-native-coverage-preflight.md`.
   Compare the intended input with the reviewed revision; the matrix owner
   verifies the final clean SHA after all pre-tag edits. Check the existing
   transfer, console, elevation, toolchain, locked caches, synthetic smoke and
   Wintun verification evidence against the intended runner. Confirm it can
   enforce no egress and switch between two mutually exclusive, scoped online
   windows. Do not book if it can only toggle unrestricted Internet access.
2. Verify the offline command lines against `.github/workflows/windows.yml`
   and the parent matrix. On the console, the matrix owner inventories the
   runner **before any smoke**, disconnects the test NIC, and runs unfiltered,
   uncached `go test` across `./...` with baseline opt-ins absent. Package
   serialization for WFP is not a test filter. The pinned vendor check, core
   build, full `buildcore -test`, named soak, *both* real-core packages, full
   interactive captcha package, Wintun pair and Rust notices also stay offline.
   The private card specifies argv, scoped opt-ins and the evidence due from
   each. A matching offline hash status or template startup/stop result is
   coverage of that stock assertion, not of live validation.
3. Check that the card builds the native `netguard` and `winsys` test binaries
   on the same SHA before enabling the NIC. Route-only supplements use an up
   interface without public access. For v0.8.1 the first online invocation
   selects **only** `TestDualStackListener`, `TestLoopbackIndexBlocks` and
   `TestPhysicalIndexPasses`; the second selects **only**
   `TestDNSGuardPermitsPrograms` and its normal child helpers. Exact targets
   and allowed operations are in the private sheet. Check for remaining
   offline processes, enforce the scoped boundary before each invocation and
   remove each exception on exit or failure. Do not request a second endpoint
   or enable access for a whole package.
4. Check the handoff: real command exit codes, per-name baseline results,
   same-SHA supplements joined to skips, and separate Rust ignored/not-compiled
   dispositions. Require a before/after comparison of the original network
   and driver state, processes and hidden profile roots in both temp locations.
   Give `lead` a booking decision from the existing evidence, naming any
   missing prerequisite. Test execution and live restoration belong to the
   matrix, not to this readiness review.

## Done when

- The schedule covers both unfiltered Windows jobs and all required same-SHA
  supplements, including the complete interactive package, elevated route and
  WFP checks, Wintun pair, notices, soak and both real-core packages. For
  disconnected-baseline skips it names the command, prerequisite and expected
  per-test evidence. Only authorized probes run online, separately, after
  isolated processes exit; a missing positive control blocks booking.
- Approved transfer and staged sources, locked caches, tools, elevation,
  independent console, synthetic WebView2 smoke and verified Wintun have
  evidence or a named missing condition. Prior evidence establishes the
  method, not a result on the final SHA. Confirmation does not require
  rerunning the suites in preflight.
- Before-smoke and final inventories cover adapters, drivers, routes, DNS,
  WFP, processes, run directories and hidden WebView2 test roots in both temp
  locations. Restoration leaves unattributed items untouched. `lead` receives
  a go or a specific no-go, not a new release criterion or a qualification
  claim.
