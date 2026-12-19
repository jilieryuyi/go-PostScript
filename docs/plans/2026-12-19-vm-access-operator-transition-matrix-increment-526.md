# Increment 526 — VM access-operator transition matrix

## Goal
Validate the complete `readonly`, `executeonly`, and `noaccess` operator behavior at the VM boundary for array, string, and dictionary runtime references. Ensure successful transitions are monotonic, aliases observe the same underlying access state, and rejected permission escalation preserves operands and object state.

## Inspection findings
- Standard registry already registers all three access operators.
- `operatorAccess` normalizes the top operand, applies `restrictObjectAccess`, and replaces the top operand only after successful restriction.
- `restrictObjectAccess` supports runtime arrays, strings, and dictionaries.
- Existing tests cover portions of the individual operators and lower-level object access matrix, but do not provide one consolidated VM transition/alias/failure-atomicity matrix across all three composite types.

## Checklist
- [ ] Add table-driven VM tests in the existing `vm/vm_test.go` for array, string, and dictionary access transitions.
- [ ] Verify `readonly` retains read and execute but denies write; `executeonly` retains execute only; `noaccess` denies all.
- [ ] Verify a second object operand alias observes access changes made through the first alias.
- [ ] Verify attempted access escalation is rejected without changing operand order, operand identity, or access state.
- [ ] Keep all tests in the existing VM test file; do not create additional test files.
- [ ] Run gofmt and targeted/full Go tests if a runnable Go environment is available; never claim unrun tests passed.
- [ ] Record CI status; CI failure does not block the next independent increment.
- [ ] Update development plan index, status, and log after implementation.

## Validation policy
Local test commands must be executed before being marked passed. CI failures and unavailable logs are recorded separately and do not suspend development.
