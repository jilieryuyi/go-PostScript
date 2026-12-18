# Increment 384 — Independent encoded system-name identities and capacity retry

## Goal
Verify two distinct resolved PLRM system-name indices remain independent through CopyFrom, Delete, reinsertion, and capacity failure/retry. Literal and executable encodings of the same index must alias each other, but different indices must never collide.

## Checklist
- [x] Inspect existing EncodedName identity and single-name lifecycle tests.
- [x] Confirm PLRM index 42 resolves to "currentshared" and index 75 resolves to "get".
- [x] Add one combined regression test to object/object_test.go; no new test file.
- [x] Copy duplicate literal/executable encodings for both indices into a destination with ordinary LiteralName keys.
- [x] Verify same-index encodings collapse with last-value-wins while different indices remain independent.
- [x] Delete one encoded identity and verify the other encoded identity and unrelated marker remain accessible.
- [x] Reinsert the deleted name through ordinary Name and verify it returns at the tail.
- [x] Force a full-capacity CopyFrom failure with a new distinct key and verify destination atomicity.
- [x] Free one slot, retry the exact source, and verify both encoded identities reconcile independently and preserve order.
- [x] Keep production code unchanged and tests consolidated in object/object_test.go.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Inspect push CI: Go CI run 50382164413 and Runner Diagnostic run 50382164403 failed with empty job step lists; no test command executed, classify as runner infrastructure failure and continue.

## Scope
Test-only coverage of multiple encoded PLRM system-name identities across alias deduplication, deletion isolation, reinsertion, and capacity recovery.
