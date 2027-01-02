# Lexer malformed-name recovery — Increment 185

Date: 2026-12-18
Branch: main
Test commit: c512f51da1ce0eafa932f6312f28bab7baf1a971

## Goal
Exercise deterministic scanner state after malformed hexadecimal escapes in executable, literal, and immediately evaluated names.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L185-01 | Audit existing name escape tests | Completed | Existing tests cover valid escaped delimiters, all decoded byte values, and error positions; recovery after malformed names was missing |
| L185-02 | Add executable-name recovery case | Completed (written) | `bad#G0 tail` reports malformed escape, then returns Name(`tail`) at byte offset 6 |
| L185-03 | Add literal-name recovery case | Completed (written) | `/bad#0 tail` reports incomplete escape, then returns Name(`tail`) at byte offset 7 |
| L185-04 | Add immediately-evaluated-name recovery case | Completed (written) | `//bad#GG tail` reports malformed escape, then returns Name(`tail`) at byte offset 9 |
| L185-05 | Assert EOF after recovered token | Completed (written) | Existing recovery table verifies the next call returns EOF |
| L185-06 | Keep tests grouped | Completed | Extend existing recovery test in `lexer/lexer_test.go`; no new test file |
| L185-07 | Archive plan/status/log | Completed | Tracking documents updated |
| L185-08 | Run gofmt and focused Lexer tests | Pending | Requires actual Go execution |
| L185-09 | Run full suite and coverage gate | Pending | Record actual output and measured percentages |
| L185-10 | Race, Fuzz, Vet | Pending | Run when execution environment is available |

## Implementation
- Extended `TestLexErrorsLeaveDeterministicNextState` with three malformed-name cases.
- Each case checks the lexical error, recovered following name and exact source position, then EOF.
- No production code changed and no additional test file was created.

## Verification
- Test changes committed as `c512f51da1ce0eafa932f6312f28bab7baf1a971`.
- gofmt, focused/full Go tests, independent coverage, Race, Fuzz, and Vet have not been executed in this environment. Do not claim success.
- CI failures without step logs do not block the next increment.

## CI evidence

- Runner Diagnostic Run `50311830628` (#1345) and Go CI Run `50311830466` (#1731) completed as failure.
- Both jobs exposed no steps and log downloads returned `BlobNotFound`; no Go command output is available.
- Test execution remains unverified. CI infrastructure/log failure does not block continued development.
