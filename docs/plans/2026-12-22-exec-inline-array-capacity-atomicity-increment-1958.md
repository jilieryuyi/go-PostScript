# Increment 1958 — Explicit exec inline-array capacity atomicity

## Scope
Verify explicit `exec` on parser-style inline arrays reserves execution capacity atomically and does not consume the operand on overflow.

## Changes
- Cover an inline array whose expansion exactly fits the available execution-stack capacity.
- Cover an inline array whose expansion exceeds the remaining capacity while later program work is pending.
- Verify overflow leaves the array operand intact and Execute cleanup clears pending execution work and restores the caller execution-stack attachment.
- Keep both related cases together in the existing `vm/vm_test.go`.

## Acceptance / progress
- [x] Audit `operatorExec` and `scheduleExecObject` capacity reservation and operand-pop ordering.
- [x] Add exact-capacity success coverage.
- [x] Add insufficient-capacity failure-atomicity coverage.
- [x] Consolidate cases in `vm/vm_test.go`.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, and 100% Lexer/Parser coverage gates.
- [ ] Hosted Go CI acceptance; inspect and repair failures.

## Status
Regression tests committed to `main`; formatting and execution validation remain pending. Local Go test execution is not claimed.
