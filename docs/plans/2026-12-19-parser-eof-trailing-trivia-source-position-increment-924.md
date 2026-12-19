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
- [x] Archived plan before implementation.
- [x] Tests remain in existing `parser/parser_test.go`.
- [x] Covered trailing LF and CRLF.
- [x] Covered a trailing PostScript comment and mixed tab/comment/CRLF/spaces suffix.
- [x] Asserted zero-width EOF and exact byte offset, line, and column at source end.
- [x] Asserted successful one-node AST and preserved final integer-token span before trailing trivia.
- [x] No production change or additional test file.
- [x] Go CI run #2816 and Runner Diagnostic #2430 were created for test commit `9de63c083de59cbe7abd02719c48735fd47b4bdf`; both jobs completed with `failure`, but `steps=null` and `logs_url=null`, so the root cause is unknown. CI failure did not block progress.
- [ ] Local gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no pass or coverage percentage is claimed.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise record checks as unexecuted and do not claim passing tests or coverage.
