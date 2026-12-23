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

- [ ] Inventory existing control-scope runtime-error tests and determine which cover executable arrays versus procedure literals.
- [ ] Trace marker cleanup and dictionary rollback for nested executable-array failures under control operators.
- [ ] Add a focused regression for any missing combination, without adding a test file.
- [ ] Confirm completed operand effects, dictionary scope restoration, pending marker/backing-slot cleanup, caller execution-stack restoration, and interpreter reuse.
- [ ] Update `DEVELOPMENT_PLAN.md` and this archive.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s`; do not rerun an already reported successful suite.
- [ ] Ignore CI results.

## Constraints

- Commit directly to `main`.
- Keep tests in existing `vm/vm_test.go`; no new test file.
- No speculative production changes.

## Status

Planned; 0% complete.
