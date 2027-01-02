# 开发增量计划 2026-12-18-16

> 分支：`main`
> 基线：`a1576faa98baeb3751cbf305fbcd17ba3e505f9e`
> 主题：条件分支与 repeat 次数边界的 VM 集成测试。
> 测试布局：继续集中在 `vm/vm_test.go`。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P16-01 | 审查 if / ifelse / repeat 的执行调度语义 | 已完成（静态审查） | 确认操作数顺序、选中分支、repeat marker 规则 |
| P16-02 | 覆盖 if true/false | 已编写，待执行 | true 执行过程体，false 不执行；两种情况均消费操作数 |
| P16-03 | 覆盖 ifelse true/false | 已编写，待执行 | 只执行选中过程体，未选中分支无副作用 |
| P16-04 | 覆盖 repeat 0/1/N 次 | 已编写，待执行 | 计数与哨兵结果精确，marker 最终清空 |
| P16-05 | 覆盖条件分支与 repeat 调度容量不足的失败原子性 | 已编写，待执行 | 错误返回后操作数完整保留，执行栈不被部分修改 |
| P16-06 | gofmt、go test ./... | 待执行 | 取得真实 Go Runner 命令输出 |
| P16-07 | Lexer / Parser 各自语句覆盖率达到 100% | 未完成 | 分别生成 coverprofile 并由 go tool cover 验收 |
| P16-08 | Race / Fuzz / Vet | 待执行 | 取得真实命令结果 |
| P16-09 | 更新状态、日志并归档计划 | 待完成 | 完成与待执行项如实记录 |

## 实施原则

- 仅在既有 `vm/vm_test.go` 增加测试，不创建同模块碎片测试文件。
- 首轮不改生产代码；若新增用例揭示实际缺陷，再追加最小修复及回归断言。
- CI 无执行步骤或日志时不得宣称测试通过，但不阻塞后续开发。
- Lexer/Parser 100% 覆盖率必须以真实 coverprofile 验收。

## 实施记录

- 在 `vm/vm_test.go` 新增 `TestConditionalOperatorsExecuteOnlySelectedProcedures`，覆盖 if true/false、ifelse true/false，检查仅选中分支产生结果，未选中分支不执行。
- 新增 `TestRepeatExecutesProcedureExactNumberOfTimes`，覆盖 repeat 0、1、4 次，使用累加结果验证实际执行次数，并断言执行栈清空。
- 新增 `TestControlOperatorSchedulingOverflowPreservesOperands`，覆盖 if、ifelse、repeat 的执行栈调度容量不足，断言 ErrStackOverflow、原操作数深度/顺序/类型/值/过程体长度保留，且执行栈清空。
- 测试均集中在既有 `vm/vm_test.go`；未修改生产代码，未新增测试文件。
- 测试提交：`f5e6b06392b5d47545b1530785ce09dc80c6ae3a`、`a4b71f84ce78fbae033c22c68bd628e91f6122cd`、`a78290b378ac72fee9bbcd7376cda0cf8decfe23`。
- Go CI Run `50280651941`（#1587）Job `155085800865` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280651938`（#1201）Job `155085799814` 同样无 steps/logs。
- 无可核验的 Go 命令执行证据；测试状态仍为已编写、待执行，未宣称通过。
