# 开发增量计划 2026-12-18-04

> 分支：`main`
> 基线：`3f959adf47c2ebe2ab1ec4287f4dd5944f11a4ea`
> 代码提交：`61b841ef8cc03291a5132ede6c09bfd06c9b8bd3`
> 目标：验证 VM 可执行名称别名解析在自引用情况下受执行预算约束，并检查失败退出后的运行时清理。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P4-01 | 核对 main HEAD、VM 执行路径与现有预算测试 | 已完成 | 确认字典解析后 executable NameKind 会重新入执行栈；已有通用预算测试 |
| P4-02 | 增加自引用 executable-name alias 预算回归测试 | 已编写，待执行 | self-alias 必须以 ErrExecutionLimit 终止，Steps 等于预算 |
| P4-03 | 验证 Execute 失败后执行栈清理及 Context.ExecutionStack 恢复 | 已编写，待执行 | 错误返回后 ExecutionStack.Len()==0，原 Context.ExecutionStack 恢复 |
| P4-04 | 检查 Go CI Run #1572 是否启动实际步骤 | 进行中 | 获取 job/steps；无 steps 时如实记录并继续开发 |
| P4-05 | gofmt、go test ./...、Lexer/Parser coverprofile | 未完成 | 取得真实执行结果及两包覆盖率报告 |
| P4-06 | 依据真实覆盖缺口补齐 Lexer/Parser | 未开始 | 补测对应 coverprofile 未覆盖语句，不新增分散测试文件 |
| P4-07 | Lexer、Parser 各自达到 100% 语句覆盖率 | 未完成 | go tool cover -func 两包 total 均为 100.0% |
| P4-08 | Race、Fuzz、Vet | 未开始 | 实际命令结果归档；未执行不得标记完成 |

## 本轮审查与实现

- main 基线提交：`3f959adf47c2ebe2ab1ec4287f4dd5944f11a4ea`。
- 审查 `vm/execution.go`：字典中解析到非操作符对象时调用 `scheduleObject`；可执行名称会重新压入执行栈，再次走动态名称查找。若名称指向自身，解释器应持续消耗执行预算并以 `ErrExecutionLimit` 退出。
- 审查 `vm/operator.go`：内建操作符执行本身通过 `ExecutionContext.Tick` 计入预算。此前覆盖一般预算耗尽与 loop/repeat，但没有直接覆盖字典自引用 executable-name alias 的终止行为。
- 已在既有 `vm/vm_test.go` 增加 `TestInterpreterBoundsSelfReferentialExecutableNameAliases`。测试将 userdict 中 `again` 定义为指向自身的 executable NameKind，执行 `again`，断言错误为 `ErrExecutionLimit`、Steps 精确为 5，并验证失败后执行栈清空、Context.ExecutionStack 恢复。
- 未新增测试文件，未改动生产代码。测试已提交，尚未取得执行结果。

## CI 与验证说明

- 本轮代码提交触发 Go CI Run `50277887786`（#1572）及 Runner Diagnostic Run `50277887671`（#1186）；初次检查时均为 queued。
- 等待获取 jobs/steps 结果；只有真实执行输出才可标记测试通过。
- 当前 Lexer/Parser 没有 coverprofile，覆盖率仍未测量，100% 目标未验收。

## 后续顺序

1. 复核 Run #1572/#1186；若无 steps，归档基础设施问题但继续开发。
2. 继续审查 VM 的错误路径、执行预算和状态恢复边界，优先覆盖真实遗漏语义。
3. 获取 Go 执行环境后先 gofmt，再 go test ./...，分别生成 lexer/parser coverprofile。
4. 仅依据实际 coverprofile 补齐未覆盖语句，保持测试文件按模块集中。
5. 每轮增量归档计划、状态、日志，逐项标记完成/待执行/未开始。


## CI 复核（2026-12-18）

- Go CI Run `50277887786`（#1572）Job `155076366634` completed/failure，Jobs API 返回 `steps=null`。
- Runner Diagnostic Run `50277887671`（#1186）Job `155076365984` completed/failure，同样无 steps。
- 没有可核验的 checkout、Go setup、gofmt 或 go test 执行输出。P4-02/P4-03 维持“已编写、待执行”，CI 基础设施故障不阻断开发。
