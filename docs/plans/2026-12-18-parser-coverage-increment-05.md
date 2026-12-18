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


## 执行结果（更新）

- P5-02 已完成：`.github/workflows/ci.yml` 的 push / pull_request paths 已加入 `docs/**`，提交 `74f9d707d7e7c0c194b7413ec9f2607c93268978`。
- P5-03 已完成：文档触发验证产生 Go CI Run #1359（`50246778219`）。
- P5-04 未完成：Run #1359 的 Job steps 为空，日志下载返回 404 BlobNotFound，未生成覆盖率 artifact。
- 为隔离主 Runner 池，新增 ubuntu-slim 独立 Go 验证路径，提交 `216f9fa958612f1bb1fd7d7f73a1c8e664ec9c8c`；该路径包含 go test ./...、双包覆盖率和 100.0% 门禁。
- 修正该 workflow 的覆盖率报告换行输出，提交 `aaf66661dd823b7845f3472d6f88c9d39b805ead`。
- 两条路径均被触发：主 CI Run #1360（`50246862343`）和 ubuntu-slim Runner Diagnostic（`50246862288`）。两者均失败且 steps=[]；均未进入 checkout / setup-go / go test，未产生 artifact。
- P5-06 已完成：已证实主 `ubuntu-24.04` 与备用 `ubuntu-slim` 两条 Runner 路径均未启动任何步骤。此为托管 Runner 启动问题，不能归因于 Go 源码。
- P5-05 / P5-08（实际覆盖率验收）仍未完成；没有 coverprofile 就不新增猜测性测试。
