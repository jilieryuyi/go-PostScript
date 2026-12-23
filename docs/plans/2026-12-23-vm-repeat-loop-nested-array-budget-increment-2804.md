# Increment 2804 — nested executable-array budget exhaustion across Repeat and Loop continuations

## Goal
Exercise execution-budget exhaustion during nested executable-array expansion while both an outer Repeat continuation and an inner Loop continuation are active.

## Audit finding
Existing tests cover Repeat/Loop simultaneous continuations exhausting the budget during ordinary procedure-body dispatch, and mixed Repeat/Stopped/Loop exhaustion. Separate regressions cover nested executable-array exhaustion for individual loop, repeat, forall, and for scopes. The composition of both Repeat and Loop markers with nested-array expansion was not covered.

## Implementation
- Reuse `vm/vm_test.go`; do not create a new test file.
- Place a large executable array inside the inner Loop procedure, itself nested in an outer Repeat procedure.
- Set a finite budget that expires partway through array expansion.
- Verify exact step accounting, ordered partial array operands, cleanup of both continuations and execution backing slots, caller execution stack/sentinel restoration, guard release, and interpreter reuse after budget extension.

## Constraints
- Commit directly to `main`.
- No production changes unless a concrete defect is demonstrated.
- Keep related tests together in `vm/vm_test.go`.
- Ignore all CI results.

## Checklist
- [x] Confirm Increment 2803 full-suite test feedback without rerunning.
- [x] Audit existing Repeat/Loop mixed-marker and individual nested-array budget tests.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsRepeatLoopScopesAndAllowsReuse` to existing `vm/vm_test.go`.
- [x] Statically review exact budget accounting, partial-array ordering, both continuation cleanup, backing-slot clearing, caller stack/sentinel restoration, guard release and interpreter reuse.
- [x] User confirmed the full `go test ./... -count=1 -v -timeout 300s` suite passed; no rerun performed.

## Status
Regression committed, statically reviewed, and user-validated by the full Go suite (100%).


## Commit
- Test implementation: `134378eea3f4d83affa2b7fe9f1f3794b2e56015`.
