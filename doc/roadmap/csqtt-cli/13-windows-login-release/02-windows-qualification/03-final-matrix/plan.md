---
kind: task
status: in-progress
detailed: true
depends: [01-peer-counter, 02-offline-supervisor]
---

# Qualify the final `main` SHA for v0.8.1

## Task

Execute the [native matrix](../plan.md#native-matrix-for-the-final-candidate)
after both repairs and all other pre-tag edits are committed. The result is a
release decision for one clean `main` SHA, not a sum of earlier partial runs.
The filtered Go run and focused login results on `f1f4587` are not a full
baseline. The local Rust results after `69d5c83` (419 passed, 13 ignored) and
the offline real-core and Go race results after `2f0e77e` verify the repairs,
not the release revision on Windows.

## Steps

1. **Check the runner before booking the full run** (matrix §2). On an
   authorized, isolated Windows amd64 runner, confirm an interactive session can
   actually open a synthetic WebView2 window; check elevation, network-control
   permissions, driver policy and console access independent of the test network.
   Verify the toolchain, pinned inputs and private evidence path. If file exchange
   needs a check, one harmless file returned intact suffices. If a required
   capability or approved path is missing, stop and tell `lead`; do not improvise
   a transfer, weaken protection or start a partial run as qualification.
2. **Freeze and run the baseline** (matrix §§1, 3–4). Have `lead` identify the
   clean full `main` SHA after the last pre-tag edit. Run the `test` and `core`
   job commands on that source; save named results and exit codes. Use the
   unfiltered Go JSON run for per-test evidence: stock `windows.yml` reports
   package status, which cannot show which passing packages contained skips.
3. **Close the native gaps** (matrix §§3–5). Verify named WFP, DNS and route
   outcomes; elevation alone does not prove execution. Run the full interactive
   captcha package, both adapter cases with the verified Wintun DLL, the named
   ignored Rust soak and Rust-inclusive notices as specified. Neither a DLL
   signature check nor a green hosted job exercises those opt-ins.
4. **Decide before tagging** (matrix §§6–7). Compare final and initial state
   even on failure; reconcile tests by name and SHA. Report missing evidence
   or unresolved failures privately; a green retry alone is not a diagnosis.
   Hand only a fully qualified SHA to `lead`, who checks green Linux and Windows
   CI on that SHA before tagging. The tag workflow reruns CI and builds a draft;
   it is not the pre-tag qualification run.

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
