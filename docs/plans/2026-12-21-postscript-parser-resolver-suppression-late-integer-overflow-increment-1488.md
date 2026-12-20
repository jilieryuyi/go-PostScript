# Increment 1488 — ParseSource resolver side-effect suppression on late decimal integer overflow

Date: 2026-12-21  
Branch: `main`  
Scope: Ensure a late ASCII decimal integer lexical overflow prevents all earlier BOS system-name resolver callbacks in the public source API.

## Evidence and rationale

- `ParseSourceWithMaxDepthAndSystemNameResolver` first calls `lexer.New(source).All()`; only after complete successful lexing does it construct a Parser and permit resolver callbacks.
- Existing Parser tests cover resolver suppression for parser/BOS preflight failures, and Increment 1487 covers oversized decimal integer overflow in ParseSource without a resolver.
- The cross-boundary guarantee is important: a valid BOS object sequence with an encoded system name can precede an ASCII decimal integer that overflows finite float64. The complete source must fail lexically before any resolver callback occurs, even though an earlier BOS token would otherwise be resolvable.
- No explicit regression currently combines a valid resolver-bearing BOS token with a later decimal integer overflow in the same ParseSource call.

## Goals

1. Construct a valid BOS source containing a resolvable encoded system-name object.
2. Append CRLF/comment trivia and a 401-digit decimal integer beyond finite float64 range.
3. Call `ParseSourceWithSystemNameResolver` with a counting resolver.
4. Assert nil Program, positioned numeric-range `*lexer.LexError`, and zero resolver calls.
5. Compare the error with `lexer.New(source).All()`.
6. Keep tests in existing `parser/parser_test.go`; no new test file and no production change unless a defect is reproduced.

## Checklist

- [ ] Add the source-level resolver/late-overflow regression to parser/parser_test.go near existing ParseSource resolver tests.
- [ ] Verify byte offset, CRLF-aware line/column, error identity/type/message, nil Program, and zero resolver side effects.
- [ ] Run full tests and hosted CI including both 100% coverage gates, Race, all Fuzz targets, and Vet.
- [ ] Record exact CI run and final source SHA in all development records.

## Guardrails

- Work directly on `main`.
- Keep Parser tests grouped in parser/parser_test.go.
- No production changes unless the regression reproduces a defect.
- Do not claim completion until the full hosted workflow succeeds.
