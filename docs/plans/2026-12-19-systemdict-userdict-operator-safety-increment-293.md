# Increment 293 — systemdict/userdict operator dependency safety

## Goal
Make the `systemdict` and `userdict` VM operators reject incomplete execution contexts without panicking or mutating state, while preserving existing dictionary identity and initialization semantics.

## Audit
- `operatorSystemDict` dereferences the context and operand stack without nil checks.
- `operatorUserDict` has the same issue.
- Both operators already report an uninitialized dictionary, but this must remain a normal error path.
- Existing bootstrap tests cover successful lookup and initialization; the missing cases are nil context, missing operand stack, missing corresponding dictionary, and operand-stack overflow atomicity.

## Scope
- Validate the execution context and operand stack before inspecting dictionary metadata.
- Preserve the existing uninitialized-systemdict/userdict errors.
- Keep dictionary object identity unchanged; do not require a dictionary to remain on the dictionary stack because PostScript code can retain dictionary references after `end`.
- Add table-driven regression coverage to existing `vm/vm_test.go`; do not create another VM test file.
- Keep changes limited to these two operators and their direct tests.

## Checklist
- [x] Inspect current operators and existing bootstrap tests.
- [x] Archive this incremental plan before implementation.
- [ ] Harden `systemdict` and `userdict` dependency checks.
- [ ] Test nil context, missing operand stack, uninitialized dictionary, successful identity, and stack overflow preservation.
- [ ] Run gofmt and focused tests when a Go runner is available.
- [ ] Run `go test ./...` when a Go runner is available.
- [ ] Inspect CI workflow runs and record infrastructure outcomes.
- [ ] Update development plan, status, and log with completion and validation state.

## Validation policy
Never mark gofmt or tests as passed without execution evidence. CI initialization failures do not block the next increment.
