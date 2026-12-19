# Increment 588 — stop crossing Repeat to nearest Stopped scope

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing interleaved Loop/Repeat/Stopped tests and identify an uncovered control-scope ordering.
- [ ] Add a regression in existing `vm/vm_test.go` where `stop` executes inside a Repeat nested in an outer Stopped scope.
- [ ] Verify stop terminates the nearest Stopped scope, also discarding intervening Repeat work and iterations.
- [ ] Verify the Stopped boolean result, preserved operand side effects, following outer program execution, and empty execution stack.
- [ ] Keep tests grouped in `vm/vm_test.go`; make production changes only if the regression exposes a defect.
- [ ] Run formatting/tests only if an executable Go environment is available; do not claim unrun tests passed.
- [ ] Record CI status and diagnostic availability; CI failure does not block development.
