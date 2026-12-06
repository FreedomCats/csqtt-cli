---
kind: stage
status: in-progress
base: 16be80f
---

# Windows VK login and bugfix release

[Issue #1](https://github.com/FreedomCats/csqtt-cli/issues/1): after signing in on
Windows, the VK window closes and the CLI reports a missing token. A delayed fragment
on the OAuth callback reproduces the symptom in WebView2; the reporter's actual
redirect sequence is not known. A candidate fix and regression tests exist.

## Release scope decision

Publish `v0.8.1` from `main`, including the routing fixes since `v0.8.0` and the
Windows login fix. Use the existing release workflow and supported platforms; do
not backport to `v0.8.0` or migrate to a new upstream core.

## Children

1. [Accept the issue #1 fix](01-login-fix/plan.md) — review the five-file candidate,
   prove the regression before and after on the native WebView2 stand, and commit the fix.
2. [Qualify the Windows candidate](02-windows-qualification/plan.md) — run both
   Windows CI jobs' checks and the native opt-in suites, repair failures, and record
   what actually ran on the release revision.
3. [Tag, verify and publish v0.8.1](03-publish-release/plan.md) — tag only the
   qualified `main` SHA after green Linux and Windows CI; publish only after verifying
   the downloaded draft archives and their manifest.

Each child depends on the preceding one. As in [stage 11](../11-release-080/plan.md),
`lead` owns release pushes, the lightweight tag and publication; task coordinators
commit their reviewed changes. Keep the candidate
SHA and checks tied together: finish any pre-tag edits before the final qualification,
and record outcome-only changes after tagging rather than moving the tag.

## Done when

- The fix is reviewed and committed; the regression fails before and passes after.
- The full native Windows build and test matrix is run on the chosen release source,
  including interactive WebView2 tests and Rust core checks. Failures are investigated
  and resolved, without treating skipped checks as passes.
- The standard release workflow passes, the assets and checksums are verified, and
  the release is public. The roadmap records the revision, results and limits.
