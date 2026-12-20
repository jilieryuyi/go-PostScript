# Increment 1384 — IEEE 754 decimal underflow rounding audit

Date: 2026-12-20
Branch: `main`
Scope: Decimal real conversion at the binary64 subnormal/zero boundary.

## Goals

1. Audit round-to-nearest-even behavior at half of the smallest positive binary64 subnormal.
2. Check decimal inputs immediately below and above the midpoint, with positive and negative signs.
3. Verify signed zero via `math.Float64bits`, not numeric equality alone.
4. Preserve existing test organization: add cases only to `lexer/lexer_test.go`.
5. Change conversion code only if an actual Go conversion or PostScript semantic defect is demonstrated.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1384.1 | Inventory current normal/subnormal/underflow coverage | [x] Completed — existing `TestLexDecimalRealIEEE754Boundaries` and `TestLexDecimalExponentPaddingAndRangeBoundaries` cover smallest normal, smallest subnormal, signed subnormal, and positive/negative underflow-to-zero. |
| 1384.2 | Identify exact halfway and adjacent decimal cases | [ ] Pending — choose decimal strings whose exact values are demonstrably below, at, and above half the minimum subnormal; avoid relying on rounded decimal intuition. |
| 1384.3 | Add signed round-to-even regression cases to consolidated Lexer tests | [ ] Pending — only after exact decimal constants are independently verified. |
| 1384.4 | Run targeted tests, full suite, race, coverage, fuzz, vet and CI | [ ] Pending — do not mark complete without results for the final source SHA. |
| 1384.5 | Decide whether production conversion changes are warranted | [ ] Pending — preserve current implementation if Go's ParseFloat already meets the required behavior. |

## CI dependency and known findings

- Main HEAD at archive time: `916b84339bd3ae741edb926539c75c9d527edd65`.
- CI run #3541 (`50596740286`, source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315`) failed: gofmt found an extra blank line in `lexer/lexer_test.go`; Lexer statement coverage was 99.7% against the 100% gate. Parser coverage was 100%. The log showed the test packages themselves passing, but the overall gate failed.
- Newer CI run #3547 (`50598311856`, source SHA `ec5a5cb17fc9169daf34c9970b19655186362285`) was pending and had no jobs yet at archive time. Wait for its terminal result before pushing Go source because workflow concurrency cancels in-progress runs.
- Do not claim that #3547 validates current HEAD until its SHA is reconciled with the current branch head and its jobs/logs are available.

## Guardrails

- Work directly on `main`; no feature branch.
- Keep all Lexer regressions in `lexer/lexer_test.go`.
- No speculative source changes or duplicate existing tests.
- Distinguish binary64 rounding behavior from PLRM syntax/conformance claims.
