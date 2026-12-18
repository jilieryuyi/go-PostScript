# Increment 499 — putinterval invalid ranges and failure atomicity

## Goal
Lock down invalid-index behavior and verify rejected operations preserve both destination storage and all three operands.

## Scope
- Negative start for Array and String.
- Empty source at an offset beyond destination length (must still reject).
- Non-empty source at the exact end and beyond the end.
- MaxInt64 start with a non-empty source to exercise overflow-safe bounds checks.
- Verify destination remains unchanged and operand stack remains intact on every error.
- Reuse vm/vm_test.go; no new test files.

## Checklist
- [x] Inspect putinterval range validation and existing failure helpers.
- [x] Add Array and String invalid-range matrix.
- [x] Add shared failure assertion helper.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [x] Inspect CI and record observed outcome.

## Validation policy
A failed operation must not consume operands or mutate destination storage. CI failure does not block subsequent development; do not infer root cause from missing logs.

## CI follow-up
- Go CI Run `50411390708` and Runner Diagnostic Run `50411390713` both failed for test commit `a00eec1376e763076cc2e1956447b76f8c74aa15`.
- Both jobs returned `steps=null`; both log downloads returned `BlobNotFound`. The underlying failure cause is unavailable.
- Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed; no test pass is claimed.
