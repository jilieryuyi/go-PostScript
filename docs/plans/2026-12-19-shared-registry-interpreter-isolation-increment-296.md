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
- [x] Add shared-registry/two-context isolation regression to existing `vm/vm_test.go`.
- [ ] Run gofmt, focused test, and `go test ./...` when an executable Go runner is available.
- [x] Inspect push workflows: Go CI and Runner Diagnostic both failed; job log downloads returned 404, so the failure cause remains undetermined.
- [x] Update development plan, status, and log.

## Validation policy
Tests must not be described as passing unless executed. A missing or failed CI runner does not block subsequent development.


## Implementation record
- Added `TestInterpretersSharingRegistryKeepExecutionStateIsolated` to existing `vm/vm_test.go`.
- The regression constructs two interpreters over one shared registry and distinct execution contexts, verifies separate execution stacks and separate systemdict/userdict identities, then defines the same name to different values and proves each interpreter resolves only its own definition.
- Both interpreters subsequently execute local lookup plus arithmetic; each result is checked against its own operand stack, and execution-stack/context attachment cleanup is verified.
- No production changes were needed; the audited ownership model already isolates mutable dictionaries and stacks by ExecutionContext/Interpreter.
- Test commit: `3b7c80a2bc5747ecf2387f1d448d337ec176fb9e`.

## Validation record
- gofmt, focused test, and `go test ./...` have not been executed; no passing result is claimed.
- Go CI and Runner Diagnostic push workflows both failed; their job log downloads returned 404, so no root cause is inferred.
