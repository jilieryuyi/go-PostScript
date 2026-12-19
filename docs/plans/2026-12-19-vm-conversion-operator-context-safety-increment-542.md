# Increment 542 — conversion operator context safety

## Goal
Audit cvi/cvr/cvn conversion boundaries and make conversion operators consistently safe for missing execution state.

## Finding
- cvi and cvr validate a nil execution context and nil operand stack before access.
- cvn dereferences c.OperandStack without either guard, so direct invocation with a nil context or stack panics instead of returning a VM error.
- Numeric conversion range handling and decimal parsing have dedicated coverage from prior increments; this increment focuses on the concrete context-safety defect and regression coverage.

## Checklist
- [ ] Add the same nil-context and nil-stack validation to cvn.
- [ ] Test cvn nil context and nil operand stack return errors without panic.
- [ ] Test cvi/cvr/cvn conversion failures preserve their operands.
- [ ] Keep tests grouped in vm/vm_test.go.
- [ ] Record CI and validation state.
