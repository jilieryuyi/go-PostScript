# Increment 1287 — BOS string offsets and complete-record scanning

Date: 2026-12-20
Branch: `main`

## Specification basis
Adobe PostScript Language Reference, Third Edition, §3.14.2 (Binary Object Sequences):
- The object-record area is an uninterrupted sequence of 8-byte objects.
- String offsets are byte offsets into string values and have no alignment requirement.
- Array offsets must be multiples of 8.
- The sequence of object records ends at the earliest referenced string value (or token end when no string value is referenced).

## CI evidence and diagnosis
CI #3430 logs (run `50572763541`) showed four relevant Lexer failure groups:
- `TestLexBOSSharedStringPayloadAndEmptyStringOffsets`: a test used offset 17 at payload end and expected an out-of-range diagnostic, but the runtime's unaligned-boundary diagnostic masked the actual range issue.
- `TestLexBOSObjectRecordAndStringDataBoundaries`: offset 4 points into the first object record; current implementation reports record/string overlap, while the test expects a boundary-alignment diagnostic. The overlap diagnostic is the more direct condition.
- `TestLexBinaryObjectSequenceCharacterDataExtremeFields/.../final_byte`: a valid unaligned string offset (18) causes the scanner loop to attempt a partial 8-byte object record, contradicting the PLRM's no-string-alignment rule.
- `TestLexBOSPartialRecordBoundaryAllNextParity`: its fixture has two complete records and strings beginning at byte 17; that is not a partial record. It must be replaced with a true truncated object-record tail when no string data exists.
- CI #3432 is queued against source commit `ea8b5ba1ccced77ba5fdc95106e28f669317c78b`; it has not run yet. This increment will supersede that queued run after commit.

## Tasks
- [x] Archive this plan before source/test edits.
- [x] Changed BOS record scanning to consume only complete 8-byte records before the earliest string offset; never parse a partial record merely because a valid string offset is unaligned.
- [x] When no non-empty string/name payload establishes a string-data region, reject a payload whose object-record tail is not a whole 8-byte record.
- [x] Kept an out-of-range unaligned string offset regression; the decoder now reports bounds failure rather than incorrectly requiring string alignment.
- [x] Updated the overlapping-string/record test to assert the actual overlap diagnostic.
- [x] Replaced the false partial-record fixture with a genuine no-string payload containing a truncated record; preserved Next/All and normal/extended header parity.
- [x] Kept all tests in `lexer/lexer_test.go`; no new test file.
- [ ] Validate focused Lexer tests, full Lexer suite, coverage, and full CI. Do not mark validation complete until observed.

## Validation
- PLRM §3.14.2 reviewed; this increment follows the explicit distinction between string offsets (unaligned allowed) and array offsets (8-byte aligned).
- CI #3430 showed Lexer coverage 99.7%, Parser coverage 100.0%; Fuzz and Vet passed; package tests failed.
- CI #3432 remains queued at plan creation time.
- No local Go test execution is available; no passing result is claimed.

## Acceptance
- Valid non-aligned string offsets are accepted when the complete object-record area is valid.
- A truncated object-record tail without string data is rejected.
- Array offset alignment rules remain unchanged.
- Test suite remains grouped in `lexer/lexer_test.go`.


## Implementation checkpoint (2026-12-20)
- [x] Corrected the name-range fixture so its first integer record has valid unused fields and execution reaches the intended name-offset range check (`ee77de7`).
- [x] Corrected Go indentation in `lexer/binary.go` (`472616a`).
- [x] All source/test changes are committed on `main`; no uncommitted workspace exists in this workflow.
- [ ] CI validation remains pending. No local Go test execution is available and no test pass is claimed.
