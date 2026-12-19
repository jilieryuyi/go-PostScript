# Increment 980 — align Parser diagnostics and preflight contracts

- [ ] Normalize Parser test expectations to the user-facing delimiter glyphs emitted by diagnostics: `]`, `}`, and `>>`, rather than internal Token kind identifiers.
- [ ] Align missing-EOF composite cases with the whole-stream preflight contract and retain explicit-EOF composite-boundary checks.
- [ ] Review unreachable BOS object-table tail tests against the documented reachable-root validation rule; only reachable records should be required to pass structural preflight.
- [ ] Correct the shared multi-node cycle fuzz graph and verify path-local cycle closure from each root.
- [ ] Correct remaining shared-DAG and dual-cycle retry depth boundaries from actual traversal depth.
- [ ] Inspect source-span expectation failures against byte-based lexer positions, without changing valid lexer behavior to match stale offsets.
- [ ] Keep all Parser tests in `parser/parser_test.go`.
- [ ] Run Go CI with formatting gate, full test suite, race, fuzz, and Vet; record exact outcomes.

## Evidence

Go CI #3003 exposed broad Parser test failures. Several groups expect enum names where the implementation intentionally reports PostScript delimiter glyphs. Missing-EOF cases conflict with the complete-token-stream preflight. BOS unreachable-tail tests conflict with the existing rule that only top-level roots and recursively reachable records are validated. Shared graph fixtures also need to match actual contiguous reference ranges and path-local recursion.

## Verification

Pending. CI #3004 is queued for the formatting correction commit.
