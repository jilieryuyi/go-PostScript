# Increment 237 — Parser AST equivalence across BOS byte-order variants

## Completed
- [x] Reviewed existing Lexer coverage for all four normal BOS variants (128–131); kept low-level byte-order testing there.
- [x] Added `TestParseSourceWithSystemNameResolverBOSByteOrderEquivalence` to `parser/parser_test.go`.
- [x] Constructed equivalent Type 3 executable, Type 3 literal, and Type 6 name records in big-endian, little-endian, big-endian native-real, and little-endian native-real variants.
- [x] Asserted resolver order/count and each name token's kind, value, and execution semantics.
- [x] Compared complete ASTs across all four encodings.
- [x] No production changes and no additional test files.

## Validation
- [ ] Local gofmt, focused/full tests, Race / Vet, and coverage were not executed; no pass is claimed.
- [ ] CI status for the latest commit remains to be checked.

## Status
Implementation and documentation complete; runtime validation remains pending.
