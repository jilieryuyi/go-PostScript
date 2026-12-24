# Increment 3567 — PLRM §3.2.2 numeric grammar assertion audit

Date: 2026-12-24  
Repository: jilieryuyi/go-PostScript  
Target branch: main

## Objective

Complete an assertion-level review of ASCII-04 and ASCII-05 in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md`. Keep PostScript numeric grammar distinct from Go conversion behavior and implementation value-range policy.

## Audit findings

- Decimal integer grammar is constrained to an optional leading sign followed by one or more ASCII decimal digits. Empty sign-only strings and non-decimal forms are not numbers.
- Real grammar is validated before `strconv.ParseFloat`: optional sign; a mantissa with digits on at least one side of an optional decimal point; and an optional exponent with its own optional sign and at least one digit.
- The exponent matrix covers 216 valid combinations across mantissa forms, leading signs, exponent marker case, exponent signs, and exponent digit forms. Malformed exponent and mantissa lookalikes are asserted as executable names.
- Go-only spellings such as NaN, Inf, hexadecimal floats, and underscore-separated numbers are excluded by the PostScript grammar check.
- Radix bases are restricted to 2..36. Radix digits are unsigned, case-insensitive, and validated against the selected base. Existing tests cover every base, every legal digit value, uppercase alphabetic digits, and the first invalid digit at each base boundary.
- Decimal integer overflow promotion to float64 and values outside representable implementation range are tracked separately from lexical grammar; these are implementation policies, not additional PostScript productions.

## Evidence reviewed

- Implementation: `lexer/lexer.go` — `parseNumber`, `parseRadixBase`, `numericSyntax`, `radixDigits`, `decimalDigits`, `signedDecimalDigits`, `realSyntax`.
- Tests: `lexer/lexer_test.go` — `TestLexPLRMNumberGrammarConformance`, `TestLexPLRMNumericLookalikesRemainNames`, `TestPostScriptRealExponentGrammarMatrix`, `TestParseNumberStrictPostScriptForms`, `TestLexEveryRadixDigitBoundary`, `TestLexEveryLegalRadixDigitValue`, `TestLexNumericValuesOutsideImplementationRange`.
- Updated traceability rows ASCII-04 and ASCII-05 in `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` with assertion-level scope.

## Result

- No demonstrated numeric grammar gap found in this pass.
- No production change and no redundant test added.
- No new test file; all evidence remains in `lexer/lexer_test.go`.
- Static assertion audit: **100% for this increment's scoped review**. This is not an overall PostScript parsing coverage claim.
- Local test execution for the latest source remains subject to user feedback; CI results are ignored.

## Next

Continue Increment 3566's remaining ASCII-01…ASCII-12 assertion audit, then proceed through Parser, Binary Token, BOS, mixed-stream and corpus evidence. Keep native external BOS corpus and broader real-world mixed-encoding corpus open until independently sourced, licensed byte fixtures are verified.
