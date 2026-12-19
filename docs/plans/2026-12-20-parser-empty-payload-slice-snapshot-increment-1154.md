# Increment 1154 — Preserve nil versus non-nil zero-capacity token payloads

- Branch: `main`
- Scope: Parser constructor snapshot semantics for empty mutable payload slices.
- Rationale: `NewWithMaxDepth` deep-clones token payload graphs. Empty slices with zero capacity have no mutable backing range, but nil and non-nil empty slices are observably distinct Go values. Lock this boundary down for the three supported slice payload families without fragmenting the parser test suite.

## Tasks
- [x] Audited existing grouped coverage; an additional proposed test was found to duplicate broader existing regressions and was removed in follow-up commit.
- [x] Existing `TestNewPreservesNilEmptyAndZeroLengthPayloadSemantics` and `TestNewPreservesNilnessOfZeroCapacityPayloads` cover nil/non-nil empty `[]any` and `[]byte`.
- [x] Existing tests cover nil/non-nil empty BOS object tables and nested/cyclic graph identity.
- [x] Existing tests assert nilness, len/cap, capacity-tail isolation, and append isolation.
- [ ] Run gofmt, focused test, `go test ./...`, race, vet, and Lexer/Parser coverage workflow; local clone and runner execution are unavailable, so no test pass is claimed.
- [x] Inspect Go CI and Runner Diagnostic after the implementation commit; Go CI run `50541693367` is pending with zero jobs returned; Runner Diagnostic `50541693403` is queued with one job (`155950772917`) not started and no steps/logs exposed. This is runner-allocation pending, not a code/test failure.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, `DEVELOPMENT_LOG.md`, and `docs/PARSER_COVERAGE.md`.

## Acceptance criteria
The parser snapshot preserves nil versus non-nil empty-slice semantics for each supported mutable payload family; tests remain grouped in `parser/parser_test.go`; no validation is marked passed without execution evidence.

## Status
Plan archived; duplicate regression removed after audit because broader existing tests already cover the requested semantics. Validation remains pending.
