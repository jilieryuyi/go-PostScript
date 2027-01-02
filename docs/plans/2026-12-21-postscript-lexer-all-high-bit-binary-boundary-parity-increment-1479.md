# Increment 1479 — Lexer All() parity for high-bit name / binary-introducer boundaries

Status: PLANNED

## Goal
Verify that the aggregate Lexer.All() API preserves the exact lexical failure contract for every high-bit name / reserved binary-introducer adjacency already covered through incremental Next() calls.

## Rationale
- Increment 1478 exhaustively exercises 0xA0–0xFF ordinary name bytes immediately followed by 0x80–0x9F binary-token introducers for executable, literal, and immediately-evaluated names (9,216 combinations).
- Those assertions exercise the two Next() calls directly.
- Lexer.All() has a distinct public contract: it must return no partial token slice when a later token fails, preserve the original LexError location, and leave the scanner cursor immediately after the consumed binary introducer, before any payload bytes.
- This increment closes that API-parity gap without duplicating the full per-case token assertions.

## Implementation
- [x] Added an aggregate-API regression alongside the existing matrix in lexer/lexer_test.go.
- [x] Reused the exact three name forms, all 96 ordinary high-bit bytes, and all 32 reserved binary introducers (9,216 cases).
- [x] Called All() on a fresh lexer for each case.
- [x] Asserted returned tokens are nil on failure (no partial token leakage).
- [x] Asserted errors.As identifies *LexError and its full Position equals the binary introducer position.
- [x] Asserted lexer.off remains exactly one byte after the introducer offset (the introducer is consumed; its absent payload is not).
- [x] Kept all Lexer tests in lexer/lexer_test.go; no new test file and no production code change.

### Implementation update
- Added `TestLexAllEveryHighBitNameByteBeforeEveryBinaryIntroducer` covering the same 9,216 combinations as Increment 1478.
- Asserted All() returns nil partial tokens, reports `*LexError` at the introducer's byte/line/column, and leaves the cursor one byte after the consumed introducer.
- Full hosted CI validation pending.

## Validation
- [ ] Run gofmt and go test ./....
- [ ] Confirm Lexer and Parser statement coverage gates remain 100.0%.
- [ ] Confirm Race Detector, all three configured Fuzz targets, and go vet ./....
- [ ] Inspect hosted CI for the exact tested source SHA.
- [ ] Mark COMPLETE only after every workflow step succeeds.

## Constraints
- Development branch: main.
- Reserved binary-token introducers are 0x80–0x9F; ordinary high-bit name bytes are 0xA0–0xFF.
- Preserve byte-oriented source offsets.
- Consolidate regressions in lexer/lexer_test.go.
- CI failures must be diagnosed and corrected before closure.
