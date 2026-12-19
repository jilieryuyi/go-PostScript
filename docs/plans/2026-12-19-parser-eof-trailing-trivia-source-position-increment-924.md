# Increment 924 — EOF source positions after trailing trivia

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Verify end-to-end that lexer-produced EOF tokens are zero-width and located at the physical end of the source after trailing whitespace and comments, including LF and CRLF line endings.

## Design
- Add a table-driven regression test to the existing parser/parser_test.go.
- Obtain tokens from lexer.New(source).All() and parse the complete stream.
- Cover trailing LF, trailing CRLF, trailing PostScript comment, and mixed trailing whitespace/comment.
- Assert EOF Start == End, exact byte offset, line, and column at end-of-source.
- Assert the last syntax token ends before EOF when trailing trivia exists and that Parse succeeds with the expected AST.

## Acceptance
- [ ] Archive plan before implementation.
- [ ] Keep tests in existing parser/parser_test.go.
- [ ] Cover LF and CRLF trailing trivia.
- [ ] Cover comment-only and mixed whitespace/comment suffixes.
- [ ] Assert EOF zero-width span and exact end-of-source position.
- [ ] Assert AST and final syntax-token span.
- [ ] No production change or extra test file unless a defect is exposed.
- [ ] Record CI/runtime validation accurately; CI failures do not block progress.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise record checks as unexecuted and do not claim passing tests or coverage.
