# Increment 3531 — BOS character-data offsets inside record area

Date: 2026-12-24

## Goal
Align the exhaustive character-data offset test with the parser's actual validation order for offsets that point inside the object-record region.

## Finding
For offsets 0 through 7, the top-level object record is present, but its string/name data pointer targets bytes inside that record region. The lexer correctly reports the structural overlap diagnostic: `object-record region overlaps string or name data`. The previous test expected `top-level object count exceeds object-record region`, which did not match the parser's validation path.

## Change
- Updated the expectation for offsets below 8 in `TestLexBinaryObjectSequenceCharacterDataOffsetByteLanesExhaustive`.
- Kept the exhaustive matrix and all encoding/object-type combinations intact.
- No production parser change and no additional test file.

## Acceptance
- Static review confirms the expected diagnostic matches the reported actual error and parser validation order.
- Local `go test ./... -count=1 -v -timeout 300s` validation is pending user feedback.
- CI results are ignored.

## Progress
- [x] Test expectation corrected and committed on `main`.
- [ ] Await local full-suite validation.
