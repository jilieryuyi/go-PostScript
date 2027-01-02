# 开发增量计划 2026-12-18-02

> 分支：`main`
> 基线提交：`e6418c3793ce0fed348153e0b5dc157c7db55002`
> 本增量代码提交：`34bcbb4d47cbd4793aae213c81fe36f7358e73f5`
> 目标：继续推进 PostScript Parser 集成边界与 Lexer/Parser 100% 语句覆盖率；CI 启动故障不作为停止开发的条件。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P2-01 | 核对 main 基线、最近提交及测试文件组织 | 已完成 | 基线为 e6418c3；Parser 测试仍集中于 parser/parser_test.go，Lexer 测试仍集中于 lexer/lexer_test.go |
| P2-02 | 补充 ParseSourceWithSystemNameResolver 端到端集成测试 | 已编写，待执行 | 自定义 resolver 解析二进制 literal/executable system-name；AST Token.Kind、Value、Executable 均断言正确 |
| P2-03 | 执行 gofmt、go test ./... 与 Lexer/Parser 独立 coverprofile | 未完成（执行环境阻塞） | 取得真实命令结果及非空 lexer.cover、parser.cover |
| P2-04 | 按实际 coverprofile 补齐 Lexer/Parser 未覆盖语句 | 未开始 | 所有补测对应真实未覆盖行；测试仍按模块集中 |
| P2-05 | Lexer 与 Parser 分别达到 100.0% 语句覆盖率 | 未完成 | go tool cover -func 报告两包 total 均为 100.0% |
| P2-06 | 执行 Race、三组 Fuzz 与 Vet | 未开始 | 记录实际执行结果；环境问题单独标记，不伪报通过 |

## 本轮审计与实施

- 最近确认的 main 提交为 `e6418c3793ce0fed348153e0b5dc157c7db55002`（PostScript integer division/modulo tests）；本轮以其为基线继续开发。
- 审查 `parser/parser.go` 的 `ParseSourceWithSystemNameResolver`：该公开入口把 resolver 传入 Lexer，再把解析后的 token 交给 Parser。Lexer 已分别测试二进制 system-name 的 literal 与 executable 解码，但 Parser 公共入口缺少同一条链路的端到端断言。
- 已在既有 `parser/parser_test.go` 增加 `TestParseSourceWithSystemNameResolverPreservesNameAttributes`，使用二进制 token 145/146 和自定义 resolver，验证解析后的名称值、Token.Kind 与 Node.Executable 属性。
- 没有新增测试文件；未改动生产解析逻辑。
- 代码提交：`34bcbb4d47cbd4793aae213c81fe36f7358e73f5`。该测试目前仅代表“已编写”，尚未执行，不得标记为通过或覆盖率已提升。

## CI 基线状态

- 基线提交 `e6418c3` 对应 Go CI Run `50276578171`（#1569），Job `155071941338` completed/failure，Jobs API 的 `steps=null`。
- 同提交 Runner Diagnostic Run `50276577993` 的 Job `155071939407` 同样 failure 且无 steps。
- 现有证据无法证明 checkout、Go setup、gofmt、go test 或覆盖率步骤启动。该失败不归类为源码测试失败，也不归类为测试通过。
- 本轮没有可用 Go 执行结果或 coverprofile；Lexer/Parser 覆盖率继续标记为**未测量**，100% 目标未验收。

## 下一步顺序

1. 检查本轮测试提交触发的 CI Job；若仍无 steps，记录后继续静态审查，不重复重试无步骤 Job。
2. 继续核对 Parser 对外入口、resolver、错误透传和 AST 属性；只补有源码依据的集成边界，不制造重复测试。
3. 一旦获得执行环境，先运行 gofmt 与 go test ./...，再分别生成 Lexer/Parser coverprofile。
4. 根据真实未覆盖语句集中补测，随后执行 Race、Fuzz、Vet。
5. 每轮继续增量归档计划、状态和开发日志。任何未运行项目都保留“待执行/未测量”状态。


## 提交后 CI 复核（2026-12-18）

- Parser 集成测试提交 `34bcbb4d47cbd4793aae213c81fe36f7358e73f5` 对应 Go CI Run `50276995768`（#1570），Job `155073338177` completed/failure，Jobs API 返回 `steps=null`。
- 同提交 Runner Diagnostic Run `50276995719` 的 Job `155073337142` 同样 failure 且 `steps=null`。
- 没有可观察的 checkout、Go setup、gofmt、go test 或 coverprofile 步骤；测试状态仍为“已编写、未执行”。CI 故障不阻断后续静态开发。
