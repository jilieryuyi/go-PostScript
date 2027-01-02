# Increment 1393 — Numeric conversion boundary audit

Date: 2026-12-20
Branch: `main`
Scope: audit PostScript decimal/radix/real number conversion boundaries and fallback-name semantics.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1393.1 | Compare `parseNumber`, `numericSyntax`, and lexer fallback behavior | [x] Completed — valid numeric spellings that cannot be represented are diagnosed; malformed numeric lookalikes retain Name fallback where intended. |
| 1393.2 | Audit decimal int64 boundaries and decimal-to-real fallback | [x] Completed — int64 endpoints, positive/negative overflow into float64, and values beyond float64 range are covered by existing tests. |
| 1393.3 | Audit radix base parsing, uint64 bit-pattern limits, and overflow diagnostics | [x] Completed — bases are constrained to 2..36; uint64 values preserve two's-complement int64 interpretation; uint64 overflow is rejected and reported as numeric range failure. |
| 1393.4 | Audit real grammar, exponent range, and invalid numeric lookalikes | [x] Completed — strict PostScript real syntax is separated from Go-only forms; exponent overflow is rejected; malformed forms remain names. Underflow also follows the range-error path through `ParseFloat`, but lacks a dedicated regression assertion. |
| 1393.5 | Review existing tests and avoid splitting same-module test files | [x] Completed — relevant cases are already grouped in `lexer/lexer_test.go`; no duplicate tests or new files added. |
| 1393.6 | Archive findings and identify any follow-up tests or fixes | [x] Completed — no production defect found. Follow-up: add a focused underflow regression test to lock the existing range-error behavior when the CI queue clears. |

## Guardrails

- Work directly on `main`.
- Preserve PLRM number grammar and established Name fallback behavior.
- Keep lexer tests in `lexer/lexer_test.go`.
- Do not treat CI as green without a terminal successful run.

## CI dependency

CI #3547 validates source SHA `ec5a5cb17fc9169daf34c9970b19655186362285` and is still queued without jobs. This audit is documentation/review-only and does not supersede that source validation.

## Audit result

No production change was justified by this review. Existing behavior is internally consistent across numeric parsing and lexical classification:

- Decimal integers outside int64 but representable as float64 become `Real`.
- Decimal values outside float64 range are rejected as implementation-range errors.
- Radix integers are interpreted as unsigned 64-bit bit patterns and converted to int64; values above uint64 are rejected.
- Real spellings are grammar-validated before `ParseFloat`; malformed Go-only spellings do not become numbers.
- Valid numeric spellings that exceed implementation range are distinguished from ordinary malformed numeric-looking names.

The only identified coverage improvement is a dedicated real-underflow test (for example a valid exponent spelling whose value underflows float64). It should be added to `lexer/lexer_test.go`, after the outstanding source CI run has reached a terminal result, to avoid canceling queued validation unnecessarily.

CI #3547 remains queued for source SHA `ec5a5cb17fc9169daf34c9970b19655186362285`; no CI success is claimed by this audit.
