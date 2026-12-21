# Increment 1546 — repair exp underflow and NaN atomicity regressions

- Branch: `main`
- Status: **PLANNED**
- Evidence: hosted Go CI run #3916 reported three VM failures in `go test -race ./...`.

## Work
- [ ] Correct the underflow fixture: use a positive base greater than one with a sufficiently negative exponent (for example, `2 -2000 exp`) so the mathematical result underflows to zero rather than overflows.
- [ ] Make NaN operand atomicity assertions NaN-aware; IEEE-754 NaN is unequal to itself.
- [ ] Preserve finite-result validation and verify zero underflow is accepted as a valid finite result.
- [ ] Remove all extra blank lines reported by the CI gofmt diff in existing `vm/vm_test.go`.
- [ ] Re-run hosted CI and verify tests, race detector, fuzzers, vet, and 100% lexer/parser coverage.

## CI evidence
- Run #3916: `exp positive base underflow to zero` failed because the test used `0.5 ^ -2000`, which overflows.
- Run #3916: NaN base/exponent atomicity checks falsely reported mutation because direct NaN equality is always false.
- Run #3916: gofmt reported excess blank lines in `vm/vm_test.go`.
