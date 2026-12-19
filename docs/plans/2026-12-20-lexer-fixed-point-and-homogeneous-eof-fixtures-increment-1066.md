# Increment 1066 — Fixed-point and homogeneous-array Lexer fixtures

## Objective
Repair stale boundary-test fixtures identified by the archived Go CI #3155 race diagnostics. `Lexer.All()` appends EOF; fixed-point 32-bit payloads require four bytes after the representation byte.

## Scope
- Correct the two 32-bit big-endian fixed-point payloads in `TestLexBinaryFixedPointRepresentationBoundaries` to contain four bytes.
- Update the fixed-point and homogeneous-array boundary assertions to account for the terminal EOF token.
- Update the zero-length homogeneous-array/trailing-token assertion to account for both the trailing integer and EOF.
- Keep all tests in the existing `lexer/lexer_test.go`; no production changes or new test files.

## Acceptance criteria
- [ ] Every fixed-point boundary fixture contains the declared payload width and asserts token plus EOF.
- [ ] Every homogeneous-array boundary fixture asserts array token plus EOF.
- [ ] Zero-length array test asserts array, trailing integer, EOF.
- [ ] Focused/full Lexer tests pass in CI; unrelated BOS failures remain tracked.
- [ ] Plan, status, and log are incrementally updated.
