# Increment 1553 — aload / astore access and stack boundaries

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: array load/store operator permission and stack behavior.

## Work
- [x] Verified aload accepts read-write/read-only arrays and rejects execute-only/no-access arrays atomically.
- [x] Verified astore rejects read-only, execute-only and no-access destinations without consuming operands.
- [x] Verified aload stack overflow preserves the array operand and stack.
- [x] Verified empty managed/inline array aload/astore behavior.
- [x] Kept tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA.

## Conformance focus
`aload` pushes array elements in order followed by the original array; `astore` stores stack values into the array in order and leaves the array. Access errors and stack overflow must not partially consume operands or mutate array contents.
