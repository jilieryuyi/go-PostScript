# Increment 1547 — atan scale extremes and exp finite-range boundaries

- Branch: `main`
- Status: **PLANNED**
- Scope: PostScript binary numeric operators `atan` and `exp`.

## Work
- [ ] Verify `atan` quadrant and axis results at extreme finite magnitudes and for subnormal inputs.
- [ ] Verify `atan` scale invariance for very large and very small finite operand pairs, with tolerance appropriate to float64.
- [ ] Cover `exp` overflow, underflow, negative-base integer exponents, and fractional negative-base domain errors.
- [ ] Assert all failed operations preserve both original operands and stack depth.
- [ ] Keep tests in existing `vm/vm_test.go`; no new test file.
- [ ] Verify hosted CI on latest main; address failures and continue.

## Conformance note
This increment strengthens numeric boundary regression coverage; it does not claim complete PLRM conformance for all numeric operators.
