# Increment 3518 — Exhaustive BOS extended-header top-level count field domain

## Goal
Exercise every raw 16-bit extended-header top-level count field value and verify its interpretation and its consistency with the available top-level records.

## Normative basis
- Adobe PostScript Language Reference, Third Edition, §3.14.2.
- The extended BOS header carries a 16-bit top-level object count; zero is invalid, and the declared count cannot exceed the available top-level records.

## Changes
- Add `TestLexBinaryObjectSequenceExtendedHeaderTopLevelCountFieldDomainExhaustive` to existing `lexer/lexer_test.go`.
- Cover count values 0–65535 for token types 128–131 (262,144 combinations).
- Build an 8-byte extended header declaring a 16-byte sequence with exactly one integer record.
- Verify count 1 succeeds and decodes the expected object; count 0 reports the nonzero-count error; counts 2–65535 report top-level count bounds errors.
- No production code changes and no new test file.

## Scope note
This exhaustively covers the header field's raw domain and mismatch rejection behavior. It does not allocate a valid sequence for every possible count; representative valid larger counts (including 255, 256 and 65535) are covered by the existing boundary test.

## Validation
- Code commit: `4eff4b0bd3164a7ef6c7873bc0b359e92b74c9c2`.
- No Go test command was run in this increment. Await user local full-suite feedback; CI is ignored.
- Increment 3517 was accepted after the user's latest full-suite pass.

## Status
IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING / 90%.
