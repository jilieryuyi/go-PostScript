# Increment 1383 — PLRM numeric and radix lexical conformance audit

Date: 2026-12-20
Branch: `main`
Scope: PostScript Language Reference Manual Third Edition §3.2.2 numeric syntax and §3.2.3 radix numbers.

## Goals

1. Map signed decimal integers/reals, exponent forms, radix prefixes, signs and token termination to the PLRM grammar.
2. Audit overflow and malformed-number recovery: huge integer/radix values, exponent extremes, missing digits, invalid radix digits, and adjacent delimiters.
3. Verify source positions and that malformed numeric prefixes do not consume the following token.
4. Compare existing tests before adding anything; keep all Lexer tests in `lexer/lexer_test.go`.
5. Change production code only for a demonstrated PLRM or robustness defect.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1383.1 | Map PLRM numeric productions to scanner implementation | [x] Completed — reviewed `parseNumber`, `numericSyntax`, `realSyntax`, `radixDigits`, decimal digit helpers and scanner dispatch. |
| 1383.2 | Inventory existing decimal/exponent/radix and overflow tests | [x] Completed — existing consolidated Lexer suite covers signed decimal bounds, real/exponent grammar, radix bases 2–36, uint64 bit-pattern boundaries and conversion overflow. |
| 1383.3 | Exercise malformed-number recovery and token-boundary cases | [x] Completed — existing tests cover malformed numeric lookalikes remaining names, range errors, following-token recovery, and token source positions. |
| 1383.4 | Implement evidence-backed fix and add focused regression cases in existing Lexer test file | [x] Completed — audit found no demonstrated implementation defect or missing regression case; no speculative code or duplicate tests added. |
| 1383.5 | Run package tests, race, coverage, fuzz, vet and final CI | [ ] Pending — latest relevant source CI #3550 (`50598974099`) targets the current corrected source SHA and remains queued; this audit is not CI-accepted yet. |

## Audit evidence

- Production review: `lexer/lexer.go` numeric parsing and grammar helpers.
- Existing tests are consolidated in `lexer/lexer_test.go`; relevant coverage includes `TestLexNumericRangeAndRadixBoundaries`, `TestParseNumberStrictPostScriptForms`, `TestParseNumberIntegerRangeAndOverflow`, `TestNumericSyntaxHelpers`, `TestRealSyntaxGrammarBoundaries`, `TestLexNumericValuesOutsideImplementationRange`, `TestParseNumberRadixAndDecimalConversionBoundaries`, `FuzzPostScriptNumericGrammarClassification`, and `TestLexEveryRadixDigitBoundary`.
- Existing recovery cases include out-of-range real/radix tokens followed by a name, malformed numeric lookalikes remaining executable names, and source-position assertions. The audit therefore avoids duplicating these cases.

## CI dependency and known failures

- Historical source-validation run #3541 (`50596740286`, SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`) completed with failure: gofmt and Lexer 100% statement coverage gates failed (Lexer was 99.7%); Parser coverage was 100%. The latest follow-up run #3550 (`50598974099`) targets corrected source SHA `9c36ddc9f64fd0ba62f718cd12f3444a65d68d1b` and is queued. Its final result must gate acceptance.
- Earlier runs exposed Parser cycle-closure assertion failures; a later run `50594714560` passed all then-current gates. This historical pass does not validate current source.
- Do not infer the newest source is green from an older successful run. Wait for #3550 and record its exact outcome.
- The workflow uses `cancel-in-progress: true`; avoid pushing Go source while the latest source run is queued/running. Documentation-only commits do not match the CI path filters.

## Guardrails

- Work directly on `main`; no feature branch.
- Keep Lexer tests consolidated in `lexer/lexer_test.go`.
- Do not equate 100% Go statement coverage with complete PLRM conformance.
- If no genuine gap is found, record the audit as complete without speculative code or redundant tests.


## PLRM source cross-check — 2026-12-20

- Consulted Adobe's official *PostScript Language Reference, Third Edition*, Chapter 3, “Numbers” (section 3.2.2; official PDF: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf).
- The specification explicitly defines radix values as `base#number`, base 2–36, with the number consisting only of digits valid for that base. It treats the radix payload as an **unsigned integer**, then maps its bit pattern to a PostScript integer object. There is no sign inside the radix payload.
- Existing implementation matches this: `radixDigits` accepts only radix digits; `parseNumber` uses `ParseUint` and reinterprets the 64-bit pattern as `int64`. Existing tests reject `16#-FF`, `16#+FF`, and `+16#ff` as numeric values; scanner tests preserve malformed radix candidates as names.
- This authoritative spec check confirms the unsigned radix behavior is intentional; no production change or duplicate test is warranted.
