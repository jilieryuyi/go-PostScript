# Increment 1544 — integer rounding identity and signed-boundary matrix

- Branch: `main`
- Status: **PLANNED**
- Scope: PostScript LanguageLevel 1 `ceiling`, `floor`, `round`, and `truncate` with integer operands.

## Work
- [ ] Verify that each operator leaves integer operands unchanged, including `math.MinInt64`, `math.MaxInt64`, negative values, zero, and positive values.
- [ ] Assert integer result type/value and exactly one operand remains on the stack.
- [ ] Keep the matrix in existing `vm/vm_test.go`; do not add a test file.
- [ ] Run focused/full tests where available and verify hosted CI on the final `main` SHA; diagnose and repair CI failures without stopping subsequent work.

## Conformance note
This increment covers integer-operand identity and signed boundaries only; it does not claim complete rounding-operator conformance.
