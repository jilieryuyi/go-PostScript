# Lexer name boundaries around opaque binary payloads — Increment 187

Date: 2026-12-18
Branch: main
Test commit: 76d9d9a24846ed827aacdf5f44db7516204d49e5

## Goal
Exercise the boundary between all three name token forms and binary token payloads, confirming that the introducer terminates a name and that payload bytes remain opaque data.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L187-01 | Audit existing mixed ASCII/binary tests | Completed | Existing test covered executable name before numeric binary tokens, but not all name forms or delimiter-like payload bytes |
| L187-02 | Cover executable name followed by binary string | Completed (written) | Name ends at introducer; binary string is a separate token |
| L187-03 | Cover literal and immediately-evaluated names | Completed (written) | Both prefixes preserve their respective token kinds |
| L187-04 | Verify opaque payload | Completed (written) | Payload bytes 0x80, slash, and 0x9F remain exact string data and are not tokenized |
| L187-05 | Verify source text and positions | Completed (written) | Raw binary spelling, offsets, byte-based line/column, trailing name and EOF are asserted |
| L187-06 | Keep tests grouped | Completed | Reuse lexer/lexer_test.go; no new test file |
| L187-07 | Archive plan/status/log | Completed | Tracking documents updated |
| L187-08 | Run gofmt and focused Lexer tests | Pending | Requires actual Go execution |
| L187-09 | Run full suite and coverage gate | Pending | Record actual output and measured percentages |
| L187-10 | Race, Fuzz, Vet | Pending | Run when execution environment is available |

## Implementation
- Added `TestLexNameBoundariesAroundOpaqueBinaryPayload`.
- Exercises executable, literal, and immediately-evaluated names directly adjacent to a short binary string.
- Payload includes binary introducer-range bytes and a PostScript delimiter; verifies they remain payload bytes.
- Asserts original token text, exact values, source offsets, positions, trailing name, and EOF.
- No production code changed; no new test file.

## Verification
- Test changes committed as `76d9d9a24846ed827aacdf5f44db7516204d49e5`.
- gofmt, focused/full Go tests, independent coverage, Race, Fuzz, and Vet have not been executed in this environment. Do not claim success.
- CI failures without Go command logs do not block the next increment.

## CI evidence

- Runner Diagnostic Run `50312389760` (#1347) and Go CI Run `50312389870` (#1733) failed.
- Both jobs returned no steps; log downloads returned `BlobNotFound`. No Go command output is available.
- Test execution remains unverified. CI infrastructure/log failures do not block continued development.
