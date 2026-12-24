# Increment 3512 — BOS string character-data length domain

## Goal
Exhaust the unsigned 16-bit length field for BOS string objects across all four standard BOS token encodings.

## Normative basis
- PLRM Third Edition §3.14.2 object record layout and §3.14.3 string objects.
- String length is an unsigned 16-bit byte count. Empty strings disregard the value/offset field; non-empty strings reference a byte range in the sequence payload.

## Changes
- Add `TestLexBinaryObjectSequenceStringLengthDomainExhaustive` to the existing `lexer/lexer_test.go`.
- Enumerate all 65,536 lengths for token types 128–131 (262,144 cases).
- For length zero, use an intentionally out-of-range offset and verify the empty string is accepted because the offset is ignored.
- For lengths 1–65,535, place the string at the exact start of the character-data area and verify the decoded length and first/last payload bytes.
- Add BOS-15 to the requirements traceability matrix; keep tests in the existing lexer test file.

## Validation
- Static review confirms full 16-bit loop bounds, four encodings, zero-length ignored-offset behavior, and exact-end payload ranges.
- User's latest full-suite pass validates increments 3510 and 3511, not this new increment.
- A boundary fixture defect was found: lengths above 65,523 make the complete normal-header sequence exceed 65,535 bytes, so `bosNormal` wrapped its uint16 total-size field to zero. The decoder correctly interpreted the resulting invalid normal header as having a total size smaller than its header.
- Fixed the exhaustive fixture to emit a normal 4-byte header while total size fits uint16, then an 8-byte extended header (16-bit top-level count + 32-bit total size) when it does not. Production decoding/validation was intentionally unchanged.
- Full Go suite validation for 3512 is pending user feedback; no Go test command was run here.
- This closes the string-length field domain only; name-length signed semantics and native external BOS corpus remain separate gaps.

## Commits
- Test: `c3e284c46fe8f16e445d3dd052704fc487352994`
- Offset correction: `8df1611328fffd30aab2f7837f0c8e98931259f9`
- Requirements matrix: `d64e898f510116761eef93fac044228549e34d3a`

## Status
FIXTURE CORRECTED / STATIC REVIEW PASSED / VALIDATION PENDING.