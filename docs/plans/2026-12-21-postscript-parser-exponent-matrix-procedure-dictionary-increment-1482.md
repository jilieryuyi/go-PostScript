# Increment 1482 — Parser exponent matrix across procedures and dictionaries

Status: PLANNED

## Goal
Extend the public ParseSource exponent matrix beyond array elements and verify the same valid/malformed exponent token semantics inside procedure bodies and dictionary values.

## Existing evidence and gap
- Increment 1481 carries 216 valid exponent spellings and 23 malformed numeric-like names through ParseSource as array elements.
- Existing Parser tests cover representative exponent forms in procedures and dictionary values, but the exhaustive matrix currently exercises only the array context.
- This increment checks composite-context consistency and dictionary key/value ordering without changing Lexer or Parser production behavior.

## Implementation
- [ ] Add one focused integration test to existing parser/parser_test.go.
- [ ] Reuse the 216 valid and 23 malformed spellings from the established exponent grammar matrix.
- [ ] Place the matrix in a procedure body and as dictionary values; pair each dictionary value with a unique literal-name key.
- [ ] Assert procedure AST shape and dictionary alternating key/value order.
- [ ] For every numeric value, assert Real kind, exact spelling, float64 value parity with standalone Lexer, and non-executable numeric attribute.
- [ ] For every malformed candidate, assert executable Name kind and exact source spelling/value.
- [ ] Assert dictionary keys remain LiteralName and non-executable.
- [ ] Assert exact source byte offsets and CRLF-aware line/column spans for all tested values and dictionary keys.
- [ ] Keep all Parser tests in parser/parser_test.go; no new test file and no production change unless a real defect is demonstrated.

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
