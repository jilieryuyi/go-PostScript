# Increment 1467 — Numeric overflow diagnostics through public ParseSource

Date: 2026-12-20
Branch: main
Status: COMPLETE

## Goal
Strengthen the public Lexer→ParseSource integration contract for syntactically valid PostScript numeric spellings whose values exceed the implementation's supported numeric range.

## Existing coverage audit
- Lexer tests already cover decimal exponent overflow, radix uint64 overflow, decimal float overflow, and token-start diagnostics.
- Parser has a focused ParseSource test for one exponent overflow spelling (`1e309`) at source origin.
- Missing deterministic public API assertions: radix overflow, decimal-to-float overflow, overflow after a CRLF/comment and an already valid root, nil partial Program, and parity with the original Lexer diagnostic.

## Scope
- Expand the existing numeric malformed-name/overflow diagnostics test in parser/parser_test.go; do not add another test function or test file.
- Cover decimal exponent overflow, radix integer overflow, decimal float overflow, and overflow following a valid root after a CRLF-terminated comment.
- Assert ParseSource returns a nil Program and the original *lexer.LexError, with exact message and byte/line/column at the offending number.
- Independently run lexer.New(source).All() and assert the public ParseSource error preserves the same diagnostic type/message/position.
- Keep this increment test-only unless a reproducible mismatch is found.

## Acceptance
- [x] Confirm no equivalent public ParseSource matrix already exists.
- [x] Cover exponent, radix, and decimal-float overflow plus CRLF/comment-prefixed later-token overflow.
- [x] Assert nil Program, *lexer.LexError, exact diagnostic message, and exact byte/line/column.
- [x] Assert Lexer and ParseSource diagnostics match.
- [x] Keep tests consolidated in parser/parser_test.go.
- [x] gofmt and go test ./... pass.
- [x] Hosted CI passes formatting, full tests, Lexer/Parser 100.0% coverage gates, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Fix any CI failure before marking COMPLETE.
- [x] Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md incrementally.

## Test organization
Extend the existing TestParseDecimalExponentMalformedNamesAndOverflowDiagnostics subtest in parser/parser_test.go. No new test file.

## Risks / constraints
- Distinguish malformed numeric lookalikes (which remain executable names) from valid numeric spellings that overflow implementation range (which must return LexError).
- Do not return a partial AST when lexing fails after earlier valid tokens.


## Implementation update
- [x] Expanded the existing numeric overflow subtest with decimal exponent overflow, radix uint64 overflow, decimal float overflow, and overflow after a valid root plus CRLF comment.
- [x] Asserted ParseSource returns nil Program and the original *lexer.LexError.
- [x] Asserted exact diagnostic message and byte/line/column position, and compared ParseSource error fields against lexer.New(source).All().
- [x] Kept changes in the existing TestParseDecimalExponentMalformedNamesAndOverflowDiagnostics test in parser/parser_test.go; no new test file or production changes.
- Source commits: `db0a33535b3bb28b0ada2e930c60895512485a04`, `879ab6d5f5fa955d7a2f1e5d77f1bc0208191d4f` (CRLF fixture correction).
- [ ] Hosted CI validation pending.


## Final validation — COMPLETE
- [x] Tested source commit: `879ab6d5f5fa955d7a2f1e5d77f1bc0208191d4f`.
- [x] GitHub Actions CI #3691 (`50648393568`) concluded `success`.
- [x] All workflow steps succeeded: gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage gates, Race Detector, Lexer grammar Fuzz, Parser source grammar Fuzz, Parser arbitrary-token-stream Fuzz, `go vet ./...`, diagnostics upload, runner cleanup, and job completion.
- [x] The earlier #3690 run was cancelled by the follow-up source update; its interrupted Race step is not treated as a code failure. The final run passed Race.
- [x] Test-only change; no new test file or production code modification.
