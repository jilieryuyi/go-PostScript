# Increment 1666 — Undefined BOS object types through file token

## Goal
Exercise the BOS decoder's undefined object-type rejection through the VM file-token operator, including stack and stream lifecycle guarantees.

## Scope
- Cover every currently unassigned object type code in the 4-bit BOS object type field (7, 8, and 11–15).
- Assert the diagnostic identifies the exact type code.
- Assert the file operand remains on the stack, the non-EOF error does not close the file, and the byte following the malformed BOS sequence remains readable.
- Reuse `vm/vm_test.go`.

## Implementation and validation
- [x] Add one table-driven VM integration test for all seven undefined object type codes.
- [x] Verify precise error text, stack atomicity, file lifecycle, and following stream byte.
- [x] Keep tests in the existing VM test file.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Test and plan committed directly to `main`. Hosted CI status is tracked separately; local Go execution is unavailable in this GitHub-only editing session.
