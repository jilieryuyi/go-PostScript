# Increment 292 — dictionary lookup operator dependency safety

## Goal
Make the public VM dictionary lookup operators `load` and `where` return deterministic errors for incomplete execution contexts instead of panicking, while preserving operands and dictionary state on all validation failures.

## Audit
- `operatorLoad` dereferences the execution context and operand stack without checking either dependency.
- `operatorWhere` has the same unchecked context/operand-stack access.
- Both operators rely on dictionary-stack lookup helpers for malformed-entry validation, but neither currently defines a clear error contract for a missing dictionary stack.
- The recent Increment 291 integration covers successful lookup/shadowing, not malformed execution-context dependencies.

## Scope
- Add explicit nil/incomplete-context checks to `operatorLoad` and `operatorWhere`.
- Validate dictionary-stack availability before reading or consuming operands.
- Preserve the operand stack when dependencies or dictionary entries are invalid.
- Add focused table-driven regression coverage in the existing `vm/vm_test.go`; do not create another VM test file.
- Keep the change limited to dictionary lookup operators; do not broaden into unrelated operators.

## Checklist
- [x] Inspect current lookup implementations and existing integration coverage.
- [x] Archive this incremental plan before implementation.
- [ ] Harden `load` and `where` dependency validation.
- [ ] Add nil-context, missing-stack, malformed-dictionary-stack, and operand-preservation tests.
- [ ] Run gofmt and focused lookup tests when a Go runner is available.
- [ ] Run `go test ./...` when a Go runner is available.
- [ ] Inspect CI job steps and record infrastructure failures without blocking the next increment.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md` with observed completion and validation state.

## Validation policy
Do not mark formatting or tests as passed without execution evidence. Empty CI steps/logs are infrastructure failures, not evidence of a code failure and not a reason to stop development.
