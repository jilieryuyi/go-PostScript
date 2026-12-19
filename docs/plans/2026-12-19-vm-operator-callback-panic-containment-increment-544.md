# Increment 544 — operator callback panic containment

## Goal
Contain panics raised by registered operator callbacks at the VM dispatch boundary and return a contextual execution error instead of allowing a panic to unwind into the embedding application.

## Audit finding
- OperatorRegistry.Register accepts arbitrary Go callbacks, including host/application extensions.
- OperatorRegistry.Execute previously invoked the callback directly after charging one execution step.
- A callback panic therefore escaped the VM API and could terminate an embedding process or bypass its normal error handling.

## Implementation
- Changed OperatorRegistry.Execute to use a named error result and a narrowly scoped deferred recovery around callback execution.
- Convert a recovered panic into an error identifying the operator name and panic value.
- Preserve existing validation and budget behavior: invalid registry/context/stack and unknown operator checks still happen before Tick; a callback that panics consumes exactly one execution step, like any attempted callback.
- Add TestOperatorRegistryConvertsCallbackPanicToExecutionError to the existing vm/vm_test.go.
- The regression test checks contextual error reporting, one charged step, and preservation of the operand stack when the callback panics before mutating it.
- No separate test file is added.

## Scope and limitation
- Recovery prevents panic propagation; it cannot roll back arbitrary side effects a callback performed before panicking. Registered callbacks remain responsible for validating inputs and making their own mutations atomic.

## Validation
- Source-level inspection completed.
- gofmt, go test ./vm, and go test ./... have not been executed through the current GitHub connection; no local pass is claimed.
- CI outcome will be recorded after the main-branch commit. CI failures without logs do not block the next independent increment.

## Checklist
- [x] Audit callback invocation boundary.
- [x] Convert callback panics into contextual errors.
- [x] Add colocated regression coverage.
- [x] Preserve execution-step accounting.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.
