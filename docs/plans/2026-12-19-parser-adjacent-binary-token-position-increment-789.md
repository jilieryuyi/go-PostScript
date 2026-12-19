# Increment 789 — Adjacent binary token source-position continuity

- [x] Inspect existing lexer binary truncation/stream-continuity tests and parser BOS source integration coverage.
- [x] Identify the remaining cross-layer case: a BOS inline opaque String payload immediately followed by another binary token, with no textual separator.
- [ ] Add a bounded fuzz target to the existing `parser/parser_test.go`; no new test file.
- [ ] Vary opaque payload bytes, including CR, LF, CRLF, and boundary-ending CR.
- [ ] Append a binary int32 token directly after the BOS payload; verify both AST roots, values, order, and exact source spans.
- [ ] Verify byte offset, line, and column for the adjacent binary token after CRLF accounting.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record CI result; CI failures do not block independent development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Keep the fuzz target in `parser/parser_test.go`, adjacent to existing BOS source integration tests. No new test file.

## Scope
Test-only increment unless a concrete production defect is demonstrated.