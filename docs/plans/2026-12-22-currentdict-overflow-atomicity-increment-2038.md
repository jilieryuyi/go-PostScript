# Increment 2038 — currentdict operand overflow atomicity

## Scope
Audit `currentdict` when its result cannot be pushed because the operand stack is already at capacity.

## Work and acceptance
- [x] Verify a full operand stack returns `ErrStackOverflow`.
- [x] Verify the exact pre-existing operand sequence remains unchanged.
- [x] Verify the dictionary stack depth and current dictionary identity remain unchanged.
- [x] Keep the regression beside related VM dictionary-stack tests in `vm/vm_test.go`.
- [ ] Run gofmt and focused VM tests.
- [ ] Run full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Record hosted CI terminal result for the final source SHA.

## Status
Regression committed directly to `main` in `4a650d193ba806042f3c37e2a2d4f8264ed10b5c`. No production change or additional test file. Runtime validation has not been executed in this workflow; no test pass is claimed.
