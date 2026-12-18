# Increment 233 — resolver-aware source parsing failure contract

## Goal
Cover the end-to-end failure boundary when source contains valid binary system-name references followed by malformed PostScript text.

## Completed
- [x] Inspected resolver-aware source parsing and existing ParseSource coverage.
- [x] Added `TestParseSourceWithSystemNameResolverPreservesLexicalFailure` to the existing `parser/parser_test.go`.
- [x] Used a complete ASCII BOS payload with two executable system-name records and verified resolver calls occur for indices 7 and 8.
- [x] Appended an unterminated string and asserted the API returns a nil Program rather than a partial AST.
- [x] Asserted the original `*lexer.LexError` type, exact byte position, and `unterminated string` message are preserved.
- [x] Kept all tests in `parser/parser_test.go`; no new test file and no production code change.

## Validation
- [ ] `gofmt`, `go test ./parser`, `go test ./...`, Race / Vet, and coverage were not executed locally; no pass is claimed.
- [x] Checked GitHub Actions for the latest commit; no push workflow run was returned at the time of inspection.

## Status
Implementation and documentation complete; runtime validation remains pending.
