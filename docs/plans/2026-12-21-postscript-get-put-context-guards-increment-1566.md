# Increment 1566 — get/put incomplete-context safety

## Finding
The known and undef operators validate that the execution context and operand stack exist before peeking. get and put previously dereferenced the context directly, so malformed direct invocations could panic.

## Change
- Add the same defensive context/operand-stack validation to operatorGet and operatorPut.
- Cover nil contexts and missing operand stacks for both operators in the existing vm/vm_test.go.
- Keep related VM operator tests consolidated; do not add a new test file.

## Acceptance
- [x] Implement guards and regression cases.
- [ ] Hosted gofmt and complete CI validation.
