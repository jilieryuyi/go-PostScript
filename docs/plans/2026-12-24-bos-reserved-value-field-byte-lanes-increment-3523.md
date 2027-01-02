# Increment 3523 — BOS reserved 32-bit Value field byte lanes

## Goal
Strengthen validation of the 32-bit Value field for Null, Boolean, and Mark BOS records without attempting an impractical 2^32-value brute-force sweep.

## Coverage
- Four BOS encodings (128–131).
- Null (0), Boolean (4), and Mark (10).
- For each type/encoding, all 256 byte values are tested independently in each of the four Value-field byte lanes.
- Additional multi-byte patterns: 0x00000101, 0x01000001, 0x80000000, 0x80000001, and 0xffffffff.
- Zero is accepted for Null/Mark; only 0 and 1 are accepted for Boolean.
- Every rejected value asserts the expected lexical error category, BOS-start position, and cursor rollback.
- This is byte-lane exhaustive coverage, not a claim to exhaust all 2^32 combinations.

## Implementation
- Reuse `TestLexBinaryObjectSequenceReservedValueFieldByteLanesExhaustive` in `lexer/lexer_test.go`.
- No production code changes and no new test file.

## Validation
- User reported the previous full suite passed; that accepts Increment 3522.
- No Go tests run for this increment; await user-reported local full-suite validation. Ignore CI.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
