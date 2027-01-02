# Increment 2805 — nested executable-array budget exhaustion across Repeat, Stopped and Loop scopes

## Goal
Exercise execution-budget exhaustion during nested executable-array expansion while an outer Repeat, middle Stopped and inner Loop scope are simultaneously active.

## Audit finding
Existing tests cover mixed Repeat/Stopped/Loop budget exhaustion during ordinary body dispatch and nested executable-array exhaustion across Repeat+Loop. The three-scope combination with exhaustion during nested-array expansion was not covered.

## Implementation
- Reuse `vm/vm_test.go`; do not add a test file.
- Nest a Loop body containing a large executable array inside Stopped, itself inside Repeat.
- Exhaust a finite budget during array expansion.
- Verify exact budget accounting, ordered partial array operands, cleanup of all three scopes and execution backing slots, caller stack/sentinel restoration, guard release, and interpreter reuse after budget extension.

## Constraints
- Commit directly to `main`.
- No production changes unless a concrete defect is demonstrated.
- Keep related tests together in `vm/vm_test.go`.
- Ignore all CI results.

## Checklist
- [x] Confirm Increment 2804 full-suite pass feedback without rerunning.
- [x] Audit existing mixed-scope and nested-array budget tests.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsRepeatStoppedLoopScopesAndAllowsReuse` to `vm/vm_test.go`.
- [x] Statically review fixture nesting, partial-array ordering, budget boundary, scope cleanup, and reuse assertions.
- [x] User confirmed the full `go test ./... -count=1 -v -timeout 300s` suite passed; no rerun performed.

## Status
Regression committed, statically reviewed, and user-validated by the full Go suite (100%).

## Commit
- Test implementation: `c851241a8ff210fef902a69d4772041126700fb0`.