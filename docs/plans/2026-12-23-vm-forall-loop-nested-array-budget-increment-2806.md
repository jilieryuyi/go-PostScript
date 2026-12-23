# Increment 2806 — nested executable-array budget exhaustion across Forall and Loop scopes

## Goal
Exercise execution-budget exhaustion during nested executable-array expansion while a Forall iteration continuation and an inner Loop continuation are both active.

## Audit finding
Existing coverage tests Forall and Loop nested-array budget exhaustion independently, and covers nested Forall iteration behavior. It does not exercise the Forall+Loop dual-continuation cleanup path while nested-array expansion itself consumes the remaining budget.

## Implementation
- Add the regression to the existing `vm/vm_test.go`; do not create a new test file.
- Execute a one-element source array with `forall`; its procedure enters an unbounded `loop` whose body contains a large executable array.
- Exhaust a finite execution budget during that array expansion.
- Assert exact budget accounting, ordered partial array results, cleanup of both continuations and backing slots, caller stack/sentinel restoration, guard release, and interpreter reuse after budget extension.

## Constraints
- Commit directly to `main`.
- No production changes unless the regression demonstrates a concrete defect.
- Keep related tests together in `vm/vm_test.go`.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2805 full-suite pass feedback without rerunning.
- [x] Audit existing Forall, Loop, and nested-array budget tests.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsForallLoopScopesAndAllowsReuse` to `vm/vm_test.go`.
- [x] Statically review fixture shape, budget boundary, partial-array ordering, continuation cleanup, and reuse assertions.
- [x] User confirmed the full `go test ./... -count=1 -v -timeout 300s` suite passed; no rerun performed.

## Status
Regression committed, statically reviewed, and user-validated by the full Go suite (100%).

## Commit
- Test implementation: `20f368e08cccd0733c73e472c661ed28137ed744`.