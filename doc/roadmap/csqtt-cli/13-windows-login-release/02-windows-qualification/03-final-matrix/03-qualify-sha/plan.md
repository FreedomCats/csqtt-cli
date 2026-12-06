---
kind: task
status: todo
depends: [01-route-oracle, 02-coverage-preflight]
---

# Run the complete matrix on one frozen SHA

## Task

After a positive preflight and review of all necessary repairs, have `lead`
identify the clean final `main` SHA. Execute the [parent matrix](../../plan.md#native-matrix-for-the-final-candidate)
on that SHA, with its isolation, opt-ins and cleanup checks. Stop if a required
capability is missing; do not substitute a selected suite for qualification.

## Done when

- Both native job baselines, including unfiltered uncached Go JSON and the
  stock Rust test command against the verified pin, have per-test evidence and
  exit codes. The full synthetic interactive package, elevated network checks,
  both Wintun cases, real-core in both Go packages, named soak and Rust notices
  meet the parent's gates. No earlier SHA contributes a pass.
- Baseline skips and ignores are reconciled by name and SHA to supplemental
  results or explicit remaining gaps without double counting. The private
  initial/final inventories account for cleanup even on failure. A failure,
  missing required result or unresolved residue blocks handoff; report to
  `lead`. A reviewed repair or other pre-tag edit requires a new complete run.
- Only a qualified SHA is handed to `lead` to check green Linux and Windows
  CI before tagging. Neither tagging nor publication is part of this task.
