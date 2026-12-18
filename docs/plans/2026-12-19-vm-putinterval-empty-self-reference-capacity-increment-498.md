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
- [ ] Add empty composite and same-reference tests.
- [ ] Add capacity-constrained inline Array overlap test.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [ ] Inspect CI and record observed outcome.

## Validation policy
Empty intervals at valid offsets are successful no-ops. Same-reference offset-zero copies are successful no-ops. Tests must distinguish these valid cases from out-of-range non-empty intervals. No test pass is claimed without execution evidence.

## Test organization
All cases remain in vm/vm_test.go.
