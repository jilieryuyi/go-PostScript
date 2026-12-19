# Increment 550 — exec procedure capacity regression

## Finding
The interpreter and control-scope suite covers many stack boundaries, but the direct `exec` procedure-expansion boundary needs an explicit paired regression: overflow must preserve the operand procedure, while exact capacity must schedule all procedure members in source order.

## Change
- Add `TestExecProcedureExpansionCapacityBoundary` to the existing `vm/vm_test.go`.
- Cover execution-stack overflow without consuming the procedure operand or leaving partial execution work.
- Cover exact-capacity scheduling and source-order popping.
- No new test file and no production behavior change.

## Validation
- Remote source, test, and plan checks only.
- Local gofmt, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection.
- CI outcome checked after commit.

## Checklist
- [x] Add exec overflow operand-preservation regression.
- [x] Add exact-capacity source-order regression.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.
