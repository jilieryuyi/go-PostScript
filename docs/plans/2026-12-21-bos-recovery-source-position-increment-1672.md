# Increment 1672 — BOS recovery source-position continuity

## Goal
Strengthen recovery-chain guarantees by proving that line/column positions remain correct when ordinary PostScript text recovered after a malformed BOS contains line breaks, and that the following valid BOS starts at the exact physical source position.

## Scope
- Extend the existing grouped integration test in `lexer/lexer_test.go`.
- Reuse the existing matrix for BOS token types 128–131 and normal/extended headers.
- Use a newline-bearing recoverable payload and assert token offsets, lines, and columns.
- Do not add a new test file.

## Implementation and validation
- [x] Change the recoverable ASCII payload to include LF between the integer and name.
- [x] Assert integer begins at the payload boundary and expected first-line column.
- [x] Assert recovered name begins at line 2, column 1.
- [x] Assert the following valid BOS begins at line 2, column 6, with its exact byte offset.
- [x] Apply the same offset/line/column assertions to the recovered token chain returned by `All()`.
- [ ] Run gofmt and focused Lexer tests for both `Next()` and `All()` recovery paths.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser 100% statement coverage gates.
- [ ] Inspect hosted CI and repair evidenced failures without stopping development.

## Progress
Test extension committed directly to `main` in `c737f86`; `All()` position parity added in `1d1de1d`. Hosted validation is pending; no local Go execution is available in this GitHub-only editing session.
