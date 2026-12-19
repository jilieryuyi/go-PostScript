# Increment 530 — composite access isolation across nested references

## Goal
Lock down non-recursive access semantics for composite objects: restricting an owner dictionary must not implicitly restrict nested array/string/dictionary values, while restricting a nested object must affect every alias to that same object.

## Inspection findings
- VM operator readonly/executeonly/noaccess dispatches through restrictObjectAccess.
- restrictObjectAccess calls SetAccess only on the composite object passed to it; it does not traverse nested values.
- Dictionary.Get returns stored Object values, preserving composite pointers.
- Existing increment 529 verifies alias identity and failed operations, but does not directly assert the non-recursive boundary for owner and child permissions.

## Checklist
- [ ] Verify making an owner dictionary ReadOnly does not change nested array, string, or child dictionary access modes; previously acquired aliases remain writable.
- [ ] Verify making an owner dictionary NoAccess blocks future get operations but does not invalidate already acquired nested aliases.
- [ ] Verify restricting a nested composite through one alias is visible through every other alias and rejects writes through those aliases.
- [ ] Verify failed operations preserve operand references/order and the nested object state.
- [ ] Keep tests in existing vm/vm_test.go; do not add test files.
- [ ] Run gofmt, targeted VM tests, and full Go tests if an executable Go environment is available; do not claim unrun tests passed.
- [ ] Check CI and record actual status; CI failures do not block further increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly; neither blocks continued development.
