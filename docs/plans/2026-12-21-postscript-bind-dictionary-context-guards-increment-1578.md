# Increment 1578 — bind dictionary-context safety

## Findings
- `bindChildren` dereferences `c.DictionaryStack` when it encounters an executable name, without validating either the context or dictionary stack.
- `operatorBind` validates only the operand stack; a context with an operand stack but no dictionary stack can still panic when binding an executable name.

## Implementation
- [ ] Validate the execution context and dictionary stack at the `bindChildren` helper boundary.
- [ ] Make `operatorBind` reject a missing dictionary stack before inspecting or modifying the procedure operand.
- [ ] Add consolidated tests in existing `vm/vm_test.go` for nil helper context, missing dictionary stack, and atomic operator failure.
- [ ] Verify formatting, focused/full tests, race, fuzz, vet, and hosted CI.

## Acceptance
Direct helper calls and registered `bind` calls return descriptive errors rather than panicking; invalid contexts preserve the original procedure operand and its children.
