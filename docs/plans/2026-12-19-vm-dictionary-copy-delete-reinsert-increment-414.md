# Increment 414 — Dictionary Copy delete/reinsert capacity and ordering

## Goal
Verify that a successful multi-key Copy leaves dictionary storage in a consistent state for subsequent deletion and alias-based reinsertion.

## Audit
- Existing tests cover alias overwrite/undef/reinsert in isolation and Copy overlap ordering in isolation.
- The missing integration is delete/reinsert after a multi-key Copy, including capacity reuse and insertion-order movement.
- Source-side duplicate canonical keys cannot be produced through the public Put API because Put canonicalizes and replaces aliases; avoid manufacturing invalid internal state in a VM test.

## Changes
- Extend the existing Copy overlap subtest in vm/vm_test.go.
- Delete a copied key, reinsert it through an equivalent String key, and assert it moves to the tail.
- Assert the dictionary returns to exactly full capacity without duplicate logical keys.
- No production code changes and no new test files.

## Checklist
- [x] Audit existing alias reinsertion and Copy ordering coverage.
- [x] Cover delete/reinsert after successful Copy.
- [x] Verify canonical alias identity, final order, values, and capacity reuse.
- [x] Keep tests in vm/vm_test.go.
- [x] Update cumulative plan, status, log, and increment archive.
- [ ] Run gofmt, focused VM tests, and go test ./...; not executed in this environment.
- [ ] Inspect push CI; do not block development on queued/failed runners.

## Expected behavior
- Delete removes the logical entry and releases one capacity slot.
- Put using an equivalent key alias reuses that slot and appends the entry at the end.
- Final length equals capacity and no duplicate canonical key is introduced.