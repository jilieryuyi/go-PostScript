# Increment 1512 — Exhaustive BOS tag-byte domain and opaque-position accounting

## Goal
Extend BOS tag coverage from representative values to the complete byte domain and verify that tag bytes treated as opaque payload do not corrupt the source position of tokens following a BOS sequence, including LF/CR handling.

## Baseline
- Increment 1511 is complete.
- CI #3794 (run `50674254355`) passed every workflow step on source SHA `def385674029d110078ca11f14f23bd0f9a397bc`.
- Existing ParseSource tag tests cover representative values 0, 1, 9, 13, 127, 128, and 255.
- BOS payload consumption uses `advanceOpaque`, which updates physical line/column state while consuming binary data.

## Planned work
- [x] Audit tag-byte extraction and opaque payload position accounting.
- [x] Extend ParseSource tag coverage to all 256 possible tag byte values for BOS token types 128–131.
- [x] Add following-ASCII-token position checks for LF and CR tag bytes.
- [x] Cover CRLF pair behavior where the pair crosses an opaque payload chunk boundary if a reproducible fixture can express it without violating BOS record validity.
- [x] Verify tag preservation, token order, source offsets, line numbers, and columns.
- [x] Keep tests in `parser/parser_test.go`; no new test file and no production changes unless a reproducible defect is found.
- [x] Complete all hosted CI gates on final source SHA.

## Acceptance criteria
- Every possible tag byte is preserved through ParseSource for all four BOS token variants.
- LF/CR tag bytes do not cause following ASCII token positions to drift from actual source accounting.
- Existing 100% Lexer/Parser statement coverage remains intact.
- Tests stay consolidated in `parser/parser_test.go`.
- Final CI passes gofmt, full tests, coverage gates, Race, all three Fuzz targets, and Vet.

## Constraints
- Branch: `main` only.
- No new parser test file.
- No production changes absent a demonstrated defect.
- CI failures must be fixed before marking Increment 1512 complete.


## CI completion
- [x] CI #3796 (run `50674695836`) passed every workflow step on source SHA `ab5837365df04e877cb5904633f5d1a5182d9bc1`.
