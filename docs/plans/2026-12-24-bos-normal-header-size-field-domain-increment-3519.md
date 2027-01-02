# Increment 3519 — Exhaustive BOS normal-header declared-size field domain

## Goal
Exercise every raw 16-bit normal-header total-size field value for all four BOS token encodings and verify valid framing, rejection classification, and cursor recovery.

## Normative basis
- Adobe PostScript Language Reference, Third Edition, §3.14.2.
- The normal BOS header stores total sequence size in an unsigned 16-bit field; the total includes the 4-byte header.

## Changes
- Add `TestLexBinaryObjectSequenceNormalHeaderDeclaredSizeFieldDomainExhaustive` to the existing `lexer/lexer_test.go`.
- Cover all values 0–65535 for token types 128–131 (262,144 combinations).
- Use one valid 8-byte integer object as the backing payload and vary only the encoded total-size field.
- Verify size 12 decodes exactly one object and then EOF; values 0–3 are rejected as smaller than the header; values 4–11 are rejected because the declared count cannot fit; values 13–65535 are rejected as exceeding the available input.
- For every invalid value, assert a positioned `*LexError` and that the cursor remains at the payload start (offset 4).
- No production code changes and no new test file.

## Commits
- Initial exhaustive test: `62852174f9f1b2744034ff35f03c2a04ab7a109d`.
- Cursor and same-lexer EOF assertion refinement: `8cea822b7934b0952e3e25f9597bdc5b8018cb2f`.

## Validation
- Static review completed; the four encoding variants and all 65,536 field values are enumerated.
- No local Go test command was run in this increment.
- Await user-reported local full-suite validation. Ignore all CI results.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
