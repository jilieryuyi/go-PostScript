# Increment 1570 — copy operator context safety

## Finding
The copy operator accessed OperandStack immediately and could panic when directly invoked with a nil or incomplete execution context.

## Change
- Validate the execution context and operand stack before inspecting operands.
- Add nil-context and missing-stack regression cases to vm/vm_test.go.
- Keep all existing copy semantics unchanged for valid contexts.

## Acceptance
- [x] Guard and regression coverage added.
- [ ] Hosted formatting and full CI validation.
