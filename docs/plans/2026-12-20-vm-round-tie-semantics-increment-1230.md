# Increment 1230 — PostScript round tie semantics

Date: 2026-12-20
Branch: `main`

## Goal
Correct `round` for real operands to match Adobe PostScript Language Reference: when a value is equally close to two integers, return the greater integer. In particular, `-6.5 round` returns `-6.0`.

## Implementation
- [x] Replaced Go's away-from-zero rounding with a PostScript-compatible split using `math.Modf`: exact ties resolve toward the greater integer.
- [x] Avoided `floor(n + 0.5)` because floating-point addition can misround adjacent representable values around half boundaries.
- [x] Added positive/negative ties, adjacent representable values on both sides of ±0.5, negative half, large exact integer, and integer-type preservation tests in existing `vm/vm_test.go`.
- [x] Existing non-finite input rejection and stack-preservation behavior remains unchanged.
- [x] No new test files were added.

## Validation
- [x] Source and regression tests committed directly to `main`.
- [x] Go CI #3335 observed for latest source commit `11af5b7a5d0b8ff0b1a932bcac2fed524672a7ec`.
- [ ] Verify gofmt, full tests, exact Lexer/Parser 100.0% statement coverage, race, fuzz targets, and vet through a runner.
- [ ] Fix reproducible defects without weakening quality gates.

## CI context
Go CI #3332 (run `50556292873`) was cancelled before execution. Subsequent runs #3333 and #3334 were also cancelled before steps ran. Latest Go CI #3335 (run `50556459351`) is queued with job `155996855758`; no validation result is inferred.

## Status
Implementation and grouped tests are committed. Hosted runtime validation is pending.
