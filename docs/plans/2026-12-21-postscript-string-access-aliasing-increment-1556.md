# Increment 1556 — String access permissions across aliases

## Goal
Verify that string access restrictions remain consistent through getinterval and search-created views, and that VM operators reject unreadable/unwritable aliases atomically.

## Scope
- ReadOnly source aliases remain readable/executable but cannot be written through.
- search result slices inherit ReadOnly access and reject mutation through putinterval.
- ExecuteOnly and NoAccess strings reject read-oriented getinterval/search without consuming operands.
- Reuse existing vm/vm_test.go; no new test files.

## Acceptance
- [ ] ReadOnly getinterval and search views preserve access and shared backing storage.
- [ ] Mutation through restricted aliases fails without changing backing bytes or stack.
- [ ] ExecuteOnly/NoAccess getinterval and search failures preserve operands.
- [ ] Hosted CI is inspected and recorded.
