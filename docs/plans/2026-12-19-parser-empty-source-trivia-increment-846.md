# Increment 846 — empty source and trivia-only parsing

Date: 2026-12-19  
Branch: `main`  
Status: **Implementation complete; runtime validation pending**

## Goal
Verify the public `ParseSource` entry point returns a valid empty Program for an empty source and for sources containing only PostScript whitespace/comments, including each supported line-ending form.

## Plan
- [x] Archive this plan before implementation.
- [x] Add a table-driven integration test to the existing `parser/parser_test.go`; do not create a new test file.
- [x] Cover empty input, all PostScript whitespace bytes, EOF-terminated comments, and comments terminated by CR, LF, CRLF, or Form Feed.
- [x] Assert a non-nil Program with zero nodes and no error for every case.
- [x] Keep this as parser integration coverage; do not duplicate lower-level Lexer tests or change production code without a demonstrated defect.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, race, vet, and Parser coverage when runtime access is available.
- [ ] Update the development plan and status with implementation and validation outcomes.

## Acceptance
- `ParseSource` returns a non-nil empty Program for all trivia-only inputs.
- Comments terminate consistently at EOF, CR, LF, CRLF, and Form Feed.
- All tests remain grouped in the existing Parser test file.
