# Increment 1548 — sqrt, ln and log boundary semantics

- Branch: `main`
- Status: **PLANNED**
- Scope: unary numeric math operators `sqrt`, `ln`, and `log`.

## Work
- [ ] Cover positive and negative zero behavior, including signed-zero preservation for sqrt.
- [ ] Cover smallest subnormal and maximum finite positive operands.
- [ ] Cover NaN/infinity rejection and domain-error stack atomicity.
- [ ] Verify result types and exact/appropriate float64 results.
- [ ] Keep all cases in existing `vm/vm_test.go`; avoid new test files.
- [ ] Verify hosted CI and fix any failures.

## Conformance note
Tests focus on the currently implemented real-valued unary operators and do not claim full PLRM conformance for unrelated operators.
