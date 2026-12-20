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
- CI #3591 (`50606812314`) was cancelled after the source push. CI #3592 (`50607299674`) exposed gofmt errors; Lexer/Parser coverage enforcement and Race passed, while `go test ./...` was skipped by the format gate. The formatting errors were corrected in `236a097` and `4e676a3`.

## Constraints
- Keep Lexer tests consolidated in `lexer/lexer_test.go`.
- No production change unless a concrete regression is exposed.
- Replacement CI #3594 (run `50607630955`, job `156156499976`) targets the final source commit `4e676a36257e442cddea133ec5db086b5abc9bf7`. It remains queued with no runner steps or logs; no final validation result is available.
- Do not claim tests or CI passed without actual execution evidence.


## Latest verification checkpoint — 2026-12-20
- Rechecked #3594: job `156156499976` remains `queued`; steps are empty and log retrieval returns no artifact. Combined commit status has no reported statuses.
- Source inspection confirms the Lexer comment scanner stops at CR, LF, and Form Feed; CRLF is consumed as CR then LF through whitespace handling. The new cross-product test asserts that `tail` is tokenized after each ending.
- Keep 1414.4 and 1414.6 open until the replacement CI actually runs and the results are recorded.
