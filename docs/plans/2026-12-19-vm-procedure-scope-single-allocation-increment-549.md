# Increment 549 — procedure scope single-allocation scheduling

## Finding
The prior atomic implementation built a temporary pending slice and then copied it into the execution stack through `pushExecutionObjects`. It was atomic, but required an avoidable temporary allocation and copy.

## Change
- Preflight capacity for the complete procedure body plus marker.
- Extend the execution stack once.
- Store the marker at the lowest new slot, followed by the procedure body in reverse order, preserving LIFO execution order.
- Keep the existing grouped regression test in `vm/vm_test.go`; no additional test file.

## Validation
- Remote source and regression-test checks only.
- Local gofmt, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection.
- CI outcome checked after commit.

## Checklist
- [x] Retain whole-scope capacity preflight.
- [x] Commit marker and body in one append without a temporary pending slice.
- [x] Retain overflow atomicity and execution-order regression coverage.
- [ ] Run gofmt and Go tests.
- [ ] Record CI outcome.
