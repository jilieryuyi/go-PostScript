# Increment 1414 — Binary-introducer bytes across comment line endings

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen the Increment 1413 comment-context matrix by crossing every binary-token introducer byte (128–159) with all four PostScript comment terminators: LF, CR, CRLF, and Form Feed. Existing tests cover introducers with LF and cover the terminators independently; this increment checks their interaction.

## Planned work
- [x] 1414.1 Inspect existing grouped Lexer tests and confirm the missing cross-product.
- [ ] 1414.2 Extend the existing `TestLexBinaryTokenIntroducersRemainDataInStringsAndComments` in `lexer/lexer_test.go`; do not add a new test file.
- [ ] 1414.3 Assert the post-comment `tail` name is emitted for each byte/terminator pair.
- [ ] 1414.4 Run gofmt, focused Lexer tests, and `go test ./...` where execution is available.
- [ ] 1414.5 Commit the test-only change directly to `main`.
- [ ] 1414.6 Update this plan and the repository development documents with actual test and CI outcomes.

## Constraints
- Keep Lexer tests consolidated in `lexer/lexer_test.go`.
- No production change unless a concrete regression is exposed.
- The hosted CI #3591 (run `50606812314`) for Increment 1413 remains queued with no runner steps. A new source push may supersede it; the newer CI run must be treated as the authoritative validation for the updated source.
- Do not claim tests or CI passed without actual execution evidence.
