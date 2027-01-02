# Increment 1473 — Raw non-UTF-8 PostScript name bytes through public ParseSource

Status: COMPLETE

## Goal
Verify that public `ParseSource` preserves arbitrary high-bit name bytes without UTF-8 normalization or replacement, across executable, literal, and immediately-evaluated names and nested composite contexts.

## Audit
- Lexer already has `TestLexNamesPreserveNonASCIIBytesAndBytePositions`, including bytes 0xA0, 0xC3, and 0xFF for executable, literal, and immediately-evaluated names.
- Parser has valid UTF-8 name coverage and byte-oriented UTF-8 source-position coverage, but no direct public ParseSource regression using invalid UTF-8/high-bit raw name bytes was found.
- This increment closes the Lexer-to-public-Parser integration gap; it should not change production code unless the test reveals a real defect.

## Implementation
- [x] Added a compact byte-slice ParseSource source containing raw high-bit bytes in executable, literal, and immediately-evaluated names.
- [x] Included nested procedure and dictionary key/value positions to verify classification and order in composites.
- [x] Asserted exact raw byte preservation in Token.Text and Token.Value, executable flags, AST shape, and byte-based line/column spans.
- [x] Added a distinct raw-byte seed to the existing `FuzzParseSourcePublicAPIParity` corpus.
- [ ] Keep tests in `parser/parser_test.go`; do not add a test file.

## Validation
- [x] Run gofmt and `go test ./...`.
- [x] Confirm Lexer and Parser statement coverage gates remain 100.0%.
- [x] Confirm Race Detector, all three configured Fuzz targets, and `go vet ./...`.
- [x] Inspect hosted CI #3705 for exact tested source SHA `a87a4145b3cd771fd68940f39b8f31fba75b47a5`.
- [x] Mark COMPLETE after every CI workflow step succeeded.

## Constraints
- Development branch: `main`.
- Preserve byte-oriented PostScript name semantics; do not impose UTF-8 validity on name bytes.
- Avoid production changes unless tests demonstrate an implementation defect.
- Keep module tests consolidated and avoid new test files.
- CI failures must be corrected before closure; cancelled runs do not count as validation.


## Implementation update
- Added `TestParseSourcePreservesRawNonUTF8NameBytesAcrossNestedComposites` to `parser/parser_test.go`.
- Covers raw bytes 0xA0, 0xC3, 0xFF in executable, literal, and immediately-evaluated names; a raw 0xE9, 0x80 dictionary key; nested procedure and dictionary operands; and CRLF after a trailing comment.
- Asserts AST shape/order, exact raw Token.Text/Token.Value bytes, name kind, executable flag, and byte-based offset/line/column spans.
- Added a raw-byte seed to `FuzzParseSourcePublicAPIParity`; no production changes or new test files. CI validation pending.


## CI-driven fixture correction
- CI #3703 exposed two issues before the final correction: one extra blank line before the new test (gofmt), and raw byte 0x80 in the dictionary key fixture. Byte 0x80 is a binary-token introducer in this lexer, so it correctly begins a binary object sequence rather than remaining part of a name.
- Replaced the dictionary-key bytes with 0xE9, 0xA0, both outside the binary-token introducer range, and removed the extra blank line. Fix commit: `a87a4145b3cd771fd68940f39b8f31fba75b47a5`.
- Full CI validation on the corrected source is pending.


## CI closure
- CI #3705 (`50652589737`) passed all workflow steps on exact source SHA `a87a4145b3cd771fd68940f39b8f31fba75b47a5`.
- All test, coverage, race, fuzz, and vet gates passed. Increment 1473 is COMPLETE.
