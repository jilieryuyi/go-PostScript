# Increment 464 — CopyFrom replacement capacity retry and retained snapshots

## Goal
Cover a repeated CopyFrom lifecycle where the source replaces a composite value and adds an entry, the destination first rejects the update atomically due to capacity, then succeeds after capacity is freed.

## Scope
- Add one focused test to the existing `object/object_test.go`.
- Preserve a pre-update Entries snapshot and the destination's original composite identity.
- Replace the source's composite graph and add a source-only key.
- Assert failed CopyFrom leaves destination entries and composite identity untouched, and does not leak source aliases.
- Free one destination slot and retry; assert the new graph is adopted while the old snapshot remains attached to the old graph.
- Verify mutations on old and new graphs remain isolated after reconciliation.
- No production change unless a defect is demonstrated.

## Checklist
- [x] Recheck remote main and inspect existing CopyFrom capacity, replacement, and nested-identity tests.
- [x] Identify the uncovered combination: replacement + extra key + capacity failure + retry + retained pre-update snapshot.
- [x] Archive this plan before implementation.
- [x] Add `TestDictionaryCopyFromReplacementCapacityFailureRetryRetainsSnapshots` to existing `object/object_test.go`.
- [ ] Execute gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [x] Inspect push workflow lookup for the test commit; no workflow runs were returned.
- [x] Update development status and log.

## Validation policy
Do not report tests as passing unless actually executed. Unavailable CI is not a pass.


## Implementation record
- Added `TestDictionaryCopyFromReplacementCapacityFailureRetryRetainsSnapshots` to `object/object_test.go`.
- The test starts with a destination holding an existing composite and a local-only key; the source then replaces the composite and adds another key.
- It checks capacity failure preserves the destination's entries and old composite identity, and that rejected source aliases do not leak.
- After deleting the local-only key, a retry adopts the new source graph while the pre-update Entries snapshot remains attached to the old graph.
- Mutations to the old and new graphs remain isolated after reconciliation.
- Test commit: `75d75f407ced1f43b297f29d0b1ec2590f7cb2d5`.
- No production changes and no new test files.
- Local gofmt, `go test ./object`, and `go test ./...` were not executed; validation remains unverified.
- Push workflow lookup returned no runs; CI status is unavailable, not passed.
