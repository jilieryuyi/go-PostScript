# Increment 1482 — Parser exponent matrix across procedures and dictionaries

Status: PLANNED

## Goal
Extend the public ParseSource exponent matrix beyond array elements and verify the same valid/malformed exponent token semantics inside procedure bodies and dictionary values.

## Existing evidence and gap
- Increment 1481 carries 216 valid exponent spellings and 23 malformed numeric-like names through ParseSource as array elements.
- Existing Parser tests cover representative exponent forms in procedures and dictionary values, but the exhaustive matrix currently exercises only the array context.
- This increment checks composite-context consistency and dictionary key/value ordering without changing Lexer or Parser production behavior.

## Implementation
- [x] Add one focused integration test to existing parser/parser_test.go.
- [x] Reuse the 216 valid and 23 malformed spellings from the established exponent grammar matrix.
- [x] Place the matrix in a procedure body and as dictionary values; pair each dictionary value with a unique literal-name key.
- [x] Assert procedure AST shape and dictionary alternating key/value order.
- [x] For every numeric value, assert Real kind, exact spelling, float64 value parity with standalone Lexer, and non-executable numeric attribute.
- [x] For every malformed candidate, assert executable Name kind and exact source spelling/value.
- [x] Assert dictionary keys remain LiteralName and non-executable.
- [x] Assert exact source byte offsets and CRLF-aware line/column spans for all tested values and dictionary keys.
- [x] Keep all Parser tests in parser/parser_test.go; no new test file and no production change unless a real defect is demonstrated.

### Implementation result
- Added `TestParseSourceRealExponentGrammarMatrixAcrossCompositeContexts` to parser/parser_test.go.
- Reused all 216 valid and 23 malformed exponent spellings in a procedure body and as dictionary values (478 exponent-bearing AST value nodes total).
- Paired dictionary values with 239 unique literal-name keys and verified alternating key/value order.
- Asserted token kind/value/text, executable attributes, exact source byte offsets, and CRLF-aware line/column spans for procedure values, dictionary keys, and dictionary values.
- No production changes or new test files.

## Validation
- [ ] gofmt and go test ./...
- [ ] Lexer and Parser statement coverage gates remain 100%.
- [ ] Race Detector, all configured Fuzz targets, and go vet pass.
- [ ] Inspect hosted CI for the exact source SHA.
- [ ] Mark complete only after all workflow steps succeed.

## Constraints
- Work directly on main.
- Preserve existing AST execution-attribute semantics.
- Keep same-module tests consolidated.
- Do not infer complete PostScript conformance from statement coverage.


## Completion
- CI #3722 (run 50657258371) passed all 20 workflow steps on source SHA `cbf4142d1e34722e23c5f5753c1ee11753031c98`.
- All 216 valid and 23 malformed exponent forms were checked through procedure and dictionary-value contexts.
- Increment 1482 is complete; no production changes or new test files.
