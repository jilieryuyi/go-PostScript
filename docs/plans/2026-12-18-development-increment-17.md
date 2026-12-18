# 开发增量计划 2026-12-18-17

> 分支：`main`
> 基线：`ca37a0e52cfe01e1fddd67d029fda16729b1a724`
> 主题：嵌套 loop/repeat/stopped 的 marker 边界与跨作用域恢复。
> 测试布局：仅扩展 `vm/vm_test.go`。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P17-01 | 复核 execution marker 的压栈、重入和移除语义 | 已完成（静态审查） | 明确 exit 最近 loop/repeat、stop 最近 stopped 的边界 |
| P17-02 | 覆盖 repeat 内嵌套 loop 的 exit | 已编写，待执行 | exit 只终止最近 loop，外层 repeat 继续剩余轮次 |
| P17-03 | 覆盖 stopped 内嵌套 loop 的 stop | 已编写，待执行 | stop 清理到最近 stopped，外层程序继续执行 |
| P17-04 | 覆盖 loop 内嵌套 stopped 的正常结束与 stop | 已编写（正常结束路径），待执行 | stopped 结果布尔值正确，loop 可由后续 exit 正常终止 |
| P17-05 | 验证异常后 execution stack 清空及 context stack 恢复 | 已编写，待执行 | 失败后可复用 interpreter，外部 execution stack 恢复 |
| P17-06 | gofmt、go test ./... | 待执行 | 取得真实 Go Runner 命令输出 |
| P17-07 | Lexer / Parser 各自语句覆盖率达到 100% | 未完成 | 分别生成 coverprofile 并由 go tool cover 验收 |
| P17-08 | Race / Fuzz / Vet | 待执行 | 取得真实命令结果 |
| P17-09 | 更新状态、日志并归档计划 | 待完成 | 完成与待执行项如实记录 |

## 实施原则

- 控制流测试集中在既有 `vm/vm_test.go`，不新增零散测试文件。
- 首轮仅新增集成测试；如发现 marker 清理缺陷，再增加最小生产修复。
- CI 无执行步骤或日志时不得宣称测试通过，但不阻塞后续开发。
- Lexer/Parser 100% 覆盖率必须以真实 coverprofile 验收。

## 实施记录

- 新增 `TestExitInsideLoopNestedInRepeatPreservesOuterRepeat`：repeat 内启动 loop，exit 只退出最近 loop，repeat 仍完成三轮；累加结果为 33，确保循环后哨兵不执行。
- 新增 `TestStopInsideLoopNestedInStoppedDiscardsOnlyStoppedScope`：stopped 内启动 loop，stop 跨过内层 loop 清理到最近 stopped marker，返回 true，外层程序继续执行。
- 新增 `TestStoppedNormalCompletionInsideLoopCanExitLoop`：loop 内 stopped 正常结束返回 false，随后 exit 退出 loop，后续外层语句执行。
- 新增 `TestNestedLoopExecutionErrorRestoresContextAndAllowsReuse`：嵌套 loop 中出现未定义名称后，execution stack 清空、context 恢复先前 execution stack，interpreter 可再次执行。
- 所有测试集中在 `vm/vm_test.go`，未新增测试文件，未修改生产代码。
- 测试提交：`80cd804a5e69c258ba28470e3342c4ece30df994`。
- Go CI Run `50280947885`（#1588）Job `155086830786` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280947967`（#1202）Job `155086830330` 同样无 steps/logs。
- 无可核验的 Go 命令执行证据；测试状态仍为已编写、待执行，未宣称通过。
