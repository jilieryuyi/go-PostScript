# Increment 325 — Signed-zero Delete compaction and slot reuse

## Goal
Verify that deleting a real zero key through its opposite sign compacts insertion-ordered entries correctly and releases exactly one capacity slot for subsequent insertion.

## Audit
- Increment 323 covers deleting +0.0 through -0.0 and reinserting with the opposite sign.
- CRUD tests cover ordinary deletion and insertion-order behavior separately.
- Missing combined edge: remove a signed-zero key from the middle of a full dictionary, verify survivor order and length, then reuse the freed slot without disturbing survivors.

## Scope
- Extend existing `object/object_test.go`; no new test file.
- Fill a dictionary to capacity with an entry before, a +0.0 entry in the middle, and an entry after it.
- Delete the zero key using -0.0; assert returned value, exact remaining order, length, and capacity.
- Insert a new key into the released slot and verify final order and all surviving values.
- No production changes unless a regression is exposed.

## Checklist
- [x] Audit signed-zero Delete/reinsert and ordinary deletion/order tests.
- [x] Add `TestDictionarySignedZeroDeleteMiddleEntryCompactsAndReusesCapacity` to existing `object/object_test.go`; no new test file.
- [ ] Run gofmt, focused object tests, and `go test ./...`; not executed, runtime validation remains unverified.
- [x] Archive implementation outcome and CI diagnosis in development status and log.
- [x] Record current CI startup failure; runtime validation remains unverified and development continues.

## Validation
Opposite-sign deletion must remove exactly one logical entry, preserve the relative order and values of survivors, release one slot, and allow a new key to append at the end.
