# Increment 3515 — Exhaustive BOS immediately-evaluated name length domain

## Goal
Complete exhaustive signed 16-bit name-length field evidence for BOS object type 6, complementing Increment 3513's exhaustive type 3 coverage and Increment 3514's executable-attribute boundary matrix.

## Normative basis
- Adobe PostScript Language Reference, Third Edition, §3.14.2 and Table 3.27.
- BOS object type 6 uses the same signed 16-bit name-length domain as type 3: 1–32767 are character-data lengths; -1 is the system-name-table sentinel; zero and -32768…-2 are reserved.
- The -1 system-name reference for an immediately-evaluated name remains non-literal.

## Changes
- Add `TestLexBinaryObjectSequenceImmediatelyEvaluatedNameLengthDomainExhaustive` to existing `lexer/lexer_test.go`.
- Enumerate all 65,536 raw field values for each of BOS token types 128–131 (262,144 combinations).
- Assert positive lengths decode exact character-data sizes, -1 preserves the unsigned index and non-literal semantics, and every reserved value is rejected.
- Existing Increment 3514 separately covers executable attribute clear/set boundaries. No production-code change and no new test file.

## Validation
- Static review: four encodings × all 65,536 field values.
- Code commit: `3dcae1470a602ce68cd6d38b6a32f01925bab8ac`.
- No Go test command was run in this increment. Await user local full-suite feedback; CI is ignored.
- Increment 3514 was verified from the user's report that the latest main full suite passed.
- Overall LanguageLevel 3 parsing coverage remains below final acceptance until normative matrix, mixed-stream evidence, corpus and robustness gaps are closed.

## Status
IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING / 90%.
