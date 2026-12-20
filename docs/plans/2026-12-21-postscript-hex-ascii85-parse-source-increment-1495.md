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
- [x] Preserved the existing malformed-input tests; audit found no missing Parser-specific error contract, so no duplicate error tests were added.
- [x] Hosted CI #3751 passed gofmt, full tests, both 100% coverage gates, Race, all three Fuzz targets, Vet, diagnostic artifact upload, and cleanup.
- [x] Corrected the stale Increment 1494 in-progress checkpoint in DEVELOPMENT_STATUS.md; the plan document's duplicate stale checkpoint is also removed in this archival update.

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

## Final validation — COMPLETED
- Final source SHA: `6ac674d8a996bd95ad00356b3c592202f2a53d83`.
- CI #3751 / run `50664578821`: `success`.
- All 20 job steps completed successfully: gofmt, full tests, Lexer and Parser 100% statement coverage gates, Race, Lexer Grammar Fuzz, Parser Source Grammar Fuzz, Parser arbitrary-token-stream Fuzz, go vet, diagnostic artifact uploads, and cleanup.
- Artifacts: `parser-coverage-reports` and `go-ci-diagnostics`.
- No production changes; no new test files; all 33 cases remain in `parser/parser_test.go`.
