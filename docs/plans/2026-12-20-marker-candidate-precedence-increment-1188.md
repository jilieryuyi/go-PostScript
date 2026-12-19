# Increment 1188 — Marker candidate precedence and malformed-marker skipping

- Branch: `main`
- Status: In progress
- Goal: document and test the precedence rule when `removeNearestMarker` receives multiple candidate kinds: the nearest marker in stack order wins, regardless of candidate argument order. Also verify malformed marker payloads are skipped without disturbing a valid outer marker.
- [x] Inspect current implementation, existing consolidated marker tests, and CI state.
- [x] Archive this plan before code changes.
- [ ] Add coverage to existing `vm/vm_test.go` for different candidate kinds where the topmost stack marker is not the first requested kind.
- [ ] Assert returned kind, removed suffix, preserved outer marker metadata, and cleared backing slots.
- [ ] Extend nil/unknown marker coverage only if needed to test malformed-marker skipping in the same scenario.
- [ ] Run formatting, focused VM tests, and full suite if local execution is available.
- [ ] Inspect CI jobs/logs for the code commit and update the recorded state.
- [ ] Update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, `DEVELOPMENT_LOG.md`, and this plan.

## Scope
Test-only changes in the existing `vm/vm_test.go`; no new test file. Production changes only if the test exposes an actual contract defect.

## Completion criteria
With multiple requested kinds, removal chooses the topmost matching marker by stack position, not by order of the kinds slice. Invalid/nil marker payloads are ignored, and cleanup zeroes only the removed suffix.

## Delivery status
- [x] Added coverage in existing `vm/vm_test.go` where candidate kinds are passed as loop then repeat, but the repeat marker is closer to the stack top.
- [x] Asserted the nearest repeat marker wins regardless of candidate-list order.
- [x] Included nil and unknown-kind marker payloads above the valid candidate; both are skipped without blocking the valid match.
- [x] Verified the outer loop marker and composite procedure metadata remain intact, then can be removed independently.
- [x] Verified all discarded backing slots are zeroed after each cleanup.
- [x] No production code change and no new test file.
- [ ] Local formatting, focused VM tests, and full suite have not been executed.
- [ ] CI run for code commit `12455c8c6a2d12ff1b7813c73bc9b5dfd0f65ae2` pending inspection.
- Status: test implementation complete; runtime/CI validation pending.

## CI snapshot: 50548698508
- Run `50548698508` for code commit `12455c8c6a2d12ff1b7813c73bc9b5dfd0f65ae2` is `pending` with zero jobs; no runner logs or test result are available.
- Prior Run `50548561880` for Increment 1187 is `completed/cancelled`, also with zero jobs. No CI pass is claimed.
