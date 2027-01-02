# Increment 1459 — Escaped delimiters and nested literal strings through public ParseSource

Date: 2026-12-20
Branch: main
Status: IN PROGRESS

## Goal
Verify that escaped parentheses and backslashes remain literal string data while unescaped nested parentheses control literal-string nesting through the public `ParseSource` API. Preserve exact raw source slices and byte/line/column spans inside composite objects.

## Evidence and rationale
- Lexer-level literal-string scanning already has focused coverage for escaped delimiters and nested parenthesis depth.
- Recent public-source integration increments connected numeric, encoded-string, whitespace/comment, high-byte, and octal/line-continuation behavior to Parser AST construction.
- The public integration inventory still needs one compact regression that combines escaped opening/closing parentheses, escaped backslash, and nested unescaped parentheses; avoid duplicating lower-level Lexer-only tests.
- This is a test-evidence increment. Do not change production code unless the new public API regression demonstrates a reproducible defect.

## Scope
- Inspect existing Lexer literal-string tests and Parser public-source tests first; avoid duplicating an already equivalent end-to-end case.
- If the public integration gap remains, add one focused test to existing `parser/parser_test.go`.
- Use a nested array or procedure containing a string with nested unescaped parentheses and escaped `(`, `)`, and backslash characters.
- Assert exact decoded bytes, literal String token kind, non-executable AST attribute, original token spelling/source slice, and exact start/end byte offsets and line/column coordinates.
- Include a following operand to prove the closing delimiter does not consume adjacent source.
- Add one representative valid input to the existing Parser source Fuzz corpus.
- Keep tests consolidated in `parser/parser_test.go`; do not add a new test file.
- Do not change Lexer/Parser production code without evidence.

## Acceptance
- [x] Existing test inventory checked: Lexer already tests escaped delimiters/nesting; Parser already checks delimiter payloads but did not assert public token source spans or a following top-level operand.
- [x] Extended the existing `TestParseStringPayloadDelimitersDoNotAffectCompositeStructure` rather than adding a duplicate test. It validates escaped delimiters, escaped backslash, nested unescaped parentheses, and a following `/after 9` sequence through `ParseSource`.
- [x] Asserted decoded value, raw token spelling/source slice, literal String/non-executable attributes, string byte/line/column span, and following name span.
- [x] Added the exact matching source spelling as a seed to existing `FuzzParserNeverPanics`; corrected the seed to match the one-backslash escaped delimiters in the regression.
- [ ] `gofmt` and `go test ./...` pass.
- [ ] Hosted CI passes Lexer/Parser 100.0% statement coverage gates, Race, all configured Fuzz targets, Vet, diagnostics upload, and job completion.
- [ ] Diagnose and fix every CI failure before marking COMPLETE.
- [ ] Hosted CI for final source SHA `400398f48fd0e87ce600b1c42519a0000583c761` must pass before closure.
- [ ] Update root plan, status, and log incrementally; close only after green CI.

## Test organization
Use the existing `parser/parser_test.go`; rely on existing Lexer tests in `lexer/lexer_test.go`. No new test files.

## Risks / constraints
- PostScript literal-string nesting is based on unescaped parentheses; escaped delimiters are data and must not affect nesting depth.
- Go test string literals must make CR/backslash spelling unambiguous; prefer byte-oriented construction if needed.
- This increment establishes focused public-API integration evidence, not full PLRM conformance.
