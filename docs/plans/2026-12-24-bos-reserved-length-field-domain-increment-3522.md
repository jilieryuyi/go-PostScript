# Increment 3522 — BOS reserved object Length field domains

## Goal
Exhaust the complete unsigned 16-bit Length field for object types whose Length field is reserved and must be zero.

## Coverage
- Object types: Null (0), Boolean (4), and Mark (10).
- All Length values 0–65535 for each type.
- Four BOS encodings (128–131): 786,432 combinations.
- Zero is accepted; every non-zero value is rejected.
- Assert the expected error category, BOS-start error position, and payload-start cursor rollback.
- Use zero in the reserved value field to isolate Length validation.

## Implementation
- Reuse `TestLexBinaryObjectSequenceReservedLengthFieldDomainsExhaustive` in `lexer/lexer_test.go`.
- No production code changes and no new test file.

## Validation
- User reported the previous full suite passed; that accepts Increment 3521.
- No Go tests run for this increment; await user-reported local full-suite validation. Ignore CI.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
