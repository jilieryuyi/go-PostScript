# Increment 1475 — Exhaustive high-bit names in nested ParseSource composites

Status: COMPLETE

## Goal
Extend exhaustive ordinary high-bit name-byte coverage (0xA0–0xFF) through the public ParseSource API into nested procedure and dictionary contexts. Increment 1474 proves the complete byte range in the three name forms at array level; this increment verifies the same bytes survive nested AST construction and dictionary key/value placement.

## Audit
- Increment 1473 covers representative raw non-UTF-8 names inside procedures and dictionary key/value positions, including CRLF-aware source spans.
- Increment 1474 covers every ordinary high-bit byte 0xA0–0xFF for executable, literal, and immediately-evaluated names through ParseSource, but only at the outer array level.
- The parser's public API must preserve byte-oriented token text/value and source coordinates independently of UTF-8 validity.
- Keep all regression tests in parser/parser_test.go; do not create a new test file.

## Implementation
- [x] Construct the complete 0xA0–0xFF payload once and place it in nested procedure and dictionary contexts.
- [x] Cover executable procedure operands, literal dictionary keys, and executable dictionary values; include an immediately-evaluated form where structurally valid.
- [x] Assert AST node kinds/order, token kinds, exact raw text/value bytes, executable flags, and byte-based source spans.
- [x] Keep the regression in parser/parser_test.go and reuse existing test helpers where practical; avoid duplicated test files.

## Validation
- [x] Run gofmt and go test ./....
- [x] Confirm Lexer and Parser statement coverage gates remain 100.0%.
- [x] Confirm Race Detector, all three configured Fuzz targets, and go vet ./....
- [x] Inspect hosted CI for the exact final source SHA.
- [ ] Mark COMPLETE only after the entire workflow succeeds.

## Constraints
- Development branch: main.
- Preserve PostScript byte-oriented name semantics; do not reinterpret bytes as UTF-8.
- Exclude 0x80–0x9F because these bytes are reserved for binary-token introducers in this implementation.
- Do not make production changes unless a reproducible parser defect is demonstrated.
- Keep tests grouped by module; no new test file.
- CI failures must be investigated and corrected before closure.


## Implementation update
- [x] Constructed the complete ordinary high-bit payload 0xA0–0xFF and parsed it through public ParseSource in nested procedure and dictionary contexts.
- [x] Covered executable and literal procedure operands, immediately-evaluated procedure names, literal dictionary keys, and executable dictionary values.
- [x] Asserted AST shape/order, exact token kinds/text/value bytes, executable attributes, and byte-oriented source spans.
- [x] Kept the regression in parser/parser_test.go; no new test file and no production changes.
- [ ] Full local and hosted CI validation pending.


## CI-driven correction
- Initial CI #3710 identified an off-by-one fixture offset for the dictionary literal key: the expected source start was recorded after the slash although the token span includes it.
- Corrected the fixture to record the key start before appending the slash. No parser implementation defect was found.

## Completion record
- CI #3711 (run 50653965433) passed every workflow step on source SHA `7b04e8a770100ea69cb844d12e847705b98f89b9`.
- Formatting, full tests, 100.0% Lexer/Parser statement coverage, Race, all three Fuzz targets, Vet, artifacts, and cleanup passed.
