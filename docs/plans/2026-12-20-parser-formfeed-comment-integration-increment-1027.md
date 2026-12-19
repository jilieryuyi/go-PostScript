# Increment 1027 — Form-feed comment boundary integration

Date: 2026-12-20
Branch: `main`
Base: `9ad3fb05dbfdb843aefe9f472f2a4424c7fc6423`

## Goal
Close a small Lexer-to-Parser integration gap: verify that a PostScript comment terminated by Form Feed separates adjacent tokens without losing byte-oriented source positions or AST token spans.

## Scope
- Extend the existing Parser module test file `parser/parser_test.go`.
- Use a source containing an integer, a comment terminated by Form Feed, a second integer, and a trailing comment.
- Assert exact Lexer token spans and EOF position, then assert Parser acceptance and AST span/value preservation.
- No production change unless the regression exposes a real defect; do not add a new test file.

## Checklist
- [x] Inspect existing Lexer Form Feed comment tests and Parser mixed-newline comment integration coverage.
- [x] Archive this incremental plan before implementation.
- [ ] Add the focused Lexer-to-Parser integration regression in `parser/parser_test.go`.
- [ ] Run gofmt and focused/full tests where execution is available; do not claim unexecuted checks.
- [ ] Inspect Go CI and Runner Diagnostic runs for the resulting test commit; record exact job state and logs availability.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and this plan with completion state.
