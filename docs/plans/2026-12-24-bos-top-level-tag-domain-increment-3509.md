# Increment 3509 — BOS top-level tag byte-domain conformance

## Goal
Exhaustively verify the one-byte BOS top-level tag domain and ensure the Lexer and Parser preserve tag metadata without confusing it with subsidiary unused bytes or object payload.

## Normative basis
- PLRM Third Edition §3.14.6: tag values 0–249 are available for general use; 250–255 are reserved for special significance (currently 250 is defined for error reporting).
- PLRM §3.14.2 / Figure 3.3: the tag occupies the second byte of the first top-level object; subsidiary object second bytes remain zero.

## Changes
- Expand the existing `TestLexBinaryObjectSequencePreservesTopLevelTag` in `lexer/lexer_test.go` to enumerate all 256 tag values for all four BOS token encodings (128–131).
- Assert BOS+EOF token sequence, exact tag preservation, and unchanged integer object value.
- Extend the existing Parser metadata regression to test boundary tags 0, 249, 250, 251, and 255 across all four encodings.
- Keep tests in the existing module test files; no new test file or dependency.

## Validation
- Static review confirms the tests exercise 1,024 Lexer combinations and 20 Parser boundary combinations.
- Full Go test validation is pending user feedback for this increment; no Go test command was run here.
- This is tag metadata parsing coverage, not execution of tag-250 error-report semantics.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING.