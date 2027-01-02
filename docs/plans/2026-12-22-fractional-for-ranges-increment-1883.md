# Increment 1883 — fractional and mixed-numeric for ranges

## Goal
Exercise PostScript `for` iteration with real values and mixed integer/real operands, complementing existing integer-only positive/negative range coverage.

## Scope
- Add one table-driven regression to the existing `vm/vm_test.go`.
- Cover fractional positive and negative increments, inclusive endpoints, and integer/real type mixing.
- Assert emitted iteration values numerically and preserve the existing test-file grouping.
- No production change unless the regression exposes a defect.

## Validation
- [ ] gofmt
- [ ] Focused test: `go test ./vm -run TestForOperatorFractionalAndMixedNumericRanges`
- [ ] Full `go test ./...`
- [ ] Race, configured Fuzz, Vet, Lexer/Parser 100% coverage gates
- [x] Hosted CI run `50868952888` created for test commit `b18fc49c`; current state: queued (no conclusion yet).

## Progress
- [x] Regression added to existing VM test file.
- [x] Test commit: `b18fc49c8bc0cb5e1c0e3a54a193e4a530d270f3`.
- [ ] Local execution and hosted CI validation pending.
