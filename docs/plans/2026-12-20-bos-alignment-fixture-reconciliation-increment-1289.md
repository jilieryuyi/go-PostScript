# Increment 1289 — reconcile BOS alignment fixtures and coverage

Date: 2026-12-20
Branch: `main`

## CI evidence
CI #3439 (run `50574274417`, source `1b7b5604e9e18b6de260aa9e05cd828345f3d0eb`) completed:
- gofmt passed.
- Parser coverage 100.0%.
- Lexer coverage 99.9%; one uncovered statement remains at `lexer/binary.go:390` (`pendingCR = true`).
- Tests failed in Lexer, Parser, and VM; Race failed because package tests failed. No `WARNING: DATA RACE` appears in the log.
- Fuzz lexer grammar, parser source grammar, arbitrary parser token streams, and `go vet` passed.
- The Parser illegal-token fixture correction in Increment 1288 removed the partial-program fixture failures; two of three mixed-newline cases passed, while the dictionary case still has an expected-position mismatch.

## BOS fixture diagnosis
Increment 1287 intentionally changed semantics according to PLRM §3.14.2: string/name byte offsets need not be 8-byte aligned; array offsets still must be aligned.
The current test suite contains stale assumptions:
- `name-unaligned-data-region` expects a valid non-aligned name byte offset to fail.
- `TestLexBinaryObjectSequenceRejectsUnalignedStringRegion` expects a valid string byte offset 9 to fail.
- `TestDecodeBinaryObjectSequenceRejectsPartialObjectRecord` uses a string at offset 9, so the 9-byte tail is character data, not a partial object record.
- `TestLexBinaryObjectSequenceRejectsPartialObjectRecordRegion` similarly uses a string offset 9 and must be reclassified as a valid unaligned string region.
- `TestLexBinaryObjectSequenceCharacterDataRegionBoundaries/unaligned earliest offset` uses offset 9 but supplies only one byte at offset 8, making the referenced string out of range rather than testing alignment.
- `TestLexBinaryObjectSequenceCrossTypeSharedPayload` declares one top-level object but asserts metadata count two.
- `TestLexBOSPartialRecordBoundaryAllNextParity` encodes the extended-header top-level count in big-endian order even for little-endian variants.
- `FuzzBOSObjectAndStringDataRegionBoundaries` still rejects any non-aligned earliest string offset.

## Tasks
- [x] Archive this plan before edits.
- [x] Removed the invalid unaligned-name rejection case and added a positive unaligned-name offset assertion.
- [x] Converted unaligned-string rejection to a positive acceptance test.
- [x] Kept true partial-record rejection tests free of non-empty string references.
- [x] Fixed cross-type shared payload top-level count.
- [x] Fixed little-endian extended-header top-level count fixture.
- [x] Updated unaligned character-data boundary test and fuzz invariant to use floor(offset/8) record count and accept valid padding.
- [x] Corrected the dictionary mixed-newline synthetic Illegal position expectation from actual lexer prefix position.
- [x] Added a deterministic direct regression for the Lexer `pendingCR` branch at `lexer/binary.go:390`; preserved a focused staged-read CRLF test.
- [x] Kept all tests in existing `lexer/lexer_test.go` and `parser/parser_test.go`; added no test files.
- [ ] Run CI and inspect all remaining Parser/VM failures separately.

## Validation
- CI #3439: format passed; Parser coverage 100.0%; Lexer 99.9%; all three fuzz targets and Vet passed; tests and Race failed.
- Coverage artifact `17344786931` confirms the sole uncovered Lexer statement at `lexer/binary.go:390`.
- No local Go test execution is available.

## Acceptance
- Valid unaligned string/name offsets pass; array alignment remains enforced.
- Genuine truncated object-record tails without character data fail.
- Test fixtures encode top-level counts correctly for all byte orders.
- Lexer coverage reaches 100.0%; Parser remains at 100.0%.
- Full CI results are reported without treating test-induced Race failure as a data race.


## Implementation checkpoint (2026-12-20)
- [x] Lexer and Parser fixture changes committed in `1073734` and `7b580ac`.
- [x] Run #3439 exposed these stale test assumptions; no production code was changed in this increment.
- [ ] CI #3441 / run `50574696087` is queued against `7b580ac`; validation pending.
- No local Go test execution is available.
