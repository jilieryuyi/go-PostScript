# Increment 1067 — Separate binary introducer and delimiter predicates

## Objective
Fix the stale helper-boundary test that treats bytes 128 and 159 as PostScript delimiters/whitespace. The Lexer deliberately models binary-token introducers with a separate `isBinaryTokenIntroducer` predicate; these bytes are not ordinary delimiters.

## Scope
- Remove 128 and 159 from the positive `isDelimiterOrSpace` test set.
- Add direct positive and negative boundary checks for `isBinaryTokenIntroducer` in the same helper test.
- Keep all tests in `lexer/lexer_test.go`; no production change or new test file.

## Acceptance criteria
- [ ] ASCII delimiters and whitespace remain covered by `isDelimiterOrSpace`.
- [ ] Binary introducer range boundaries 128 and 159 are covered by `isBinaryTokenIntroducer`, with 127 and 160 rejected.
- [ ] Focused/full Lexer tests pass in CI.
- [ ] Update plan, status, and log.
