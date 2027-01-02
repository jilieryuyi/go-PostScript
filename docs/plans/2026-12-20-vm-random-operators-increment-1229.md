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

## Completed
- [x] Added deterministic context-local PRNG state to `ExecutionContext` (initial state 1).
- [x] Implemented and registered `rand`, `srand`, and `rrand`; standard operator count and required-name assertions updated from 90 to 93.
- [x] `rand` advances a 31-bit LCG and does not mutate state if the operand stack is full.
- [x] `srand` accepts integer seeds and normalizes signed values into the 31-bit range; invalid operands leave stack and state unchanged.
- [x] `rrand` returns current state without advancing it.
- [x] Added tests for reseed reproducibility, context isolation, range/type, invalid seed, underflow, negative seed normalization, and stack overflow.
- [x] All VM tests remain grouped in existing `vm/vm_test.go`; no new test files.

## Validation
- [x] Source and tests committed directly to `main`.
- [x] Push-triggered Go CI #3332 observed for current test commit `6aad957c00879aa818bb8a689aa5837980692d62`.
- [x] CI #3335 later exposed gofmt violations in compact inline conditionals in the new grouped tests; these were expanded in `vm/vm_test.go` by commit `61e696f7cefe4db296aedb2dcd461cc6a50da0d2`.
- [ ] Obtain current-HEAD runner validation for gofmt/full tests.
- [ ] Verify exact 100.0% Lexer/Parser coverage, race, all fuzz targets, and vet.
- [ ] Fix reproducible CI failures without weakening quality gates.

## Status
Implementation and consolidated regression tests are committed. CI #3332 is queued; runtime validation remains pending and no test-pass claim is made.
