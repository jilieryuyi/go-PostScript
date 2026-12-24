# Increment 3511 — BOS real-object scale-field domain

## Goal
Exhaust the 16-bit length/scale field for BOS real objects across all four BOS token encodings.

## Normative basis
- PLRM Third Edition §3.14.2 object records and §3.14.4 number representations.
- For BOS real objects, scale 0 selects IEEE binary32; scales 1–31 select signed 32-bit fixed-point; larger values are invalid.

## Changes
- Add `TestLexBinaryObjectSequenceFixedPointScaleDomainExhaustive` to the existing `lexer/lexer_test.go`.
- Enumerate all 65,536 scale-field values for token types 128, 129, 130 and 131 (262,144 decode cases).
- Verify scale 0 as IEEE binary32, scales 1–31 as signed fixed-point, and reject every scale 32–65,535.
- Keep detailed signed fixed-point endpoint regressions in place.
- Update the parsing requirements matrix with BOS-14.

## Validation
- Static review confirms exhaustive loop bounds and correct expected-value calculation for IEEE scale 0 versus fixed-point scales 1–31.
- User reports the latest-main full `go test ./... -count=1 -v -timeout 300s` passed; no duplicate test run was performed.
- This increment closes only the BOS real-object scale-field domain; it does not establish overall LanguageLevel 3 parsing conformance.

## Commits
- Test: `b006b02d5c6535a39ef227d141529ec25daa4661`
- Expected-value correction: `4c5bdf26a7a11719e235f095529ab1ed43d973cf`
- Matrix: `c86a41dddd3fa32a4d954c99155cb610e858e385`

## Status
VERIFIED / 100% for the BOS real-object scale-field domain.