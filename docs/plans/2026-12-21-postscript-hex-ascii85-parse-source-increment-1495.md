# Increment 1495 — Hex and ASCII85 ParseSource integration matrix

## Goal
Close the successful-token integration gap for PostScript hexadecimal and ASCII85 strings through the public ParseSource API.

## Audit
- Lexer already has concentrated coverage in `lexer/lexer_test.go` for hexadecimal strings (empty/even/odd nibble payloads, PostScript whitespace, invalid bytes, CRLF positions, adjacent tokens) and ASCII85 (zero tuple, partial tuple boundaries, whitespace, invalid digits/overflow, terminator/EOF, adjacent tokens, comments and delimiters).
- Parser currently has malformed-input propagation and unterminated-string position tests for both encodings, but no corresponding success-path ParseSource matrix verifying AST node metadata and source spans.
- The existing Parser tests are in `parser/parser_test.go`; keep all new coverage there.

## Planned work
- [x] Archive this plan before implementation.
- [x] Added successful ParseSource integration cases for hexadecimal strings: empty payload, even nibble payload, odd nibble padding, and whitespace inside the payload.
- [x] Added successful ParseSource integration cases for ASCII85: empty payload, zero tuple abbreviation, partial tuple, a known readable payload, and embedded PostScript whitespace.
- [x] Exercised array, procedure, and dictionary value contexts (33 table-driven cases).
- [x] Asserted decoded Value, String token kind, non-executable AST atom, exact raw Text/source slice, AST placement/order, and byte/line/column spans.
- [ ] Preserve existing malformed-input tests; add no duplicate error cases unless the audit reveals a missing Parser-specific contract.
- [ ] Run hosted CI and require gofmt, full tests, both 100% coverage gates, Race, all Fuzz targets, and Vet.
- [ ] Correct stale Increment 1494 plan/status checkpoint text so each document has one consistent terminal state.

## Acceptance criteria
All selected valid Hex and ASCII85 samples parse through ParseSource with the same decoded values and source metadata as Lexer tokens, in all three composite contexts. Every CI step passes. Increment 1494 remains consistently marked COMPLETED in all tracking documents.

## Constraints
- Branch: `main` only.
- Tests stay in `parser/parser_test.go`.
- No production changes unless a reproducible ParseSource defect is found.
- Do not mark completion before the final CI run succeeds.

## Formatting correction
- CI #3750 (run `50664484741`) failed at the gofmt check; the test step was skipped, so it did not validate the new integration cases.
- Review located one extra blank line before `TestParseSourceEncodedStringsPreserveValuesAndSpans` in `parser/parser_test.go`.
- Removed the extra blank line in formatting-only commit `6ac674d8a996bd95ad00356b3c592202f2a53d83`.
- Replacement CI #3751 (run `50664578821`) targets the corrected source SHA `6ac674d8a996bd95ad00356b3c592202f2a53d83`; final acceptance remains pending.
