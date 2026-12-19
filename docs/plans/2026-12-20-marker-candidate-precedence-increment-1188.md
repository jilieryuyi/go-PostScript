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