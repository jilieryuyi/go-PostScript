# Increment 2784 — 嵌套 executable array 与控制作用域错误恢复审计

## Goal

Audit recovery when nested executable arrays execute inside control operators and stopped scopes, especially whether runtime failures discard pending control markers and restore dictionary scopes without losing completed operand effects.

## Scope

- Compare executable-array nesting inside `repeat`, `loop`, `for`, `forall`, and `stopped` with existing procedure-based control-scope error tests.
- Verify a nested executable array runtime error preserves completed operands while clearing pending array siblings, outer tails, and control markers.
- Verify temporary dictionary scopes are restored to the Execute entry state on control-scope failure.
- Verify the caller's pre-existing execution stack is restored and the same interpreter can be reused.
- Add regression coverage only for a demonstrated gap, in existing `vm/vm_test.go`.
- Avoid production changes unless a reproducible defect is established.

## Checklist

- [x] Inventory existing control-scope runtime-error tests: repeat, nested stopped, and stop-then-error cases cover procedure literals, but lacked a nested executable-array failure inside a control operator.
- [x] Traced Execute's deferred cleanup: active control markers trigger dictionary-stack rollback on failure, while completed operands remain available.
- [x] Added `TestExecuteNestedExecutableArrayRepeatErrorRestoresControlScopeAndAllowsReuse` to existing `vm/vm_test.go`; no new test file.
- [x] Regression asserts completed body prefix retention, dictionary scope restoration, cleared marker/nested-array backing slots, caller execution-stack identity/sentinel restoration, guard release, and same-interpreter reuse.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s`; do not rerun an already reported successful suite.
- [ ] Ignore CI results.

## Constraints

- Commit directly to `main`.
- Keep tests in existing `vm/vm_test.go`; no new test file.
- No speculative production changes.

## Status

Regression committed; awaiting user-reported full test result. Approximately 85% complete.

- Test commit: `863e30b9ebabe8d606c297d4cf096399579d9d65`.
