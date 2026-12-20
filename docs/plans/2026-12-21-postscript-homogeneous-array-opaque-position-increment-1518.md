# Increment 1518 — Homogeneous-array opaque payload source positions

## Goal
Verify that binary homogeneous-number-array tokens (type 149) preserve source positions when CR, LF, and CRLF bytes occur inside opaque numeric payloads or when a CR at the payload boundary pairs with an ASCII LF after the token.

## Existing coverage audit
- [x] Lexer has generic opaque-payload CRLF accounting and broad binary-token position tests.
- [x] Homogeneous-number-array tests cover numeric representations and ParseSource AST/value/source spans.
- [x] No dedicated homogeneous-array ParseSource test previously combined CR/LF payload bytes with a following ASCII token.
- [x] Added four focused ParseSource cases: CRLF inside payload, bare CR, bare LF, and CR at payload end paired with ASCII LF.
- [x] Asserted raw token bytes, token end position, following token start/end positions, and single-line CRLF accounting.

## Changes
- Test-only change in parser/parser_test.go; no new test file and no production changes.
- Test addition: 1de01fa8d1f3aaae5f26d245fa693d38a1198cb4.
- Corrected gofmt and byte/string comparison: 4ab7a35cd6fa3a0c4851bf0a8d777ad33b1c9255.

## Acceptance criteria
- [x] Source-position matrix added without duplicate generic opaque-token tests.
- [x] gofmt and go test ./... pass.
- [x] Lexer and Parser statement coverage each remain 100%.
- [x] go test -race ./... passes.
- [x] All three configured fuzz targets pass.
- [x] go vet ./... passes.
- [x] Hosted CI passes on the exact final source SHA.

## CI acceptance
- CI #3810, run 50677862710, passed all workflow steps on source SHA 4ab7a35cd6fa3a0c4851bf0a8d777ad33b1c9255: gofmt, full tests, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- Current main HEAD c0170b93ad0bad3c10cd7147e1edc55dfa3459aa is 10 documentation-only commits ahead of the tested source SHA; no source files changed after CI #3810.

## Status
COMPLETED — homogeneous-array opaque CR/LF source-position integration is covered and all hosted quality gates pass.
