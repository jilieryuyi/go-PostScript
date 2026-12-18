# BOS truncation recovery positions — Increment 191

Date: 2026-12-18
Branch: main
Test commit: 4c6b294f523d74614d5110edda9b7b931b7fdc19

## Goal
Verify cursor recovery after truncated Binary Object Sequence (BOS) normal headers, extended headers, and payloads. Preserve exact source positions and prove that unread payload bytes are not consumed on failure.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L191-01 | Audit BOS scanner read boundaries | Completed | Normal 3-byte header, extended 4-byte header, and payload bounds checked against current implementation |
| L191-02 | Cover truncated normal header | Completed (written) | Subsequent Next() scans remaining bytes from the byte immediately after BOS marker |
| L191-03 | Cover truncated extended header | Completed (written) | Initial header is consumed; incomplete extended header leaves remaining byte for subsequent scan |
| L191-04 | Cover truncated normal BOS payload | Completed (written) | Header consumed, payload left untouched; CRLF then following Name have exact positions |
| L191-05 | Cover truncated extended BOS payload | Completed (written) | Extended header consumed, payload left untouched; CRLF then following Name have exact positions |
| L191-06 | Assert EOF stability and test grouping | Completed | Repeated EOF stable; tests remain in lexer/lexer_test.go |
| L191-07 | Archive plan/status/log | Completed | Tracking documents updated |
| L191-08 | Run gofmt and focused Lexer tests | Pending | Requires actual Go execution |
| L191-09 | Run full suite and coverage gate | Pending | Record actual output and measured percentages |
| L191-10 | Race, Fuzz, Vet | Pending | Run when execution environment is available |

## Implementation
- Added `TestLexBOSTruncationErrorsPreserveNextPosition` to existing `lexer/lexer_test.go`.
- Four cases: truncated normal header, truncated extended header, truncated normal payload with CRLF, and truncated extended payload with CRLF.
- Each case checks LexError at BOS start, exact subsequent token kinds/text/spans, EOF, and repeated EOF.
- No production code changes and no new test file.

## Verification
- Test commit: `4c6b294f523d74614d5110edda9b7b931b7fdc19`.
- gofmt, focused/full Go tests, independent coverage, Race, Fuzz, and Vet have not been executed in this environment. Do not claim success.
- CI failures without Go command logs do not block the next increment.

## CI evidence

- Runner Diagnostic Run `50313870711` (#1356) and Go CI Run `50313870619` (#1742) failed.
- Both jobs returned no steps; log downloads returned `BlobNotFound`. No Go command output is available.
- Test execution remains unverified. CI infrastructure/log failures do not block continued development.
