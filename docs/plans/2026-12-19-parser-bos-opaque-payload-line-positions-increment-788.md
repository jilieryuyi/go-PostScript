# Increment 788 — End-to-end BOS opaque-payload line-ending positions

- [x] Inspect the binary object sequence scanner's opaque-byte position accounting and the parser's public source entry point.
- [x] Confirm existing coverage separately exercises lexer CR/LF boundaries and parser BOS materialization; add one cross-layer regression target rather than duplicating either module's unit matrix.
- [x] Add a bounded fuzz target to the existing `parser/parser_test.go`; do not create a new test file.
- [x] Generate valid inline binary String payloads containing arbitrary bytes, including CR, LF, CRLF, and a CR at the payload boundary.
- [x] Verify the following ordinary PostScript token's byte offset, line, and column after the opaque BOS payload, including CRLF split across the payload/source boundary.
- [x] Verify ParseSource preserves the BOS root and following sibling order and exact source spans.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [x] Record CI result; CI failures do not block independent development.
- [x] Mark implementation complete and runtime validation pending separately in the plan and status archive.

## Test organization
Keep the test in `parser/parser_test.go`, alongside existing ParseSource and BOS integration tests. No new test file.

## Scope
Test-only increment unless the new regression demonstrates a concrete production defect.

## Implementation outcome
- Added `FuzzParseSourceBOSOpaquePayloadLineEndingPositions` to `parser/parser_test.go`.
- Seeds cover empty payloads, CR, LF, CRLF, and CRLF split across the opaque BOS payload boundary; fuzz payloads are capped at 48 bytes.
- The test validates the BOS root and inline String payload, then checks the following integer token's offset/line/column and the BOS token's source span.
- No production code changed and no new test file was created.
- Runtime validation remains pending: no local Go execution was available, so gofmt, fuzzing, package/full tests, race, and vet are not claimed as passed.
- CI: no push workflow run was returned for implementation commit `fff273e74962e9c5ac00148ceb6e783f59136041`; previous increment 787 CI runs failed without job steps/logs. Neither observation blocks the next increment.
