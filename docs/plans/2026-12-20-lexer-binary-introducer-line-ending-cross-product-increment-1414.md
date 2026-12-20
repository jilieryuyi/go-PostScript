# Increment 1414 — Binary-introducer bytes across comment line endings

Date: 2026-12-20
Branch: `main`

## Goal
Strengthen the Increment 1413 comment-context matrix by crossing every binary-token introducer byte (128–159) with all four PostScript comment terminators: LF, CR, CRLF, and Form Feed. Existing tests cover introducers with LF and cover the terminators independently; this increment checks their interaction.

## Planned work
- [x] 1414.1 Inspect existing grouped Lexer tests and confirm the missing cross-product.
- [x] 1414.2 Extended the existing `TestLexBinaryTokenIntroducersRemainDataInStringsAndComments` in `lexer/lexer_test.go`; do not add a new test file.
- [x] 1414.3 Assert the post-comment `tail` name is emitted for each byte/terminator pair.
- [ ] 1414.4 Re-run gofmt, focused Lexer tests, and `go test ./...` after the formatting correction; prior CI #3592 failed its gofmt gate, while package coverage and coverage enforcement passed and Race passed.
- [x] 1414.5 Committed the test-only change directly to `main`.
- [ ] 1414.6 Update this plan and the repository development documents with actual test and CI outcomes.

## Implementation checkpoint
- Test-only change committed directly to `main`: `db7a50727eea3baab6aeeb14cb993c5c4766c99b`; gofmt corrections committed as `236a0978586a73b8e63d4a909fb5312458623fce` (matrix-entry indentation) and `4e676a36257e442cddea133ec5db086b5abc9bf7` (extra blank line).
- The single existing matrix test now checks all 32 introducer bytes against LF, CR, CRLF, and Form Feed comment endings (128 byte/ending combinations). No new test file or production code change.
- CI #3591 (`50606812314`) was cancelled after this source push superseded its queued run. The replacement push workflow has not appeared in the commit-run query yet; execution is not verified.

## Constraints
- Keep Lexer tests consolidated in `lexer/lexer_test.go`.
- No production change unless a concrete regression is exposed.
- The hosted CI #3591 (run `50606812314`) for Increment 1413 remains queued with no runner steps. A new source push may supersede it; the newer CI run must be treated as the authoritative validation for the updated source.
- Do not claim tests or CI passed without actual execution evidence.
