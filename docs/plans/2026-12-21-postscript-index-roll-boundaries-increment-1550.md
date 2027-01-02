# Increment 1550 — operand stack index and roll boundaries

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: PostScript operand-stack operators `index` and `roll`.

## Work
- [x] Covered index zero, deepest valid index, exact out-of-range, negative, maximum and malformed indices.
- [x] Covered zero/one element, positive/negative/full/multiple rotations and MinInt64/MaxInt64 shifts.
- [x] Verified negative/out-of-range counts and malformed/noninteger operands preserve the complete stack.
- [x] Kept tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA and repair failures.

## Conformance focus
`index` duplicates the selected element without changing its original. `roll` rotates the top n elements by j positions, with positive and negative j normalized modulo n. Invalid operands must not partially consume the stack.
