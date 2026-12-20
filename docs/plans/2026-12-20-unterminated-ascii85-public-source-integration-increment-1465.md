# Increment 1465 — Unterminated ASCII85 strings through public ParseSource

Date: 2026-12-20
Branch: main
Status: PLANNED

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
- [ ] Confirm no equivalent public ParseSource EOF regression already exists.
- [ ] Public ParseSource covers all selected unterminated ASCII85 boundaries.
- [ ] Lexical error parity, nil Program, exact diagnostic, and source coordinates asserted.
- [ ] Existing FuzzParseSourcePublicAPIParity corpus extended.
- [ ] Tests remain grouped in parser/parser_test.go; no new test file.
- [ ] gofmt and go test ./... pass.
- [ ] Hosted CI passes formatting, full tests, Lexer/Parser 100.0% coverage gates, Race, all Fuzz targets, Vet, diagnostics upload, and cleanup.
- [ ] Fix any CI failures before marking COMPLETE.
- [ ] Update root plan, status, and development log incrementally.

## Test organization
Use parser/parser_test.go and FuzzParseSourcePublicAPIParity. Do not add a new test file.

## Risks / constraints
- Unterminated ASCII85 reports the opening `<~` position; compare with Lexer output rather than infer coordinates.
- A preceding valid root must not leak as a partial Program on lexical failure.
- Keep the scope limited to EOF termination behavior; malformed-but-terminated payload validation is already covered.

