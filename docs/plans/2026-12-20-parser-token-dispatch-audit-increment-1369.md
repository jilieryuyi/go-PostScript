# Increment 1369 — Parser token dispatch and AST mapping audit

Date: 2026-12-20
Branch: `main`
Base commit: `295c6353cad4d81568929141f6ec5ed4ec731115`

## Scope

Audit the parser's complete lexical-kind dispatch against the lexer enum and
verify accepted/rejected cases, AST node kinds, executable flags, child counts,
token preservation, and parser cursor/depth behavior. Keep all parser tests in
`parser/parser_test.go`.

## Findings

- The lexer currently declares 20 kinds, from `Illegal` through `Mark`.
- The existing table-driven `TestParseObjectCoversEveryLexerKind` iterates the
  complete enum range and fails if any declared kind lacks an explicit case.
- The matrix exercises all accepted kinds and expected AST shape/flags, all
  structural closing/EOF/illegal rejections, and an unknown future kind.
- Separate existing tests cover malformed atom and structural payloads,
  source-span ordering/coordinates, BOS object types, homogeneous numeric
  arrays, depth boundaries, and composite rollback.
- No missing dispatch arm or concrete production defect was found in this
  audit. Avoid duplicate tests and unnecessary production changes.

## Plan and status

| Item | Work | Status |
|---|---|---|
| 1369.1 | Compare lexer Kind enum with parser dispatch and test matrix | [x] Complete |
| 1369.2 | Verify every declared kind has an explicit table entry | [x] Complete |
| 1369.3 | Verify AST kind, executable flag, child count, token identity and cursor/depth assertions | [x] Complete |
| 1369.4 | Cross-check malformed payload, unknown-kind, BOS and homogeneous-array coverage | [x] Complete |
| 1369.5 | Identify a non-duplicative next syntax-conformance gap and add focused regression coverage | [ ] Pending |
| 1369.6 | Run focused Parser tests and complete CI validation (normal, Race, Fuzz, coverage, gofmt, Vet) | [ ] Pending |

## CI

- CI #50593198339 for source commit `8d1333d` remains queued/pending at the
  latest inspection; its test job has no steps or logs.
- No new test execution or pass is claimed in this increment.
- This audit and plan are archived before the next implementation batch. The
  next workflow must be inspected rather than assuming success.

## Test organization

No new test file was created. Parser tests remain consolidated in
`parser/parser_test.go`.
