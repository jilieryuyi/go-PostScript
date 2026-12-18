# Increment 290 — dictionary operator access and failure atomicity

## Goal
Verify and harden dictionary access behavior across VM get/put/undef/copy operators, with explicit stack and dictionary state preservation on errors.

## Audit findings
- Dictionary Get rejects ExecuteOnly/NoAccess; Put/Delete require ReadWrite.
- VM get/put/undef delegate to the dictionary API before consuming operands, so ordinary dictionary errors should preserve the operand stack.
- Dictionary copy delegates to CopyFrom, which preflights access and capacity before mutating.
- Existing tests cover selected access failures but do not comprehensively exercise VM put/get/undef/copy error paths and successful deletion/reuse.

## Scope
- Add table-driven VM tests for get/put/undef access-denied and malformed-key/capacity failures, checking operands and dictionary snapshots.
- Add successful undef + put capacity-reuse test.
- Add dictionary copy source/destination access mode matrix, verifying no partial mutation and operands preserved on failure.
- Add CopyFrom self-copy and insertion-order/replacement semantics tests at object layer.
- Keep tests in object/object_test.go and vm/vm_test.go.
- Archive plan, status, and log.

## Checklist
- [x] Audit dictionary access and operator mutation ordering.
- [ ] Add VM get/put/undef failure-atomicity tests.
- [ ] Add delete/reinsert capacity reuse operator test.
- [ ] Add CopyFrom access matrix and order/self-copy tests.
- [ ] Archive status and development log.
- [ ] Inspect CI and record validation evidence.

## Validation policy
Do not claim gofmt or tests pass without execution evidence. CI failures without logs do not block implementation.
