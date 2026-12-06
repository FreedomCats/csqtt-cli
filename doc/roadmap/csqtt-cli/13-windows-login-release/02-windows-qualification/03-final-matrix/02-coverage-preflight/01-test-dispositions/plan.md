---
kind: task
status: done
detailed: true
---

# Settle the coverage and positive-control path

Run the three stock socket-binding tests as a separate online supplement under
the approved narrow exception. Keep the unfiltered baseline isolated.

## Task

Use the private `windows-native-coverage-preflight.md` in `doc/local/` as the
working inventory, not as run evidence. Most rows already have an unchanged,
isolated execution path. Three Windows socket binding tests obtain their
positive controls under the v0.8.1-only network exception. No second endpoint,
new harness or live provider validation is needed.

## Steps

1. Check the sheet against `go-excluded.tsv`, `rust-excluded.txt`, the previous
   command selections and the separate skip/ignore tables. Use the reviewed
   source revision and check subsequent diffs for inventory changes, including
   the route-oracle children. Preserve distinct dispositions for partial family
   selections, host-dependent controls, Windows-inapplicable cases and ignored
   server tests. Do not repeat the source audit of unchanged rows.
2. Confirm the phase assigned to each former filter. Seeded data, fake pages,
   loopback HTTP/TLS stands and injected proxy dials run unchanged. WebView2,
   Node, real-core subprocesses and the OS resolver stay within the same
   no-egress boundary, including background traffic and errors. The eight Rust
   DNS/direct cases need local packet assertions or failed DNS refresh, not
   public replies. `TestRealCoreCheckHashes` accepts a matching `unavailable`
   result on normal exit; `TestRealCoreTemplateDomains` needs startup, flags
   and clean shutdown, not successful name resolution. A test timeout is not
   the expected refusal. Do not alter the solver, redirect a live service, or
   infer a pass from these observations.
3. Use `internal/netguard/live_test.go:21–99,103–154` and
   `internal/netguard/netguard_windows_test.go:18–45` to verify the exception:
   three tests need a real unbound TCP connect **and** a matching UDP DNS reply;
   each then exercises its own interface-bound path. Record the named online
   supplement, fixed destinations, required eligible default, operations and
   child results privately. Neither a hosts entry nor link-down exercises a
   positive control. The separate unknown-index test requires only the
   pre-connect guard error, in the offline baseline.
4. Keep that exception separate from the Yandex permission, which applies
   solely to `TestDNSGuardPermitsPrograms`, not to `netguard` or the core.
   Hand the two non-overlapping windows and the offline dispositions to the
   readiness check; a missing restriction is a no-go, not permission to widen
   either window.

## Done when

- The sheet accounts for 18 Go and 17 Rust filters by name, their partial child
  selections, full interactive and real-core coverage, and baseline harness
  skips/ignores separately. Each row says what must actually succeed or fail,
  where traffic could go and what evidence the final run must retain.
- The three success-dependent tests have a confirmed controlled path or a
  specific unresolved condition reported to `lead`; other groups have not
  acquired an unnecessary external dependency. A no-go blocks booking.
- Verification here is comparison with source, test lists and private evidence;
  no build, test, guest provisioning or network probe is part of this task.

## Outcome

The inventory accounts for all 18 Go and 17 Rust filters and distinguishes
them from harness skips and ignores. The public socket and DNS positive
controls have separate, narrowly authorized supplements. The other required
assertions have offline execution paths. These are execution dispositions,
not test results; the next task verifies runner readiness.
