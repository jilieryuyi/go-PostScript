# Increment 1154 — Preserve nil versus non-nil zero-capacity token payloads

- Branch: `main`
- Scope: Parser constructor snapshot semantics for empty mutable payload slices.
- Rationale: `NewWithMaxDepth` deep-clones token payload graphs. Empty slices with zero capacity have no mutable backing range, but nil and non-nil empty slices are observably distinct Go values. Lock this boundary down for the three supported slice payload families without fragmenting the parser test suite.

## Tasks
- [ ] Add one consolidated regression test to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Cover nil and non-nil zero-length/zero-capacity `[]any` and `[]byte` token payloads.
- [ ] Cover nil and non-nil zero-length/zero-capacity BOS `[]lexer.BinaryObject` object tables.
- [ ] Assert cloned payloads preserve nilness and exact len/cap metadata.
- [ ] Run gofmt, focused test, `go test ./...`, race, vet, and Lexer/Parser coverage workflow; record only observed results.
- [ ] Inspect Go CI and Runner Diagnostic after the implementation commit; distinguish runner-allocation failures from code/test failures.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, `DEVELOPMENT_LOG.md`, and `docs/PARSER_COVERAGE.md`.

## Acceptance criteria
The parser snapshot preserves nil versus non-nil empty-slice semantics for each supported mutable payload family; tests remain grouped in `parser/parser_test.go`; no validation is marked passed without execution evidence.

## Status
Planning archived; implementation and validation pending.
