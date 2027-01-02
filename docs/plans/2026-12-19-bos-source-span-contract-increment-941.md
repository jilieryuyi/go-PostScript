# BOS source-span contract repair — Increment 941

## Evidence

Go CI #2876 shows a large cluster of valid BOS end-to-end tests rejected with:
`binary object sequence source span does not match declared total size N`.

The lexer reads a BOS header whose TotalSize includes the complete BOS encoding, including its four-byte header. The resulting token span is half-open: End.Offset - Start.Offset equals the number of consumed source bytes. The parser currently requires TotalSize + 1, producing a systematic one-byte mismatch.

## Scope

- Correct the BOS token span check to compare the half-open source span width directly with TotalSize.
- Add a focused regression test in the existing `parser/parser_test.go`, retaining module test grouping.
- Preserve all other BOS metadata, payload, and object-reference validation.
- Re-check latest CI; record unrelated synthetic fixture, EOF, diagnostics, and coverage failures separately.

## Checklist

- [x] Inspect CI #2876 failures and confirm common BOS span mismatch.
- [x] Archive plan before implementation.
- [x] Correct source-span width contract: the half-open Token span must equal `TotalSize`, not `TotalSize + 1`.
- [x] Update the existing source-span regression table to accept exact width and reject one-byte-short/long spans.
- [x] Update plan/status/log records; Go CI #2881 is still running against the BOS fix commit and #2882 is queued for the follow-up VM compile fix.

## Acceptance

A real BOS token whose consumed source width equals its declared TotalSize is accepted by this validation; spans one byte shorter or longer are rejected. No payload or object metadata validation is weakened.
