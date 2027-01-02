# Increment 1480 — PostScript real-number exponent grammar matrix

Status: PLANNED

## Goal
Strengthen conformance coverage for the PLRM real-number grammar, specifically exponent forms and their interaction with optional signs and decimal-point placement.

## Specification basis
Adobe PostScript Language Reference, Third Edition, Chapter 3, "Numbers": a real consists of an optional sign and one or more decimal digits, with an embedded period, a trailing exponent, or both. An exponent is E/e, optionally followed by a sign, then one or more decimal digits. Examples include 1E6, 1.0E6, and 1.0E-6.
Reference: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## Implementation
- [x] Add a table-driven grammar matrix adjacent to existing numeric grammar tests in lexer/lexer_test.go.
- [x] Cover optional leading sign (+, -, absent).
- [x] Cover integer mantissas, trailing decimal point, fractional mantissas, and leading decimal point.
- [x] Cross exponent marker E/e with absent, positive, and negative exponent signs.
- [x] Cross exponent digits including zero, single-digit, and leading-zero multi-digit forms.
- [x] For every valid spelling, assert numericSyntax, parseNumber, and public Lexer.Next() agree and produce a Real token.
- [x] For malformed exponent spellings, assert they remain ordinary Name tokens rather than being misclassified as numbers.
- [x] Keep all lexer tests in lexer/lexer_test.go; no new test file. Avoid production changes unless a demonstrated conformance defect is found.

### Implementation result
- Added `TestPostScriptRealExponentGrammarMatrix` in lexer/lexer_test.go.
- Valid cross-product: 4 mantissa forms × 3 leading-sign forms × 2 exponent markers × 3 exponent-sign forms × 3 exponent digit forms = 216 valid spellings.
- Added 23 malformed exponent candidates; verified they remain Name tokens and are rejected by numericSyntax/parseNumber.
- Helper and public Lexer.Next() results agree; no production changes or new test files.

## Validation
- [x] gofmt and go test ./... passed.
- [x] Lexer and Parser statement coverage gates remained 100.0%.
- [x] Race Detector, all three configured Fuzz targets, and go vet ./... passed.
- [x] CI #3717 (run 50655985973) passed all workflow steps on source SHA `98b4adfb75d63a9b796b7fc69ae5b75cfe7459a0`.
- [x] Marked COMPLETE.

## Constraints
- Development branch: main.
- Preserve byte-oriented source positions and existing error contracts.
- Keep same-module tests together.
- Increment plan/status/log documents on every development step.
