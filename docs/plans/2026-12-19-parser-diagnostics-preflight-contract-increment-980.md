# Increment 980 — align Parser diagnostics and preflight contracts

- [x] Normalize Parser test expectations to the user-facing delimiter glyphs emitted by diagnostics: `] `, `}`, and `>>`, rather than internal Token kind identifiers.
- [x] Align missing-EOF composite cases with the whole-stream preflight contract and retain explicit-EOF composite-boundary checks.
- [x] Review unreachable BOS object-table tail tests against the documented reachable-root validation rule; only reachable records should be required to pass structural preflight.
- [x] Correct the shared multi-node cycle fuzz graph and verify path-local cycle closure from each root.
- [x] Correct remaining shared-DAG and dual-cycle retry depth boundaries from actual traversal depth.
- [ ] Inspect remaining source-span expectation failures against byte-based lexer positions, without changing valid lexer behavior to match stale offsets.
- [x] Keep all Parser tests in `parser/parser_test.go`; no test-file split.
- [ ] Run Go CI with formatting gate, full test suite, race, fuzz, and Vet; record exact outcomes.

## Evidence

- `169c8ee`: delimiter diagnostics now assert PostScript glyphs (`]`, `}`, `>>`) rather than enum identifiers.
- `2f0a0e5`: shared-DAG/cycle parity assertions distinguish the path that expands the shared node from the path that closes the active cycle.
- `344e18e`: corrected multi-node cycle fixture comments to match its contiguous object-reference ranges.
- `9dd4329`: missing-EOF composite expectation now matches whole-stream preflight; unreachable BOS tail fixtures now assert that unreachable records do not invalidate reachable roots and that resolver calls occur only for reachable roots.

## Verification

- Latest main HEAD: `9dd43291bdc7244beba51af065901c50d582ba15`.
- Go CI Run `50502279522` (#3006): cancelled; its test job is marked cancelled and provides no test evidence.
- Runner Diagnostic Run `50502279414` (#2620): job was queued at last inspection; no steps or logs available yet.
- No local Go execution was performed. Formatting, focused/full tests, race, fuzz, Vet, and coverage remain unverified; do not claim a pass.
