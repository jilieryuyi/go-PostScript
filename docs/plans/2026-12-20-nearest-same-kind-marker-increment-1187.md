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