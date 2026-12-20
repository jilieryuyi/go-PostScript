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
- [ ] Hosted CI passes formatting, full tests, 100.0% Lexer/Parser coverage, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [ ] Fix all CI failures before marking COMPLETE.
- [ ] Update detailed plan, root plan, status, and log incrementally.

## Test organization
Use existing `parser/parser_test.go` and its existing Parser Fuzz target. Do not create another test file.

## Risks / constraints
- Truncated octal escape digits are consumed as part of the unterminated literal string; EOF must not turn them into a valid token.
- Error location is the opening parenthesis of the literal string, not the EOF position.
- Byte offsets and line/column values must account for preceding CRLF bytes.
