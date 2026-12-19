# Increment 605 — snapshot execution marker metadata at scheduling time

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI status unavailable; local validation unavailable
- Module: vm
- Scope: ensure a scheduled control marker owns a stable copy of its control metadata rather than retaining the caller's mutable marker pointer.
- Rationale: `pushProcedureScope` currently stores `markerObject(marker)` directly. A caller retaining the marker pointer can mutate kind/remaining after successful scheduling and silently alter already-queued control flow.
- Compatibility constraint: copy only the marker struct. Preserve the procedure object's existing child-slice semantics so Repeat can continue to re-snapshot mutable procedure contents on each iteration.
- Test placement: extend the existing marker tests in `vm/vm_test.go`; do not add a new test file.
- Acceptance criteria:
  - [x] Scheduling stores a distinct marker metadata object.
  - [x] Mutating the caller's marker kind and remaining count after scheduling does not alter the queued marker metadata.
  - [x] The queued procedure still refers to the same procedure child backing data, preserving intentional per-iteration procedure snapshot behavior.
  - [ ] Existing marker validation, Repeat, Loop, Stopped, and control-flow tests remain covered.
  - [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed.
  - [ ] CI workflow status could not be retrieved for the test commit; no run result is claimed. CI availability does not block subsequent increments.

- Implementation commit: `279ff47be1e7cef83ba22ac79b91b5090a3d0a90`.
- Test commit: `efc059e712fd464bff2d76b9b31e5b838cce7dd6`.
