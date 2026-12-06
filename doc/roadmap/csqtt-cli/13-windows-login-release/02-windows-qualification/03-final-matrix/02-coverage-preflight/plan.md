---
kind: stage
status: done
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

The inventory distinguishes test filters from harness skips, identifies the stock probes and prerequisites, and provides a runnable unfiltered schedule with cleanup.

## Outcome

All previous filters have dispositions. The standard runner and file exchange are available. No custom firewall or per-process network gate is required. This completes preparation, not release qualification.
