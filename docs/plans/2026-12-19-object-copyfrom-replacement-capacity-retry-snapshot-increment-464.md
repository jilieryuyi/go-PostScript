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
- [ ] Add focused test to existing `object/object_test.go`.
- [ ] Execute gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [ ] Inspect push CI; CI failure does not block progress.
- [ ] Update development status and log.

## Validation policy
Do not report tests as passing unless actually executed. Unavailable CI is not a pass.
