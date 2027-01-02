# Increment 542 — conversion operator context safety

## Goal
Audit cvi/cvr/cvn conversion boundaries and make conversion operators consistently safe for missing execution state.

## Finding
- cvi and cvr validate a nil execution context and nil operand stack before access.
- cvn dereferences c.OperandStack without either guard, so direct invocation with a nil context or stack panics instead of returning a VM error.
- Numeric conversion range handling and decimal parsing have dedicated coverage from prior increments; this increment focuses on the concrete context-safety defect and regression coverage.

## Implementation record
- Added an early nil execution context / nil operand stack guard to `operatorCvn`, matching `cvi` and `cvr`.
- Added direct nil-state regression tests and a conversion-failure stack-preservation test.
- All tests remain grouped in `vm/vm_test.go`.
- Local gofmt and Go tests have not been executed through this GitHub connection.

## CI record
- Go CI Run `50421433849` is queued for test commit `b0a833145d`.
- Runner Diagnostic Run `50421433855` is queued for the same commit. A preceding run for the implementation commit was cancelled; the earlier runner diagnostic was still in progress at inspection time.
- No actual Go test output is available; no CI pass is claimed.

## Checklist
- [x] Add the same nil-context and nil-stack validation to cvn.
- [x] Test cvn nil context and nil operand stack return errors without panic.
- [x] Test cvi/cvr/cvn conversion failures preserve their operands.
- [x] Keep tests grouped in vm/vm_test.go.
- [ ] Record CI and validation state.
