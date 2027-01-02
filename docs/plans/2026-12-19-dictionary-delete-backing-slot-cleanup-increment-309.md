# Increment 309 — Dictionary deletion backing-slot cleanup

## Goal
Lock down the dictionary storage invariant that deleting an entry clears the vacated backing-array slot, including deletion from the middle and tail, without changing the dictionary's logical capacity or remaining insertion order.

## Audit
- Existing object tests already cover CRUD, insertion order, delete/reinsert capacity reuse, scalar key behavior, and copy atomicity.
- `object.Dictionary.Delete` currently shifts later entries left, zeroes the former final entry, and shortens the slice.
- Existing VM scope cleanup tests cover a related stack backing-slot invariant, but there is no direct dictionary regression asserting the backing slot is zeroed after deletion.

## Scope
- Add a focused test to existing `object/object_test.go`; do not create another test file.
- In package `object`, inspect the backing storage through the dictionary's internal `entries` slice.
- Verify middle deletion clears the old tail slot after shifting, and tail deletion clears the removed slot directly.
- Verify logical capacity remains constant, length decreases exactly once, and surviving entries retain insertion order and values.
- No production changes expected unless the regression exposes a defect.

## Checklist
- [x] Audit existing dictionary storage, deletion, capacity, and insertion-order tests.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestDictionaryDeleteClearsVacatedBackingSlots` to existing `object/object_test.go`.
- [ ] Run gofmt, focused object test, and `go test ./...` if execution is available; otherwise retain unverified status.
- [x] Inspect GitHub Actions: Go CI run 50359090076 and Runner Diagnostic run 50359089995 both failed; jobs returned `steps: null`, log downloads returned HTTP 404 BlobNotFound, and no test output is available. CI failure is non-blocking.
- [x] Update `docs/DEVELOPMENT_PLAN.md`, `docs/DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.

## Validation
The test directly verifies the vacated `Entry` is the zero value after both middle and tail deletion, while logical dictionary contents and capacity remain consistent.


## CI follow-up
- Go CI run 50359090076 and Runner Diagnostic run 50359089995 both concluded `failure`.
- Jobs 155356121825 and 155356120767 returned `steps: null`; log downloads returned HTTP 404 BlobNotFound. No test output is available; failure cause remains unknown.
- Local gofmt, focused object test, and `go test ./...` remain unexecuted/unverified.
