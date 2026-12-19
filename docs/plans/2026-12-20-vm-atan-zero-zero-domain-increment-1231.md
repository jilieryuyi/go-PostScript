# Increment 1231 — PostScript atan zero/zero domain

Date: 2026-12-20
Branch: `main`

## Goal
Make `atan` reject the undefined input pair `0 0`, matching Adobe PostScript Language Reference. Either numerator or denominator may be zero, but not both; `0 0 atan` must report an undefined-result error.

## Implementation
- [x] Rejects `atan` when both converted numeric operands compare equal to zero, including negative floating-point zero.
- [x] Validation occurs before stack mutation; both operands remain on the stack on failure.
- [x] Added integer-zero/integer-zero and real-negative-zero/integer-zero error cases.
- [x] Added negative vertical-axis result coverage (270 degrees); existing tests cover other axes and quadrants.
- [x] All tests remain grouped in existing `vm/vm_test.go`; no new test file.

## Validation
- [x] Source and tests committed directly to `main`.
- [x] Expanded all compact inline test conditionals identified during gofmt audit in the shared `vm/vm_test.go` file (commit `61e696f7cefe4db296aedb2dcd461cc6a50da0d2`).
- [ ] Verify gofmt, full tests, exact Lexer/Parser 100.0% statement coverage, race, fuzz targets, and vet through CI.

## CI context
CI #3335 was superseded by subsequent commits before execution. Latest run is being reconciled against the current main source SHA; no runtime validation is inferred.

## Status
Implementation and grouped regression tests are committed. CI #3338 is queued for current source; no test-pass claim is made.
