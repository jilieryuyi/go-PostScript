# Increment 2022 — Index and roll underflow atomicity

## Scope
Cover insufficient operand stacks for the `index` and `roll` operators and prove failures do not consume or rewrite any available operands.

## Cases
- `index` on an empty stack.
- `index` with an integer index but no value to select.
- `roll` on an empty stack.
- `roll` with only one control operand, leaving the required count/shift pair incomplete.

## Acceptance criteria
- Each invalid invocation returns an error.
- The entire operand stack remains byte-for-byte equivalent at the object-value level.
- Tests remain grouped in `vm/vm_test.go`; no additional test file.
- No production change unless a regression test exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector
- [ ] Configured fuzz jobs
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression test committed; validation pending. Local Go execution is unavailable in this workflow.
