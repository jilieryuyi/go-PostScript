# Increment 1477 — Exhaustive binary-token introducer boundaries after names

Status: PLANNED

## Goal
Verify that every reserved binary-token introducer byte (0x80–0x9F) terminates ordinary PostScript name scanning for all three name forms and is handed to the binary scanner at the exact byte offset.

## Audit
- Existing `TestLexBinaryTokenIntroducersTerminateASCIIWordsAndNames` uses a representative 0x88 introducer.
- Existing exhaustive tests classify all bytes 0x80–0x9F and verify their treatment inside strings/comments, but do not cross the complete range with each name prefix.
- `scanWord` and `scanName` both stop before binary introducers; this increment locks down their public `Next` behavior and source spans.
- Keep all lexer tests consolidated in lexer/lexer_test.go; do not add a test file.

## Implementation
- [x] Iterate every byte 0x80–0x9F for executable, literal, and immediately-evaluated names.
- [x] Call Next once and assert the name token kind, exact value, raw text, and byte-oriented start/end positions.
- [x] Call Next again and assert the binary scanner reports a LexError located at the introducer byte for the deliberately truncated binary token.
- [x] Ensure test cases use independent Lexer instances and subtest names that identify the name form and byte.
- [x] Keep the change in lexer/lexer_test.go; no production changes and no new test file.

## Validation
- [ ] Run gofmt and go test ./....
- [ ] Confirm Lexer and Parser statement coverage gates remain 100.0%.
- [ ] Confirm Race Detector, all three configured Fuzz targets, and go vet ./....
- [ ] Inspect hosted CI for the exact tested source SHA.
- [ ] Mark COMPLETE only after the entire workflow succeeds.

## Constraints
- Development branch: main.
- Preserve the reserved binary-token range exactly: 0x80–0x9F.
- Do not treat introducer bytes as whitespace or ordinary name data.
- Tests for the lexer remain consolidated in lexer/lexer_test.go.
- CI failures must be investigated and corrected before closure.


## Implementation update
- Added `TestLexEveryBinaryIntroducerTerminatesAllNameForms` in lexer/lexer_test.go.
- The matrix covers 32 introducer bytes across executable, literal, and immediately-evaluated names (96 boundary cases).
- Each case asserts exact name token kind/value/text and byte span, then confirms the following scan returns a LexError at the introducer offset because the binary token is intentionally truncated.
- No production code changes and no new test file. Full validation pending.


## CI-driven correction
- CI #3713 identified one extra blank line before the new top-level test comment. Removed the extra blank line; no code or assertion change.
- Revalidation is running on the corrected source revision. Increment remains IN PROGRESS until the complete workflow succeeds.
