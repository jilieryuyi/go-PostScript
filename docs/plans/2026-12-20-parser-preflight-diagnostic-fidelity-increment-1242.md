# Increment 1242 — Parser payload preflight and diagnostic fidelity

Date: 2026-12-20
Branch: `main`

## CI evidence
- Latest known completed failure diagnostics are from CI #3347, whose Parser coverage job reported:
  - malformed atom payload errors were detected only after earlier valid tokens had advanced `Parser.pos`;
  - invalid negative source spans normalized their diagnostic offset to zero although tests require the original offending token start;
  - binary-object graph/snapshot tests reported cycle expansion and overlapping-slice snapshot mismatches;
  - a test panic at `parser/parser_test.go:39910` aborted the Parser test process, leaving the generated Parser coverage profile at 0.0%.
- CI #3359 targets the latest VM regression test commit and remains queued; its results are not yet available.

## Tasks
- [x] Archive this incremental plan before Parser changes.
- [x] Trace malformed atom cursor failures to missing all-token payload validation in `validateTokenStreamSourceOrder`.
- [x] Trace negative-offset diagnostic mismatch to `normalizeDiagnosticPosition` in the source-span preflight path.
- [ ] Preflight atom and homogeneous numeric-array payloads before parser traversal, without invoking resolver callbacks.
- [ ] Preserve the original offending token position for invalid source spans.
- [ ] Investigate binary-object reference-cycle expansion failures and correct tests/implementation only after identifying the source of divergence.
- [ ] Investigate transitive overlapping byte/object slice cloning failures; prevent test panics so coverage data can be emitted.
- [ ] Keep Parser tests consolidated in `parser/parser_test.go`.
- [ ] Run fresh CI and obtain a real Parser coverage profile; target 100.0% Parser coverage.

## Status
CI diagnostics identify deterministic Parser preflight defects and separate unresolved BOS graph/snapshot defects. No coverage pass is claimed.
