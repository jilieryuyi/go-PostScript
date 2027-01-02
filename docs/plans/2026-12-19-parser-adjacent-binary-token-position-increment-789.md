# Increment 789 — Adjacent binary token source-position continuity

- [x] Inspect existing lexer binary truncation/stream-continuity tests and parser BOS source integration coverage.
- [x] Identify the remaining cross-layer case: a BOS inline opaque String payload immediately followed by another binary token, with no textual separator.
- [x] Add a bounded fuzz target to the existing `parser/parser_test.go`; no new test file.
- [x] Vary opaque payload bytes, including CR, LF, CRLF, and boundary-ending CR.
- [x] Append a binary int32 token directly after the BOS payload; verify both AST roots, values, order, and exact source spans.
- [x] Verify byte offset, line, and column for the adjacent binary token after CRLF accounting.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record CI result; CI failures do not block independent development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Keep the fuzz target in `parser/parser_test.go`, adjacent to existing BOS source integration tests. No new test file.

## Scope
Test-only increment unless a concrete production defect is demonstrated.

## Implementation outcome
- Added `FuzzParseSourceAdjacentBinaryTokensPreservePositions` to the existing `parser/parser_test.go`.
- Covers arbitrary opaque payload bytes, CR/LF/CRLF, CRLF boundary cases, and a binary int32 token immediately following the BOS payload without a textual separator.
- Verifies all three root nodes, BOS string contents, token ordering, and exact BOS/following-token source spans.
- No production code changed; no new test file created.
- Runtime validation remains pending: gofmt, focused fuzzing, parser/full tests, race, and vet have not been executed in this environment.
- CI: Runner Diagnostic run #2238 was queued for implementation commit `80c2a2dd99baf60d246661413603552ee6fa239c`; result pending at archive time.

- CI result: Go CI #2624 and Runner Diagnostic #2238 both failed for implementation commit `80c2a2dd99baf60d246661413603552ee6fa239c`; both job-step queries returned empty arrays and logs were unavailable (BlobNotFound). Root cause is unknown. CI failure does not block development.
