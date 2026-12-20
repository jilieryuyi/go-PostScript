# Increment 1465 — Unterminated ASCII85 strings through public ParseSource

Date: 2026-12-20
Branch: main
Status: COMPLETE

## Goal
Verify that public ParseSource preserves EOF-truncated ASCII85 lexical diagnostics and never returns a partial Program.

## Rationale
- Lexer.scanASCII85 reports an opening-delimiter diagnostic when the `~>` terminator is missing.
- Existing Parser coverage checks one malformed, terminated ASCII85 payload, but does not cover unterminated ASCII85 at EOF through the public ParseSource boundary.
- Keep the regression in the existing Parser test module and reuse the established lexer/parser parity pattern.

## Scope
- Add table-driven public ParseSource cases for an empty ASCII85 payload missing its terminator, a non-empty payload missing its terminator, a valid preceding root followed by a truncated ASCII85 string, and a CRLF-prefixed truncated source.
- Assert nil Program, exact *lexer.LexError message, equality with lexer.New(source).All(), and exact opening-delimiter byte/line/column.
- Add representative malformed EOF cases to the existing FuzzParseSourcePublicAPIParity seed corpus.
- No production changes unless tests expose a public API defect.

## Acceptance
- [x] Confirmed no equivalent public ParseSource EOF regression existed.
- [x] Public ParseSource covers all selected unterminated ASCII85 boundaries.
- [x] Lexical error parity, nil Program, exact diagnostic, and source coordinates asserted.
- [x] Existing FuzzParseSourcePublicAPIParity corpus extended.
- [x] Tests remain grouped in parser/parser_test.go; no new test file.
- [x] gofmt and go test ./... pass.
- [x] CI #3687 passes formatting, full tests, Lexer/Parser 100.0% coverage gates, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Fixed the CI formatting failure before marking COMPLETE.
- [x] Update root plan, status, and development log incrementally.

## Test organization
Use parser/parser_test.go and FuzzParseSourcePublicAPIParity. Do not add a new test file.

## Risks / constraints
- Unterminated ASCII85 reports the opening `<~` position; compare with Lexer output rather than infer coordinates.
- A preceding valid root must not leak as a partial Program on lexical failure.
- Keep the scope limited to EOF termination behavior; malformed-but-terminated payload validation is already covered.



## Implementation update
- [x] Confirmed the existing Parser test covered malformed terminated ASCII85 data but not an EOF-truncated `<~...` source through ParseSource.
- [x] Added table-driven public ParseSource coverage for an empty payload, a non-empty payload, a valid preceding root, and a CRLF-prefixed unterminated ASCII85 string.
- [x] Asserted nil Program, exact `*lexer.LexError` message, structural equality with `lexer.New(source).All()`, and exact opening-delimiter byte/line/column.
- [x] Added the EOF boundary cases to the existing `FuzzParseSourcePublicAPIParity` seed corpus.
- [x] Tests remain consolidated in `parser/parser_test.go`; no new test file and no production changes.
- Source commits: `0e22fe5b04a490c122b9ac5a3b360183744d86f2` (test implementation), `21fd2c9dc7bc69e0cd4d5f711a694043ffdc1a24` (CRLF byte spelling), `7fa18fca7925499c01c7affb7d4d7207aef1a86e` (restore unrelated existing Fuzz seed spellings).
- [x] Hosted CI validation pending; do not close the increment until the final source and docs commits have successful CI.


## CI formatting correction
- [x] CI #3685 reported a gofmt failure; inspection found one extra blank line between the preceding hexadecimal EOF test and the new ASCII85 test.
- [x] Removed the extra blank line in source commit `86a944da5e1a0931994db77e9054ab5904110ddc`.
- [x] Re-run and verify every hosted CI gate on the corrected source revision.


## Validation closure
- [x] Final tested source SHA: `86a944da5e1a0931994db77e9054ab5904110ddc`.
- [x] CI #3687 (`50647173550`) completed with conclusion `success`: gofmt, full `go test ./...`, Lexer/Parser 100.0% statement coverage reports and gates, Race, all three Fuzz targets, Vet, diagnostics upload, and job cleanup.
- [x] Closed Increment 1465. The later documentation-only commits do not change the tested Go source.
