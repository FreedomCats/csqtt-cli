---
kind: task
status: todo
depends: [01-peer-counter, 02-offline-supervisor]
---

# Qualify the final `main` SHA for v0.8.1

## Task

Execute the [native matrix](../plan.md#native-matrix-for-the-final-candidate)
after both repairs and all other pre-tag edits are committed. The result is a
release decision for one clean `main` SHA, not a sum of earlier partial runs.
Retain previous evidence for its own revision; a change in how files reach a
runner is not a reason to repeat tests on an unchanged revision.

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
