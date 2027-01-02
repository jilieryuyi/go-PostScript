# Increment 1489 — Radix integer overflow and recovery conformance

## Goal
Close the remaining public Lexer regression gap around PLRM Third Edition §3.2.2 radix integers: verify the unsigned 64-bit implementation boundary in every supported radix and preserve the same atomic error/recovery contract already established for decimal overflow.

## Normative basis
Adobe, *PostScript Language Reference*, Third Edition, §3.2.2 (Numbers): a radix token has the form `base#number`, with base 2–36; its digit sequence is unsigned; values are interpreted as an unsigned integer and converted to the implementation's integer representation. This repository currently models that representation as a 64-bit two's-complement bit pattern.

## Planned work
- [x] For every radix 2 through 36, verify the largest accepted unsigned 64-bit value (`2^64-1`) maps to the int64 bit pattern -1.
- [x] For every radix 2 through 36, verify `2^64` is classified as numeric syntax and produces the positioned numeric-range LexError rather than an executable Name.
- [x] Verify Lexer.All() returns no partial token slice on overflow and leaves the cursor at the end of the offending token.
- [x] Verify incremental Next() yields the same prefix and error as All(), including exact source position after CRLF.
- [x] Verify both paths can continue after the error and return the following valid Name and EOF with exact spans.
- [x] Keep all cases in the existing `lexer/lexer_test.go`; do not create another test file.
- [x] CI #3735 passed gofmt, full tests, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
- [x] Recorded exact source SHA `ae504a0f0fdfe13d36628a44ea6f73c83176391e` and successful terminal CI #3735 (run `50661012574`).

## Acceptance criteria
All 35 radices pass the valid-boundary and overflow/recovery matrix; no production behavior or public API changes are required unless the regression tests expose a concrete defect. The full CI workflow for the final source SHA must conclude success. Go statement coverage is recorded separately from PLRM language conformance.

## Status
COMPLETED. Corrected source SHA `ae504a0f0fdfe13d36628a44ea6f73c83176391e` passed CI #3735 (run `50661012574`) with every workflow step successful.

## Implementation checkpoint
- Added `TestLexRadixIntegerOverflowIsAtomicAndMatchesNext` to the existing `lexer/lexer_test.go`.
- The test covers all 35 bases, validates `2^64-1` as the `int64(-1)` bit pattern, and validates `2^64` as a numeric-range error.
- Both `All()` and incremental `Next()` are checked for nil partial results, matching error positions, cursor position after CRLF, and suffix/EOF recovery.
- No production code changes and no new test file.
- Source commit: `c36a95f7e1d23eda592b8b04e5697da21ea600b6`.
- [x] Superseded by corrected source SHA `ae504a0f0fdfe13d36628a44ea6f73c83176391e`; CI #3735 passed in full.

## CI formatting follow-up
- CI #3734 (run `50660933679`) exposed one extra blank line before the new test comment; the gofmt gate failed and the normal test step was skipped. Coverage collection and its 100% gates succeeded, but this does not validate the new test.
- Removed the extra blank line in style-only commit `ae504a0f0fdfe13d36628a44ea6f73c83176391e`.
- [x] CI #3735 (run `50661012574`) completed successfully on corrected source SHA `ae504a0f0fdfe13d36628a44ea6f73c83176391e`; all 20 workflow steps passed, including all three Fuzz targets and Vet.

## Final validation
- CI #3735: https://github.com/jilieryuyi/go-PostScript/actions/runs/50661012574
- Exact validated source SHA: `ae504a0f0fdfe13d36628a44ea6f73c83176391e`.
- Final conclusion: `success`; all 20 workflow steps succeeded.
