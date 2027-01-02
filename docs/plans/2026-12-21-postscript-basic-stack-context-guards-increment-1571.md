# Increment 1571 — basic stack operator context safety

## Finding
The basic dup, exch, pop, and count operators, plus maxlength, dereferenced OperandStack without first validating the execution context.

## Change
- Add consistent nil-context and missing-stack guards to all five operators.
- Add table-driven regression cases to the existing vm/vm_test.go.
- Preserve normal PostScript stack and dictionary introspection behavior.

## Acceptance
- [x] Guards and regression tests added.
- [ ] Hosted formatting and full CI validation.
