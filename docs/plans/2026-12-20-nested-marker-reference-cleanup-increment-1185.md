# Increment 1185 — Nested execution-marker reference cleanup

- Branch: `main`
- Status: In progress
- Goal: strengthen `removeNearestMarker` regression coverage for nested scopes with composite marker procedures and pending composite work. Removing an inner marker must release the entire discarded suffix while preserving the outer scope and its procedure payload.
- [x] Recheck main, existing marker tests, implementation, and latest CI state.
- [x] Inspect `removeNearestMarker`: it clears every slot from the matched marker through the current stack top before truncating.
- [x] Extend the existing consolidated marker-scope test in `vm/vm_test.go`; no new test file.
- [ ] Verify outer marker and its composite procedure payload survive inner-scope removal.
- [ ] Verify the removed inner marker, later marker, and pending composite work leave no references in any backing-capacity slot.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...` if an executable checkout is available.
- [ ] Check the CI run for the code commit and inspect jobs/logs when available.
- [ ] Update the plan, development plan, status, and log with exact implementation and validation evidence.

## Scope and test organization
Keep changes in the existing `TestExecutionStackRemoveNearestMarkerClearsOnlyInnerScope` inside `vm/vm_test.go`. Do not create a new test file. Production code remains unchanged unless a regression demonstrates an implementation defect.

## Completion criteria
A matching inner marker removes its marker and all pending suffix work, zeroes every discarded backing slot, and preserves the outer marker plus its composite procedure. Local and hosted test results are recorded independently.

## Delivery status
- [x] Extended the existing `TestExecutionStackRemoveNearestMarkerClearsOnlyInnerScope` in `vm/vm_test.go`.
- [x] Added composite procedure payloads to outer and inner markers plus composite pending work in the discarded suffix.
- [x] Asserted removing the inner stopped marker preserves the outer marker's Identity/Children payload and pre-marker operand.
- [x] Asserted every backing-capacity slot is the zero `object.Object` after removal, proving discarded marker/work references are cleared.
- [x] No production code change and no new test file.
- [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` have not been executed.
- [x] Go CI run `50548304319` targets code commit `8dada8e0185f2f12413757a97f61184ec7825baa`; status pending with zero jobs/artifacts at last check.
- [x] Increment 1184 CI run `50548179767` is now cancelled with zero jobs; no test result is available.
- [ ] Inspect CI jobs/logs when a runner is allocated.
- Status: implementation complete; runtime/CI validation pending.
