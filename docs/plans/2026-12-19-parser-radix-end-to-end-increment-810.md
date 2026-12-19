# Increment 810 — end-to-end radix number parsing matrix

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: parser
- Scope: verify that all supported radix digit values survive the complete source → lexer → parser pipeline, not only the lexer's internal numeric converter.
- Prior work: Increment 809 exhaustively tested all legal radix digit values in lexer internals; parser atom tests cover representative decimal numbers but do not exercise the complete radix matrix.
- Test placement: extend existing `parser/parser_test.go`; no new test file.
- Acceptance criteria:
  - [ ] For each radix 2..36 and every legal digit, ParseSource produces exactly one Integer AtomNode with the expected int64 value.
  - [ ] For alphabetic digits, verify both lowercase and uppercase source spellings through ParseSource.
  - [ ] Verify source text and source spans are preserved for each parsed radix atom.
  - [ ] Verify a multi-digit radix value is preserved through AST construction.
  - [ ] Update development plan/status and parser/lexer coverage records.
  - [ ] Runtime tests/gofmt/coverage not claimed unless actually executed.
  - [ ] Check CI and record diagnostics; CI failures do not block development.

