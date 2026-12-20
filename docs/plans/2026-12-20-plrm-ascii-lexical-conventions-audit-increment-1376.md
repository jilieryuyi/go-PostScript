# Increment 1376 — PLRM ASCII lexical-conventions audit

Date: 2026-12-20
Branch: `main`
Prerequisite validation: Increment 1374 source commit `a76429f` remains under CI #3539; queued jobs are not treated as successful.

## Objective

Advance the project's stated goal of complete PostScript language parsing by auditing the ASCII lexical conventions against Adobe *PostScript Language Reference*, Third Edition, §3.2. This increment is a standards-conformance audit, not a Go statement-coverage exercise.

## Scope

- Review whitespace and comment termination, including CR/LF/CRLF and Form Feed.
- Review numeric syntax and radix-number constraints against the grammar, including sign, decimal point, exponent, and integer-to-real overflow behavior.
- Review name syntax, delimiter termination, `#xx` escapes, empty literal names, and immediately evaluated names.
- Review parenthesized strings, nested delimiters, escape handling, octal escapes, and line continuation.
- Review hexadecimal and ASCII85 strings, including whitespace, odd nibble, zero shorthand, partial groups, and malformed endings.
- Review token delimiters, source positions, and EOF/error recovery boundaries.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1376.1 | Map each §3.2 lexical production/convention to current implementation and existing test names | [x] Complete — audit map recorded in `docs/SYNTAX_SUPPORT.md` |
| 1376.2 | Identify missing, contradictory, or stale claims in `docs/SYNTAX_SUPPORT.md` | [x] Complete — no contradictory claim found; remaining open items correctly remain open |
| 1376.3 | For each genuine gap, add a minimal implementation and positive/negative/boundary regression | [x] Complete — no concrete §3.2 implementation defect established in this pass; no speculative code change |
| 1376.4 | Extend existing `lexer/lexer_test.go`; do not create per-feature test files | [x] Complete — existing consolidated tests already exercise the reviewed cases; no redundant tests added |
| 1376.5 | Keep grammar conformance statuses separate from Go statement coverage | [x] Complete — syntax matrix retains explicit PLRM audit and real-sample gaps |
| 1376.6 | Run complete CI on the final source commit; inspect test, Race, both 100.0% coverage gates, all Fuzz jobs and Vet | [ ] Pending |
| 1376.7 | Update syntax matrix and cumulative plan/status/log with evidence and completed checkboxes | [ ] Pending |

## Guardrails

- Work directly on `main`; do not create feature branches.
- Do not push another source commit while #3539 is queued; first obtain the Increment 1374 CI result to avoid cancelling the active validation.
- Do not mark an item conformant based only on an implementation or a Go coverage percentage. Require a PLRM reference, positive/negative/boundary inputs, and passing test evidence.
- Keep Lexer tests in `lexer/lexer_test.go`; avoid test-file proliferation.
- If no implementation gap is found, record the audit evidence rather than adding redundant tests or code.


## Audit evidence — 2026-12-20

The current ASCII scanner and consolidated Lexer regression suite were reviewed. The evidence map below is a code/test inventory, not a declaration that every PLRM production is fully conformant:

| PLRM §3.2 area | Implementation path | Existing consolidated regression evidence |
|---|---|---|
| White space and comments | `isWhite`, `skipSpaceAndComments`, `advance` | `TestLexAllWhitespaceAndCommentLineEndings`, `TestLexFormFeedTerminatesComment`, `TestLexCROnlyCommentAndPosition`, `TestLexCommentSeparatesAdjacentTokens` |
| Decimal and radix numbers | `scanWord`, `parseNumber`, `numericSyntax`, `realSyntax`, `radixDigits` | `TestLexPLRMNumberGrammarConformance`, `TestLexNumericRangeAndRadixBoundaries`, `TestLexEveryRadixDigitBoundary`, `TestLexEveryLegalRadixDigitValue`, `TestLexDecimalExponentOverflowAndMalformedClassification` |
| Names and escaped bytes | `scanWord`, `scanName`, `decodeName` | `TestLexNameEscapes`, `TestLexEmptyAndImmediatelyEvaluatedNames`, `TestLexNameEscapesDecodeEveryByteValue`, `TestLexNameEscapesCanEncodeDelimiterBytes`, `TestLexNameDelimiterBoundaries` |
| Nested strings and escapes | `scanString`, `advance` | `TestLexNestedStringAndLineContinuation`, `TestLexEveryStringEscape`, `TestLexStringOctalEscapesExhaustive`, `TestLexStringLineContinuationPreservesSourcePositions`, `TestLexTruncatedOctalStringEscapesReachStableEOF` |
| Hexadecimal strings | `scanHexString` | `TestLexHexStrings`, `TestLexHexStringsAcceptEveryPostScriptWhitespaceByte`, `TestLexHexErrorPointsAtInvalidByte`, `TestLexHexErrorPositionAfterCRLF` |
| ASCII85 strings | `scanASCII85`, `validateASCII85`, `decodeASCII85Token` | `TestLexASCII85PartialTupleBoundaries`, `TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples`, `TestLexASCII85AcceptsEveryPostScriptWhitespaceByte`, `TestLexASCII85TerminatorAndEOFBoundaries` |
| Delimiters, positions and recovery | `Next`, `isDelimiterOrSpace`, `token`, `advance` | `TestLexDelimiterBoundariesInsideNames`, `TestLexTokenTextAndPositions`, `TestLexCRLFPositionAndOffsets`, `TestLexErrorsLeaveDeterministicNextState`, `TestLexerErrorRecoveryAndEOFState` |

No new test file or source patch was justified by this review. The remaining standards audit, full positive/negative/boundary traceability for every normative production, real PS/EPS sample corpus and mixed ASCII/binary conformance remain open. No item is upgraded to `conformant` or `tested` solely from source inspection.
