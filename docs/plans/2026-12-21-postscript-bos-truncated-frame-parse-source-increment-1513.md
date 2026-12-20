# Increment 1513 — BOS character-data range validation through ParseSource

## Goal
Verify malformed BOS Name/String character-data references through the public `ParseSource` API. Failures must be positioned `*lexer.LexError` values and must not return a partial `Program`.

## Audit findings
- [x] Normal and extended header truncation boundaries are already covered in Lexer and ParseSource tests.
- [x] Fixed-size object-record truncation is covered across BOS encodings and parser contexts.
- [x] Extended header lengths/counts, invalid scalar fields, undefined object types, and subsidiary record tags have existing tests.
- [x] Existing `TestParseSourceBOSRejectsMalformedCharacterDataRangesAcrossContexts` covers Name, immediately evaluated Name, and String offsets outside payload bounds, ranges crossing payload end, and offsets aliasing the object-record region.
- [x] The matrix checks all four BOS encodings, top-level/array/procedure/dictionary-value contexts, diagnostic text, BOS introducer position, and failure atomicity.
- [x] Added exact end-of-payload offset cases for both Name and String.
- [x] Removed the redundant duplicate matrix; tests remain consolidated in `parser/parser_test.go`.

## Changes
- Test-only changes; no production implementation changes.
- No new test files.
- Matrix addition: `348bef87a351af9a2c85147687f4903c27b6b1b1`.
- Duplicate cleanup: `7a2daa8791b2a3143fe97ef5bff75e591b0b18cf`.
- Exact payload-end cases: `0f3fa73277094a08cba184f4664f7185ef943837`.
- Formatting and diagnostic corrections: `72765f742d830fa6ee33cdd24e064b611276e199`.

## Acceptance criteria
- [x] Malformed Name/String range cases consolidated without duplicate test functions.
- [x] `gofmt` clean.
- [x] `go test ./...` passes.
- [x] Lexer and Parser statement coverage each remain 100.0%.
- [x] `go test -race ./...` passes.
- [x] All three configured fuzz targets pass.
- [x] `go vet ./...` passes.
- [x] Hosted CI passes on the exact final source SHA.

## CI acceptance
- CI #3802, run `50675506307`, passed all steps on source SHA `72765f742d830fa6ee33cdd24e064b611276e199`: formatting, full tests, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- The current main HEAD `2fd7dce1e31d5345d6189a88ef6f04d12d575a83` is three documentation-only commits ahead of the tested source SHA; no source files changed after CI #3802.

## Status
COMPLETED — all planned tests and quality gates passed; no production-code defect was found in this increment.
