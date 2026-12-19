# Increment 926 — empty Procedure delimiter and following-root boundaries

## Goal
Close the source-level boundary-assertion gap for empty Procedure composites, complementing Increment 925's empty Dictionary delimiter coverage without duplicating the broad empty-composite smoke test.

## Scope
- Keep all Parser regression cases in `parser/parser_test.go`.
- Cover adjacent `{}`, PostScript comment/LF trivia between delimiters, and CRLF trivia with surrounding top-level roots.
- Assert executable Procedure semantics, empty children, exact opening-token identity/span, root ordering, and final parser cursor/depth.
- No production-code change unless the regression exposes a concrete parser defect.

## Checklist
- [x] Inspect existing empty-composite tests and Increment 925 boundary coverage; confirm the missing assertion is source-level Procedure delimiter identity/trivia/root boundaries.
- [x] Add `TestParseEmptyProcedureTriviaPreservesDelimiterAndRootBoundaries` to existing `parser/parser_test.go`; no new test file or production-code change.
- [x] Review fixture bytes and expected source spans/roots: adjacent braces, comment/LF, CRLF with surrounding integer roots; assert exact opening-token identity, one-byte span, executable empty Procedure, root order, and cursor/depth.
- [ ] Archive plan, development status, and development log incrementally.
- [ ] Run gofmt, focused Parser test, `go test ./...`, race, vet, and independent Lexer/Parser coverage when an executable Go environment is available.
- [ ] Record only observed test/CI results; 100% statement coverage remains unclaimed until measured.

## Validation constraints
CI failures or unavailable runners do not block the next development increment. Unexecuted checks remain explicitly pending.
