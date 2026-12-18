# 开发增量计划 2026-12-18-18

> 分支：`main`
> 基线：`bd4c95c317d3003adcc15789dfdd8f506bc8d434`
> 主题：执行预算耗尽时的控制 marker 清理与状态边界。
> 测试布局：仅扩展 `vm/vm_test.go`。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P18-01 | 审查 Tick 在普通对象、marker 和控制操作符路径上的调用位置 | 已完成（静态审查） | 明确预算耗尽发生点与 Execute defer 清理行为 |
| P18-02 | 覆盖 loop 多轮运行时预算耗尽 | 计划中 | 返回 ErrExecutionLimit，执行栈清空，context 原栈恢复 |
| P18-03 | 覆盖 repeat 迭代 marker 处预算耗尽 | 计划中 | 不误报成功完成，执行栈清空 |
| P18-04 | 覆盖 stopped 过程内预算耗尽 | 计划中 | 返回预算错误而非 false，marker 清理 |
| P18-05 | 验证预算耗尽后的 operand side effects 与步骤计数 | 计划中 | 已完成的操作数副作用保留，steps 不超过预算 |
| P18-06 | gofmt、go test ./... | 待执行 | 取得真实 Go Runner 命令输出 |
| P18-07 | Lexer / Parser 独立 coverprofile 与各自 100% | 未完成 | 分别生成 coverprofile 并由 go tool cover 验收 |
| P18-08 | Race / Fuzz / Vet | 待执行 | 取得真实命令结果 |
| P18-09 | 更新状态、日志并归档计划 | 待完成 | 完成与待执行项如实记录 |

## 实施原则

- 首轮仅增加 VM 集成测试，测试集中于 `vm/vm_test.go`。
- 预算耗尽应作为执行错误返回；不能把被中断的 stopped 过程错误标记为正常完成。
- 不因测试尚未执行而声称通过；CI 缺少 steps/logs 时照实归档并继续开发。
