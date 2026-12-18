# Parser Parse 生命周期、并发缓存与输入快照增量计划 2026-12-18-12

> 分支：`main`
> 基线 HEAD：`0d1d28656b73321250660ea70d775e22dd57627d`
> 目标：审查 Parser 的一次性 Parse 生命周期、并发调用、成功/失败缓存及构造时输入快照隔离；核对既有集中测试，避免重复测试和无依据改动。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P12-01 | 核对 main HEAD、分支及最新 CI | 已完成 | 记录基线 SHA、Run/Job 状态 |
| P12-02 | 审查 Parse / parse / sync.Once 生命周期 | 已完成（静态） | 成功、失败及重复调用行为一致 |
| P12-03 | 审查 New 的 Token slice 与可变 payload 快照隔离 | 已完成（静态） | caller 修改不影响 Parser 快照 |
| P12-04 | 对照并发成功/失败、缓存和快照测试 | 已完成 | 测试集中于 parser/parser_test.go |
| P12-05 | 判断是否存在可证实的独立测试/生产缺口 | 已完成（静态） | 不凭声明数量或猜测添加用例 |
| P12-06 | 执行 gofmt、go test ./... 与 Race | 未完成（无可用 Runner） | 获得真实命令输出 |
| P12-07 | 生成 Lexer / Parser 独立 coverprofile | 未完成 | 获得两份非空 profile 和逐函数报告 |
| P12-08 | 按真实未覆盖语句补测并分别验收 100.0% | 未完成 | 仅以 go tool cover 实测报告验收 |
| P12-09 | 同步滚动计划、状态和开发日志 | 已完成 | 三份文档及本增量计划均归档 |
| P12-10 | 清理 CI 文档路径触发，避免仅归档计划时反复创建无效 Job | 已完成 | push / pull_request 不再因 docs/** 触发；源码、模块和 workflow 仍触发 |

## 审查结果

- `Parser.Parse` 对 nil receiver 返回 SyntaxError；正常实例通过 `sync.Once` 只执行一次内部遍历，并缓存成功结果或失败错误。
- `NewWithMaxDepth` 复制 Token slice，并通过统一图上下文复制可变 payload，处理共享 slice、重叠 slice view、循环引用和 BOS 对象序列。
- `parser/parser_test.go` 已包含 caller token slice 修改隔离、重复成功/失败缓存、16 个 goroutine 并发共享成功结果/失败结果，以及多类 payload 图克隆与输入隔离测试。
- 本轮未发现可由当前源码与现有测试对照明确证明的独立缺口；不新增重复测试，不猜测性修改生产代码。
- 测试声明和静态审计不能替代实际执行。Lexer / Parser 语句覆盖率仍为未测量，100% 目标未验收。

## CI 记录

- Go CI Run #1395（`50248265743`），Job `154977091617`：failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run #664（`50248265684`），Job `154977090726`：failure，`steps=null`、`logs_url=null`。
- 两个 Job 均无工作流步骤执行证据；不把它们归类为 Go 测试失败或通过，也不让该环境问题阻断后续静态审查与计划推进。

## 下一步

1. 继续对 Lexer / Parser 的公开输入契约和错误边界做静态交叉核对，避免重复已经覆盖的场景。
2. 获取可执行 Go 环境后，优先运行 `gofmt`、`go test ./...`、Race 和两个独立 coverprofile。
3. 只按 `go tool cover -func` 报告补齐未覆盖语句；分别达到 100.0% 后才验收。
4. 测试仍分别集中在 `lexer/lexer_test.go` 和 `parser/parser_test.go`。


## CI 触发治理补充

- 文档归档触发的 Run #1399 / Diagnostic #668 均无执行 steps。
- 已在提交 `3570cd89786770e62bee9e82098ad7b88d6bdfec` 中移除 push / pull_request 的 `docs/**` 路径触发，保留 Go 源码、模块和 workflow 触发。
