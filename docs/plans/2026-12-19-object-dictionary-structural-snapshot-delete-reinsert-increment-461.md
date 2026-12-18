# Increment 461 — Structural snapshot lifecycle across Delete and reinsert

## Goal
Verify that a Dictionary Entries snapshot retains the original structural Object.Children reference after its key is deleted and reinserted with a different composite value.

## Scope
- Add one regression test to existing `object/object_test.go`.
- Store a nested structural Array/Procedure graph and capture Entries.
- Delete the key and verify the returned Object retains the original Children storage.
- Reinsert the same key with a distinct structural graph.
- Mutate the old snapshot's nested Children and verify the deleted Object sees it while the current Dictionary value remains independent.
- Verify replacing the snapshot's outer Entry value does not change the live dictionary.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect existing Delete/reinsert, external-reference, Entries snapshot, and CopyFrom lifecycle tests.
- [x] Identify missing direct coverage for structural Children snapshots surviving Delete plus same-key reinsertion.
- [x] Archive incremental plan.
- [ ] Add grouped regression test to `object/object_test.go`.
- [ ] Run gofmt, focused object tests, and `go test ./...`; record actual outcomes.
- [ ] Inspect push CI; CI failure does not block progress.
- [ ] Update `docs/DEVELOPMENT_STATUS.md` and `docs/DEVELOPMENT_LOG.md`.

## Test organization
Keep the test with existing Dictionary snapshot and Delete/reinsert tests in `object/object_test.go`.

## Validation policy
Do not report tests as passing unless actually executed. Distinguish unavailable CI from a passing workflow.
