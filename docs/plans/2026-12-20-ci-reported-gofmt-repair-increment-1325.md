# Increment 1325 — CI-reported gofmt repair

## Evidence
Go CI #3479 ran on older commit `ac98697882aab970b282c04b036fe9529c7b2412` and its formatter identified two test files. The exact diff showed four remaining formatting changes in `parser/parser_test.go` and one in `lexer/lexer_test.go`.

## Changes
- Parser: normalized one byte-slice literal and aligned three `Objects` fields in the typed-nil encoded-name test cases.
- Lexer: aligned the `want string` field in the reserved-representation test table.
- Existing module test files were reused; no additional test files created.

## Checklist
- [x] Retrieve CI gofmt diff.
- [x] Apply exact Parser formatting corrections to current main.
- [x] Apply exact Lexer formatting correction to current main.
- [ ] Verify gofmt and Parser compilation on a fresh run against current source.
- [ ] Investigate VM failures reported by the old run's race detector and reproduce on current source.
- [ ] Verify 100.0% Lexer and Parser statement coverage on current source.

## Validation
Changes follow exact gofmt output from CI. No local tests or current-main test pass are claimed.
