# Increment 793 — BOS shared-reference graphs inside ASCII dictionaries

- [x] Inspect existing shared/cyclic BOS graph tests and mixed ASCII/BOS depth tests.
- [x] Identify uncovered composition: one BOS with multiple top-level roots sharing nested binary-array references while parsed as an operand inside an ASCII dictionary/procedure context.
- [x] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [x] Generate ASCII composite nesting with BOS shared roots and nested shared array references.
- [x] Verify each root materializes the expected independent AST subtree and preserves root order/value.
- [x] Exercise exact depth success and one-level-over failure for the shared-reference graph.
- [x] Add a cycle variant at the deepest boundary; verify finite materialization or correct depth rejection.
- [x] Verify failure returns no partial Program, rolls back cursor/depth, and repeated Parse returns cached error.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` beside existing binary shared/cyclic-reference tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.
## Implementation outcome
- Added `FuzzParserBOSSharedReferencesInsideASCIIComposites` to existing `parser/parser_test.go`; no new test file.
- Builds mixed ASCII array/procedure/dictionary nesting around a BOS whose two top-level roots share a nested binary-array reference.
- Verifies both materialized AST subtrees, root order and terminal integer value, exact-depth success, one-level-over rejection, cursor/depth rollback, and cached repeated errors.
- Adds a self-referential BOS array variant at the cycle-closing depth boundary and one level below it.
- No production code changes.
- Runtime validation (gofmt, fuzz execution, parser/full tests, race, vet) remains pending; no pass claimed.
- CI: no push workflow runs were returned for implementation commit `ad6d16f8e3278adc1ce77b9fd4f61f127fbfdff3`; CI outcome unavailable and does not block development.
