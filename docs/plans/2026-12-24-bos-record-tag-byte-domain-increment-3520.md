# Increment 3520 — BOS object-record tag-byte domain

## Goal
Exhaustively verify the BOS record second-byte rule: the first top-level record's byte is the sequence tag and may contain any 8-bit value; every subsidiary record's corresponding unused byte must be zero.

## Coverage
- Four BOS encodings: token types 128–131.
- All 256 byte values in the first record's tag position: accepted and preserved as `BinaryObjectSequenceData.Tag`.
- All 256 byte values in a subsidiary record's unused tag position: zero accepted; 1–255 rejected with the expected positioned `LexError`.
- Two integer records ensure both the top-level and subsidiary record paths are exercised.
- Total: 2,048 encoding/field-position cases.

## Implementation
- Reuse `TestLexBinaryObjectSequenceRecordTagByteDomainExhaustive` in `lexer/lexer_test.go`.
- No production changes and no new test file.
- For rejected subsidiary bytes, assert BOS-start error position and cursor rollback to payload offset 4.

## Validation
- Await user-reported local full-suite run. No Go test command run in this increment; CI results are ignored.

## Status
IMPLEMENTED / STATIC REVIEW PENDING USER TEST / 80%.
