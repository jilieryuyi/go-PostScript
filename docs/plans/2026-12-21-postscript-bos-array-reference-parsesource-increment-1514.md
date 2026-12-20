# Increment 1514 — BOS array-reference validation through ParseSource

## Goal
Strengthen the public ParseSource contract for malformed BOS array references. Lexer-level validation failures must surface as positioned *lexer.LexError values, and ParseSource must not return a partial Program.

## Existing coverage audit
- [x] Lexer tests cover unaligned array offsets, exact record-boundary references, ranges beyond record bounds, character-data overlap, and empty-array offsets.
- [x] Parser unit tests cover negative/out-of-range BinaryArrayReference values, empty references, shared references, cycles, and depth boundaries.
- [x] ParseSource tests cover successful shared and cyclic references across all four BOS encodings.
- [x] Added a focused ParseSource malformed-reference matrix for unaligned offset, beyond-record range, target in character data, and range crossing into character data.
- [x] Added a ParseSource success case for a zero-length reference at the exact record-region end.
- [x] The matrix covers all four encodings and top-level, array, procedure, and dictionary-value contexts; asserts LexError type/message, BOS source position, and no partial Program.

## Changes
- Test-only change in parser/parser_test.go; no new test file and no production changes.
- Source commit: 687606f140572667758c2bf2b7569ff8e0188fee.
- Cases exercise public ParseSource integration without duplicating the lower-level Lexer test suite.

## Acceptance criteria
- [x] Table-driven ParseSource integration matrix added without duplicate scenarios.
- [ ] gofmt and go test ./... pass.
- [ ] Lexer and Parser statement coverage each remain 100%.
- [ ] go test -race ./..., all three configured fuzz targets, and go vet ./... pass.
- [ ] Hosted CI passes on the exact final source SHA.

## Baseline and CI
- Increment 1513 completed with CI #3802 / run 50675506307 passing all gates on source SHA 72765f742d830fa6ee33cdd24e064b611276e199.
- CI #3803 / run 50676015119 is running against the new source SHA 687606f140572667758c2bf2b7569ff8e0188fee.

## Status
IN PROGRESS — public ParseSource matrix committed; final quality gates pending.
