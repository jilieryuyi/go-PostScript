# Increment 1400 — CI queue reconciliation and Lexer All() recovery contract audit

Date: 2026-12-20
Branch: `main`

## Goal
Reconcile the latest source-validation workflow without mistaking queued/cancelled runs for successful validation, and audit whether Increment 1399 introduced duplicated Lexer recovery tests or a test-file proliferation problem.

## Planned work
- [x] 1400.1 Inspect current `main` head, latest source commits, and recent GitHub Actions runs.
- [x] 1400.2 Inspect the exact CI run and job state for source commit `fce6dc93ff06a8261cd721bf88f18bc9795ac796`.
- [x] 1400.3 Compare the new BOS `All()` recovery matrix with existing generic `All()` partial-result and `Next()` recovery tests.
- [x] 1400.4 Confirm tests remain grouped in `lexer/lexer_test.go`; avoid duplicate tests and unnecessary new files.
- [ ] 1400.5 Obtain a terminal CI result for the latest source SHA, including tests, gofmt, 100% Lexer/Parser statement coverage, race, fuzz and vet.
- [x] 1400.6 Incrementally archive findings in the plan, status and development log.

## Findings
- The current branch head is documentation-only commit `ee2f56ee88ac99bc022253c4f102991b26514397`; the latest source-validation target remains `fce6dc93ff06a8261cd721bf88f18bc9795ac796`.
- Go CI run `50602168481` targets that source SHA and remains `pending`; its only job (`156139405877`) is `queued` and has no executed steps.
- Earlier source run `50602144196` for the preceding source commit was cancelled after the formatting-only source push. A cancelled run is not a passing validation.
- Existing `TestLexerAllDiscardsPartialTokensOnLexicalError` already covers generic `All()` partial-result behavior; `TestLexErrorsLeaveDeterministicNextState` covers ordinary lexical recovery; `TestLexBOSPartialRecordBoundaryAllNextParity` covers BOS `Next()`/`All()` parity.
- Increment 1399 adds distinct coverage for the BOS-specific header/payload rollback boundary and resumed `All()` behavior across four encodings and two header widths. It is not redundant with the generic tests.
- No production defect or additional test gap was established in this audit. No source/test changes are warranted in this increment.

## Validation
Static source/test and workflow inspection only. No local Go execution was available in this session. CI remains queued, so tests, gofmt, coverage, race, fuzz and vet are **not yet verified** for the latest source SHA.

## Next step
Wait for run `50602168481` to start and reach a terminal result. If it fails, inspect the failed step and logs, fix the demonstrated issue in the existing module test file or production source, and let the newest source SHA receive a complete CI run. Continue the parser/language-conformance audit without adding redundant tests or splitting same-module tests into extra files.
