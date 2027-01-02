# Increment 1483 — Lexer.All() decimal exponent overflow atomicity

Status: PLANNED

## Goal
Verify that decimal exponent values with valid PostScript numeric spelling but values outside the implementation's float64 range preserve the same positioned LexError through Lexer.Next() and Lexer.All(), and that All() never leaks partial tokens.

## Existing evidence and gap
- Existing Lexer tests cover exponent overflow diagnostics through Next().
- Earlier increments established All() atomicity for malformed binary-token combinations.
- A focused aggregate-API regression for decimal exponent overflow after zero or more valid prefix tokens was not found.

## Implementation
- [x] Add one table-driven test to existing lexer/lexer_test.go.
- [x] Cover positive/negative exponent overflow and an exponent too large for ParseFloat's exponent parser.
- [x] Test the overflow token at source offset zero and after valid integer/real prefix tokens, including CRLF-separated input.
- [x] Assert All() returns nil tokens and a *LexError at the exact overflow token start.
- [x] Assert incremental Next() yields the same preceding tokens and equivalent LexError, with deterministic cursor position.
- [x] Assert error message remains "numeric value exceeds implementation range".
- [x] Keep tests in lexer/lexer_test.go; no new test file and no production change unless a demonstrated defect is found.

### Implementation result
- Added `TestLexAllDecimalExponentOverflowIsAtomicAndMatchesNext` to lexer/lexer_test.go.
- Covers overflow at offset zero, after an integer, after a CRLF-separated real, and an exponent string beyond ParseFloat's exponent parser range.
- Verifies nil All() tokens, exact LexError position/message, preceding Next() tokens, and identical final cursor/position.
- No production changes or new test files.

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


## Completion
- CI #3724 (run 50657798916) passed all 20 workflow steps on source SHA `a3d5bdda1140ab4c618b55fb7ce81f4fb456f8f0`.
- The test verifies All() atomicity for exponent overflow at offset zero and after valid integer/real prefixes, including CRLF.
- No production changes or new test files; Increment 1483 complete.
