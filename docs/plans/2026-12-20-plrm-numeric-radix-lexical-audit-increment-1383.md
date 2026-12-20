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
| 1383.1 | Map PLRM numeric productions to scanner implementation | [ ] Pending |
| 1383.2 | Inventory existing decimal/exponent/radix and overflow tests | [ ] Pending |
| 1383.3 | Exercise malformed-number recovery and token-boundary cases | [ ] Pending |
| 1383.4 | Implement evidence-backed fix and add focused regression cases in existing Lexer test file | [ ] Pending |
| 1383.5 | Run package tests, race, coverage, fuzz, vet and final CI | [ ] Pending |

## CI dependency and known failures

- Latest source-validation run #3541 (`50596740286`) targets source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`; it was queued when this plan was created.
- Earlier runs #3541 predecessor tests exposed Parser test assertion failures in `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity`. The failing assertions concerned expected cycle-closure shape/depth; later source/test commits were validated by run #50594714560, whose complete test, coverage, race, fuzz and vet steps succeeded.
- Do not infer the newest source is green from an older successful run. Wait for #3541 and record its exact outcome.
- The workflow uses `cancel-in-progress: true`; avoid pushing Go source while the latest source run is queued/running. Documentation-only commits do not match the CI path filters.

## Guardrails

- Work directly on `main`; no feature branch.
- Keep Lexer tests consolidated in `lexer/lexer_test.go`.
- Do not equate 100% Go statement coverage with complete PLRM conformance.
- If no genuine gap is found, record the audit as complete without speculative code or redundant tests.
