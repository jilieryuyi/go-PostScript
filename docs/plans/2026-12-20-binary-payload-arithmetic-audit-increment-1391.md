# Increment 1391 — Binary payload arithmetic and narrowing audit

Date: 2026-12-20
Branch: `main`
Scope: prove bounds for binary scalar, homogeneous-array, and BOS payload arithmetic; retain consolidated lexer tests.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1391.1 | Audit homogeneous numeric-array count/size multiplication and slicing | [ ] Pending |
| 1391.2 | Audit scalar string lengths and binary read cursor arithmetic | [ ] Pending |
| 1391.3 | Audit BOS uint32/uint16 offsets, host-int conversions, and array-reference range arithmetic | [ ] Pending |
| 1391.4 | Compare existing boundary, truncation, recovery, and fuzz tests; add tests only for a real uncovered case | [ ] Pending |
| 1391.5 | Record conclusions and CI status | [ ] Pending |

## Guardrails

- Work directly on `main`.
- Keep binary lexer tests in `lexer/lexer_test.go`; do not proliferate files.
- Do not introduce defensive branches for mathematically unreachable states solely to inflate coverage.
- Preserve valid input semantics and the 100% Lexer/Parser statement-coverage gate.
- CI run #3546 for source SHA `e2247e54ce80417711db994bc5311324e74b6dfd` is pending; do not claim it passed.
