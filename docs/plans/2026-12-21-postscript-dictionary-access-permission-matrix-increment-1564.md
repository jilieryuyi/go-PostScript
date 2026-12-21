# Increment 1564 — dictionary access permission matrix

## Goal
Lock down dictionary access semantics using the same permission-matrix discipline already applied to arrays and strings.

## Scope
- Verify read behavior for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
- Verify write behavior for Put, Delete, and CopyFrom destination.
- Verify CopyFrom permits a ReadOnly source but rejects ExecuteOnly and NoAccess sources.
- Verify access restrictions remain monotonic.
- Keep all cases in object/dictionary_test.go.

## Acceptance
- [x] Add consolidated permission matrix.
- [x] Add source/destination CopyFrom access cases.
- [x] Add monotonic access restriction case.
- [ ] Hosted CI formatting and complete validation.

## Progress
Tests are added; no production defect was established, so production code remains unchanged. Hosted CI validation is pending.
