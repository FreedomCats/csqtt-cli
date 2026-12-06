---
kind: task
status: done
detailed: true
---

# Validate the Windows default-route oracle

## Task

Determine whether `TestDefaultInterfaceMatchesBestRoute/IPv4` detected a
wrong default interface or compared two different answers. With the sole
link down, `DefaultInterface` reported no eligible default while
`GetBestInterfaceEx(dst)` returned an interface index; with the link up the
indices agreed. A destination lookup selects an interface for one address.
It does not establish that an eligible route with prefix length zero exists.
This task concerns the test oracle, not a change to routing policy.

## Steps

1. Check the contract in `internal/winsys/defaultroute_windows.go:15-67`
   and its use for each address family in `internal/netguard/netguard_windows.go:30-34`.
   Compare it with the assumptions in `internal/winsys/defaultroute_windows_test.go:34-76,97-107`.
   For each family, a default must have prefix length zero, an operationally
   up interface, an eligible tunnel type, and no excluded LUID. Rank eligible
   defaults by route metric **plus the interface metric for that family**.
   A more-specific route to `dst` wins a destination lookup, not this selection.
2. Before editing, run just the existing comparison uncached on native Windows
   with an independent console. Use two stable, reversible states: sole link
   disconnected with no eligible IPv4 default, then link up with an eligible
   IPv4 default (an isolated network is sufficient). Record SHA, test/subtest,
   result and exit code in each state. Alongside each observation capture
   active prefixes (including matches for `dst`), route and interface metrics,
   index/LUID, interface state and tunnel type, and both API results/errors.
   For an independent reference, compare the active section of `route print`
   with `Get-NetRoute -PolicyStore ActiveStore`, `Get-NetIPInterface` and
   `Get-NetAdapter` for the same family and index. Do not add the interface
   metric twice when a view already reports the effective metric. A configured
   default row alone is not evidence that it is usable. These are local table lookups;
   do not send a reachability probe. Keep raw tables and identifiers private.
3. Derive the expected eligible default(s) from independent OS observations,
   not from `DefaultInterface` or a second call to the selector. In
   `defaultroute_windows_test.go` correct the live comparison if the contract
   holds. Require `err == nil` and `ok == false` for an independently empty
   eligible set; otherwise require `ok == true` and a returned interface among
   the eligible minimum-metric defaults. Equal minima need not choose a
   particular index. Use destination index equality only when the winning
   route is demonstrably that unique eligible default; elsewhere keep the
   destination result as diagnostic evidence. Missing observations or API
   errors are not evidence of an empty set. Do not duplicate the production
   loop as the sole oracle, skip the disconnected case, or return early on a
   mismatch. Keep IPv6, tunnel-type and LUID exclusion coverage.
4. Make the negative assertion reproducible: a test-only case with no usable
   default and a nonzero destination index must reject a purported selection,
   and accept a genuine no-default result. Include a more-specific match and
   competing eligible defaults with different combined metrics in controlled
   test data so the oracle cannot silently accept the destination index or a
   higher-cost default. If independent evidence instead contradicts the
   product, retain the failing regression and report the topology, expected
   result and observed result to `lead` for a separate product task. Do not
   alter the selector or its callers to make the comparison pass.
5. Build the Windows test binary (`go test -c ./internal/winsys` in a
   disposable checkout); on native Windows run the focused suite with
   `go test -count=1 -json -run '^TestDefaultInterface' ./internal/winsys`
   in both states. Keep named assertions, skips and command exit codes, then
   restore the initial link, adapters and route state even on failure.

## Done when

- Before/after evidence distinguishes the two topologies and both APIs. The
  positive and no-default assertions actually execute; neither a connected
  retry nor an unavailable optional family stands in for the negative test.
  The controlled cases reject incorrect answers as well as accepting valid ones.
- A test-only correction builds and passes the relevant native named checks,
  or a demonstrated selector defect is handed off with a reproducible failing
  assertion and qualification stays blocked pending separate repair and native
  verification. Unexplained observations are not a pass. Raw evidence and the
  restoration comparison stay outside Git.

## Outcome

The original IPv4 assertion failed with the sole link down and passed with
it up. With the link down, `GetBestInterfaceEx` returned an index, but
`route print` listed no active IPv4 default. ActiveStore still listed a `/0`
on the disconnected adapter. With the link up, that default was active and
its effective metric matched the route metric plus the IPv4 interface metric.
The selector was correct in both states. No product code or policy changed.

The test now derives eligible minima from ActiveStore and
`GetAdaptersAddresses`. It requires an error-free no-default result for an
empty set, accepts any tied minimum otherwise, and requires destination
agreement only if the eligible default is the sole matching route. Missing or
unreadable observations fail the test. Controlled cases reject a spurious
selection even when the destination lookup succeeds, a more-specific route,
a higher-cost default and an excluded interface. After review, the test
decodes only PowerShell stdout and reports failures without dumping route
tables or adapter identifiers.

The final test binary built on Windows. The uncached focused suite exited
successfully in both states: 24 named passes and one skip with the link down,
25 passes with it up. Only the live LUID-exclusion test skipped without an
IPv4 default to exclude; the negative IPv4 assertion ran. IPv6 had no default
in either state, so this does not establish a positive live IPv6 result. The
final network snapshots matched the initial ones. Full release qualification
remains a separate task.
