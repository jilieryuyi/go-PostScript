# Increment 1568 — interval operator incomplete-context safety

## Finding
The getinterval and putinterval implementations dereferenced the execution context before checking that the context and operand stack existed. Direct invocation with incomplete contexts could panic.

## Change
- Add explicit nil-context and missing-operand-stack guards to both operators.
- Keep the tests together in vm/vm_test.go.
- Preserve all valid-context interval semantics.

## Acceptance
- [x] Add guards and paired regression tests.
- [ ] Hosted gofmt and full CI validation.
