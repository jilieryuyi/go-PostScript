# Increment 1474 — Exhaustive high-bit PostScript name bytes through public ParseSource

Status: COMPLETE

## Goal
Exercise every ordinary high-bit byte from 0xA0 through 0xFF through the public `ParseSource` API, in executable, literal, and immediately-evaluated names. This complements the representative raw-byte cases in Increment 1473 and the exhaustive Lexer-level byte grammar tests.

## Audit
- Lexer coverage includes `TestLexHighBytesOutsideBinaryTokenRangeRemainNameBytes` and `TestLexNamesPreserveNonASCIIBytesAndBytePositions`.
- Increment 1473 verifies representative invalid-UTF-8 byte sequences through ParseSource, but not the full allowed high-bit range.
- Bytes 0x80–0x9F are intentionally excluded because this implementation reserves that range for binary-token introducers; this test targets ordinary high-bit name bytes only.
- Keep the test in `parser/parser_test.go`; no new file and no production change expected.

## Implementation
- [x] Built a name payload containing every byte from 0xA0 through 0xFF.
- [x] Parsed that payload as executable, literal, and immediately-evaluated names in one public ParseSource input.
- [x] Asserted exact token kind, text/value bytes, execution attributes, AST order, and byte-based source spans for all three forms.
- [x] Keep tests grouped in `parser/parser_test.go`; do not add a test file.

## Validation
- [x] Run gofmt and `go test ./...`.
- [x] Confirm Lexer and Parser statement coverage gates remain 100.0%.
- [x] Confirm Race Detector, all three configured Fuzz targets, and `go vet ./...`.
- [x] Inspect hosted CI #3708 for exact tested source SHA `53e88e2504494f54ffae60a7587d11f9661348ee`.
- [x] Mark COMPLETE after every workflow step succeeds.

## Constraints
- Development branch: `main`.
- Preserve byte-oriented PostScript name semantics.
- Do not treat binary-token introducer bytes 0x80–0x9F as ordinary name bytes.
- Avoid speculative production changes.
- Keep tests consolidated and CI failures must be corrected before closure.


## Implementation update
- Added `TestParseSourceEveryHighBitNameByteRoundTrips` in `parser/parser_test.go`.
- Builds one name payload containing every byte from 0xA0 through 0xFF and parses it as executable, literal, and immediately-evaluated names through public ParseSource.
- Asserts exact raw token spelling/value bytes, token kind, execution attribute, AST order, and byte-oriented source spans for each form.
- No production change, no new test file, and no additional Fuzz seed required because Increment 1473 already seeds raw-byte inputs. Hosted CI validation pending.


## CI-driven formatting correction
- CI #3706 reported one extra blank line before `TestParseSourceEveryHighBitNameByteRoundTrips`. Removed it in commit `cbcee1f64f3e8303cbfe24b0886a3ac959cb6a04`.
- Full hosted CI validation on the corrected source is pending.


## CI-driven fixture correction
- CI #3706 showed that `make([]byte, n)` prefilled the payload with NUL bytes before the high-bit values were appended; NUL is PostScript whitespace. Corrected to `make([]byte, 0, n)` in commit `53e88e2504494f54ffae60a7587d11f9661348ee`.
- Full hosted CI validation on the corrected source is pending.


## CI closure
- CI #3708 (`50653441919`) passed every workflow step on exact source SHA `53e88e2504494f54ffae60a7587d11f9661348ee`.
- Formatting, full tests, both 100.0% coverage gates, Race, all three Fuzz targets, and Vet passed. Increment 1474 is COMPLETE.


## Completion record
- CI #3708 (run 50653441919) passed every workflow step on source SHA `53e88e2504494f54ffae60a7587d11f9661348ee`.
- Formatting, full tests, 100.0% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, artifacts, and cleanup passed.
