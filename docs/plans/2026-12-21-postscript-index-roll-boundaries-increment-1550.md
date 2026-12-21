# Increment 1550 — operand stack index and roll boundaries

- Branch: `main`
- Status: **PLANNED**
- Scope: PostScript operand-stack operators `index` and `roll`.

## Work
- [ ] Cover index zero, deepest valid index, and exact out-of-range boundary.
- [ ] Cover roll zero/one element, positive and negative rotations, and extreme signed rotation counts.
- [ ] Verify invalid counts and malformed operands preserve the entire stack.
- [ ] Keep tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA and repair failures.

## Conformance focus
`index` duplicates the selected element without changing its original. `roll` rotates the top n elements by j positions, with positive and negative j normalized modulo n. Invalid operands must not partially consume the stack.
