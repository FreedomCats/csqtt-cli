---
kind: task
status: done
detailed: true
---

# Accept the Windows VK login fix

## Task

Review and commit the existing fix for [issue #1](https://github.com/FreedomCats/csqtt-cli/issues/1).
Prove the missing-token symptom with a delayed callback on the local OAuth stand.
The stand models a possible redirect, not a recording of the reporter's login.
The contract is in [architecture §08а](../../../../architecture.md); the full
release matrix belongs to [Windows qualification](../02-windows-qualification/plan.md).

## Steps

1. Review the five candidate files together: `internal/captcha/vklogin_windows.go`,
   `internal/captcha/vklogin.go`, `internal/captcha/vklogin_stand_test.go`,
   `internal/captcha/vklogin_windows_test.go` and `doc/architecture.md`.
   Keep roadmap edits out of the fix. Check the existing callers in `vklogin_cdp.go`:
   only WebView2 opts into retrying an empty callback.
2. Run the new `TestWebView2LoginToken/late-fragment` on native Windows with an
   interactive desktop, WebView2 Runtime and `CSQTT_WEBVIEW2=1`. For the **before**
   case use a separate clean copy of the pre-fix implementation with just the two
   candidate test files applied. Require the actual missing-token failure, not a
   skip, build error, or timeout. Use the same stand and test for the **after** case;
   never revert the shared working tree. Use only synthetic credentials.
3. Trace `loginJS` → the WebView2 binding → `loginFlow.observe`. Check the main-frame,
   host and callback-path restrictions, immediate handling of a token or denial,
   and the final read of the current URL after load and two quiet seconds. Check
   that hash changes reset the timer; duplicate or stale observations must not
   consume the retry or complete another navigation. The first settled empty
   callback reopens authorization in the same profile; the second ends with
   `ErrLoginNoToken`. Preserve the independent silent/expiring-token limits,
   cancellation, profile cleanup and redacted diagnostics. Reconcile the Russian
   architecture text with the behaviour actually accepted.
4. On the fix, run `go build ./...` and, with the same WebView2 opt-in, run
   `go test -count=1 -v -run 'Test(WebView2Login|LoginJS|LoginFlow|CDPLogin)' ./internal/captcha`.
   Inspect individual results: delayed fragment succeeds on the first authorization;
   empty-first succeeds on the second; persistent empty fails after exactly two.
   Keep the existing redirect, query, denial, close and deadline cases, token
   redaction and cleanup assertions. Address review findings and repeat affected
   checks before committing the reviewed fix with `Refs #1` in its message.

## Done when

- The same delayed-fragment test ran red on the old implementation and green on
  the reviewed one for the expected reasons. The build, focused stand and shared
  login-flow tests passed; the targeted WebView2 cases were not skipped.
- Review found no outstanding blocker; the coordinator has committed the reviewed fix,
  tests and matching documentation. The outcome identifies the commit and the
  stand's verification limit, without raw logs, callback URLs or credentials.

## Outcome

The fix is on `main` in `dbd03ee`. With identical test files and a real WebView2 window,
`late-fragment` returned the missing-token error before the fix and succeeded
on the first authorization after it. `empty-first` succeeded on the second
authorization; two empty callbacks produced `ErrLoginNoToken`. The CDP path
did not opt into the new retry.

Review caught two regressions before acceptance: restoring a document could
count its earlier answer twice, and ID generation required a newer Runtime API.
Restores now retain the document's decision without reviving its pending retry;
a fresh document with the same URL is still a new answer. ID generation uses
`getRandomValues`. The native Windows build and focused login suite passed
(48 passes including subtests, no skips). The Linux build, vet and uncached
race-enabled Go suite also passed.

The stand used synthetic OAuth responses. It proves the delayed-fragment case,
not the reporter's redirect sequence or a live VK login. The restore test sent
history lifecycle events; actual back/forward caching and an older Runtime
were not tested. Full Windows release qualification is the next task.
