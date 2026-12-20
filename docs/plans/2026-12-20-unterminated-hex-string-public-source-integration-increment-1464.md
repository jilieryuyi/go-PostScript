# Increment 1464 — Unterminated hexadecimal strings through public ParseSource

Date: 2026-12-20
Branch: main
Status: COMPLETE

## Goal
Lock down public ParseSource propagation of malformed and EOF-truncated hexadecimal string diagnostics, including cases where a valid earlier object must not leak as a partial Program.

## Rationale
- Lexer tests cover valid hex strings and malformed hex digits, but the Parser public API needs explicit EOF-boundary integration coverage.
- Existing parser tests already assert lexical error propagation for malformed encoded strings and nil Program behavior; extend that pattern rather than adding test files.

## Scope
- Add table-driven cases in existing `parser/parser_test.go` for an unterminated hex-string introducer, a one-nibble payload at EOF, and an even-length payload missing its closing delimiter.
- Include a valid preceding root and a CRLF-prefixed case to verify no partial Program is published and diagnostic positions retain source coordinates.
- Compare ParseSource's lexical error with `lexer.New(source).All()` where useful, and assert exact error type/message/position.
- Add representative malformed hex-string inputs to existing `FuzzParserNeverPanics` seeds.
- No production changes unless a public API defect is exposed.

## Acceptance
- [ ] Existing lexer and parser encoded-string tests reviewed; no duplicate test file.
- [ ] Public ParseSource covers each selected unterminated hexadecimal-string boundary.
- [ ] Program is nil on failure; lexical error details match Lexer output and expected source position.
- [ ] Fuzz corpus includes malformed hex-string EOF seeds.
- [ ] gofmt and `go test ./...` pass.
- [ ] Hosted CI passes formatting, full tests, 100.0% Lexer/Parser coverage, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [ ] Fix all CI failures before marking COMPLETE.
- [ ] Update detailed plan, root plan, status, and log incrementally.

## Test organization
Use existing `parser/parser_test.go` and `FuzzParserNeverPanics`. Do not add a new test file.

## Risks / constraints
- Hex-string EOF diagnostics may point to the opening delimiter; use the Lexer contract as the source of truth and assert exact byte/line/column.
- A valid root before the malformed string must not be exposed as a partial Program.

 
## Implementation update
- Added a table-driven public ParseSource test for missing hex payload/terminator, a one-nibble payload at EOF, an even-length payload missing its terminator, and a CRLF-prefixed EOF case.
- The test compares the public API's `*lexer.LexError` with `lexer.New(source).All()`, asserts nil Program, the exact unterminated-hex diagnostic, and exact opening-delimiter byte/line/column.
- Added representative malformed hex-string seeds to existing `FuzzParserNeverPanics`; CRLF seed uses explicit source bytes.
- Tests remain consolidated in `parser/parser_test.go`; no production changes and no new test files.
- Final source candidate: `bd1670a26ac389713cc7785e594aaa20addc6c8c`.
- Hosted CI validation pending.

 
## CI failure analysis and correction
- The first hosted run identified a formatting-only failure in `parser/parser_test.go`: the insertion of the new hexadecimal Fuzz seeds left the existing first octal seed at column 1 instead of retaining the function-body tab indentation.
- Full test execution, 100.0% Lexer/Parser statement coverage, Race Detector, all three Fuzz targets, and Vet passed on the first run; formatting remained the only failed step.
- Corrected the indentation without changing test behavior in commit `05719bbe3e99b8ab903e35a09def388e3d84e3c3`.
- The next CI run must complete all gates successfully before Increment 1464 can be marked COMPLETE.


## Validation closure
- [x] The corrected Increment 1464 source is included in the final tested source SHA `86a944da5e1a0931994db77e9054ab5904110ddc`.
- [x] CI #3687 (`50647173550`) passed formatting, full tests, 100.0% Lexer/Parser coverage gates, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Closed Increment 1464.
