# Increment 3521 — BOS object-record type/executable byte domain

## Goal
Exhaustively exercise all 256 possible first bytes of a BOS object record, covering the 7-bit object type code and executable flag together.

## Coverage
- Four BOS token encodings: 128–131.
- All record-byte values 0–255 for each encoding (1,024 combinations).
- Valid types: null (0), integer (1), real (2), name (3), boolean (4), string (5), immediately evaluated name (6), array reference (9), and mark (10).
- Invalid/undefined type codes are rejected with the expected lexical error.
- Check decoded 7-bit type and executable flag for every accepted byte.
- Use canonical valid field values for each type; system-name references exercise both name type codes, and empty string/array records exercise their ignored value-field rules.
- Assert error position and cursor rollback for invalid type codes.

## Implementation
- Reuse `TestLexBinaryObjectSequenceRecordTypeByteDomainExhaustive` in `lexer/lexer_test.go`.
- No production code changes and no new test file.

## Validation
- User reported the previous full suite passed; that accepts Increment 3520.
- No Go tests run for this increment; await user-reported local full-suite validation. Ignore CI.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
