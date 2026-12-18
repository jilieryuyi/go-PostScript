# 开发增量计划 2026-12-18-14

> 分支：`main`
> 基线：`0309a17d00ffdbdb2484689d5162efc4e3cbfdd4`
> 主题：VM 控制流操作符缺少活动执行栈时的失败原子性。
> 测试布局：只扩展 `vm/vm_test.go`。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P14-01 | 审查 if / ifelse / repeat / loop / stopped 对活动 ExecutionStack 的依赖 | 已完成（静态审查） | 均通过 activeExecutionStack 检查 |
| P14-02 | 为五个操作符构造合法操作数但不提供 ExecutionStack | 已完成（用例设计） | 覆盖全部五种控制流操作符 |
| P14-03 | 增加缺少执行栈时的失败原子性回归测试 | 已编写，待执行 | 每个操作符均返回错误且操作数栈内容/顺序完全不变 |
| P14-04 | gofmt、go test ./... | 待执行 | 需要真实 Go Runner 输出 |
| P14-05 | Lexer / Parser 各自语句覆盖率达到 100% | 未完成 | 分别生成 coverprofile 并由 go tool cover 验收 |
| P14-06 | Race / Fuzz / Vet | 待执行 | 取得真实命令结果 |
| P14-07 | 更新状态、日志并归档计划 | 待完成 | 完成项、待执行项及证据如实记录 |

## 实施原则

- 本轮先补 VM 操作符上下文缺失的负向路径，不改生产代码，除非测试揭示实际缺陷。
- 所有控制流测试继续集中在 `vm/vm_test.go`。
- CI 无执行步骤/日志时不宣称测试通过；CI 故障不阻塞可审查的后续开发。
- Lexer/Parser 100% 是独立验收门槛，不用 VM 测试数量替代。

## 实施记录

- 在 `vm/vm_test.go` 新增 `TestControlOperatorsRequireExecutionStackWithoutConsumingOperands`，覆盖 `if`、`ifelse`、`repeat`、`loop`、`stopped` 五个操作符。
- 每个子测试提供类型合法的操作数，但不设置 `ExecutionStack`；断言操作符返回错误、操作数深度不变、每个操作数的 Kind/Value/Executable 与原顺序保持一致。
- 代码提交：`8aec143130f55e0231539e518493f138c2503c6a`。未修改生产代码、未新增测试文件。
- Go CI Run `50280130289`（#1583）失败；Job `155084031354` 返回 `steps=null`、`logs_url=null`，没有 Go 命令执行证据。Runner Diagnostic Run `50280130295`（#1197）同样无 steps/logs。
- 该结果属于 Runner/Job 未启动可观察步骤，不能判定测试失败，也不能判定测试通过；测试状态仍为已编写、待执行。
