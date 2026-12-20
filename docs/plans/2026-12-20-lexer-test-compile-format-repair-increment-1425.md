# Increment 1425 — Repair Lexer test compilation and formatting

Date: 2026-12-20
Branch: `main`

## Goal
Repair the CI blockers exposed by Increment 1424 and the preceding recovery-test edits without adding test files or losing coverage.

## Findings
- CI run 50610114514 (#3602) exposed a duplicate top-level test declaration: `TestLexUnexpectedClosingDelimiterRecovery` appears twice in `lexer/lexer_test.go` (one earlier position-span matrix and one later consumed-delimiter/repeated-EOF matrix).
- The second test contains distinct assertions and must be retained under a distinct name, not deleted.
- gofmt reports field alignment in `TestLexHexStringAdjacentTokenBoundaries` (the struct fields `name`, `source`, `wantKinds`, and `wantTexts`).
- The compile failure caused Lexer tests, Race, Lexer Fuzz and Vet to fail or stop; Parser source/token fuzz jobs passed. Lexer coverage artifact reports 0.0% because the package did not compile; Parser coverage reached 100.0%.

## Plan
- [x] 1425.1 Inspect CI #3602 logs and confirm exact compiler, gofmt, coverage and downstream failures.
- [x] 1425.2 Inspect both duplicate tests and identify a non-destructive unique rename.
- [x] 1425.3 Rename the second test to `TestLexUnexpectedClosingDelimiterRecoveryConsumesDelimiter`, preserving all assertions in the existing `lexer/lexer_test.go`.
- [x] 1425.4 Apply the exact gofmt alignment correction in the same existing file.
- [ ] 1425.5 Update DEVELOPMENT_PLAN.md, DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md with verified changes and pending validation.
- [ ] 1425.6 Wait for current CI #3603 to finish, then inspect results; run/trigger replacement validation as appropriate and repair any remaining failures.

## Acceptance
- No duplicate top-level test names in the Lexer package.
- `gofmt -l` reports no Go files.
- Lexer tests compile and pass; full `go test ./...`, 100% Lexer/Parser statement coverage, Race, all Fuzz jobs and Vet are validated by CI.
- No additional test file; related Lexer tests remain grouped in `lexer/lexer_test.go`.

## Validation
CI #3602 (run 50610114514) failed formatting and Lexer compilation. CI #3603 (run 50610254905) reported the same formatting and compile blockers before the repair push. The repair is committed as 98ac8df39ae17f775488863444d02b264c7dcb99. Replacement CI validation remains pending; no passing validation is claimed.
