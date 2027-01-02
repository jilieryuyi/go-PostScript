# Increment 1463 — Truncated octal literal-string errors through public ParseSource

Date: 2026-12-20
Branch: main
Status: PLANNED

## Goal
Verify that the public ParseSource APIs propagate lexer failures for literal strings that end immediately after one, two, or three octal escape digits, without returning a partial AST.

## Evidence and rationale
- `lexer/lexer_test.go` already covers truncated octal escapes and stable EOF directly at Lexer level.
- `ParseSource` delegates to `lexer.New(source).All()`; a public integration test will lock down the API boundary and exact diagnostic location.
- Existing parser integration tests cover valid octal decoding, but not the truncated-octal error path through ParseSource.

## Scope
- Add one table-driven test to existing `parser/parser_test.go` for one-, two-, and three-digit octal escapes truncated by end-of-input.
- Include a case after CRLF source text to assert byte offset and line/column are propagated correctly.
- Assert returned Program is nil, error is a `*lexer.LexError`, message is `unterminated string`, and position points to the opening parenthesis.
- Add representative truncated octal source inputs to existing `FuzzParserNeverPanics` corpus.
- No production changes unless the public integration exposes a reproducible defect.

## Acceptance
- [ ] Existing Lexer truncated-octal tests and Parser source tests reviewed; no duplicate test file.
- [ ] Public ParseSource test covers 1/2/3 octal digits truncated at EOF.
- [ ] Error type, message, nil program, and exact opening-delimiter byte/line/column position asserted.
- [ ] Fuzz corpus contains truncated octal source seeds.
- [ ] gofmt and `go test ./...` pass.
- [x] Hosted CI #3675 (`50645995175`) passed formatting, full tests, 100.0% Lexer/Parser coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Corrected the malformed CRLF fixture; the subsequent complete CI run passed.
- [x] Detailed plan and root development records updated with final CI evidence.

## Test organization
Use existing `parser/parser_test.go` and its existing Parser Fuzz target. Do not create another test file.

## Risks / constraints
- Truncated octal escape digits are consumed as part of the unterminated literal string; EOF must not turn them into a valid token.
- Error location is the opening parenthesis of the literal string, not the EOF position.
- Byte offsets and line/column values must account for preceding CRLF bytes.

 
## Implementation update
- Added table-driven public ParseSource tests for truncated one-, two-, and three-digit octal literal-string escapes.
- Added a CRLF-prefixed source case to verify the lexer error reports the opening delimiter using the correct byte offset and line/column.
- Assertions require a nil Program, `*lexer.LexError`, the `unterminated string` message, and exact opening-parenthesis position.
- Added representative truncated-octal seeds to the existing `FuzzParserNeverPanics` corpus.
- Tests remain in `parser/parser_test.go`; no production changes and no new test files.
- Final candidate source commit: `45ef4e2176f49e35b2c953f5a7af21a8ff6f8d83`.
- Hosted CI validation pending.

 
## CI failure analysis and correction
- The first CI candidate (`45ef4e2176f49e35b2c953f5a7af21a8ff6f8d83`) exposed an incorrect CRLF test fixture: its source string accidentally included a closing parenthesis, so the case was not actually truncated.
- Corrected the fixture to end after the third octal digit while retaining the CRLF prefix. No production code changed.
- Correction commit: `318fa412c77557e9f41715ea8c95ffc77876f8a2`.
- The first run reported failures in `go test` and Race; coverage gates and both completed fuzz targets passed. Full run completion and detailed log review are pending.


## Validation closure
- Final tested source SHA: `318fa412c77557e9f41715ea8c95ffc77876f8a2`.
- CI #3675 (`50645995175`) completed with conclusion `success`; formatting, full tests, Lexer/Parser 100.0% statement coverage, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup passed.
- Increment 1463 is COMPLETE.
