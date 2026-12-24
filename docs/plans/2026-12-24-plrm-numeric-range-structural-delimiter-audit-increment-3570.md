# Increment 3570 — Numeric range policy and structural delimiter assertion audit

Date: 2026-12-24
Repository: jilieryuyi/go-PostScript
Branch: main

## Scope

Complete the remaining ASCII-06 and ASCII-11 checks from the PLRM §3.2.2 lexical audit. This is a source/test assertion review; no production changes or new tests were justified.

## ASCII-06 — numeric representation policy

- Keep numeric grammar (`numericSyntax`, `realSyntax`, `signedDecimalDigits`, `radixDigits`) separate from value representation (`parseNumber`). A lexeme may be syntactically numeric while its value is not representable by this implementation.
- Decimal integer endpoints are asserted at signed int64 min/max. Positive/negative values outside int64 are converted to float64 where representable; decimal float overflow is rejected.
- Radix values are unsigned digit sequences with a uint64 parse domain, then interpreted as a signed 64-bit two's-complement bit pattern. Tests cover signed endpoints, values mapping to -2/-1, the 64-bit all-ones boundary and uint64 overflow.
- A syntactically numeric but unrepresentable value produces a `LexError` at the token start with the implementation-range diagnostic. Malformed numeric lookalikes (e.g. incomplete exponents, malformed radix digits/bases) remain ordinary executable names.
- This policy is an implementation representation boundary, not an expansion or narrowing of the PostScript numeric lexical grammar. Exact numeric semantics beyond the implementation's supported ranges remain distinct from syntax coverage.

## ASCII-11 — structural delimiters

- Lexer dispatch emits array `[`, `]`, procedure `{`, `}`, and dictionary `<<`, `>>` structural tokens; isolated `)` and `>` are lexical errors. Exhaustive top-level byte dispatch verifies all 256 first-byte classes.
- Parser accepts matching array, procedure and dictionary closures, rejects unexpected top-level closers, and reports unterminated composites at EOF.
- `TestParseCompositeMismatchedClosersReportExactPosition` exercises all six cross-kind opener/closer combinations (array/procedure/dictionary in both applicable directions).
- Mixed nesting tests exercise crossed closers, exact offending-token locations, rollback and cached repeat failure. Additional tests cover extra top-level closers after valid roots, direct parser depth restoration and valid empty/non-empty dictionaries.
- Dictionary operand count and key validity intentionally remain execution-time dictionary semantics; Parser preserves the operand sequence rather than rejecting odd operand counts as a delimiter/syntax error.

## Evidence

- Lexer source: `lexer/lexer.go` — `parseNumber`, `numericSyntax`, `realSyntax`, `scanWord`, `Lexer.Next`.
- Lexer tests: `TestLexNumericRangeAndRadixBoundaries`, `TestLexIntegerRangeSemantics`, `TestParseNumberIntegerRangeAndOverflow`, `TestLexNumericValuesOutsideImplementationRange`, `TestLexRejectsNumericValuesOutsideSupportedRange`, `TestLexTopLevelByteDispatchExhaustive`, `TestLexUnexpectedClosingDelimiterRecovery`.
- Parser source: `parser/parser.go` — `parseComposite`, `parseDictionary`, `parseObject`.
- Parser tests: `TestParseEmptyAndValidDictionaries`, `TestParseMismatchedAndUnterminatedDelimiters`, `TestParseUnexpectedClosingDelimiters`, `TestParseCompositeMismatchedClosersReportExactPosition`, `TestParseCrossedMixedCompositeClosersReportExactTokenAndRollback`, `TestParseValidRootsThenExtraTopLevelClosersPreserveFailureBoundary`, `TestCompositeDepthRestoredAfterDirectParse`.

## Result

- ASCII-06 and ASCII-11: assertion audit complete; no demonstrated lexical/structural gap.
- Updated `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` with explicit policy boundaries and exact evidence references.
- Reused existing Lexer and Parser test files; no new tests, no production changes.
- User reported latest-main `go test ./... -count=1 -v -timeout 300s` passed; accepted without rerunning. CI ignored.
- This closes the remaining scoped ASCII audit rows, not the overall LanguageLevel 3 parsing target.

## Next

Move to the structural Parser matrix (PARSE-01..11): audit each row against PLRM §§3.2.2, 3.3.2 and 3.12.2; separate parser structure from runtime semantics and identify any genuine untested requirement before changing code.