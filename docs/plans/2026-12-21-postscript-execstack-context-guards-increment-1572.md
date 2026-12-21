# Increment 1572 — execution-stack inspection context safety

## Finding
countexecstack and execstack checked execution-stack availability but dereferenced the context and operand stack before validating them. Direct calls with nil or incomplete contexts could panic.

## Change
- Validate context and operand stack before checking execution-stack availability.
- Preserve the existing requirement for an initialized execution stack.
- Add table-driven direct-call tests to vm/vm_test.go.

## Acceptance
- [x] Guards and regression tests added.
- [ ] Hosted formatting and full CI validation.
