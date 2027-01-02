# 开发增量计划 2026-12-18-13

> 分支：`main`
> 基线：`7cce449b509663741b5ed6289920153253154d54`
> 目标：验证 `exit` 在 repeat 嵌套于 loop 时，优先退出最近的 repeat scope，且不误清理外层 loop；随后外层 loop 可继续执行并由自己的 exit 终止。
> 测试布局：仅扩展既有 `vm/vm_test.go`，不新增测试文件。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P13-01 | 审查 `operatorExit` 对 markerRepeat / markerLoop 的逆序查找 | 已完成（静态审查） | 最近的 repeat/loop marker 被选中 |
| P13-02 | 设计 repeat 嵌套 loop 的双层 exit 场景 | 已完成 | 第一次 exit 只结束 repeat，第二次 exit 结束外层 loop |
| P13-03 | 在 `vm/vm_test.go` 增加回归测试 | 已编写，待执行 | 断言 repeat 尾部哨兵、loop 后哨兵均不执行，外层计数恰为 1 |
| P13-04 | 验证执行栈清理及操作数结果 | 已写入断言，待执行 | Execute 成功，结果栈仅保留整数 1，执行栈长度为 0 |
| P13-05 | gofmt 与 `go test ./...` | 待执行 | 取得真实命令输出；无可执行 Runner 时如实保留待执行 |
| P13-06 | Lexer / Parser 独立 coverprofile 并达到 100% | 未完成 | 两个包各自 `go tool cover -func` 总覆盖率为 100.0% |
| P13-07 | Race / Fuzz / Vet | 待执行 | 取得真实执行结果 |
| P13-08 | 更新开发状态、日志并归档本轮计划 | 待完成 | 计划、状态、日志均提交到 main，明确完成与未完成项 |

## 实施边界

- 不修改生产代码，除非回归测试揭示可复现的语义缺陷。
- VM 控制流测试只放在 `vm/vm_test.go`。
- CI Runner/Job 无 steps、无 logs 时，不得标记测试通过；但继续推进可静态确认的开发工作。
- Lexer/Parser 100% 覆盖率必须由真实 coverprofile 验收，静态审查和测试数量不能替代覆盖率数据。

## 本轮执行记录

- 静态审查 `vm/operator.go` 的 `operatorExit`：从执行栈顶部向下查找最近的 loop/repeat marker，清除该 marker 及其上方待执行对象。
- 在既有 `vm/vm_test.go` 新增 `TestExitTargetsNearestRepeatBeforeEnclosingLoop`：外层 loop 内先执行 repeat；repeat body 的第一次 exit 应只清理 repeat marker，随后外层 body 的第二次 exit 应能找到并清理 loop marker。
- 测试断言 repeat 后哨兵 99 与 loop 后哨兵 88 均不执行，计数结果为整数 1，execution stack 清空。
- 测试代码提交：`33cd013a160568cf4dfb6986b9a7e1b6c58fed40`；未修改生产代码、未新增测试文件。
- 测试尚未在可执行 Go 环境运行，不能标记为通过。
