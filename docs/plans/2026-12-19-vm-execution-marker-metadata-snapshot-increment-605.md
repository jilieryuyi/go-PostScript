# Increment 605 — snapshot execution marker metadata at scheduling time

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: ensure a scheduled control marker owns a stable copy of its control metadata rather than retaining the caller's mutable marker pointer.
- Rationale: `pushProcedureScope` currently stores `markerObject(marker)` directly. A caller retaining the marker pointer can mutate kind/remaining after successful scheduling and silently alter already-queued control flow.
- Compatibility constraint: copy only the marker struct. Preserve the procedure object's existing child-slice semantics so Repeat can continue to re-snapshot mutable procedure contents on each iteration.
- Test placement: extend the existing marker tests in `vm/vm_test.go`; do not add a new test file.
- Acceptance criteria:
  - [ ] Scheduling stores a distinct marker metadata object.
  - [ ] Mutating the caller's marker kind and remaining count after scheduling does not alter the queued marker metadata.
  - [ ] The queued procedure still refers to the same procedure object / child backing data, preserving the intentional per-iteration procedure snapshot behavior.
  - [ ] Existing marker validation, Repeat, Loop, Stopped, and control-flow tests remain covered.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI independently; CI failures do not block subsequent increments.
