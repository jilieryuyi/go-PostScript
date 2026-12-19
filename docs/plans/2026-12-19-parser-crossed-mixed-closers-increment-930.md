# Increment 930 — crossed mixed-composite closing delimiters

## Goal
Verify that crossed closing delimiters are diagnosed at the exact offending token inside mixed nesting, with full top-level rollback and stable cached errors.

## Scope
- Add a table-driven regression to the existing `parser/parser_test.go`.
- Exercise Array, Procedure, and Dictionary closers each appearing where a different composite kind is expected.
- Derive the offending closer token from Lexer output and assert exact token position and diagnostic.
- Assert no partial Program, parser cursor/depth rollback, and cached error identity on repeated Parse.
- No new test file; no production changes unless a concrete defect is exposed.

## Checklist
- [x] Inspect current mixed-composite rollback and delimiter diagnostics tests.
- [x] Added `TestParseCrossedMixedCompositeClosersReportExactTokenAndRollback` to `parser/parser_test.go`.
- [x] Verified each fixture's intended nesting and selected the first mismatched closing token from Lexer output.
- [ ] Update `docs/DEVELOPMENT_PLAN.md`, this plan, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- [x] Checked push CI: Go CI #2824 and Runner Diagnostic #2438 failed; both jobs returned `steps=null` and `logs_url=null`, so root cause is unknown. CI failure did not block progress.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a Go runtime is available.

## Validation constraints
Do not claim tests or coverage passed without execution. CI failure does not block continued development.
