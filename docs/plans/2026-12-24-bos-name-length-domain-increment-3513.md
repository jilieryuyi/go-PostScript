# Increment 3513 — BOS name-length field domain

## Goal
Exhaust all 65,536 raw values of the BOS name-object length field for all four standard BOS token encodings.

## Normative basis
- Adobe PostScript Language Reference, Third Edition, §3.14.2 and Table 3.27.
- Name length is interpreted as a signed 16-bit field: positive values 1–32767 reference character data; -1 selects a system-name-table index stored as an unsigned 32-bit value; zero and -32768…-2 are reserved and rejected.

## Changes
- Add `TestLexBinaryObjectSequenceNameLengthDomainExhaustive` to the existing `lexer/lexer_test.go`.
- Enumerate every raw uint16 field value for token types 128–131 (262,144 cases).
- Verify all positive lengths decode exact character-data boundaries.
- Verify -1 preserves the full unsigned system-name index and literal-name attribute.
- Verify zero and every other negative signed value are rejected with the corresponding diagnostic.
- No production-code change and no new test file.

## Validation
- Static review confirms the loop spans 0…65535 for each of the four BOS encodings and partitions the signed field into all valid and invalid domains.
- Code commit: `b8a6383753a154ab4a5c1626890794029651b756`.
- No Go test command was run in this increment. Await the user's local full-suite result; CI is ignored.
- Overall LanguageLevel 3 parsing coverage remains below final acceptance until the full normative matrix, mixed-stream evidence, corpus and robustness gaps are closed.

## Status
IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING / 90%.
