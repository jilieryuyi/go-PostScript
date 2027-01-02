# Increment 1689 — CRLF wholly inside extended BOS size read

## Scope
Verify line/column accounting when a CRLF pair occurs wholly within the four-byte extended BOS size field.

## Checklist
- [x] Add an oversized extended-size input with CRLF inside the staged size read.
- [x] Assert the size-bounds diagnostic.
- [x] Assert final offset 8, line 2, column 2, and cleared pendingCR.
- [x] Keep the test in lexer/lexer_test.go.
- [ ] Run gofmt and focused tests.
- [ ] Run full tests, Race, configured Fuzz jobs, Vet, and Lexer/Parser coverage gates; repair evidenced CI failures.

## Status
Test commit: bfe1079. Plan commit: 3cc6e183e69dac9a87417f047aa7403d835c26c6. Hosted validation pending.
