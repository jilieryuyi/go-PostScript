# Increment 498 — putinterval empty, self-reference, and capacity boundaries

## Goal
Complete the next putinterval edge-case matrix for empty composites, identical source/destination references, and inline Array slices with intentionally different capacities.

## Scope
- Empty Array and String sources at offset zero and at the destination end.
- Empty Array and String destinations with empty sources.
- Same managed Array/String object used as both source and destination at offset zero.
- Inline Array overlapping slices with constrained/different capacities.
- Assert exact resulting storage and operand stack consumption.
- Reuse vm/vm_test.go; do not add test files.

## Checklist
- [x] Inspect current putinterval range checks, source snapshots, and slice capacity behavior.
- [x] Add empty composite and same-reference tests.
- [x] Add capacity-constrained inline Array overlap test.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [x] Inspect CI and record observed outcome.

## CI follow-up
- Go CI Run `50411215547` and Runner Diagnostic Run `50411215587` both failed for test commit `be10f355`.
- Both jobs returned `steps=null`; both log downloads returned `BlobNotFound`. The underlying failure cause is unavailable.
- Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed; no test pass is claimed.

## Validation policy
Empty intervals at valid offsets are successful no-ops. Same-reference offset-zero copies are successful no-ops. Tests must distinguish these valid cases from out-of-range non-empty intervals. No test pass is claimed without execution evidence.

## Test organization
All cases remain in vm/vm_test.go.
