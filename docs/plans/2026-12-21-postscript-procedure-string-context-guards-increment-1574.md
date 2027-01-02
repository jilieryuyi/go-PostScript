# Increment 1574 — procedure and string-format operator context safety

## Scope
Audit direct-call safety for the procedure execution/binding operators and string formatting operators. These functions are part of the VM's public-in-package operator dispatch surface and must reject incomplete contexts rather than panic.

## Implementation
- [ ] Guard `exec` before execution-stack or operand-stack access.
- [ ] Guard `bind` before operand-stack access.
- [ ] Guard `cvs` and `cvrs` before operand-stack access.
- [ ] Add consolidated nil-context and missing-operand-stack tests to existing `vm/vm_test.go`.
- [ ] Run formatting, focused/full tests, race, fuzz, vet, and hosted CI on the final main SHA.

## Acceptance
All four operators return descriptive errors for nil contexts or missing operand stacks. Existing valid execution, binding, and formatting semantics remain unchanged.
