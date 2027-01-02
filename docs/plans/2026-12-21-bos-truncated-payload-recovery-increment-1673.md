# Increment 1673 — Truncated BOS payload recovery parity

## Scope
Close the regression-test gap for a BOS sequence whose declared payload extends beyond the available input. Keep the test in the existing Lexer test file.

## Checklist
- [x] Exercise a truncated payload containing a line break and recoverable integer/name tokens.
- [x] Assert exact offset, line, and column for tokens recovered by incremental `Next()`.
- [x] Assert the second `All()` call recovers the same tokens and source positions.
- [ ] Run gofmt and focused truncated-payload recovery tests.
- [ ] Run the full Go test, race, fuzz, vet, and configured coverage gates; inspect and repair any CI failures.

## Status
Test changes committed directly to `main` in `55fe485`. Hosted CI validation remains pending; do not treat unexecuted checks as passing.
