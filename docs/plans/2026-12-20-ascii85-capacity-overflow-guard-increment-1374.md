# Increment 1374 — ASCII85 decoded-capacity integer overflow guard

Date: 2026-12-20
Branch: `main`
Baseline source: `4c765f1db5360958e6ffaef8ceffd45d3c68f146`
Latest full CI baseline: #50594714560 (all gates passed)

## Finding and rationale

Increment 1373 corrected the ASCII85 output estimate for each `z` zero shorthand. The resulting expression still performs unchecked `int` arithmetic:

`len(src)*4/5 + zeroTuples*4 + 8`

On 32-bit targets, a sufficiently large but representable input can overflow the intermediate/final capacity calculation before allocation. The decoder should reject an unrepresentable decoded-capacity estimate with a normal lexical error rather than panic. The guard must itself avoid overflowing while computing the ordinary tuple estimate.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1374.1 | Confirm ASCII85 capacity arithmetic and define architecture-independent overflow boundaries | [x] Complete |
| 1374.2 | Add a checked capacity helper using division-first arithmetic and MaxInt bounds | [ ] Pending |
| 1374.3 | Return a positioned LexError when decoded capacity cannot be represented | [ ] Pending |
| 1374.4 | Add synthetic boundary tests without allocating huge buffers | [ ] Pending |
| 1374.5 | Keep tests in existing `lexer/lexer_test.go`; do not create a new test file | [ ] Pending |
| 1374.6 | Run full CI and inspect tests, gofmt, both 100.0% coverage gates, Race, all Fuzz jobs and Vet | [ ] Pending |

## Guardrails

- Work directly on `main`; no feature branches.
- Preserve Lexer and Parser statement coverage at 100.0%.
- Do not weaken CI gates.
- Keep related Lexer tests together in `lexer/lexer_test.go`.
- Mark implementation and validation complete only after the corresponding source commit and hosted CI result are verified.
