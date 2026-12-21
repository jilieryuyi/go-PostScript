# Increment 1548 — sqrt, ln and log boundary semantics

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: unary numeric math operators `sqrt`, `ln`, and `log`.

## Work
- [x] Covered positive/negative zero rejection for ln/log and signed-zero preservation for sqrt.
- [x] Covered smallest subnormal and maximum finite positive operands for all three operators.
- [x] Added NaN/infinity and domain-error cases to the existing operand-preservation test matrix.
- [x] Asserted real result types, finite values, signed zero, and float64 results with boundary-aware tolerance.
- [x] Kept all cases in existing `vm/vm_test.go`; no new test file.
- [ ] Verify hosted CI on final main SHA and fix any failures.

## Conformance note
Tests focus on the currently implemented real-valued unary operators and do not claim full PLRM conformance for unrelated operators.
