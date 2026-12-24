# Increment 3544 — ASCII85 non-adjacent digit-pair interaction matrix

## Goal
Complete the pairwise interaction coverage for the five digits of a complete ASCII85 tuple without duplicating the adjacent-position matrix from Increment 3543.

## Scope
- Exercise every pair of non-adjacent positions in a five-digit tuple.
- Sweep all 85 legal digit values at both selected positions.
- Independently calculate the complete base-85 value in uint64.
- Verify exact big-endian uint32 output for valid tuples and the 32-bit overflow LexError for invalid tuples.
- Verify token source/span/cursor and continuity to a following integer token.

## Coverage
- Six non-adjacent position pairs × 85 × 85 values = 43,350 combinations.
- Adjacent pairs remain covered by Increment 3543; single-position and partial-tuple domains remain covered by Increments 3541–3542.
- Reuse `lexer/lexer_test.go`; no new test file and no production-code change.

## Acceptance
- User-reported `go test ./... -count=1 -v -timeout 300s` passes on the updated main branch.
- Do not rerun tests already reported by the user.
- Ignore CI results.
- This increment closes only the non-adjacent pairwise ASCII85 lexical evidence gap; it does not claim exhaustive 85^5 tuple coverage or overall LanguageLevel 3 conformance.

## Status
IMPLEMENTED / STATIC REVIEW PENDING / USER VALIDATION PENDING / 85%.
