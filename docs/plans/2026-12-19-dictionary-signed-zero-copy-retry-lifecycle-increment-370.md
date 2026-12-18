# Increment 370 — Dictionary signed-zero CopyFrom retry lifecycle

## Goal
Verify that Integer(0), Real(+0), and Real(-0) remain one dictionary identity across failed and successful CopyFrom rounds, while preserving destination key representation and insertion order.

## Checklist
- [x] Inspect existing signed-zero lookup/delete/CopyFrom coverage and avoid duplicating the simple alias cases.
- [x] Add one grouped lifecycle test to object/object_test.go; no new test file.
- [x] Simulate a legacy source snapshot containing Integer(0), Real(+0), and Real(-0) aliases.
- [x] Verify over-capacity CopyFrom is atomic, including destination backing storage and all zero-alias lookups.
- [x] Delete a destination-only entry and retry the same source merge at exact capacity.
- [x] Verify last equivalent source value wins and all three zero representations resolve to it.
- [x] Repeat CopyFrom with a different alias order and verify the destination's original Real(-0) key representation and position remain stable.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified.
- [ ] Record CI outcome and runner diagnosis.

## Scope
Test-only increment. No production implementation changes unless validation reveals a defect. Runner infrastructure failures are non-blocking.
