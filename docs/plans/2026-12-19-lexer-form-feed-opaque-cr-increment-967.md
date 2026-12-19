# Lexer form-feed and opaque CR line accounting — Increment 967

## Evidence

- CI for commit `e8fc228` reports `TestLexAllWhitespaceAndCommentLineEndings/whitespace/FF` and comment/Form Feed position failures: the second token is left on line 1 instead of line 2.
- `Lexer.advance` treats LF and CR as line endings but currently treats Form Feed as an ordinary column increment.
- `Lexer.advanceOpaque` has the same omission for Form Feed.
- `TestAdvanceAfterOpaqueCRDistinguishesFollowingBytes` documents the boundary contract: when an opaque read ends immediately after CR and more source remains, `pendingCR` is set regardless of whether the next byte is LF; the next ordinary/opaque advance clears it and handles a non-LF byte normally.
- Current `advanceOpaque` sets `pendingCR` only when the next byte is already LF, violating that explicit boundary-state contract.

## Scope

- Continue directly on `main`.
- Update both ordinary and opaque byte advancement so Form Feed increments the line and resets the column.
- Set `pendingCR` when an opaque chunk ends immediately after CR while source bytes remain; subsequent advancement resolves whether an LF follows.
- Add/adjust focused assertions only in existing `lexer/lexer_test.go`.
- Do not add test files.

## Checklist

- [x] Archive plan before implementation.
- [ ] Correct Form Feed position accounting in ordinary and opaque advancement.
- [ ] Correct pending-CR boundary state after opaque reads.
- [ ] Run focused Lexer tests locally if repository execution is available; otherwise rely on fresh CI evidence.
- [ ] Update plan, status, and development log incrementally.
- [ ] Inspect fresh CI; keep unrelated Lexer/Parser/VM failures separate.

## Acceptance

- Form Feed separates tokens and advances the source position to the next line, column 1.
- Form Feed terminating a comment leaves the next token at the next line, column 1.
- Opaque CR-at-boundary sets pending state even when the following byte is not LF; the next advance clears pending state and consumes the following byte exactly once.
- CRLF remains one line break.
- Tests stay grouped in `lexer/lexer_test.go`.
