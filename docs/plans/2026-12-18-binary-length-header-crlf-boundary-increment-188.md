# Binary length-header CRLF boundary — Increment 188

Date: 2026-12-18
Branch: main
Test commits: ec16915c0794fe727eb3e55e1a50c985e46651c5, e5a9d43122ae0d0943630b356f85b7f91381a13e

## Goal
Cover a physical CRLF pair split across the separate reads of a 16-bit binary-string length header and its payload, then verify position tracking through a consecutive binary string and a following text token.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L188-01 | Audit existing opaque-payload CR/LF cases | Completed | Existing coverage handles CRLF within payload and one-byte header/payload boundaries; no 16-bit length-header CR + payload LF case |
| L188-02 | Add 16-bit binary string boundary test | Completed (written) | Type 143 header ends in CR and payload starts in LF |
| L188-03 | Assert exact payload preservation | Completed (written) | First payload retains its leading LF and all 12 following bytes |
| L188-04 | Assert CRLF physical position accounting | Completed (written) | Adjacent header CR + payload LF advances exactly one line |
| L188-05 | Assert consecutive Binary Token and text token positions | Completed (written) | Following binary string starts at offset 16 / line 2 column 13; trailing Name starts at offset 19 / line 3 column 1; EOF at 20 / 3:2 |
| L188-06 | Keep tests grouped | Completed | Reuse lexer/lexer_test.go; no new test file |
| L188-07 | Archive plan/status/log | Completed | Tracking documents updated |
| L188-08 | Run gofmt and focused Lexer tests | Pending | Requires actual Go execution |
| L188-09 | Run full suite and coverage gate | Pending | Record actual output and measured percentages |
| L188-10 | Race, Fuzz, Vet | Pending | Run when execution environment is available |

## Implementation
- Added `TestLexBinaryLengthHeaderCRLFCrossesPayloadBoundary`.
- A 16-bit big-endian binary string has a length header whose last byte is CR; the first payload byte is LF. Those bytes are adjacent in the source but consumed by distinct read operations.
- The test checks exact payload bytes, the next binary string's start position, the following Name position after another payload CR, and EOF.
- No production code changed; no new test file.

## Verification
- Test commits: `ec16915c0794fe727eb3e55e1a50c985e46651c5` (test addition), `e5a9d43122ae0d0943630b356f85b7f91381a13e` (corrected expected byte-based column).
- gofmt, focused/full Go tests, independent coverage, Race, Fuzz, and Vet have not been executed in this environment. Do not claim success.
- CI failures without Go command logs do not block the next increment.

## CI evidence

- Go CI Run `50312716669` (#1735) and Runner Diagnostic Run `50312716890` (#1349) failed.
- Both jobs returned no steps; log downloads returned `BlobNotFound`. No Go command output is available.
- Test execution remains unverified. CI infrastructure/log failures do not block continued development.
