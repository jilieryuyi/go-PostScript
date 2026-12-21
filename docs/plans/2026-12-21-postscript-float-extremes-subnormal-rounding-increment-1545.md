# Increment 1545 — finite floating-point extremes and subnormal rounding

- Branch: `main`
- Status: **PLANNED**
- Scope: PostScript `ceiling`, `floor`, `round`, and `truncate` for finite real operands.

## Work
- [ ] Cover positive and negative maximum finite float values and adjacent extreme values.
- [ ] Cover positive and negative smallest nonzero subnormal values; assert exact zero sign where applicable.
- [ ] Assert real result type, exact expected result/sign bit, and one-item operand stack.
- [ ] Keep tests in existing `vm/vm_test.go`; do not add a test file.
- [ ] Check current hosted CI and final main SHA; diagnose and repair failures without stopping development.

## Conformance note
The increment tests finite floating-point range and underflow-adjacent behavior. It does not claim full PLRM numeric conformance.
