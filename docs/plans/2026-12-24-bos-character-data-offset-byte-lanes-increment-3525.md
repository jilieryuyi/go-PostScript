# Increment 3525 — BOS character-data offset byte lanes

## Goal
Strengthen 32-bit offset validation for BOS String, Name, and immediately evaluated Name records.

## Coverage
- Four BOS encodings (128–131).
- String (5), Name (3), and immediately evaluated Name (6).
- For each record type and encoding, test all 256 byte values independently in each of the four 32-bit offset byte lanes.
- Add boundary and multi-byte patterns including 0, 1, 7, 8, 9, 0x00000108, 0x01000008, 0x7fffffff, 0x80000000, and 0xffffffff.
- A one-byte payload at offset 8 is accepted; all other tested offsets are rejected.
- Verify lexical error category, BOS-start position, and cursor rollback.
- This is byte-lane exhaustive coverage, not a full 2^32 Cartesian sweep.

## Implementation
- Add `TestLexBinaryObjectSequenceCharacterDataOffsetByteLanesExhaustive` to existing `lexer/lexer_test.go`.
- No production changes and no new test file.

## Validation
- Increment 3524 accepted based on user-reported full-suite pass.
- No Go tests run for Increment 3525; await user local full-suite validation. Ignore CI.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
