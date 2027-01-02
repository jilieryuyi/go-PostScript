# Increment 929 — mixed composite EOF diagnostic matrix

## Goal
Expand source-level EOF diagnostics for mixed Array, Procedure, and Dictionary nesting, including LF and CRLF transitions.

## Scope
- Extend the existing `TestParseNestedCompositeEOFDiagnostics` table in `parser/parser_test.go`.
- Add mixed nesting permutations whose innermost composite differs.
- Include multiline LF/CRLF fixtures.
- Assert innermost expected closing delimiter and exact EOF byte offset, line, and column using the existing test harness.
- No new test file and no production changes unless a concrete defect is exposed.

## Checklist
- [x] Inspect existing nested EOF diagnostics and CRLF token-span tests.
- [x] Added six mixed nesting and newline fixtures to the existing table-driven test.
- [x] Independently calculated expected EOF line/column values from the decoded source bytes; existing harness checks byte offset using `len(source)`.
- [ ] Update `docs/DEVELOPMENT_PLAN.md`, this plan, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
- [x] Checked push CI for the newline-fixture correction commit: Go CI #2823 and Runner Diagnostic #2437 failed; both jobs returned `steps=null` and `logs_url=null`, so root cause is unknown. Development continued.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage when a Go runtime is available.

## Validation constraints
Do not claim tests or coverage passed without execution. CI failure does not block continued development.
