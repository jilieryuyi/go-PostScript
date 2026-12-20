# Increment 1417 — Escaped CR string position accounting

Date: 2026-12-20
Branch: `main`

## Goal
Close the narrow PLRM string-literal regression gap: escaped standalone CR is already checked for decoded value, but it is missing from the table that asserts the string token end position and the following token start position.

## Plan
- [x] 1417.1 Inspect the current CI queue and confirm whether the latest source run has obtained a runner.
- [x] 1417.2 Compare existing string escape/value tests with the detailed line-ending position matrix.
- [ ] 1417.3 Add the escaped-CR case to the existing detailed Lexer position matrix in `lexer/lexer_test.go`.
- [ ] 1417.4 Run formatting and focused/full tests where an execution environment is available; otherwise record hosted CI evidence without claiming local execution.
- [ ] 1417.5 Reconcile the replacement CI run and update the development plan, status, and log.

## Expected regression
For source `(a\\\rb) 7`, the literal string decodes to `ab`; the string ends at byte offset 6, line 2, column 3; the following integer begins at byte offset 7, line 2, column 4. The CR is one line ending, not two.

## Constraints
- Keep all Lexer tests in `lexer/lexer_test.go`; do not add a test file.
- Work only on `main`.
- CI queue delays do not block useful development. Record cancellations and replacement runs accurately.
- Do not mark formatting, tests, coverage, Race, Fuzz, Vet, or CI as passed without execution evidence.
