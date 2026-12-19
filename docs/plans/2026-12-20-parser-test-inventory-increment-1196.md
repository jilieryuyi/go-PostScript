# Increment 1196 — Parser test inventory and coverage traceability

- Branch: `main`
- Status: Static inventory complete; executable coverage evidence remains blocked
- Goal: record existing Parser test-topic coverage so follow-up work does not duplicate already extensive regression suites.
- [x] Recheck current `parser/parser.go` and `parser/parser_test.go` on `main`.
- [x] Count named Parser test functions in the current consolidated test file: 545.
- [x] Inventory existing tests by topic: composite/dictionary parsing, BOS materialization and references, resolver ordering/panics, nesting depth, token/source-span validation, atom/structural payload validation, EOF framing, rollback/caching, and nil/unknown-token handling.
- [x] Reconfirm Go CI #3299 (`50550066755`) has zero jobs and zero artifacts.
- [ ] Obtain real `parser.cover` and `lexer.cover` artifacts from an authorized manual workflow dispatch.
- [ ] Compare `go tool cover -func` output against the static inventory and add only tests for confirmed uncovered statements.
- [ ] Keep the 100.0% Lexer/Parser statement-coverage gates unchanged.

## Scope

Documentation-only inventory. The count of test functions is not a coverage percentage and does not prove branches/statements execute.

## Validation

- No source or test code changed.
- Local Go tests and coverage profiles remain unavailable.
- CI remains unverified because the pending run has no allocated job.