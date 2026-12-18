# Increment 336 — Dictionary capacity and failure atomicity

## Goal
Lock down fixed-capacity behavior and ensure failed writes/copies never partially mutate a dictionary.

## Scope
- Extend the existing `object/object_test.go`; no new test file.
- Cover zero capacity, exact capacity, replacement while full, and overflow insertion.
- Verify failed Put leaves entries, length, and capacity unchanged.
- Verify Delete releases a slot for a subsequent insertion.
- Verify CopyFrom capacity overflow rolls back both matching-key replacement and new-key insertion.

## Checklist
- [x] Audit NewDictionary, Put, Delete, and CopyFrom capacity paths.
- [x] Add zero-capacity and exact-capacity boundary tests.
- [x] Add full-capacity replacement and overflow insertion atomicity tests.
- [x] Add delete-and-reuse capacity test.
- [x] Add CopyFrom overflow atomicity test including existing-key replacement.
- [x] Keep tests in existing `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; runtime validation remains unverified.
- [x] Archive plan and update cumulative plan/status/log.

## Validation
Test source is committed. No claim of test success is made until actual Go execution output is available.
