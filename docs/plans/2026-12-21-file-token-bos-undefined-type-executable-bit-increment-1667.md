# Increment 1667 — Undefined BOS types with executable bit

## Goal
Verify that the BOS record executable flag does not alter recognition or diagnostics for undefined 7-bit object type codes when decoding through the VM file-token operator.

## Scope
- Exercise all currently unassigned object type codes (7, 8, 11–15).
- Test both executable-bit states for each code.
- Preserve assertions for exact diagnostics, operand-stack atomicity, file lifecycle, and following stream position.
- Reuse `vm/vm_test.go`.

## Implementation and validation
- [x] Expand the existing table-driven integration test to 14 type/flag combinations.
- [x] Assert each combination reports the underlying 7-bit undefined type code.
- [x] Assert original file operand, open state, and next stream byte are preserved.
- [x] Keep tests in the existing VM test file.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Test expansion and plan committed directly to `main`. Hosted CI is queued; local Go execution is unavailable in this GitHub-only editing session.
