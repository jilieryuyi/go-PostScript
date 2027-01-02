# Increment 1549 — PostScript trigonometric angle semantics

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: unary `sin` and `cos` operators.

## Work
- [x] Added cardinal-angle cases from 0 through ±270 degrees, including negative and beyond-one-turn inputs.
- [x] Added periodic-equivalence cases at ±810 degrees.
- [x] Added positive/negative zero checks for both operators and asserted real finite result values.
- [x] Added NaN and positive/negative infinity cases for sin/cos to the existing unary atomicity table.
- [x] Kept all tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA and repair failures.

## Conformance focus
PostScript trigonometric operands are degrees. Tests compare cardinal-angle results with a tight floating-point tolerance and verify periodicity for exactly representable degree offsets. Invalid operands must leave the operand stack unchanged.
