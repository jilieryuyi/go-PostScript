

## 2026-12-18 Parser BOS 顶层递归路径隔离增量 94

- [x] 检查 Parser 顶层 BOS 循环复用 path map 的生命周期。
- [x] 在既有 Parser 测试中增加两个顶层记录共享同一个自循环目标的组合场景。
- [x] 断言第二个顶层记录重新展开目标，并只在嵌套访问时闭合循环。
- [x] 测试集中在 parser/parser_test.go 既有函数，无新增测试文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：d2d28d063b42ae7404f6aef8340bd45b3d7bee9a；计划：docs/plans/2026-12-18-parser-coverage-increment-94.md。


### Increment 94 — CI 原始记录

- Go CI Run `50287455673`（#1608），Job `155108873706`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- Runner Diagnostic Run `50287455630`（#1222），Job `155108872872`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- 无 Go 测试输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 94 — CI 验证状态

- [x] 复核 Go CI #1608 / Runner Diagnostic #1222。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：d2d28d063b42ae7404f6aef8340bd45b3d7bee9a；计划：docs/plans/2026-12-18-parser-coverage-increment-94.md。
