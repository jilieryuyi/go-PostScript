# Increment 3526 — BOS Array offset byte lanes

## Goal
Exhaustively exercise each byte lane of the 32-bit byte offset stored by non-empty BOS Array reference records, including alignment and record-region bounds.

## Coverage
- Four BOS encodings (128–131).
- Array reference records with Length=1.
- All 256 values in each of the four offset byte lanes.
- Additional patterns: 0, 1, 7, 8, 9, low/high lane combinations, high-bit values, and values near UINT32_MAX.
- Offset 0 is a valid self-reference for the one-record fixture.
- Nonzero unaligned offsets must report the 8-byte alignment error.
- Nonzero aligned offsets must pass alignment and report array-range bounds failure.
- Verify LexError type, BOS-start position, and cursor rollback.
- This is byte-lane exhaustive coverage, not a full 2^32 Cartesian sweep.

## Implementation
- Add `TestLexBinaryObjectSequenceArrayOffsetByteLanesExhaustive` to existing `lexer/lexer_test.go`.
- No production changes and no new test file.

## Validation
- Increment 3525 accepted based on user-reported full-suite pass.
- No Go tests run for Increment 3526; await user local full-suite validation. Ignore CI.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
