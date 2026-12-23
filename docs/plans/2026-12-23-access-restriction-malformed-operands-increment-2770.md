# Increment 2770 — malformed operands for access restriction operators

## Goal

Verify readonly, executeonly, and noaccess reject malformed or unsupported operands atomically.

## Audit

- operatorAccess validates procedures with requireProcedure before mutation.
- restrictObjectAccess validates non-nil runtime pointers for arrays, strings, and dictionaries.
- Unsupported kinds, including files and scalars, return errors.
- Existing tests covered successful restrictions and malformed procedures, but not the composite payload matrix or stack preservation for all three operators.

## Changes

- [x] Add wrong-type and nil payload cases for arrays, strings, and dictionaries.
- [x] Add unsupported FileKind and scalar operand cases.
- [x] Exercise readonly, executeonly, and noaccess against every case.
- [x] Assert errors preserve the complete operand stack.
- [x] Reuse vm/vm_test.go; no production change and no new test file.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Test commit: 547a516e91c64b7580c5a07fd6da9cf0a15e3436.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Direct commits to main; no new test file; ignore CI.