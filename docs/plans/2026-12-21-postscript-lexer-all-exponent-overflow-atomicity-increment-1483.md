# Increment 1483 — Lexer.All() decimal exponent overflow atomicity

Status: PLANNED

## Goal
Verify that decimal exponent values with valid PostScript numeric spelling but values outside the implementation's float64 range preserve the same positioned LexError through Lexer.Next() and Lexer.All(), and that All() never leaks partial tokens.

## Existing evidence and gap
- Existing Lexer tests cover exponent overflow diagnostics through Next().
- Earlier increments established All() atomicity for malformed binary-token combinations.
- A focused aggregate-API regression for decimal exponent overflow after zero or more valid prefix tokens was not found.

## Implementation
- [ ] Add one table-driven test to existing lexer/lexer_test.go.
- [ ] Cover positive/negative exponent overflow and an exponent too large for ParseFloat's exponent parser.
- [ ] Test the overflow token at source offset zero and after valid integer/real prefix tokens, including CRLF-separated input.
- [ ] Assert All() returns nil tokens and a *LexError at the exact overflow token start.
- [ ] Assert incremental Next() yields the same preceding tokens and equivalent LexError, with deterministic cursor position.
- [ ] Assert error message remains "numeric value exceeds implementation range".
- [ ] Keep tests in lexer/lexer_test.go; no new test file and no production change unless a demonstrated defect is found.

## Validation
- [ ] gofmt and go test ./...
- [ ] Lexer and Parser statement coverage gates remain 100%.
- [ ] Race Detector, all configured Fuzz targets, and go vet pass.
- [ ] Inspect hosted CI against exact source SHA.
- [ ] Mark complete only after every workflow step succeeds.

## Constraints
- Work directly on main.
- Preserve current numeric classification and error-position semantics.
- Keep same-module tests consolidated.
