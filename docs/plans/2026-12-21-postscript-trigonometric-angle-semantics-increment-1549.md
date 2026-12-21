# Increment 1549 — PostScript trigonometric angle semantics

- Branch: `main`
- Status: **PLANNED**
- Scope: unary `sin` and `cos` operators.

## Work
- [ ] Cover cardinal angles and negative angles.
- [ ] Cover periodic equivalence over multiple full turns.
- [ ] Verify signed-zero behavior and finite real result types.
- [ ] Extend non-finite input atomicity cases to both operators.
- [ ] Keep tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on the final main SHA and repair failures.

## Conformance focus
PostScript trigonometric operands are degrees. Tests compare cardinal-angle results with a tight floating-point tolerance and verify periodicity for exactly representable degree offsets. Invalid operands must leave the operand stack unchanged.
