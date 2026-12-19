# Increment 925 — empty Dictionary delimiter and following-root boundaries

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Strengthen the parser boundary coverage for empty literal dictionaries when trivia occurs between delimiters. Verify the closing delimiter is consumed exactly once, subsequent top-level objects remain separate, and AST token source spans remain faithful.

## Design
- Add one table-driven test to existing parser/parser_test.go.
- Cover adjacent delimiters, comment plus LF between delimiters, and CRLF-separated delimiters with a preceding and following top-level atom.
- Tokenize each source with lexer.New(...).All(), parse with ParseSource, and compare dictionary opening-token spans to lexer tokens.
- Assert dictionary is literal and empty, root ordering/value preservation, and EOF cursor behavior where directly observable via Parser.

## Acceptance
- [ ] Archive plan before implementation.
- [ ] Keep test in existing parser/parser_test.go.
- [ ] Cover adjacent empty dictionary delimiters.
- [ ] Cover comment/LF trivia and CRLF trivia between delimiters.
- [ ] Assert empty DictionaryNode, literal execution flag, opening-token span, root ordering, and following atom.
- [ ] No production changes and no additional test file unless a defect is exposed.
- [ ] Record CI/runtime validation honestly; CI failures do not block development.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise record checks as unexecuted; do not claim passing tests or coverage.
