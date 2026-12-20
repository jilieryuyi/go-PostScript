# Increment 1393 — Numeric conversion boundary audit

Date: 2026-12-20
Branch: `main`
Scope: audit PostScript decimal/radix/real number conversion boundaries and fallback-name semantics.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1393.1 | Compare `parseNumber`, `numericSyntax`, and lexer fallback behavior | [ ] Pending |
| 1393.2 | Audit decimal int64 boundaries and decimal-to-real fallback | [ ] Pending |
| 1393.3 | Audit radix base parsing, uint64 bit-pattern limits, and overflow diagnostics | [ ] Pending |
| 1393.4 | Audit real grammar, exponent range, and invalid numeric lookalikes | [ ] Pending |
| 1393.5 | Review existing tests and avoid splitting same-module test files | [ ] Pending |
| 1393.6 | Archive findings and identify any follow-up tests or fixes | [ ] Pending |

## Guardrails

- Work directly on `main`.
- Preserve PLRM number grammar and established Name fallback behavior.
- Keep lexer tests in `lexer/lexer_test.go`.
- Do not treat CI as green without a terminal successful run.

## CI dependency

CI #3547 validates source SHA `ec5a5cb17fc9169daf34c9970b19655186362285` and is still queued without jobs. This audit is documentation/review-only and does not supersede that source validation.
