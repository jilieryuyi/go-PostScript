# Increment 1186 — Marker lookup non-mutation and repeated cleanup

- Branch: `main`
- Status: In progress
- Goal: verify unsuccessful marker searches are strictly non-mutating for composite execution objects, then verify successive `removeThroughMarker` calls remove the nearest requested scope without retaining discarded references.
- [x] Recheck current main, marker implementation, existing consolidated VM marker tests, and CI.
- [x] Confirm `removeNearestMarker` returns without modifying the stack when no requested marker is found.
- [x] Archive this plan before test changes.
- [ ] Strengthen the existing missing-scope test with composite objects and full backing-capacity equality checks.
- [ ] Extend an existing marker cleanup test to cover successive nested removals and verify remaining outer scope.
- [ ] Run formatting, focused VM tests, and full suite if a local checkout/runtime is available.
- [ ] Inspect CI jobs and logs for the code commit when runners start.
- [ ] Update development plan/status/log and this increment plan with exact validation state.

## Scope and organization
Test-only work in existing tests in `vm/vm_test.go`; no new test file. Do not change production behavior unless tests expose a defect.

## Completion criteria
A failed marker search leaves stack length, live values, and backing slots unchanged. Consecutive scope removals clear each discarded suffix, preserve outer values until their marker is selected, and leave no stale references in released slots. Report local tests and CI independently.