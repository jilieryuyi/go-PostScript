# Lexer non-ASCII name bytes and positions — Increment 186

Date: 2026-12-18
Branch: main
Test commit: 7047553bc851075be20191cbdd9ee7110632a953

## Goal
Verify the byte-oriented contract for PostScript names across executable, literal, and immediately evaluated forms, including source spelling and positions for non-ASCII bytes.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L186-01 | Audit existing name coverage | Completed | Existing tests exhaustively cover decoded escaped bytes but do not directly assert raw non-ASCII bytes and byte-based positions for all three name kinds |
| L186-02 | Add non-ASCII executable-name case | Completed (written) | Preserve bytes A0 C3 FF in value and raw spelling |
| L186-03 | Add non-ASCII literal-name case | Completed (written) | Preserve bytes A0 C3 FF after slash prefix |
| L186-04 | Add non-ASCII immediately-evaluated-name case | Completed (written) | Preserve bytes A0 C3 FF after double-slash prefix |
| L186-05 | Assert source positions and following token | Completed (written) | Assert end offset/column use byte counts and following name starts after exactly one separator byte |
| L186-06 | Keep tests grouped | Completed | Add one focused test to `lexer/lexer_test.go`; no new test file |
| L186-07 | Archive plan/status/log | Completed | Tracking documents updated |
| L186-08 | Run gofmt and focused Lexer tests | Pending | Requires actual Go execution |
| L186-09 | Run full suite and coverage gate | Pending | Record actual output and measured percentages |
| L186-10 | Race, Fuzz, Vet | Pending | Run when execution environment is available |

## Implementation
- Added `TestLexNamesPreserveNonASCIIBytesAndBytePositions`.
- Covers raw bytes `A0 C3 FF` in executable, literal, and immediately evaluated names.
- Verifies decoded value, original token text, end Position, and next-token offset.
- No production code changed and no additional test file was created.

## Verification
- Test changes committed as `7047553bc851075be20191cbdd9ee7110632a953`.
- gofmt, focused/full Go tests, independent coverage, Race, Fuzz, and Vet have not been executed in this environment. Do not claim success.
- CI infrastructure failures without Go command logs do not block the next increment.

## CI evidence

- Runner Diagnostic Run `50312099955` (#1346) and Go CI Run `50312099975` (#1732) completed as failure.
- Both jobs exposed no steps and log downloads returned `BlobNotFound`; no Go command output is available.
- Test execution remains unverified. CI infrastructure/log failure does not block continued development.
