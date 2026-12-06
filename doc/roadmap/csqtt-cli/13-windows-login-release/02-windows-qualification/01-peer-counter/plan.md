---
kind: task
status: done
detailed: true
---

# Resolve the peer counter failure

## Task

`listen_peer::tests::without_pin_replies_follow_the_last_sender` observed 44 bytes
instead of 88; it never reached the assertion about the reply destination. Establish
whether both datagrams completed processing and how each was counted. Preserve both
the unpinned last-sender contract and pinned-peer isolation (architecture decisions
Р2, Р4 and patches П2, П8). This check can run locally before [native
qualification](../03-final-matrix/plan.md).

## Steps

1. Start with the existing synthetic loopback fixture in
   `scripts/vendorcore/files/rust-client/listen_peer.rs:230–282,312–363`.
   Run the named Rust test locally, e.g. from `core/rust-client` with
   `cargo test --locked listen_peer::tests::without_pin_replies_follow_the_last_sender -- --exact`.
   Check that one test actually ran. Record what the failing run proves and
   whether it reproduces locally; a passing retry does not explain the sample.
2. Trace the two sends separately. In `core/rust-client/dispatcher.rs:1192–1206`
   admission updates the peer **before** dispatch, but uplink credit is applied
   **after** dispatch. Distinguish receive, admit/drop, dispatch outcome and
   resulting credit with bounded test observations. In particular both sends use
   the same inner SYN: check whether both are direct under the fixture conditions
   (`dispatcher.rs:1437–1447`, `direct_relay.rs:737–744`). Neither scheduling delay
   nor a routing change is established by the value 44.
3. Make the fixture wait for an observable processing boundary, not a fixed
   sleep. Use a bounded wait that reports the missing step and last observation;
   the deadline fails the test, it does not signal success. For positive deltas
   check the **exact** credited lengths after processing. For the shared pinned
   cases, an unchanged counter (especially zero) cannot acknowledge receipt of a
   rejected datagram: establish that the reader handled the negative input before
   sampling. Keep the two distinct loopback senders and the actual reply socket
   assertions; do not replace integration coverage with a gate-only unit test.
   If the fixture depends on an unrelated relay outcome, isolate that dependency
   using synthetic traffic, and document the evidence for the change.
4. Change the vendor source under `scripts/vendorcore/files/` (and test-only
   wiring via `scripts/vendorcore/rules.go` only if needed). Regenerate with
   `go run ./scripts/vendorcore -upstream <pinned-checkout>` and inspect the
   generated diff in `core/`. Do not hand-edit the generated copy or update the
   upstream pin. If tracing demonstrates a product regression, keep the failing
   synthetic case and report the evidence to `lead` for a separate reviewed fix;
   do not adapt the expected result to current behaviour.
5. From the repository root verify `go run ./scripts/vendorcore -check -upstream
   <pinned-checkout>`, `go run ./scripts/buildcore` and `go run ./scripts/buildcore
   -test`. Inspect the individual peer test results as well as the suite result.
   Use local results to accept the repair, not to claim a Windows pass.

## Done when

- The evidence distinguishes fixture behaviour from any demonstrated product
  defect, states any limit on reproducing the original run, and explains why
  the repaired test cannot pass on a missed second input. A longer sleep, a
  passing retry, a skipped case or a weaker byte assertion is not evidence.
- The unpinned test observes one then two full packet lengths and a reply only
  to the last sender. Both pinned integration tests still prove the foreign
  input is not credited and cannot redirect the reply, including before the
  pinned sender's first input.
- Vendor verification, the native local build and the Rust suite pass with the
  reviewed change; any separate product fix needed to meet these criteria has
  been accepted. The upstream pin and runtime peer/accounting contracts are intact.

## Outcome

The original test reproduced 44 instead of 88 in a loopback-only run. The
reader admitted both 44-byte SYNs and selected the second sender for replies.
The first dispatch was `Direct`. After its TCP connect failed, the relay's
failure memory sent the second SYN towards the tunnel; with no workers it was
`Dropped` and earned no credit. Waiting longer would not change that result.
The original Windows run did not trace dispatch, so its cause is not known.

The fixture now sends an ACK for a synthetically established direct flow: no
outer connect is needed. It still uses the real UDP reader, dispatcher and
accounting. Each send must produce its own observed result before the next
send or reply check. Without a pin, the test requires exactly 40 then 80
direct bytes. With a pin, a test-only counter in the reader acknowledges each
rejection before the test checks that no bytes were credited. All three tests
verify the reply on both sockets, including the case where the pinned sender
has not sent anything yet.

The three named tests passed individually. Vendor verification against the
unchanged pin, the native build and the default Rust suite passed locally
(419 passed, 13 ignored). No runtime change or separate product defect was
identified. Native Windows qualification remains a separate task.
