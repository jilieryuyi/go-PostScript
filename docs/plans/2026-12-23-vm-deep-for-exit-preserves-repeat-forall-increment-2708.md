# Increment 2708 — deep for exit preserves repeat and forall

## Goal
Extend the existing twelve-stopped-scope regression for `exit` targeting a nested `for`, ensuring all enclosing `stopped` scopes complete normally and outer `repeat`/`forall` continuations remain live at depths beyond twelve.

## Checklist
- [x] Inspect and reuse `TestExitInsideForAcrossTwelveStoppedScopesPreservesRepeatAndForall` semantics.
- [x] Add table-driven depths 13, 16, and 32 to existing `vm/vm_test.go`; no new test file.
- [x] Verify the `for` exits after its first iteration, then every enclosing stopped scope produces its false result and sentinel.
- [x] Verify both repeat iterations and both forall values continue, with exact operand order/depth.
- [x] Verify execution-stack/backing-slot/context-reference cleanup.
- [x] Update development plan/status/log and mark Increment 2707 verified from user feedback.
- [ ] Await user feedback for the new test run; no local test execution. Ignore CI.

## Constraints
- Work directly on `main`; keep related VM tests in the existing test file.
- No production changes unless tests expose a concrete defect.
- Ignore all CI results.

## Status
Implementation and static review complete; runtime validation pending user feedback (about 80%).

## Follow-up repair
- Corrected the operand diagnostic's missing `depth` argument, which had shifted `object.Object` into a `%d` formatting slot and caused the reported vet failure.
- Reviewed all `Fatalf` calls in the new test; the remaining format verbs and arguments align on static inspection.
- Fix commit: `9353baf22951139e94278a40a8af192b625481a6`.
- Runtime validation remains pending user feedback; no local test execution. Ignore CI.

## Repeated vet report investigation
- The reported `Fatalf` mismatch corresponds to the pre-fix source (missing `depth` argument).
- Confirmed the current `main` version at the reported line supplies `depth` before `got`; the exact correction is in commit `9353baf22951139e94278a40a8af192b625481a6`.
- No additional code edit is warranted. Sync the local checkout to latest `main` before rerunning; Increment 2708 runtime validation remains pending. Ignore CI.


## Validation complete
- User confirmed the full go test ./... -count=1 -v -timeout 300s command passed after the vet-format fix was synchronized.
- Increment 2708 is 100% complete. No test rerun. CI ignored.
