# Increment 2795 — nested executable-array operator panic inside a loop scope

## Goal
Verify callback-panic recovery when a registered operator panics inside a nested executable array while a `loop` marker is active.

## Audit finding
Increments 2792–2794 cover nested executable-array callback panics under repeat, stopped, and for markers. Increment 2788 covers ordinary nested executable-array errors across loop scopes, but the corresponding loop-marker callback-panic path is not explicitly covered.

## Implementation
- Add one focused regression to the existing `vm/vm_test.go`; do not create another test file.
- Schedule a loop body that retains a completed operand prefix, opens a temporary dictionary scope, and invokes a deliberately panicking registered operator from a nested executable array.
- Assert panic contextualization, operand-prefix preservation, dictionary rollback, loop marker and pending-work cleanup, zeroed execution backing slots, caller execution stack/sentinel restoration, guard release, and Interpreter reuse.

## Constraints
- Direct commit to `main`.
- Keep VM tests consolidated in `vm/vm_test.go`.
- No production changes unless the regression exposes a concrete defect.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2794 full-suite test feedback and mark it verified; do not rerun the user-confirmed test.
- [x] Compare existing loop ordinary-error coverage with repeat/stopped/for callback-panic coverage.
- [x] Add `TestExecuteNestedExecutableArrayOperatorPanicUnwindsLoopScopeAndAllowsReuse` to the existing `vm/vm_test.go`.
- [x] Review operand-prefix preservation, dictionary rollback, marker/pending-work/backing-slot cleanup, caller stack/sentinel restoration, guard release, and Interpreter reuse assertions.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`.

## Validation
- Increment 2794 was confirmed by the user as passing the full Go test suite.
- Increment 2795 runtime validation is pending.

## Status
Regression committed and statically reviewed; runtime validation pending (about 90%).
