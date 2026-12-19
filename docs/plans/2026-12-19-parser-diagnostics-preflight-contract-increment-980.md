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


## Implemented in increment 980

- `169c8ee`: expected delimiter diagnostics now use the literal PostScript delimiters.
- `9dd4329`: renamed and corrected the unreachable-record preflight regression: malformed records beyond declared/reachable roots must not invalidate the sequence; the reachable root still resolves normally.
- `4c39b89`: replaced the malformed multi-node graph with a contiguous-reference two-node cycle entered from two different parent roots.
- `307a133`: corrected mixed shared-DAG topology so left and right branches use distinct scalar records while retaining shared cycle traversal.
- `65aa70d`: raised the shared dual-cycle root retry boundary to account for the full root→C→Z→W→X→Y→X closure path.
- Missing EOF composite cases now assert the explicit whole-stream preflight error; explicit EOF cases continue to assert the composite-specific boundary error.
- Go CI #3003's formatting diff was fixed in `344e18e`; its only reported diff was comment alignment in the multi-node cycle literal. CI #3004 was queued on that formatting-only revision; later code changes will require a fresh run.


## Additional boundary corrections

- `bc6abfe`: preflight failure cursor for tokens-after-EOF now remains zero; unknown-token error expectations use the actual `unknown token kind N` message; the empty-array reference test now makes the tested reference reachable from the declared root; the shared-subgraph depth test uses an explicit max depth of 5 for the failing path and 6 for the exact successful boundary; and the synthetic top-level EOF token is zero-width.
- CI interpretation correction: workflow steps `Collect lexer coverage` and `Collect parser coverage` use `continue-on-error: true`. Their green step conclusion means a profile was produced, not that all package tests passed. The 100% coverage enforcement step is a separate result. Parser/full-suite test success remains unverified until the non-continued baseline test step passes.
- Current Go CI #3011 / Runner Diagnostic #2625 queued for the current main revision.


Follow-up: commit `8d144f5` corrected the empty-array reference test's AST assertion to include the outer BOS wrapper and its one empty array root.
