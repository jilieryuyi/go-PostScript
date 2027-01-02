# Increment 3516 — Exhaustive BOS object type and attribute byte domain

## Goal
Verify the complete one-byte BOS object type/attribute field domain, complementing the signed length-domain tests for name and immediately-evaluated name objects.

## Normative basis
- Adobe PostScript Language Reference, Third Edition, §3.14.2 and Table 3.27.
- The record's first byte contains the Executable attribute in bit 7 and the object type in bits 0–6.
- Defined object type codes exercised here: 0, 1, 2, 3, 4, 5, 6, 9 and 10. Other low-seven-bit codes are undefined and rejected.

## Changes
- Add `TestLexBinaryObjectSequenceObjectTypeAndExecutableByteDomainExhaustive` to existing `lexer/lexer_test.go`.
- Enumerate raw first-byte values 0x00–0xff for all four BOS token encodings (1,024 combinations).
- Verify the low-seven-bit type code, high-bit Executable attribute, valid type-specific decoded values, and rejection of every undefined type code.
- Verify type 3 executable/literal behavior, type 6 always-immediately-evaluated system-name behavior, and ignored value fields for empty string/array objects.
- No production code changes and no new test file.

## Validation
- Static review: full 8-bit record first-byte domain across all four encodings.
- Code commit: `e923cd4f8a8211c33ba12fafbccefd0a5f367cb9`.
- No Go test command was run in this increment. Await user local full-suite feedback; CI is ignored.
- Increments 3514 and 3515 remain pending fresh user-reported full-suite validation following the Type 6 boundary fixture correction.

## Status
IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING / 90%.
