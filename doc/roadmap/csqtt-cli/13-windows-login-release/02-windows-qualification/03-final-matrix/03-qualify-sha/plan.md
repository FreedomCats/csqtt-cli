---
kind: task
status: in-progress
detailed: true
depends: [01-route-oracle, 02-coverage-preflight]
---

# Run the complete matrix on one frozen SHA

## Task

After a positive preflight and review of all necessary repairs, have `lead`
identify the clean final `main` SHA. Execute the [parent matrix](../../plan.md#native-matrix-for-the-final-candidate)
on that SHA, with its isolation, opt-ins and cleanup checks. Stop if a required
capability is missing; do not substitute a selected suite for qualification.

## Steps

1. Stage the clean candidate. Record the SHA, native tool versions, initial state and command exit codes.
2. Follow the [native matrix](../../plan.md#native-matrix-for-the-final-candidate): build, vet, unfiltered Go and Rust suites, then the named opt-ins and interactive local browser tests. Use ordinary test networking for the agreed probes. No new firewall policies or packet inspection gates.
3. Record per-suite elapsed time, pass/fail/skip and cleanup. Rerun a check only for an identified change or cause; distinguish any later repair from the original result.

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
  `lead`. Check a repair with its targeted test first; qualify the final release code. A documentation-only SHA change is not by itself a reason to rerun.
- Only a qualified SHA is handed to `lead` to check green Linux and Windows
  CI before tagging. Neither tagging nor publication is part of this task.
