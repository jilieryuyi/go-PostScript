# Increment 1478 — Exhaustive high-bit name and binary-introducer adjacency

Status: PLANNED

## Goal
Close the remaining lexical-boundary cross-product: verify that every ordinary high-bit name byte (0xA0–0xFF) remains part of a PostScript name while every reserved binary-token introducer (0x80–0x9F) immediately following it starts a separate binary token.

## Audit
- Increment 1477 exhaustively tested all 32 reserved introducers after ASCII executable, literal, and immediately-evaluated names.
- Earlier increments exhaustively tested ordinary high-bit name bytes 0xA0–0xFF in all three name forms.
- The two exhaustive dimensions have not yet been combined in a single adjacency matrix.
- Keep Lexer regressions consolidated in lexer/lexer_test.go; do not add a test file.

## Implementation
- [ ] Cross every ordinary high-bit byte 0xA0–0xFF with every reserved introducer 0x80–0x9F.
- [ ] Exercise executable, literal, and immediately-evaluated names (96 × 32 × 3 = 9,216 cases).
- [ ] Assert exact name token kind, raw text, value byte, and byte-oriented source span.
- [ ] Assert the subsequent scan reports a LexError at the exact introducer offset for the deliberately truncated binary token.
- [ ] Keep the regression in lexer/lexer_test.go; no production changes or new test files.

## Validation
- [ ] Run gofmt and go test ./....
- [ ] Confirm Lexer and Parser statement coverage gates remain 100.0%.
- [ ] Confirm Race Detector, all three configured Fuzz targets, and go vet ./....
- [ ] Inspect hosted CI for the exact tested source SHA.
- [ ] Mark COMPLETE only after the entire workflow succeeds.

## Constraints
- Development branch: main.
- Ordinary high-bit name data is 0xA0–0xFF; reserved binary introducers are 0x80–0x9F.
- Do not classify reserved introducers as name data.
- Tests for the Lexer remain consolidated in lexer/lexer_test.go.
- CI failures must be investigated and corrected before closure.
