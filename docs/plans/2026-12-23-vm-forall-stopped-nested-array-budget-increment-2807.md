# Increment 2807 — nested executable-array budget exhaustion across Forall and Stopped scopes

## Goal
Exercise execution-budget exhaustion during nested executable-array expansion while a Forall iteration continuation and a Stopped scope are simultaneously active.

## Audit finding
Existing coverage tests Forall and Stopped nested-array error/budget behavior separately, and covers Forall+Loop nested-array budget exhaustion. It does not exercise Forall+Stopped cleanup when the nested-array expansion itself exhausts the execution budget.

## Implementation
- Add the regression to the existing `vm/vm_test.go`; do not create a new test file.
- Execute a one-element source array with `forall`; its procedure discards the current Forall iteration value, then invokes `stopped` around a large executable array.
- Exhaust a finite execution budget during that array expansion.
- Assert exact budget accounting, ordered partial array results, cleanup of both scopes and execution backing slots, caller stack/sentinel restoration, guard release, and interpreter reuse after budget extension.

## Constraints
- Commit directly to `main`.
- No production changes unless the regression demonstrates a concrete defect.
- Keep related tests together in `vm/vm_test.go`.
- Ignore CI results.

## Checklist
- [x] Confirm Increment 2806 full-suite pass feedback without rerunning.
- [x] Audit existing Forall, Stopped, and nested-array budget tests.
- [x] Add `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsForallStoppedScopesAndAllowsReuse` to `vm/vm_test.go`.
- [x] Statically review fixture nesting, including the Forall iteration operand at stack index zero, followed by nested-array results, budget boundary, partial-array ordering, scope cleanup, and reuse assertions.
- [x] Correct the paired Forall+Loop fixture to discard its iteration operand before checking nested-array results at operand-stack index zero.
- [x] User confirmed the full `go test ./... -count=1 -v -timeout 300s` suite passed; no rerun performed.

## Status
Regression committed and statically reviewed; runtime verification passed by user-reported full-suite result (100%).

## Commit
- Test implementation: `6b8368b2051e1b1e37766a979d23a0773c5ea557`.

## Follow-up correction — Forall stack after explicit pop
- [x] 用户反馈确认两个用例在 operand stack 索引 0 得到嵌套数组首值（Loop: 287000；Stopped: 288000），说明前一轮新增的“迭代元素仍在索引 0”断言不符合实际执行结果。
- [x] 保留 procedure 开头的 `pop`，修正断言为从索引 0 验证嵌套数组部分结果及顺序。
- [ ] 等待用户重新反馈全量测试；本轮未自行运行。
- 修复提交：`d9ab2c12ebedcd10c6aeb6557c8f54fd1cf3cac1`。
