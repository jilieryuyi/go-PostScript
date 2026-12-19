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

## Delivery status
- [x] Strengthened `TestExecutionStackRemoveNearestMarkerMissingScopeIsNonMutating` with a composite procedure object and a second live stack value.
- [x] Captured the entire backing-capacity slice before an unsuccessful lookup and asserted it remains deeply equal afterwards.
- [x] Extended `TestExecutionStackRemoveNearestMarkerClearsOnlyInnerScope` to remove the outer loop marker in a second operation and verify all backing slots remain zero.
- [x] No production code change and no new test file.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed.
- [ ] No CI run has yet been returned for code commit `74b3095b838570ef57d295c1aeade988060f20d5`; previous run `50548304319` remains pending with zero jobs.
- [ ] Recheck workflow run creation and inspect jobs/logs when available.
- Status: implementation complete; runtime/CI validation pending.
