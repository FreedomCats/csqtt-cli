---
kind: stage
status: blocked
base: 16be80f
---

# Windows VK login and bugfix release

[Issue #1](https://github.com/FreedomCats/csqtt-cli/issues/1): after signing in on
Windows, the VK window closes and the CLI reports a missing token. A delayed fragment
on the OAuth callback reproduces the symptom in WebView2; the reporter's actual
redirect sequence is not known. A candidate fix and regression tests exist.

## Release scope decision

The published `v0.8.0` and current `main` differ by more than this fix, including
vendored core routing changes. Decide whether to release the accepted changes in
`main` together with the fix or backport the fix alone to `v0.8.0`.

## Done when

- The fix is reviewed and committed; the regression fails before and passes after.
- The full native Windows build and test matrix is run on the chosen release source,
  including interactive WebView2 tests and Rust core checks. Failures are investigated
  and resolved, without treating skipped checks as passes.
- The standard release workflow passes, the assets and checksums are verified, and
  the release is public. The roadmap records the revision, results and limits.
