# Increment 3517 — Exhaustive BOS normal-header top-level count domain

## Goal
Exercise every nonzero one-byte top-level count accepted by a normal BOS header and verify that the count governs the complete top-level record prefix.

## Normative basis
- Adobe PostScript Language Reference, Third Edition, §3.14.2.
- A nonzero normal-header count byte gives the number of top-level objects. A zero count byte selects the extended-header form instead.

## Changes
- Add `TestLexBinaryObjectSequenceNormalHeaderTopLevelCountByteDomainExhaustive` to existing `lexer/lexer_test.go`.
- Cover count values 1–255 for BOS token types 128–131 (1,020 complete sequences).
- Each generated sequence contains exactly the declared number of integer records.
- Verify BOS token kind, top-level count metadata, decoded object count, and every integer value.
- No production code changes and no new test file.

## Validation
- Static review: all nonzero normal-header count-byte values across four encodings.
- Code commit: `ea042edf5a6d9b5ecd0b1e0c281b664a922b907d`.
- No Go test command was run in this increment. Await user local full-suite feedback; CI is ignored.
- Increments 3514, 3515 and 3516 were accepted after the user's latest full-suite pass.

## Status
IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING / 90%.
