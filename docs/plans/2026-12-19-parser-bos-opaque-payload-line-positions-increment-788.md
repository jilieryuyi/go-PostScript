# Increment 788 — End-to-end BOS opaque-payload line-ending positions

- [x] Inspect the binary object sequence scanner's opaque-byte position accounting and the parser's public source entry point.
- [x] Confirm existing coverage separately exercises lexer CR/LF boundaries and parser BOS materialization; add one cross-layer regression target rather than duplicating either module's unit matrix.
- [ ] Add a bounded fuzz target to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Generate valid inline binary String payloads containing arbitrary bytes, including CR, LF, CRLF, and a CR at the payload boundary.
- [ ] Verify the following ordinary PostScript token's byte offset, line, and column after the opaque BOS payload, including CRLF split across the payload/source boundary.
- [ ] Verify ParseSource preserves the BOS root and following sibling order and exact source spans.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record CI result; CI failures do not block independent development.
- [ ] Mark implementation and validation separately in the plan and status archive.

## Test organization
Keep the test in `parser/parser_test.go`, alongside existing ParseSource and BOS integration tests. No new test file.

## Scope
Test-only increment unless the new regression demonstrates a concrete production defect.