# Increment 1413 — Exhaustive binary-introducer bytes in lexical contexts

Date: 2026-12-20
Branch: `main`

## Goal
Close the previously identified Lexer test gap for bytes 128–159: prove every binary-token introducer byte remains ordinary payload inside parenthesized strings and ordinary comment data until a line ending.

## Planned work
- [x] 1413.1 Reconfirm the gap from the existing Lexer implementation and grouped tests; no production behavior change is indicated.
- [ ] 1413.2 Add one table/matrix regression test to the existing `lexer/lexer_test.go`; do not create a new test file.
- [ ] 1413.3 Assert string payload/source text and comment tokenization for every byte from 128 through 159.
- [ ] 1413.4 Run gofmt, focused Lexer tests, and `go test ./...` where execution is available.
- [ ] 1413.5 Commit the test-only change directly to `main`.
- [ ] 1413.6 Reconcile this plan and `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`; continue monitoring CI #3588.

## Constraints
- Keep all Lexer tests grouped in `lexer/lexer_test.go`.
- No production changes unless the new regression test exposes a concrete defect.
- Do not claim hosted CI validation until the relevant run has completed.
