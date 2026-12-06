---
kind: stage
status: in-progress
base: 2ca5500
---

# Account for every filter before the run

Produce a private go/no-go checklist for the [native matrix](../../plan.md#native-matrix-for-the-final-candidate),
not another filtered run. Start with `go-excluded.tsv` (18 baseline filters),
`rust-excluded.txt` (17 named filters), the interactive selections, real-core
supplements and unsupplemented skips in the previous private protocol.

## Children

1. [Settle the coverage and positive-control path](01-test-dispositions/plan.md).
   Accept or correct the existing private per-test sheet, including the named
   online supplement for three binding tests that need a positive control.
2. [Make the booking decision](02-run-readiness/plan.md). Match the accepted
   test dispositions to the runner, commands and restoration checks; hand off
   one runnable schedule or a specific no-go. Neither child runs the matrix.

## Done when

- Each previous filter has its own row, with child cases where a filter or
  selection covered only part of a family. Record the test and source, what
  it asserts, fixture/input, operations including setup and subprocesses,
  possible network destinations, and the proposed run phase, prerequisites
  and evidence of isolation. Mark it runnable, inapplicable with reason, or
  blocked with the specific missing condition. List harness skips/ignores
  separately from filters. Reconcile this list with the candidate's actual
  test inventory, including baseline, full interactive and real-core commands.
- Review Go auto families, WebView2 proxy/DPI/fallback cases and the nine
  Rust component filters by behavior, not by name. A stock test on an owned,
  locally modeled page, in-memory input or synthetic response is not a live
  provider interaction. Include safe unmodified regressions; verify local
  interception covers redirects, child processes and failure paths before
  enabling the full package. Do not write, improve or debug solvers or means
  of defeating protections, or test a bypass against a live service. If a
  required assertion has no safe execution path, report the gap, not a pass.
- Assess ordinary networking by the assertion it needs. In
  `internal/netguard/live_test.go` the dual-stack, loopback-block and
  physical-index tests first require successful unbound TCP and UDP/DNS.
   For v0.8.1 the user authorized their stock TCP connect/close and DNS
   query in one separately named online run to the fixed destination, not
   an online baseline. Record the path and restrictions privately; no
   second endpoint is needed. Loopback-only success or a blanket timeout
   is not equivalent.
  The unknown-index case instead requires the specific pre-connect guard
  error and can run with the link down. Route lookups/notifications need local
  table state, not public reachability. For each of the eight Rust DNS/direct
  filters distinguish packet processing, a required successful connect/reply,
  and intentional failure (e.g. stale-cache fallback); use an owned endpoint
  or provable no-egress failure only where it preserves the assertion.
- Trace `TestRealCoreCheckHashes` and `TestRealCoreTemplateDomains` separately:
  synthetic input alone does not stop provider requests or template DNS.
  Determine whether an isolated fixture preserves each test's actual contract;
  do not call offline failure proof of live validation. If a fixture needs a
   test change, scope and review it separately before freezing the SHA. The
   only other authorized online test is the stock `TestDNSGuardPermitsPrograms`
   Yandex DNS `A IN example.com` probe, in its own window. If any additional
   external action is essential,
  send the exact need and alternatives to `lead` for a user decision **before**
  scheduling the matrix. That DNS permission is not general internet access.
- There is a feasible schedule for the *unfiltered* commands, not merely a
  whitelist for supplemental runs. Establish where isolation is enforced,
  how the online DNS exception runs alone, and how each required skipped
  baseline case will obtain a named same-SHA result. Verify approved transfer,
  staged inputs, elevation, console, synthetic WebView2 smoke, and verified
  Wintun before booking. File exchange has already succeeded; it is not an
  outstanding infrastructure blocker.
- The cleanup checklist inventories processes, adapters, drivers, routes,
  DNS, WFP, test directories and temporary WebView2 profiles **before the
  first smoke** and after the last run, including hidden `captcha-tests-*`
  under both `TEMP` and `TMP` for the interactive account. Preserve the private
  protocol's caveat: its original inventory omitted that pattern; a later
  observation cannot reconstruct it. Leave unattributed items untouched.
  A no-go names the unresolved requirement and stops the matrix; it does not
  change the release criteria.
