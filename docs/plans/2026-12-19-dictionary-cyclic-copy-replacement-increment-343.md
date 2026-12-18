# Increment 343 — Cyclic CopyFrom and reference replacement

## Goal
Exercise CopyFrom when source and destination already participate in the same reference graph, ensure cyclic values do not disturb insertion-order semantics, and verify Delete/reinsert creates a new association without invalidating the removed object.

## Checklist
- [x] Test CopyFrom where source points to destination and destination points to source; verify the copied edge becomes a destination self-reference.
- [x] Test CopyFrom of a cyclic source into a destination with an existing matching key and destination-only entry; verify replacement and insertion order.
- [x] Test Delete followed by Put using the same key with distinct nested Dictionary pointers; verify old and new identities remain separate.
- [x] Test mixed Procedure -> Array -> Dictionary nesting that closes a cycle back to the root Dictionary.
- [x] Explicitly break graph edges after assertions.
- [x] Keep tests in existing `object/object_test.go`; no new test file or production behavior change.
- [ ] Run gofmt, focused object tests, and `go test ./...`; runtime validation remains unverified.

## Compatibility observations
- CopyFrom copies Object values shallowly; it does not recursively traverse nested Dictionary pointers.
- When a source value already points at the destination, CopyFrom preserves that pointer as-is, creating a self-reference at the destination.
- Delete removes the key association and returns the old Object; reinserting the same scalar key may point to a different composite object without merging identities.

## CI follow-up
- [x] CI diagnosis: Go CI run `50371212127` (job `155398319795`) and Runner Diagnostic run `50371211926` (job `155398317746`) failed with `steps: null` and `logs_url: null`; no Go test output was produced.
- [ ] gofmt, focused object tests, and `go test ./...` remain unexecuted; runtime validation is unverified. Runner startup failure is non-blocking.
