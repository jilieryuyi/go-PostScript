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
| 1369.5 | Complete the conformance audit; no verified non-duplicative gap was found | [x] Complete |
| 1369.6 | Reuse successful full CI validation for the audited source baseline | [x] Complete |

## CI

- CI #50593198339 for source commit `8d1333d` completed successfully.
- Logs confirm normal tests, gofmt, 100.0% Lexer and Parser statement coverage,
  Race, all three Fuzz jobs, and `go vet ./...` passed.
- The audit found no new production defect or non-duplicative regression gap;
  it was intentionally closed without redundant test additions.

## Test organization

No new test file was created. Parser tests remain consolidated in
`parser/parser_test.go`.
