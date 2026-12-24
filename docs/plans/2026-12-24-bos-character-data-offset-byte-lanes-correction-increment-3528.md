# Increment 3528 — BOS character-data offset byte-lane fixture correction

## Goal
Correct the exhaustive BOS string/name/immediately-evaluated-name offset byte-lane regression so its expected object-record count follows the encoded character-data offset.

## Findings
- BOS object records occupy the complete record prefix before the earliest non-empty character-data offset.
- A valid offset in this fixture can range from 8 through 24 bytes: the number of decoded records is `floor(offset/8)`, and the first object remains the single top-level string/name object.
- Offsets 0–7 leave no complete top-level object record; offsets above 24 exceed this fixture's payload.
- The prior test incorrectly treated every offset below 24 as an overlap and only accepted offset 24, creating false failures for valid shorter record prefixes.

## Changes
- Updated the existing `TestLexBinaryObjectSequenceCharacterDataOffsetByteLanesExhaustive` in `lexer/lexer_test.go`.
- Assert valid offsets 8–24, dynamically verify decoded record count and referenced byte, and distinguish missing top-level record from out-of-bounds character data.
- Kept all four BOS encodings, three character-data object types, all byte lanes, and existing boundary patterns.
- No production-code changes and no new test file.

## Validation
- Static review only; no Go test command executed in this environment.
- Await user's local full-suite feedback. Ignore CI results.

## Status
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 85%.
