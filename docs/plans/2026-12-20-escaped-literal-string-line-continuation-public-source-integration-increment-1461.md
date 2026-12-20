# Increment 1461 — Escaped literal-string line continuation through public ParseSource

Date: 2026-12-20
Branch: main
Status: PLANNED

## Goal
Complete the public Parser integration matrix for PostScript literal-string line continuation. Lexer tests already cover escaped LF, CR, and CRLF; the existing Parser integration covers escaped CRLF only. Add the missing escaped LF and escaped CR cases through ParseSource.

## Evidence and rationale
- `lexer/lexer_test.go` / `TestLexStringLineContinuationPreservesSourcePositions` covers escaped LF, escaped CR, and escaped CRLF.
- `parser/parser_test.go` / `TestParseSourceLiteralStringEscapesPreserveNestedValuesAndSourceSpans` currently includes escaped CRLF continuation but not escaped LF or escaped CR.
- The gap is public ParseSource integration, not missing Lexer behavior.

## Scope
- Add adjacent table-driven cases to the existing Parser literal-string integration test in `parser/parser_test.go`, keeping all Parser tests in the existing file.
- Cover escaped LF, escaped CR, and escaped CRLF continuation inside nested literal strings.
- Assert each continuation is removed from decoded value, raw spelling/source slice is preserved, exact byte offsets and line/column spans are correct, and following `/after 9` operands remain correctly positioned.
- Add only useful missing LF and CR seeds to existing `FuzzParserNeverPanics` corpus.
- No production changes unless a reproducible defect is found.
- Preserve 100.0% Lexer and Parser statement coverage gates.

## Acceptance
- [ ] Existing Lexer and Parser coverage reviewed; no duplicate test or new test file.
- [ ] Public ParseSource integration covers escaped LF, escaped CR, and escaped CRLF.
- [ ] Decoded values, raw token spelling, source slices, exact byte/line/column spans, and following operands asserted.
- [ ] Fuzz corpus includes distinct LF and CR continuation cases where useful.
- [ ] gofmt and `go test ./...` pass.
- [ ] Hosted CI passes formatting, full tests, 100.0% Lexer/Parser coverage, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [ ] Fix all CI failures before marking COMPLETE.
- [ ] Update detailed plan, root plan, status, and log incrementally.

## Test organization
Use existing `parser/parser_test.go` and existing Fuzz target. Do not create a new test file.

## Risks / constraints
- A backslash followed by LF, CR, or CRLF is a line continuation and contributes no decoded newline.
- CRLF occupies two source bytes but one logical line break; offsets and coordinates must follow Lexer semantics.
- Preserve the existing source-token spelling and byte-oriented source positions.

 
## Implementation update
- Added adjacent table-driven public ParseSource coverage for escaped LF, escaped CR, and escaped CRLF continuations inside an array.
- Assertions cover the continuation-free decoded value, exact raw token spelling/source slice, token start/end byte offsets and line/column coordinates, plus the following `/after 9` operands.
- Added distinct escaped-LF and escaped-CR seeds to the existing `FuzzParserNeverPanics` corpus.
- All tests remain grouped in `parser/parser_test.go`; no production changes and no new test files.
- Source commit: `a7091997c0c70eb27b6e9a0a37c5df11c8ec8ec2`.
- Hosted CI validation pending.

- Formatting correction: aligned the table's struct fields to gofmt output after CI #3670 reported a formatting failure. Final candidate source SHA: `a7091997c0c70eb27b6e9a0a37c5df11c8ec8ec2`.
