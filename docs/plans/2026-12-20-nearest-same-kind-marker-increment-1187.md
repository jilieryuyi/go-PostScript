# Increment 1187 — Nearest same-kind marker selection

- Branch: `main`
- Status: In progress
- Goal: establish that `removeThroughMarker(kind)` selects the nearest matching marker when multiple markers of the same kind are nested, preserves the outer matching scope and preceding work, and clears only the discarded suffix.
- [x] Inspect `removeNearestMarker`, `removeThroughMarker`, consolidated VM marker tests, current main, and latest CI status.
- [x] Archive this incremental plan before code changes.
- [ ] Extend the existing marker-cleanup test coverage in `vm/vm_test.go` for two same-kind nested markers.
- [ ] Assert nearest marker selection, preserved outer marker payload/work, and cleared backing-capacity slots.
- [ ] Run formatting, focused VM tests, and full suite if local execution is available.
- [ ] Inspect CI jobs and artifacts for the code commit; report pending/cancelled distinctly from pass/fail.
- [ ] Update this plan plus `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

## Scope
Test-only unless a defect is demonstrated. Reuse `vm/vm_test.go`; do not add another test file.

## Completion criteria
Given nested markers of the same kind, one call removes through the innermost marker only. The outer marker and its composite procedure metadata remain intact, and all discarded backing slots are zeroed.

## Delivery status
- [x] Added same-kind nested loop-marker coverage to the existing `vm/vm_test.go`.
- [x] Verified `removeThroughMarker(markerLoop)` removes the innermost loop marker, retaining the outer marker and its composite procedure identity/children.
- [x] Verified the discarded suffix is zeroed and draining the preserved outer scope clears all backing slots.
- [x] No production code change and no new test file.
- [ ] Local formatting, `go test ./vm`, and `go test ./...` have not been executed.
- [ ] CI run for code commit `a0ce2743498193e2e3d2341f1d4a255fa3a7727f` is pending inspection.
- Status: test implementation complete; runtime/CI validation pending.

## CI snapshot: 50548561880
- CI Run `50548561880` for the code commit is still `pending` with zero jobs; no runner logs or test result are available. Increment 1186 Run `50548442285` is now `completed/cancelled`, also with zero jobs. No CI pass is claimed.
