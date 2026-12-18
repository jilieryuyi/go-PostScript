# Increment 300 — Nested control unwind and dictionary-scope recovery

## Goal
Exercise interactions between stopped scopes and active loop markers, and verify dictionary-scope rollback after an error between begin/end.

## Audit
- Existing tests cover nested stopped scopes and nested loop exit independently, but do not combine `stop` with an active loop marker.
- Execute restores dictionary-stack entries on error, but there is no focused regression proving that a `begin` scope opened before a later runtime error is removed while execution-stack work is cleared.
- Operand-stack rollback is intentionally not transactional: completed operator effects before an error remain observable. Tests should document this rather than silently changing semantics.

## Scope
- Add combined stopped + loop unwind coverage, asserting that stop removes pending loop work and resumes after the stopped expression.
- Add begin + runtime-error coverage, asserting dictionary stack restoration, execution stack cleanup, and preservation of already-completed operand effects.
- Reuse existing `vm/vm_test.go`; no new test files.
- Change production code only if a regression exposes a real defect.

## Checklist
- [x] Audit current nested control-flow and dictionary rollback coverage.
- [x] Archive plan before implementation.
- [ ] Add nested stop/loop and begin/error regressions.
- [ ] Fix any confirmed production defect, if found.
- [ ] Inspect diffs and workflow outcomes.
- [ ] Update development plan, status, and log.

## Validation
Do not claim gofmt or Go tests passed unless actually executed. CI failures do not block development.
