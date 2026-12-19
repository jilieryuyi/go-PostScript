# Increment 523 — Read-only put atomicity

## Goal
Close the remaining direct `put` coverage gap for read-only composite destinations, complementing existing extensive `putinterval` access tests.

## Checklist
- [x] Inspect array, string, and dictionary access enforcement.
- [x] Confirm `operatorPut` delegates writes to access-checking mutation methods.
- [x] Add one grouped regression test for read-only array, string, and dictionary destinations.
- [x] Assert failed `put` preserves all three operands and the underlying contents.
- [x] Keep tests in existing `vm/vm_test.go`; no new test file.
- [x] No production change.
- [ ] Run gofmt, `go test ./vm`, and `go test ./...`; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI Run 50416344310 and Runner Diagnostic Run 50416344220 failed; job records expose `steps=null`. Root cause unknown.

## Findings
- `Array.Put`, `String.Put`, and `Dictionary.Put` all reject non-`ReadWrite` access before changing contents.
- `operatorPut` only pops its container, key/index, and value after the mutation succeeds, so permission failures preserve the operand stack.
- Existing tests already cover `putinterval` read/write permission and failure atomicity. This increment fills the corresponding direct-`put` regression gap.

## Implementation
- Added `TestPutReadOnlyDestinationsPreserveOperandsAndContents` with array, string, and dictionary subtests.
- Source commit: `6e95b92f153664c298e8a33ca59c3947a4578882`.
- Local formatting and Go tests: not executed; no passing result is claimed.
- CI: Go CI Run 50416344310 and Runner Diagnostic Run 50416344220 both failed; job steps unavailable (`steps=null`). Root cause unknown; CI failure does not block progress.
