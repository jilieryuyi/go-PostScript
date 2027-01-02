# Increment 1422 — Comment and mixed-line-ending recovery

Date: 2026-12-20
Branch: `main`

## Goal
Audit comment/whitespace skipping around malformed tokens and mixed CR, LF, CRLF, and Form Feed line endings. Add focused coverage to the existing lexer tests for exact positions and for the documented distinction between incremental `Next()` recovery and `All()` stopping at the first lexical error.

## Plan
- [x] 1422.1 Recheck main and the latest hosted CI run.
- [x] 1422.2 Inspect `Next`, `All`, and `skipSpaceAndComments` behavior and existing coverage.
- [x] 1422.3 Add a compact table for comment/whitespace prefixes with mixed line endings before a malformed token and a following valid token.
- [x] 1422.4 Add a regression test that confirms `All()` returns an error rather than silently returning a partial token stream, while a separately driven `Next()` sequence remains recoverable.
- [x] 1422.5 Update plan/status/log and inspect the latest CI.

## Acceptance
- Exact byte offsets, line, and column are asserted across CR, LF, CRLF, and Form Feed.
- Comment terminators are handled consistently with PostScript whitespace rules.
- `All()` stops on the first lexical error; incremental `Next()` behavior is explicitly tested.
- Keep tests in `lexer/lexer_test.go`; avoid production changes unless tests demonstrate a defect.

## Validation
Formatting, focused/full Go tests, coverage, Race, Fuzz, Vet, and hosted CI remain pending until actually executed. Queued or cancelled CI is not a pass.
