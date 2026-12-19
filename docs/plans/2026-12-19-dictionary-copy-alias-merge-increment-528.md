# Increment 528 — dictionary copy aliasing and merge boundaries

## Goal
Close remaining dictionary `copy` edge cases at the VM boundary: source and destination aliases referring to the same dictionary, full-capacity destinations whose source keys all replace existing entries, deterministic insertion order, and failure atomicity at the exact capacity boundary.

## Inspection findings
- `operatorCopy` dispatches dictionary copies to `Dictionary.CopyFrom` and only consumes operands after a successful call.
- `Dictionary.CopyFrom` checks destination writability and source readability before its self-copy no-op; otherwise it builds a candidate merged entry slice and commits only after capacity validation.
- Existing VM tests already cover the full access permission matrix, nested reference identity, and a capacity-overflow failure. This increment focuses on self-aliasing and exact-capacity merge behavior rather than duplicating those tests.

## Checklist
- [ ] Test `copy` when source and destination are two operands referencing the same dictionary; assert no mutation, stable entry order, and the expected single destination result.
- [ ] Test a full destination where every source key overlaps an existing key; assert copy succeeds without requiring extra capacity and preserves destination insertion order.
- [ ] Test a full destination where one source key is new; assert failure preserves entries, order, and exact operand references/order.
- [ ] Verify a successful merge replaces overlapping values while retaining destination-only entries and appending no new keys when all keys overlap.
- [ ] Keep tests in existing `vm/vm_test.go`; do not create new test files.
- [ ] Run gofmt, targeted VM tests, and full Go tests if an executable Go environment is available; do not claim unrun tests passed.
- [ ] Check CI and record actual status; CI failures do not block later increments.
- [ ] Update development plan index, status, and log.

## Validation policy
Only commands actually executed may be marked passed. Record unavailable local execution and CI diagnostics explicitly; neither blocks continued development.
