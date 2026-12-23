# Increment 2785 — nested executable array loop error recovery audit

## Goal
Cover runtime-error cleanup when a nested executable array fails while a `loop` control marker is active.

## Scope
- Compare existing procedure-based loop error recovery with Increment 2784's nested executable-array `repeat` and `forall` cases.
- Verify completed operand effects survive while pending nested siblings, loop continuation, and temporary dictionary scopes are cleaned up.
- Verify caller-owned execution-stack attachment and contents are restored, the execution guard is released, and the same interpreter remains reusable.
- Add coverage only to existing `vm/vm_test.go`; no new test file and no speculative production changes.

## Checklist
- [x] Identified missing nested executable-array runtime-error coverage for the `loop` marker.
- [x] Added `TestExecuteNestedExecutableArrayLoopErrorRestoresControlScopeAndAllowsReuse` to existing `vm/vm_test.go`.
- [x] Assert completed operand preservation and dictionary-stack rollback.
- [x] Assert pending execution work/backing-slot cleanup and caller stack/sentinel restoration.
- [x] Assert guard release and interpreter reuse.
- [ ] Await user feedback for full `go test ./... -count=1 -v -timeout 300s`; do not rerun user-reported tests. Ignore CI.

## Constraints
- Commit directly to `main`.
- Keep same-module tests together in existing `vm/vm_test.go`.
- No new test files; no production changes without a reproducible defect.

## Status
Implementation and static review complete; runtime validation pending (about 90%).

- Test commit: `6118e35f7a936a6ff415b478b017554212da1491`.