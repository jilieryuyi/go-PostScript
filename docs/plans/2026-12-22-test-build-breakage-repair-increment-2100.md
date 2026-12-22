# Increment 2100 — Repair test build breakage

## Goal
Restore test source compilation for the reported `go test ./... -count=1 -v -timeout 10s` failures.

## Scope
- Remove the stray unmatched token in `object/object_test.go`.
- Remove the duplicated `All()` recovery block causing short-variable redeclarations in `lexer/lexer_test.go`, retaining the extended-length error assertions.
- Update stale three-result assignments from `OperandStack.Pop()` to its current two-result API in `vm/vm_test.go`.
- Inspect for further identical stale call patterns and repair only confirmed compile issues.

## Acceptance
- [ ] Archive plan before edits.
- [ ] Fix all user-reported compile errors.
- [ ] Run gofmt and focused/full tests where execution is available.
- [ ] Update development plan, status, and log.
- [ ] Ignore hosted CI results per user instruction.

## Status
Planned; implementation pending.
