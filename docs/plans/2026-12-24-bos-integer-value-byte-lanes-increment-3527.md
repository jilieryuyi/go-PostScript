# Increment 3527 — BOS Integer Value byte lanes

## Goal
Exhaustively exercise the 32-bit raw Value field for BOS Integer records and verify signed int32 interpretation across all supported BOS byte-order/real-format encodings.

## Coverage
- Four BOS encodings (128–131).
- Integer object type 1, reserved Length=0.
- All 256 values in each of the four raw Value byte lanes.
- Additional signed-boundary and mixed-byte patterns: 0, 1, INT32_MAX, INT32_MIN, adjacent negative values, UINT32_MAX, and asymmetric byte patterns.
- Every raw 32-bit pattern is valid for Integer; expected semantic value is sign-extended int32.
- This is byte-lane exhaustive coverage, not a full 2^32 Cartesian sweep.

## Implementation
- Add `TestLexBinaryObjectSequenceIntegerValueByteLanesExhaustive` to existing `lexer/lexer_test.go`.
- No production changes and no new test file.

## Validation
- Increment 3525 fixture correction awaits user full-suite validation.
- Increment 3526 array-offset byte-lane tests await user full-suite validation.
- No Go tests run for Increment 3527; await user local validation. Ignore CI.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
