# Increment 1487 — Parser propagation of decimal integer float64 overflow

Date: 2026-12-21  
Branch: `main`  
Scope: Public Parser / ParseSource handling of syntactically valid decimal integers outside the finite float64 range.

## Evidence and gap

- Increment 1486 established the public Lexer contract for 401-digit positive/negative decimal integer overflow, including positioned `*lexer.LexError`, nil partial tokens from `All()`, cursor placement, and suffix recovery.
- `ParseSource` obtains its complete token stream through `lexer.New(source).All()` and returns lexical errors unchanged.
- Existing parser regressions cover decimal exponent overflow inside arrays, procedures, dictionary values, and nested composites, plus radix and decimal-real overflow diagnostics.
- There is no corresponding ParseSource regression for a syntactically valid decimal integer whose value exceeds both int64 and finite float64 range. The propagation behavior is structurally shared, but the integer-specific source spelling and diagnostic boundary should be explicit.

## Goals

1. Cover oversized positive and negative decimal integer tokens in array, procedure, dictionary-value, and nested-composite contexts.
2. Assert ParseSource returns a nil Program rather than a partial AST.
3. Assert the original positioned `*lexer.LexError` is preserved, including message and independently computed CRLF-aware byte offset, line, and column.
4. Compare ParseSource diagnostics with Lexer.All() for each case.
5. Keep tests in the existing `parser/parser_test.go`; do not create another test file.
6. No production code changes unless the public Parser API demonstrates a defect.

## Test design

- Construct the out-of-range decimal integer as `"1" + strings.Repeat("0", 400)` and its negative counterpart.
- Exercise positive overflow as an array element after CRLF/comment trivia.
- Exercise negative overflow as a procedure operand after CRLF/comment trivia.
- Exercise positive overflow as a dictionary value.
- Exercise negative overflow in a nested array/procedure/dictionary value.
- Derive the expected token start by locating the exact numeric spelling and independently calculate CRLF-aware Position.
- Assert nil Program, exact range diagnostic, `*lexer.LexError` identity/type contract, and exact parity with `Lexer.All()`.

## Checklist

- [ ] Add the parser regression to existing `parser/parser_test.go`.
- [ ] Run targeted Parser tests and full `go test ./...`.
- [ ] Run gofmt, Lexer/Parser 100% statement coverage, Race, all three Fuzz targets, and Vet through hosted CI.
- [ ] Inspect the exact CI run and logs; repair any failures before completion.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with final source SHA and CI result.

## Guardrails

- Work directly on `main`.
- Keep parser tests consolidated in `parser/parser_test.go`.
- Do not duplicate the existing exponent-overflow test; use distinct integer-overflow source forms and contexts.
- A queued, cancelled, or partially executed workflow is not a passing validation result.
