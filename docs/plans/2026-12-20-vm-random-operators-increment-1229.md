# Increment 1229 — PostScript VM random operators

Date: 2026-12-20  
Branch: `main`

## Goal
Add the standard PostScript `rand`, `srand`, and `rrand` operators with interpreter-local deterministic pseudo-random state and safe operand-stack behavior.

## Design
- Random state belongs to each `ExecutionContext`, never a process-global source, so separate interpreters cannot affect one another.
- Use a documented 31-bit generator with a deterministic initial state; `srand` resets it and `rrand` exposes the current state.
- `rand` advances the generator and pushes a non-negative integer in the 31-bit range.
- Validate integer operands and stack capacity before changing either random state or operand stack.
- Keep all regression tests in `vm/vm_test.go`; do not create a separate random test file.

## Tasks
- [ ] Add random state to `ExecutionContext` and initialize it deterministically.
- [ ] Implement/register `rand`, `srand`, and `rrand`; update the expected standard operator count and required-name checks.
- [ ] Test repeatability after reseeding, state isolation between contexts, returned value range, seed type errors, underflow, and full-stack atomicity.
- [ ] Verify formatting, full tests, exact 100.0% Lexer/Parser statement coverage, race, all fuzz targets, and vet through CI.
- [ ] Fix any reproducible defects without weakening quality gates.

## Status
Plan archived before source changes. CI #3329 from the prior increment remains pending with no runner steps; no runtime validation claim is carried forward.
