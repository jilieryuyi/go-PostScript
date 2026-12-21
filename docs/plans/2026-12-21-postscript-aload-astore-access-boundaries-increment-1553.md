# Increment 1553 — aload / astore access and stack boundaries

- Branch: `main`
- Status: **PLANNED**
- Scope: array load/store operator permission and stack behavior.

## Work
- [ ] Verify aload accepts readable arrays and rejects execute-only/no-access arrays atomically.
- [ ] Verify astore accepts only writable arrays and rejects restricted destinations atomically.
- [ ] Verify aload stack overflow preserves the array operand and stack.
- [ ] Verify empty-array aload/astore behavior and inline child-array stack order.
- [ ] Keep tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA.

## Conformance focus
`aload` pushes array elements in order followed by the original array; `astore` stores stack values into the array in order and leaves the array. Access errors and stack overflow must not partially consume operands or mutate array contents.
