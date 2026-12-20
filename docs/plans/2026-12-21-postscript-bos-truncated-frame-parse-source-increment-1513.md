# Increment 1513 — BOS truncated-frame rejection through ParseSource

## Goal
Audit and strengthen the public `ParseSource` contract for malformed/truncated Binary Object Sequence (BOS) frames. Malformed binary input must return a positioned `*lexer.LexError` and never expose a partial `Program`.

## Audit results
- [x] Normal and extended header truncation boundaries are already covered in Lexer and ParseSource tests.
- [x] Fixed-size object-record truncation is covered across all four BOS encodings and enclosing contexts.
- [x] Extended header invalid lengths and zero extended count are covered.
- [x] Invalid object scalar fields, undefined types, and subsidiary record tags are covered.
- [x] Added public ParseSource matrix for malformed Name/String character-data offsets, payload-crossing ranges, and object-record aliases in existing `parser/parser_test.go`.
- [x] Full hosted CI pending on the final regression source SHA; do not mark complete until all gates pass.

## Scope
- Exercise Name and String offsets outside the declared BOS payload, ranges crossing the payload boundary, and offsets aliasing object-record bytes.
- Cover BOS token variants 128–131 and top-level, array, procedure, and dictionary-value contexts.
- Assert positioned `*lexer.LexError`, non-empty diagnostic, and atomic ParseSource failure.
- Reuse helpers and consolidate cases in `parser/parser_test.go`; no new test file.
- Change production code only if a reproducible defect is found.

## Acceptance criteria
- [x] Missing malformed character-data matrix added without duplicate cases.
- [ ] `gofmt` clean and `go test ./...` passes.
- [ ] Lexer and Parser statement coverage each remain 100.0%.
- [ ] `go test -race ./...`, all three configured fuzz targets, and `go vet ./...` pass.
- [ ] Hosted CI passes on the exact final source SHA.

## CI baseline
- CI #3796 passed all workflow steps on source SHA `ab5837365df04e877cb5904633f5d1a5182d9bc1`, including gofmt, full tests, 100% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- The current main HEAD includes the plan/log archive commit `c866b73f330141927d0103df5305e359cca4e2cf`; no source change has been made since the CI-tested source SHA.

## Status
IN PROGRESS — audit complete; add the missing ParseSource character-data boundary matrix next.

 
## Implementation
- [x] Added `TestParseSourceBOSRejectsMalformedCharacterDataRangesAcrossContexts` in `parser/parser_test.go`.
- [x] Covered type 3, type 6, and type 5 malformed offsets/ranges and object-record aliases.
- [x] Covered all four BOS variants and all four enclosing source contexts.
- [x] Asserted `*lexer.LexError`, diagnostic, BOS introducer position, and no partial Program.
- [ ] CI pending on source SHA `b715715e4369cb6567b281c6ac7cf77da93ceff9`.
