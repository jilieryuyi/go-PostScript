# 开发增量计划 2026-12-18-20

> 分支：`main`
> 基线：`5a35e2e1d96a572e5e06e089733ae40d83c6966d`
> 主题：Interpreter 多次 Execute 的预算生命周期与控制结构失败恢复。
> 测试布局：仅扩展 `vm/vm_test.go`。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P20-01 | 审查 ExecutionContext budget/steps 生命周期及 Execute 复用语义 | 已完成（静态审查） | 明确预算在 context 生命周期内累计，不随 Execute 重置 |
| P20-02 | 测试同一 Interpreter 连续 Execute 的预算累计 | 已编写，待执行 | 首次执行消耗预算；第二次执行按累计 steps 返回 ErrExecutionLimit |
| P20-03 | 测试预算耗尽后同一 Interpreter 清理栈并恢复调用方 ExecutionStack | 已编写，待执行 | 错误后 execution stack 为空、context stack 恢复；预算不重置 |
| P20-04 | 测试 ifelse/repeat 在执行栈容量不足时操作数原子性 | ifelse 已新增，repeat 复用既有覆盖 | ErrStackOverflow 且全部输入操作数保持原顺序 |
| P20-05 | 测试嵌套 repeat/loop 中运行错误后的作用域清理和解释器复用 | 已编写，待执行 | 返回原始错误、执行栈清空、旧 context stack 恢复 |
| P20-06 | gofmt、go test ./... | 待执行 | 取得真实 Go Runner 命令输出 |
| P20-07 | Lexer / Parser 独立 coverprofile 与各自 100% | 未完成 | 分别生成 coverprofile 并由 go tool cover 验收 |
| P20-08 | Race / Fuzz / Vet | 待执行 | 取得真实命令结果 |
| P20-09 | 更新状态、日志并归档计划 | 待完成 | 完成与待执行项如实记录 |

## 实施原则

- 所有新增测试集中在既有 `vm/vm_test.go`，不新增测试文件。
- 不假设 Execute 会重置预算；按现有 ExecutionContext 的累计计数契约验证。
- 重点验证错误路径清理与输入栈原子性；只有测试暴露确定缺陷才修改生产代码。
- CI 缺少真实执行步骤/日志时如实归档，继续推进。

## 实施记录

- 新增 `TestExecutionBudgetAccumulatesAcrossInterpreterExecuteCalls`：同一 context 的预算跨 Execute 累计；首次执行消耗唯一预算，第二次执行返回 `ErrExecutionLimit`，不误压入第二个结果。
- 新增 `TestExecutionBudgetExhaustionOnReuseRestoresPreviousExecutionStack`：预算耗尽时清空 interpreter execution stack，并恢复调用方原有 stack（含 sentinel）。
- 新增 `TestNestedRepeatLoopErrorRestoresContextAndAllowsInterpreterReuse`：repeat 内 loop 的未定义名称错误向外传播，清理 marker、恢复旧 stack，随后 interpreter 可继续执行。
- 新增 `TestIfElseSchedulingOverflowPreservesAllOperandsAndExecutionStack`：ifelse 选中分支容量不足时，三个操作数及原 execution stack 内容保持不变。
- repeat 容量不足及输入保留由既有 `TestControlOperatorSchedulingOverflowPreservesOperands` 覆盖，本轮不重复添加。
- 新增测试集中于 `vm/vm_test.go`，未新增测试文件，未修改生产代码。
- 测试提交：`338a8c716e32365379e41b0c27624792f23c5ce8`。

## CI 记录

- Go CI Run `50281795633`（#1591）Job `155089675210` failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run `50281795474`（#1205）Job `155089674193` failure，`steps=null`、`logs_url=null`。
- 没有实际 Go 命令执行证据；测试仍为已编写、待执行，不能将 runner failure 等同于源码测试失败。
