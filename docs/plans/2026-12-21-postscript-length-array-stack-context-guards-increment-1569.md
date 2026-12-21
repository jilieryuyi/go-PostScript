# Increment 1569 — length/aload/astore context safety

## Finding
The length, aload, and astore operators dereferenced the execution context's operand stack without validating the context. Direct invocation with nil or incomplete contexts could panic.

## Change
- Add explicit context and operand-stack guards to all three operators.
- Keep regression cases consolidated in vm/vm_test.go.
- Do not change valid-context semantics or add a new test file.

## Acceptance
- [x] Add guards and paired direct-call tests.
- [ ] Hosted gofmt and full CI validation.
