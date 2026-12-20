# Increment 1491 — Literal-string ParseSource integration parity

## Goal
Verify that the parser preserves Lexer literal-string semantics when strings occur in composite PostScript source, including decoded bytes, executable/literal attributes, source spans, line-ending normalization, and subsequent AST structure.

## Normative basis
Adobe, *PostScript Language Reference*, Third Edition, §3.2.3 and Chapter 3 composite-object syntax. This increment focuses on parser integration and does not claim exhaustive language conformance.

## Planned work
- [x] Archive this plan before implementation.
- [ ] Inspect existing parser string tests and avoid duplicating cases already asserted at ParseSource level.
- [ ] Add a compact table-driven integration matrix to existing `parser/parser_test.go` for strings in arrays/procedures/dictionaries.
- [ ] Cover escaped LF/CR/CRLF continuations and ordinary CRLF normalization where parser-level assertions are missing.
- [ ] Assert decoded Value, raw Text, token kind/executable attribute, AST ordering, and exact byte/line/column spans.
- [ ] Keep same-module tests consolidated; do not create another test file.
- [ ] Run focused tests and full hosted CI including gofmt, full tests, both 100% statement-coverage gates, Race, all configured Fuzz targets, and Vet.
- [ ] Record exact source SHA and terminal CI result before completion.

## Acceptance criteria
The public ParseSource API preserves literal-string decoding and source metadata across the selected composite contexts; all expected following nodes remain correctly ordered; the full CI workflow succeeds on the final source SHA.

## Status
Planned before implementation. Increment 1490 is complete on source SHA `6352323e8f68df42e1119e54949c7f8521f8bec6`; CI #3739 (run `50661978192`) passed all 20 workflow steps, including gofmt, tests, Lexer/Parser 100% statement coverage gates, Race, all three Fuzz targets, Vet, diagnostics upload, and cleanup.
