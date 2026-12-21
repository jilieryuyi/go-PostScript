# Increment 1546 — repair exp underflow and NaN atomicity regressions

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Evidence: hosted Go CI run #3916 reported three VM failures in `go test -race ./...`.

## Work
- [x] Corrected the underflow fixture to `2 -2000 exp`, which underflows to zero.
- [x] Made operand-preservation assertions NaN-aware, accounting for IEEE-754 NaN inequality.
- [x] Added finite-input validation for binary numeric math operands; finite zero underflow remains accepted.
- [x] Normalized excess blank lines reported by the CI gofmt diff in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on the final main SHA, including tests, race detector, fuzzers, vet, and 100% lexer/parser coverage.

## CI evidence
- Run #3916: `exp positive base underflow to zero` failed because the test used `0.5 ^ -2000`, which overflows.
- Run #3916: NaN base/exponent atomicity checks falsely reported mutation because direct NaN equality is always false.
- Run #3916: gofmt reported excess blank lines in `vm/vm_test.go`.
