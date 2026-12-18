# Binary truncation recovery positions — Increment 190

Date: 2026-12-18
Branch: main
Test commits: 0834095cfa9907f58931a3f6e693420a1173a4e3, 38e5c7cb9b00f729cab152c3d7f362c98c837500, 964842ae0f037faf34aaf5d81175f920ea021f8f, 09ddcc7cc8f68471de9a37ed91f19fec792ab272, b87567a00902ba11d739c456049101501dc3e6e5

## Goal
Exercise deterministic lexer state after truncated fixed-width and variable-width binary tokens, including CRLF in unconsumed payload bytes and CRLF consumed as a length header.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L190-01 | Audit current truncation/error-recovery tests | Completed | Existing tests checked that truncation returns LexError, but did not call Next again and assert exact recovery positions |
| L190-02 | Add fixed-width truncated-payload recovery case | Completed (written) | Incomplete int32 payload remains unconsumed; subsequent CRLF is skipped as one newline and stable EOF is returned |
| L190-03 | Add 16-bit string header / payload truncation case | Completed (written) | Header CRLF is consumed, declared payload is unavailable, next call returns EOF at exact line/column |
| L190-04 | Add short-string partial-payload recovery case | Completed (written) | Truncated payload remains unconsumed; next call sees the available byte as Name, then CR advances to stable EOF |
| L190-05 | Assert repeated EOF stability | Completed (written) | Repeated EOF preserves exact Start and End |
| L190-06 | Keep tests grouped | Completed | Added to existing lexer/lexer_test.go; no new test file |
| L190-07 | Archive plan/status/log | Completed | Tracking documents updated |
| L190-08 | Run gofmt and focused Lexer tests | Pending | Requires actual Go execution |
| L190-09 | Run full suite and coverage gate | Pending | Record actual output and measured percentages |
| L190-10 | Race, Fuzz, Vet | Pending | Run when execution environment is available |

## Implementation
- Added `TestLexBinaryTruncationErrorsPreserveNextPosition` to `lexer/lexer_test.go`.
- The test covers incomplete type-132 payload, type-143 16-bit string whose header consumes CRLF but whose declared payload is missing, and a truncated type-142 short string with a partial payload prefix.
- Asserts LexError origin, next token kind and exact byte offset / line / column, token end, and repeated EOF stability.
- No production code change and no new test file.

## Verification
- Test commits: `0834095cfa9907f58931a3f6e693420a1173a4e3`, `38e5c7cb9b00f729cab152c3d7f362c98c837500`, `964842ae0f037faf34aaf5d81175f920ea021f8f`, `09ddcc7cc8f68471de9a37ed91f19fec792ab272`, `b87567a00902ba11d739c456049101501dc3e6e5`.
- gofmt, focused/full Go tests, independent coverage, Race, Fuzz, and Vet have not been executed in this environment. Do not claim success.
- CI failures without Go command logs do not block the next increment.

## CI evidence

- Go CI Run `50313520487` (#1741) and Runner Diagnostic Run `50313520566` (#1355) failed.
- Both jobs returned no steps; log downloads returned `BlobNotFound`. No Go command output is available.
- Test execution remains unverified. CI infrastructure/log failures do not block continued development.
