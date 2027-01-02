# Increment 3524 — BOS Integer reserved Length field domain

## Goal
Close the remaining gap in exhaustive BOS reserved Length-field validation by including Integer objects.

## Coverage
- Four BOS encodings (128–131).
- Null (0), Integer (1), Boolean (4), and Mark (10).
- Exhaustive 16-bit Length domain 0–65535 for every type and encoding: 1,048,576 combinations.
- Length=0 must decode successfully; every non-zero Length must be rejected.
- Verify lexical error category, BOS-start error position, and cursor rollback for rejected values.

## Implementation
- Extend existing `TestLexBinaryObjectSequenceReservedLengthFieldDomainsExhaustive` in `lexer/lexer_test.go`.
- No production code changes and no new test file.

## Validation
- Increment 3523 accepted based on user-reported full-suite pass.
- No Go tests run for Increment 3524; await user local full-suite validation. Ignore CI.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
