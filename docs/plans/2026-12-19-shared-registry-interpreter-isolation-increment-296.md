# Increment 296 — shared registry and interpreter state isolation

## Goal
Verify that multiple interpreters may reuse one operator registry while keeping all mutable execution state and PostScript dictionaries isolated per ExecutionContext.

## Audit
- `Interpreter` stores the supplied registry by reference, while each instance owns a newly allocated execution stack.
- `NewInterpreter` initializes systemdict/userdict on the supplied context; the mutable dictionaries belong to the context, not the shared registry.
- Existing tests cover independent ExecutionContext stacks and single-interpreter reuse, but do not directly exercise two interpreters sharing one registry.

## Scope
- Add one focused regression in existing `vm/vm_test.go` that creates two interpreters over one registry and two contexts.
- Verify each interpreter has a distinct execution stack and each context has distinct systemdict/userdict objects.
- Define the same name to different values in each context and prove lookup/shadowing does not leak across interpreters.
- Execute a shared built-in through both interpreters and verify each writes only to its own operand stack.
- No production change unless the new regression exposes a concrete isolation defect; do not add synchronization guarantees that the API does not currently promise.

## Checklist
- [x] Inspect Interpreter, Execute, ExecutionContext, and existing lifecycle tests.
- [x] Archive this incremental plan before implementation.
- [ ] Add shared-registry/two-context isolation regression to existing `vm/vm_test.go`.
- [ ] Run gofmt, focused test, and `go test ./...` when an executable Go runner is available.
- [ ] Inspect CI workflow outcomes.
- [ ] Update development plan, status, and log.

## Validation policy
Tests must not be described as passing unless executed. A missing or failed CI runner does not block subsequent development.
