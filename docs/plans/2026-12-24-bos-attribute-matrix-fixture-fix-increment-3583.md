# Increment 3583 — BOS executable-attribute matrix fixture correction

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Reported failure

User reported 1,024 failures from `go test ./... -count=1 -v -timeout 300s`, all surfaced at `TestLexBOSObjectExecutableAttributeMatrix` with `object 0 has non-zero unused tag byte`.

## Root cause

The test matrix builds a multi-object top-level BOS containing all assigned object types × both executable-bit states. Its first record incorrectly set `record[1] = 0xfa` and expected `seq.Tag == 0xfa`. Under the Increment 3579 PLRM tag-scope correction, the second byte is a tag only for a one-object top-level sequence; in a multi-object root it is an unused field and must be zero. The production decoder is correct; the fixture contradicted the normative rule.

## Fix

- Removed the non-zero first-record second byte from the multi-object attribute matrix; all records now leave the unused byte zero.
- Changed the matrix expectation to `seq.Tag == 0`.
- Kept single-object tag coverage in `TestLexBinaryObjectSequencePreservesTopLevelTag` and `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject`.
- No production code weakened or changed.

## Validation

- The reported failure is the pre-fix baseline. The corrected test has not yet been run locally in this session.
- Do not mark the fix validated until the user reports a post-fix local test result.
- CI ignored.

## Next

Increment 3584: continue the planned same-offset BOS string-reference fixture and verify shared string identity semantics through Lexer → Parser → object conversion → VM, keeping parser syntax coverage separate from runtime aliasing semantics.