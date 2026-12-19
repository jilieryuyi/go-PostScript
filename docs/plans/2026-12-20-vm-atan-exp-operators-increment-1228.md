# Increment 1228 — PostScript VM atan and exp operators

Date: 2026-12-20  
Branch: `main`

## Goal
Implement the standard PostScript numeric operators `atan` and `exp` in the VM, with stack-atomic validation and consolidated regression coverage.

## Implementation plan
- [ ] Register `atan` and `exp` in the standard operator registry and update the registry count/required-name assertions.
- [ ] Implement `atan` for integer/real operands, interpreting the top operand as denominator and the next operand as numerator; return degrees normalized to [0, 360).
- [ ] Implement `exp` for integer/real operands as base raised to exponent; reject non-finite results and invalid domains without consuming operands.
- [ ] Add table-driven success cases, mixed numeric cases, quadrant/axis cases, and error/stack-preservation cases to the existing `vm/vm_test.go`.
- [ ] Keep all VM tests in the existing consolidated test file; do not add a new test file.
- [ ] Review formatting and source/test diffs; obtain CI results and repair reproducible failures.
- [ ] Verify `go test ./...`, race, fuzz, vet, and exact 100.0% Lexer/Parser statement coverage before marking validation complete.

## Semantics and safety
- `atan` follows PostScript operand order `num den atan`, returns degrees in [0, 360), and always returns a real object.
- `exp` follows `base exponent exp`, and always returns a real object.
- Both operators validate all operands and computed results before mutating the operand stack.
- NaN, infinity, division-quadrant ambiguities beyond the defined atan(0,0) behavior, and invalid/overflowing exponentiation are handled deterministically as documented by tests.

## Status
Implementation not yet committed at plan creation. CI validation is pending; no test-pass claim is made.
