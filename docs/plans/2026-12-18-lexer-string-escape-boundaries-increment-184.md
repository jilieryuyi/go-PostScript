# Lexer string escape boundaries — Increment 184

Date: 2026-12-18
Branch: main
Test commit: cae6dbf5c9664140865cad8cdcfaff7a604979d6

## Goal
Strengthen the existing parenthesized-string escape tests around PostScript octal escapes and CRLF line continuation, keeping all Lexer tests in the module's existing test file.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L184-01 | Audit string escape branch coverage | Completed | Existing broad escape test covered common escapes and simple octal forms but not three-digit truncation/wrap and CRLF continuation boundaries |
| L184-02 | Add octal byte-boundary cases | Completed (written) | Verify \777 yields byte FF; \1234 consumes only three octal digits and leaves '4'; one-, two-, and three-digit escapes decode correctly |
| L184-03 | Add CRLF continuation cases | Completed (written) | Backslash+CRLF is removed; an additional LF after the CRLF remains a string newline; token end line/offset are asserted |
| L184-04 | Keep tests grouped | Completed | Extend string tests in `lexer/lexer_test.go`; no new test file |
| L184-05 | Archive plan/status/log | Completed | Tracking documents updated |
| L184-06 | Run gofmt and focused Lexer tests | Pending | Requires actual Go execution |
| L184-07 | Run full suite and coverage gate | Pending | Record actual output and measured percentages |
| L184-08 | Race, Fuzz, Vet | Pending | Run when execution environment is available |

## Implementation
- Added `TestLexStringOctalAndLineContinuationBoundaries` adjacent to existing string escape tests.
- The test covers octal values wider than one byte (PostScript byte truncation), maximum three-digit consumption, 1/2/3-digit escapes, CRLF line continuation, and a distinct LF after CRLF.
- No production code changed and no additional test file was created.

## Verification
- Test changes committed as `cae6dbf5c9664140865cad8cdcfaff7a604979d6`.
- gofmt, focused/full Go tests, independent coverage, Race, Fuzz, and Vet have not been executed in this environment. Do not claim success.
- CI runner failures without step logs do not block the next increment.

## CI evidence

- Runner Diagnostic Run `50311545505` (#1344) and Go CI Run `50311545525` (#1730) completed as failure.
- Jobs returned no step details; log downloads returned `BlobNotFound`. No Go test output is available.
- Execution remains unverified; CI infrastructure failure does not block the next increment.
