# Parser / Lexer 覆盖率增量计划 2026-12-18-05

> 分支：`main`
> 本轮开始 HEAD：`6765025c21ee190c01a72f75a925e149fea8f728`
> 本轮重点：让文档归档提交也触发现有 Go CI，使每轮增量均有机会获得真实测试与覆盖率报告。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P5-01 | 审查现有 CI 触发条件与覆盖率步骤 | 已完成 | 确认 push / pull_request path filters |
| P5-02 | 将 docs/** 纳入 Go CI push / pull_request 触发范围 | 待提交 | 只调整触发路径，不改变测试门禁 |
| P5-03 | 让本轮文档提交触发 CI | 待验证 | GitHub Actions 出现本轮 HEAD 对应 run |
| P5-04 | 获取 Lexer / Parser coverprofile 和测试日志 | 待验证 | 下载 artifact / 读取步骤日志 |
| P5-05 | 若取得报告，按未覆盖语句定向补测 | 等待 P5-04 | 测试集中在 lexer/lexer_test.go、parser/parser_test.go |
| P5-06 | 若 Runner 仍未启动，记录故障并继续其他审计 | 待验证 | 明确区分 Runner 故障与源码测试失败 |
| P5-07 | 同步计划、状态、日志 | 待提交 | 三份文档一致 |

## 审查结论

- 当前 `.github/workflows/ci.yml` 已执行 `go test ./...`，分别生成 `lexer.cover` / `parser.cover`，运行 `go tool cover -func` 并要求两个包达到 100.0%。
- CI 也配置了 Race、Lexer/Parser Fuzz 和 Vet。
- 但 push / pull_request 的 paths 仅包含 Go 源文件、go.mod、go.sum 和 workflow 文件，不包含 `docs/**`。因此纯计划/状态/日志归档不会触发 CI。
- 本轮只扩大触发路径，不降低或绕过任何测试与覆盖率门禁。
- 本地执行环境仍无法解析 github.com；真实验收依赖 GitHub-hosted runner。CI 失败不阻塞后续静态审查和计划推进。

## 后续

1. 观察本轮触发的 CI run 是否成功分配 Runner。
2. 若进入执行步骤，获取完整测试结果与覆盖率 artifact。
3. 若未进入步骤，记录 Runner 元数据并继续审查尚未覆盖的源码区域，不重复已审计模块。
