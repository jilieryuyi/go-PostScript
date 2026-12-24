# Increment 3514 — BOS immediately-evaluated name length boundaries

## Goal
Close the BOS name-length boundary evidence gap for object type 6 (immediately-evaluated name), including both executable attribute states and all four standard BOS token encodings.

## Normative basis
- Adobe PostScript Language Reference, Third Edition, §3.14.2 and Table 3.27.
- Object types 3 (name) and 6 (immediately-evaluated name) share the signed 16-bit name-length interpretation: positive lengths reference character data; -1 selects a system-name-table index; zero and other negative values are reserved.
- Type 6 system-name references are non-literal irrespective of the executable attribute bit.

## Changes
- Add `TestLexBinaryObjectSequenceImmediatelyEvaluatedNameLengthDomainBoundaries` to existing `lexer/lexer_test.go`.
- Cover types 128–131, executable bit clear/set, and fields 0, 1, 32767, -32768, -2, and -1.
- Assert positive payload byte lengths, reserved-field diagnostics, unsigned system-name index preservation, and Type 6's non-literal system-name behavior.
- No production-code change and no new test file.

## Validation
- Static review: 4 encodings × 2 executable states × 6 boundary classes = 48 focused subtests.
- Code commit: `023fc947a9decf6056d3193f501b9544b7a9ea9c`.
- No Go test command was run in this increment. Await user local full-suite feedback; CI is ignored.
- Increment 3513 was verified from the user's report that the full local suite passed.
- Overall LanguageLevel 3 parsing coverage remains below final acceptance until the normative matrix, mixed-stream evidence, corpus and robustness gaps are closed.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%.

## Regression correction
- Corrected the Increment 3514 test fixture so positive Type 6 name lengths reference payload offset 8; the -1 system-name sentinel alone carries index 0xfedcba98.
- Reported failures were test-fixture errors, not production decoder failures. Fix commit: `903d14d500e4124eab707c5bf40db22a2a63be7d`.
- Await fresh local full-suite validation.


## Validation status correction
- The post-correction user retest repeated the same 16 failures. Keep Increment 3514 validation pending until the local test is confirmed to use commit `903d14d500e4124eab707c5bf40db22a2a63be7d` or a new root cause is established.
