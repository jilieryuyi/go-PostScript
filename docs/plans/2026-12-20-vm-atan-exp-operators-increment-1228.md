# Increment 1228 — PostScript VM atan and exp operators

Date: 2026-12-20  
Branch: `main`

## Goal
Implement standard PostScript numeric operators `atan` and `exp` with stack-atomic validation and consolidated regression coverage.

## Completed
- [x] Registered `atan` and `exp` in the standard operator registry; expected standard operator count updated from 88 to 90.
- [x] Implemented `atan` for integer/real operands using PostScript operand order `num den atan`, returning degrees normalized to [0, 360).
- [x] Implemented `exp` for integer/real operands as base raised to exponent.
- [x] Both operators validate operand kinds, finite inputs, and finite results before consuming operands.
- [x] Added success cases for four quadrants, axis, mixed numeric types, integer/fractional/negative powers, negative base integer power, and 0^0.
- [x] Added error cases for nonnumeric input, invalid negative-base fractional power, zero to negative power, overflow, non-finite input, and insufficient operands.
- [x] Kept all VM regression tests in the existing `vm/vm_test.go`; no new test files.

## Validation
- [x] Changes committed directly to `main`.
- [x] Push-triggered Go CI run #3328 observed for the test commit `8f901bbf9e9ed32d0346714dee0196810211e4c4`.
- [ ] Obtain run #3328 job allocation and verify gofmt/full tests.
- [ ] Verify exact 100.0% Lexer and Parser statement coverage, race, three fuzz targets, and vet.
- [ ] Fix any reproducible failures without relaxing test or coverage gates.

## Status
Implementation and consolidated regression cases are committed. Runtime validation is pending; no test-pass or coverage-pass claim is made.
