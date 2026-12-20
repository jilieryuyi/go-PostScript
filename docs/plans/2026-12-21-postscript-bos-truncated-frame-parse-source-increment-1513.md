# Increment 1513 — BOS character-data range validation through ParseSource

## Goal
Verify malformed BOS Name/String character-data references through the public `ParseSource` API. Failures must be positioned `*lexer.LexError` values and must not return a partial `Program`.

## Audit findings
- [x] Normal and extended header truncation boundaries are already covered in Lexer and ParseSource tests.
- [x] Fixed-size object-record truncation is covered across BOS encodings and parser contexts.
- [x] Extended header lengths/counts, invalid scalar fields, undefined object types, and subsidiary record tags have existing tests.
- [x] Existing `TestParseSourceBOSRejectsMalformedCharacterDataRangesAcrossContexts` covers Name, immediately evaluated Name, and String offsets outside payload bounds, ranges crossing payload end, and offsets aliasing the object-record region.
- [x] The existing matrix checks all four BOS encodings, top-level/array/procedure/dictionary-value contexts, diagnostic text, BOS introducer position, and failure atomicity.
- [x] Added exact end-of-payload offset cases for both Name and String to make the boundary explicit.
- [x] Removed the redundant duplicate matrix; tests remain consolidated in `parser/parser_test.go`.

## Changes
- Test-only changes; no production implementation changes.
- No new test files.
- Source commit adding the existing malformed-range matrix: `348bef87a351af9a2c85147687f4903c27b6b1b1`.
- Redundant matrix cleanup: `7a2daa8791b2a3143fe97ef5bff75e591b0b18cf`.
- Exact payload-end boundary cases: `0f3fa73277094a08cba184f4664f7185ef943837`.

## Acceptance criteria
- [x] Malformed Name/String range cases consolidated without duplicate test functions.
- [ ] `gofmt` clean and `go test ./...` pass on the final source SHA.
- [ ] Lexer and Parser statement coverage each remain 100.0% on final source SHA.
- [ ] `go test -race ./...`, all three configured fuzz targets, and `go vet ./...` pass on final source SHA.
- [ ] Hosted CI passes on the exact final source SHA.

## CI observations
- CI #3797 reached and passed formatting, full tests, both 100% coverage gates, Race, Lexer Fuzz, and Parser Source Fuzz, then was cancelled during Parser arbitrary-token fuzz when later pushes arrived.
- CI #3800 on the duplicate-cleanup SHA reported a formatting failure; it is not an acceptance run.
- CI #3801 was triggered for the exact-end-boundary source SHA `0f3fa73277094a08cba184f4664f7185ef943837`; its final status must be checked before this increment is marked complete.

## Status
IN PROGRESS — test matrix is consolidated and explicit end-boundary cases are committed; final CI acceptance remains open.
