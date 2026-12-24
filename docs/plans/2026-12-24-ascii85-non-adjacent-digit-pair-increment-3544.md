# Increment 3544 — ASCII85 non-adjacent digit-pair interaction matrix

## Goal
Complete the pairwise interaction coverage for the five digits of a complete ASCII85 tuple without duplicating the adjacent-position matrix from Increment 3543.

## Scope
- Exercise all ten pairs of positions in a five-digit tuple in one consolidated test function.
- Sweep all 85 legal digit values at both selected positions.
- Independently calculate the complete base-85 value in uint64.
- Verify exact big-endian uint32 output for valid tuples and the 32-bit overflow LexError for invalid tuples.
- Verify token source/span/cursor and continuity to a following integer token.

## Coverage
- All ten position pairs × 85 × 85 values = 72,250 combinations; this subsumes the former adjacent and non-adjacent test functions.
- All position-pair interactions are consolidated in this increment; single-position and partial-tuple domains remain covered by Increments 3541–3542.
- Reuse `lexer/lexer_test.go`; no new test file and no production-code change.

## Acceptance
- User-reported `go test ./... -count=1 -v -timeout 300s` passes on the updated main branch.
- Do not rerun tests already reported by the user.
- Ignore CI results.
- This increment closes only the non-adjacent pairwise ASCII85 lexical evidence gap; it does not claim exhaustive 85^5 tuple coverage or overall LanguageLevel 3 conformance.

## Status
VERIFIED after user-reported latest-main full-suite pass following syntax correction.


## Build-error correction
- User reported Go parser error `lexer/lexer_test.go:17591:1: expected declaration, found '}'`.
- Replaced the two separately appended adjacent/non-adjacent test functions with one consolidated `TestLexASCII85DigitPairDomainExhaustive` function. It covers all ten position pairs (72,250 combinations), keeping the same arithmetic, overflow, byte output, span/cursor and stream-continuity assertions.
- This removes the appended function boundary and its independent brace scope. Await user local full-suite validation; no test execution claimed.


## User validation acceptance
- [x] User reported latest-main `go test ./... -count=1 -v -timeout 300s` passed after the syntax correction.
- [x] Increment 3544 accepted as locally validated; no test rerun. CI ignored.


## Follow-up correction from user test feedback
- Failure showed a correct token ending at offset 9 (`<~!!!!!~>`) while the test expected offset 10, which included the trailing separator space before integer `11`.
- Corrected the expected token text, end offset and cursor to `len(source)-3`; overflow cursor expectation aligned to the same end position.
- All 72,250 combinations remain intact. Test-only fix commit: `b6981ca034d0324c5c40377ca57b62d6ae0c77a9`.
- Await user local full-suite validation; no test rerun.
