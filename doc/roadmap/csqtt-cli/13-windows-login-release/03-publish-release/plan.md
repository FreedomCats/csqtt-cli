---
kind: task
status: todo
depends: [02-windows-qualification]
---

# Tag, verify and publish v0.8.1

## Task

Use the [stage 11 release procedure](../../11-release-080/plan.md) and existing
`.github/workflows/release.yml`. Ship all accepted changes since `v0.8.0` with the
matching shell and patched core; no backport, new platform or core migration.

## Done when

- **Before tagging:** review `v0.8.0..main`, prepare sanitized English notes and
  check privacy, licensing and release scope. Cover the Windows login fix without
  claiming live confirmation, and the [routing changes](../../09-backlog/03-routing-follow-ups/plan.md):
  separate direct/tunnel counters (П8), direct `-tun-uds` traffic without workers
  (П9), tunnel fallback for *later* TCP connections to a failed address (П10),
  and [IP-only sessions surviving domain updates](../../09-backlog/04-routing-update-sessions/plan.md)
  (П11). Preserve their documented limits; unrelated backlog is not a release gate.
  Remote `main`, the native qualification and successful normal Linux **and** Windows
  CI must identify the same final commit. Keep the tested SHA fixed whenever possible. If it changes, reconcile the diff and verify affected outputs; a report-only edit is not itself a reason to repeat the native suite.
  Only then may `lead` push the new lightweight `v0.8.1` tag at that SHA.
- **Before publication:** the tag-push workflow passed for that tag and created a
  draft. Download its Windows amd64 ZIP, Linux amd64 and arm64 tarballs and original
  `SHA256SUMS.txt`; verify the exact asset set, all hashes and `scripts/distcheck`
  against the downloads. Match the packaged cores to the same-run artifacts. From
  the extracted Windows amd64 and Linux amd64 archives run `csqtt-cli version`
  (v0.8.1, tagged commit, no dirty suffix, core 2.5.0) and the offline core startup
  probe (`--csqtt-cli-release-probe`: usage, exit 2). Check Linux arm64 with QEMU
  and matching runtime; distinguish archive execution, emulation and hosted
  release-core evidence and disclose any unexecuted probe as in stage 11. No live
  connection is required. A wrong SHA, failed workflow, missing asset, mismatch or
  failed smoke keeps the draft unpublished; do not silently replace or move the tag.
- **After publication:** verify that `v0.8.1` is public (not draft or prerelease),
  points at the accepted revision, and serves the same three archives and manifest
  with the verified hashes. Notes and roadmap outcome state the revision, actual
  checks, skips and limits without private diagnostics.
