# Increment 1515 — PostScript lexical grammar completeness audit

## Goal
Continue toward complete PostScript language parsing by auditing the Lexer token grammar against the language's lexical forms and repository regression coverage. Statement coverage alone is not treated as proof of grammar completeness.

## Production-to-test audit
- [x] Whitespace/comments: NUL, HT, LF, FF, CR, space; CR/LF comment termination; form-feed comments; comments as token separators. Existing tests include TestLexAllWhitespaceAndCommentLineEndings, TestLexFormFeedTerminatesComment, TestLexCommentSeparatesAdjacentTokens, and mixed-newline recovery tests.
- [x] Delimiters/names: every structural delimiter, literal/executable/immediately evaluated names, empty names, adjacent token boundaries, and '#' remaining ordinary name data. Existing tests include TestLexEveryDelimiterTerminatesLiteralName, TestLexExecutableNameKindsStopAtEveryDelimiter, TestLexNameHashSuffixesRemainLiteral, TestLexHashDoesNotEscapeNameDelimiters, and ParseSource delimiter integration.
- [x] Numbers: signed decimal integers, decimal reals, exponent forms, radix bases/digits 2–36, malformed numeric lookalikes, integer promotion/overflow, and source spans. Existing tests include TestLexPLRMNumberGrammarConformance, TestLexPLRMNumericLookalikesRemainNames, TestLexEveryLegalRadixDigitValue, TestLexNumericValuesOutsideImplementationRange, and ParseSource numeric grammar matrices.
- [x] Literal strings: nested parentheses, all defined escapes, unknown escapes, octal widths, escaped LF/CR/CRLF continuations, ordinary CR/LF normalization, EOF errors, and raw source spans. Existing tests include TestLexEveryStringEscape, TestLexStringOctalEscapesExhaustive, TestLexStringEscapesEveryFollowingByte, and ParseSource literal-string integration matrices.
- [x] Hex strings: odd nibble padding, all PostScript whitespace bytes, invalid byte positions, EOF and adjacency. Existing tests include TestLexHexStrings, TestLexHexStringsAcceptEveryPostScriptWhitespaceByte, TestLexHexErrorPointsAtInvalidByte, and TestLexHexStringAdjacentTokenBoundaries.
- [x] ASCII85 strings: zero shorthand, partial tuples, overflow/invalid alphabet, all PostScript whitespace, comments, terminators, EOF, adjacency, nested AST values, and source spans. Existing tests include ValidateASCII85Contract, ASCII85 lexer boundary matrices, TestParseASCII85StringsPreserveNestedValuesAndSourceSpans, and malformed ParseSource tests.
- [x] BOS binary introducers: header/record/payload boundaries, all four encodings, tags, character data, array references, recovery, and ParseSource integration are covered by the existing Lexer and Parser suites.

## Findings
- [x] Each lexical production has representative positive, negative, and boundary coverage in the existing test suite.
- [x] ParseSource integration tests preserve token values, executability, raw text, and source spans for representative lexical forms.
- [x] No reproducible lexical grammar defect or non-duplicative missing regression case was identified in this audit.
- [x] No code changes or new test files were necessary; do not add redundant cases merely to increase test count.

## Acceptance
- [x] Production-to-test gap matrix reviewed and archived.
- [x] Existing baseline CI #3804 passed all gates on source SHA 24146d9b7e05fab3a9b685c6b9e67309886ca9ab: gofmt, tests, 100% Lexer/Parser statement coverage, Race, three Fuzz targets, Vet, diagnostics, cleanup.
- [x] No source changes were made in this audit; only planning/status documentation was updated.

## Status
COMPLETED — audit found no confirmed lexical coverage gap; existing tests already provide broad positive, negative, boundary, and ParseSource integration coverage.
