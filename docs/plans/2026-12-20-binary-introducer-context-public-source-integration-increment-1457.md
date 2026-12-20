# Increment 1457 — Binary token introducer bytes remain data through public ParseSource

Date: 2026-12-20
Branch: main
Status: IN PROGRESS

## Goal
Close the remaining integration gap between the Lexer regression for reserved binary-token introducer bytes (0x80–0x9f) and the public Parser source API. Confirm that these bytes remain ordinary string/comment data and do not become binary tokens or corrupt the following source token.

## Scope
- Add one table-driven public `ParseSource` regression to the existing `parser/parser_test.go`.
- For each byte 0x80 through 0x9f, place it inside a parenthesized literal string and a comment, followed by a normal integer token.
- Assert AST shape, exact literal-string bytes/text, source offsets, and the following integer value.
- Keep all tests grouped in the existing Parser module test file; do not create a new test file.
- No production change unless the new integration test exposes a real defect.

## Acceptance
- [ ] The regression covers every byte in [0x80, 0x9f].
- [ ] Each case proves string payload preservation, comment skipping, and correct parsing of the following integer.
- [ ] `gofmt` and `go test ./...` pass.
- [ ] Hosted CI passes: Lexer/Parser statement coverage gates (100%), Race, all configured Fuzz targets, Vet, and job completion.
- [ ] Any CI failure is diagnosed from its job log, corrected on `main`, and revalidated before closure.
- [ ] Update root development plan, status, and log; mark this increment complete only after green hosted CI.

## Test organization
Reuse `parser/parser_test.go`; no additional test files. Existing Lexer byte-context tests remain in `lexer/lexer_test.go`.

## Risks / notes
- The regression is intentionally a Parser integration test, not a duplicate Lexer unit test.
- PostScript source bytes in this range are only treated as ordinary data in the string/comment contexts under test; this does not assert that they are legal standalone ASCII source bytes.
