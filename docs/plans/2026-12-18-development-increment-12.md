# 开发增量计划 2026-12-18-12

> 分支：`main`
> 基线：`f1ee427754499f86f45f58bde6b40591cf9ec374`
> 目标：验证 `exit` 退出内层 loop 时，不会误清除位于 loop 外层的 stopped scope；保持同模块测试集中管理。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P12-01 | 审查 `operatorExit` 对 loop/repeat marker 的查找与清理范围 | 已完成（静态审查） | 只清理由最近 loop/repeat marker 起的执行项 |
| P12-02 | 在既有 `vm/vm_test.go` 增加 stopped 包裹 loop + exit 回归测试 | 已编写，待执行 | loop 内 exit 丢弃循环剩余项，外层 stopped marker 保留 |
| P12-03 | 验证 loop 后续 stopped 过程体继续执行 | 已写入断言，待执行 | 操作数栈包含后续整数结果及 stopped=false |
| P12-04 | 验证执行栈 marker 完全清理 | 已写入断言，待执行 | Execute 成功后 execution stack 长度为 0 |
| P12-05 | gofmt 与 `go test ./...` | 待执行 | 取得真实命令输出；失败记录具体包与原因 |
| P12-06 | Lexer / Parser 独立 coverprofile，分别达到 100% | 未完成 | `go tool cover -func` 总覆盖率分别为 100.0% |
| P12-07 | Race / Fuzz / Vet | 待执行 | 取得实际执行结果 |
| P12-08 | 更新开发状态、日志并归档本轮计划 | 已完成 | 文件均提交到 main，完成项与未完成项区分明确 |

## 实施边界

- 不修改生产代码，除非回归测试暴露明确且可复现的语义缺陷。
- 不新增测试文件；VM 控制流测试继续集中在 `vm/vm_test.go`。
- CI Runner/Job 启动失败不阻塞后续开发，但不得将无 steps/logs 的 CI 标记为测试通过。
- Parser 100% 语句覆盖率是持续质量目标；没有真实 coverprofile 时保持“未测量/未验收”。

## 本轮实现记录

- 在 `vm/vm_test.go` 新增 `TestExitInsideStoppedLoopPreservesEnclosingStoppedScope`。
- 构造 stopped 包裹 loop；loop body 执行 exit，后续哨兵 99 应被丢弃，loop 后的 42 应继续执行，stopped 最终应返回 false。
- 断言操作数栈为 `42, false`，且 execution stack 清空。
- 未修改生产代码，未新增测试文件。代码提交：`5f0bb42d3231ff1881c9f6da91961d9e2aa4884e`。
- 代码测试仍待真实执行；Lexer/Parser coverprofile 未生成，100% 目标未验收。

## CI 复核

- 代码提交触发 Go CI Run `50279591615`（#1581）与 Runner Diagnostic Run `50279591653`（#1195）。
- 两个 Job 均 failure，但 Jobs API 返回 `steps=null`、`logs_url=null`，没有实际步骤或测试日志。
- 因此本轮测试仍为“已编写、待执行”，不能归类为源码测试失败，也不能归类为通过。
