# Increment 1514 — BOS array-reference validation through ParseSource

## Goal
Strengthen the public ParseSource contract for malformed BOS array references. Lexer-level validation failures must surface as positioned *lexer.LexError values, and ParseSource must not return a partial Program.

## Existing coverage audit
- [x] Lexer tests cover unaligned array offsets, exact record-boundary references, ranges beyond record bounds, character-data overlap, and empty-array offsets.
- [x] Parser unit tests cover negative/out-of-range BinaryArrayReference values, empty references, shared references, cycles, and depth boundaries.
- [x] ParseSource tests cover successful shared and cyclic references across all four BOS encodings.
- [ ] Add one focused ParseSource malformed-reference matrix for the integration gaps: unaligned offset, beyond-record range, target in character data, and range crossing into character data.
- [ ] Add a ParseSource success case for zero-length reference at the exact record-region end, if not already represented by an existing source-level test.
- [ ] Verify diagnostic, BOS source position, and no partial Program across top-level, array, procedure, and dictionary-value contexts.

## Scope and constraints
- Reuse bosParserObject and bosParserSource.
- Keep tests in parser/parser_test.go; do not add a new test file.
- Do not duplicate low-level Lexer tests; exercise the public ParseSource integration path.
- No production change unless a reproducible parser/lexer defect is found.

## Acceptance criteria
- [ ] Table-driven ParseSource integration matrix added without duplicate scenarios.
- [ ] gofmt and go test ./... pass.
- [ ] Lexer and Parser statement coverage each remain 100%.
- [ ] go test -race ./..., all three configured fuzz targets, and go vet ./... pass.
- [ ] Hosted CI passes on the exact final source SHA.

## Baseline
- Increment 1513 completed with CI #3802 / run 50675506307 passing all gates on source SHA 72765f742d830fa6ee33cdd24e064b611276e199.
- Main HEAD at planning time: 15e470150e9b4195b400c76ab0d079027d4059f5 (documentation-only commits after the tested source).

## Status
PLANNED — audit baseline recorded; implementation begins after plan archival.
