---
kind: stage
status: in-progress
base: 7d494f9
depends: [01-peer-counter, 02-offline-supervisor]
---

# Qualify the final `main` SHA for v0.8.1

Execute the [native matrix](../plan.md#native-matrix-for-the-final-candidate)
after both repairs and all other pre-tag edits are committed. The result is a
release decision for one clean `main` SHA, not a sum of earlier partial runs.
The filtered Go run and focused login results on `f1f4587` are not a full
baseline. The local Rust results after `69d5c83` (419 passed, 13 ignored) and
the offline real-core and Go race results after `2f0e77e` verify the repairs,
not the release revision on Windows.

`7d494f9` is not qualified. The supervisor `TestRealCore` and Rust
`without_pin_replies_follow_the_last_sender` each have a named native pass.
The Go baseline recorded 1,288 passes, 40 skips and two failure events (one
IPv4 route subtest and its parent), with 18 filters. The scoped Rust run had
385 passes, ten harness ignores and 17 filtered tests; the interactive login
selection had 19 passes including subtests. The private protocol retains the
per-test results, supplements and cleanup limits; none qualify the next SHA.

## Children

1. [Validate the Windows default-route oracle](01-route-oracle/plan.md).
   Diagnose the failed comparison in both link states. If the selector
   violates its contract, hand the evidence to `lead` for a separate repair.
2. [Account for every filter before the run](02-coverage-preflight/plan.md).
   Establish which unchanged assertions can run on owned fixtures or under
   isolation, and surface any required check without an authorized path.
3. [Run the complete matrix on one frozen SHA](03-qualify-sha/plan.md).
   Start only after the oracle, any resulting repairs and the coverage
   preflight are accepted. Do not book a known-partial run.

## Done when

- Both Windows CI jobs' checks and the parent matrix's opt-ins have named
  results for the same full SHA. The default Go suite is unfiltered and uncached;
  all six previously excluded auto families actually run. The separate full
  interactive WebView2 suite runs login, captcha, autoclick and fallback using
  only synthetic fixtures. A selected subset is not a package pass.
- The pinned core is verified, built and tested, including the peer regression,
  explicit soak and real-core checks in both Go packages. Elevated network
  checks, both Wintun cases, Rust-inclusive notices and cleanup are accounted
  for. No earlier result is carried forward as a pass on the final SHA.
- A private per-test record distinguishes pass, fail, skip/ignored and not run;
  supplemental results are matched by name and SHA, not added to baseline
  totals. Missing required coverage, an unresolved failure or incomplete cleanup
  blocks the handoff. If a repair changes the SHA, rerun the entire matrix
  after review. Only the qualified SHA goes to `lead` for the release CI gate.
