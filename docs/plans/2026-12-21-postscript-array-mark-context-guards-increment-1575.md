# Increment 1575 — array and mark-stack operator context safety

## Scope
Harden the array/string constructors and operand-stack mark operators against direct calls with nil or incomplete execution contexts.

## Implementation
- [ ] Guard `array` and `string` before operand access.
- [ ] Guard `index` and `roll` before operand access.
- [ ] Guard `mark`, `cleartomark`, and `counttomark` before operand-stack access.
- [ ] Add consolidated nil-context and missing-operand-stack tests to existing `vm/vm_test.go`.
- [ ] Run formatting, focused/full tests, race, fuzz, vet, and hosted CI on the final main SHA.

## Acceptance
Every listed operator returns an error for nil or missing operand stacks instead of panicking; valid stack behavior remains unchanged.
