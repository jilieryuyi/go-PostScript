# Increment 500 — putinterval type errors and stack preservation

## Goal
Verify source/destination type validation for putinterval and ensure type errors preserve operands and destination state.

## Scope
- Array destination with String, Integer, and Boolean sources.
- String destination with Array, Integer, and Boolean sources.
- Unsupported destination kinds with otherwise valid Array/String sources.
- Non-integer start operand for both supported destination kinds.
- Assert failure and exact operand stack preservation; assert mutable destinations remain unchanged.
- Reuse vm/vm_test.go only.

## Checklist
- [x] Inspect runtimeArray/runtimeString dispatch and existing failure assertions.
- [x] Add source/destination mismatch matrix.
- [x] Add invalid start-type matrix.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [x] Inspect CI and record outcome.

## Validation policy
No type error may consume operands or partially mutate the destination. Do not claim tests passed without execution evidence. CI failures do not block follow-up work.

## CI follow-up
- Go CI Run `50411581525` and Runner Diagnostic Run `50411581561` both failed for test commit `b48fc82e55be144359927e344c88adafdcc6eff7`.
- Both jobs returned `steps=null`; both log downloads returned `BlobNotFound`. Root cause is unavailable.
- Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed; no pass is claimed.
