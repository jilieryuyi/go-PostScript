# Increment 793 — BOS shared-reference graphs inside ASCII dictionaries

- [x] Inspect existing shared/cyclic BOS graph tests and mixed ASCII/BOS depth tests.
- [x] Identify uncovered composition: one BOS with multiple top-level roots sharing nested binary-array references while parsed as an operand inside an ASCII dictionary/procedure context.
- [ ] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [ ] Generate ASCII composite nesting with BOS shared roots and nested shared array references.
- [ ] Verify each root materializes the expected independent AST subtree and preserves root order/value.
- [ ] Exercise exact depth success and one-level-over failure for the shared-reference graph.
- [ ] Add a cycle variant at the deepest boundary; verify finite materialization or correct depth rejection.
- [ ] Verify failure returns no partial Program, rolls back cursor/depth, and repeated Parse returns cached error.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` beside existing binary shared/cyclic-reference tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.