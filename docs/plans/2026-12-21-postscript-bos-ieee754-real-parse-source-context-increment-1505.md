# Increment 1505 — BOS IEEE-754 real ParseSource composite-context matrix

## Goal
Complete the public `ParseSource` integration coverage for BOS Type 2 real objects whose scale field is zero. Verify the IEEE-754 binary32 decoding path independently from the already-covered nonzero fixed-point scales, including sequence-endian and native-real token variants.

## Planned work
- [x] Inspected existing scale-zero Lexer and Parser tests and preserve their established binary32-to-float64 conversion semantics.
- [x] Added a consolidated table-driven ParseSource test to `parser/parser_test.go` for representative IEEE-754 binary32 bit patterns: positive/negative zero, positive/negative finite values, subnormal values, largest finite values, and positive/negative infinity; include NaN classification without assuming payload preservation beyond the documented conversion.
- [x] Covered BOS token types 128–131 and top-level, array, procedure, and dictionary-value contexts.
- [x] Encoded payload bytes using sequence byte order for token types 128/129 and native byte order for native-real token types 130/131; keep BOS header and record fields correctly encoded.
- [x] Asserted Real atom kind, literal/executable metadata, exact decoded float64 bits where conversion is deterministic (including signed zero), NaN classification, child ordering, and BOS source spans.
- [x] Kept all tests grouped in existing `parser/parser_test.go`; no new test file and no production change unless a reproducible defect is found.
- [x] Run focused tests and full hosted CI: gofmt, `go test ./...`, Lexer/Parser 100% coverage gates, Race, all three Fuzz targets, and Vet.

## Acceptance criteria
All representative scale-zero IEEE-754 values decode consistently through `ParseSource` for all four BOS token variants and contexts. Existing fixed-point and IEEE-754 semantics remain unchanged. Full hosted CI passes on the final source SHA.

## Constraints
- Branch: `main` only.
- Tests consolidated in `parser/parser_test.go`; avoid test-file proliferation.
- Do not claim full IEEE-754 payload preservation if Go's float32-to-float64 NaN conversion does not guarantee it.

## Baseline
- Increment 1504 source SHA: `fa0b91b099fa5d38d0f01a3e14bbd0950b37739b`.
- CI #3772 (run `50669689907`) passed all workflow steps on that exact SHA.


## Implementation update — hosted CI pending
- [x] Added `TestParseSourceBOSIEEE754RealAtomsAcrossCompositeContexts` to the existing `parser/parser_test.go`.
- [x] Covered positive/negative zero, finite values, smallest positive/negative subnormals, largest finite, positive/negative infinity, and NaN classification.
- [x] Covered all BOS Type 2 token variants and four ParseSource contexts; sequence/native byte-order payload encoding is explicit.
- [x] Verified exact float64 conversion bits for non-NaN values, including signed zero; NaN is checked by classification only.
- [x] No production-code changes and no new test files.
- [x] Focused and full hosted CI pending on source commit `e7e49fc7bf5e35e072b0764a6a274af963a318fb`.


## CI follow-up — EOF formatting correction
- [x] CI #3773 (run `50670085886`) failed at the gofmt gate before `go test ./...`; the appended test left an extra blank line at EOF in `parser/parser_test.go`.
- [x] Normalized the file to exactly one final newline in commit `e95dcc838f3cadb477221addca42947870e91645`.
- [x] Replacement hosted CI on the corrected source SHA is pending; no test/coverage result is claimed from #3773.


## CI failure analysis and correction
- [x] CI #3774 (run `50670161657`) passed gofmt, both 100% statement coverage gates, all three Fuzz targets, and Vet.
- [x] Full tests and Race failed because the Parser intentionally rejects non-finite real payloads (`binary real object has non-finite payload`); the initial positive matrix incorrectly expected infinity and NaN to produce AST Real atoms.
- [x] Corrected the positive matrix to cover finite IEEE-754 values only, retaining positive/negative zero, finite positive/negative values, subnormals, and largest finite.
- [x] Added a separate negative ParseSource matrix proving positive infinity, negative infinity, and NaN are rejected in all four BOS formats and all four composite contexts.
- [x] Kept tests in `parser/parser_test.go`; no production-code changes and no new test files.
- [x] Normalized EOF to exactly one newline in commit `275971ac9c5fd82a91dcaffa099e4d4f111d7028`.
- [x] Re-run full CI on corrected source SHA; do not treat #3774 as passing.


## Final validation — COMPLETED
- [x] Corrected finite/non-finite expectations based on the Parser's explicit AST invariant.
- [x] Final source SHA: `275971ac9c5fd82a91dcaffa099e4d4f111d7028`.
- [x] CI #3776 (run `50670499594`) completed with conclusion `success` on the exact final source SHA.
- [x] All workflow steps passed: gofmt, `go test ./...`, Lexer and Parser coverage collection, both 100% statement coverage gates, Race, Lexer Grammar Fuzz, Parser Source Fuzz, Parser Arbitrary Token Stream Fuzz, Vet, diagnostics upload, and cleanup.
- [x] No production-code changes; all tests remain grouped in `parser/parser_test.go`; no additional test files.
