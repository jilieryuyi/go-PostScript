# Increment 2363 — File.Flush retry after reader no progress

## Goal
Verify that a transient io.ErrNoProgress from the input-drain phase of File.Flush does not make the file terminal, and that a later retry can complete normally.

## Scope
- object/file.go: inspect the existing no-progress guard; no production change is planned unless the regression demonstrates a defect.
- object/object_test.go: keep the regression beside the existing File tests.

## Acceptance
- First Flush returns io.ErrNoProgress after the existing no-progress threshold.
- The File remains open and has no committed EOF or pending Flush EOF state.
- A subsequent Flush on the same reader succeeds when it reaches EOF.
- A later Read observes stable EOF while Flush EOF ownership remains recorded.

## Progress
- [x] Static audit of the Flush no-progress path.
- [x] Regression test added to object/object_test.go.
- [x] Test commit: a64fb37a83c8144d7c4c155cedbf997738b652f6.
- [ ] Focused and full local Go tests pending; no local Go shell is available through the GitHub file interface.
- CI results are intentionally ignored.

Estimated completion: 80% (implementation and static review complete; runtime validation pending).
