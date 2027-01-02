# Increment 1545 — finite floating-point extremes and subnormal rounding

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: PostScript `ceiling`, `floor`, `round`, and `truncate` for finite real operands.

## Work
- [x] Added positive/negative maximum finite float and adjacent finite-value cases for all four operators.
- [x] Added positive/negative smallest-subnormal cases, including signed-zero result assertions.
- [x] Asserted real result type, exact value and zero sign bit, and one-item operand stack.
- [x] Kept all 24 cases in existing `vm/vm_test.go`; no new test file.
- [ ] Hosted CI acceptance on final source SHA pending; earlier run #3916 reported gofmt and race-detector failures, so rerun and diagnose against current main.

## Conformance note
The increment tests finite floating-point range and underflow-adjacent behavior. It does not claim full PLRM numeric conformance.
