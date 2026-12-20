# Increment 1514 — BOS array-reference validation through ParseSource

## Goal
Strengthen the public ParseSource contract for malformed BOS array references. Lexer-level validation failures must surface as positioned *lexer.LexError values, and ParseSource must not return a partial Program.

## Existing coverage audit
- [x] Lexer tests cover unaligned array offsets, exact record-boundary references, ranges beyond record bounds, character-data overlap, and empty-array offsets.
- [x] Parser unit tests cover negative/out-of-range BinaryArrayReference values, empty references, shared references, cycles, and depth boundaries.
- [x] ParseSource tests cover successful shared and cyclic references across all four BOS encodings.
- [x] Added a focused ParseSource malformed-reference matrix for unaligned offset, beyond-record range, target in character data, and range crossing into character data.
- [x] Added a ParseSource success case for a zero-length reference at the exact record-region end.
- [x] Matrix covers all four encodings and top-level, array, procedure, and dictionary-value contexts; asserts LexError type/message, BOS source position, and no partial Program.

## Changes
- Test-only change in parser/parser_test.go; no new test file and no production changes.
- Matrix source commit: 687606f140572667758c2bf2b7569ff8e0188fee.
- Formatting correction: 24146d9b7e05fab3a9b685c6b9e67309886ca9ab.

## Acceptance criteria
- [x] Table-driven ParseSource integration matrix added without duplicate scenarios.
- [x] gofmt and go test ./... pass.
- [x] Lexer and Parser statement coverage each remain 100%.
- [x] go test -race ./... passes.
- [x] All three configured fuzz targets pass.
- [x] go vet ./... passes.
- [x] Hosted CI passes on the exact final source SHA.

## CI acceptance
- CI #3804, run 50676199042, passed all workflow steps on source SHA 24146d9b7e05fab3a9b685c6b9e67309886ca9ab: gofmt, full tests, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.

## Status
COMPLETED — public ParseSource array-reference integration is covered and all hosted quality gates pass.
