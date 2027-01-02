# Increment 1668 — BOS malformed record fields across byte orders

## Goal
Ensure malformed BOS object-record field combinations are rejected consistently for both big-endian and little-endian sequence encodings.

## Scope
- Reuse the existing malformed-record-fields table in `lexer/lexer_test.go`.
- Exercise null, integer, real, name, boolean, string, array-reference, and mark field invariants in both byte orders.
- Verify non-first records cannot carry the top-level tag byte in either encoding.
- Do not duplicate existing decoder logic or create another test file.

## Implementation and validation
- [x] Convert the existing malformed-record test to a two-encoding table.
- [x] Build each record and BOS header using the selected byte order.
- [x] Run all existing malformed-field diagnostics in both encodings.
- [x] Cover non-zero unused tag bytes in both encodings.
- [ ] Run gofmt and targeted Lexer tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Test expansion committed directly to `main`. Hosted CI status is tracked separately; local Go execution is unavailable in this GitHub-only editing session.
