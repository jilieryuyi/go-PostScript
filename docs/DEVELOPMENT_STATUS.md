

## 2026-12-18 Parser BOS 递归路径成功退出清理增量 96

- [x] 审查已有错误退出路径清理测试与循环引用测试。
- [x] 增加成功嵌套展开后只清理本次新增路径标记的断言。
- [x] 增加双节点循环正常闭合后保留调用方 sentinel 的断言。
- [x] 保留原有错误返回路径测试；所有场景仍集中在同一个既有测试函数。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：482c395e673752dc2d247996666e173a18e5c3ce；计划：docs/plans/2026-12-18-parser-coverage-increment-96.md。


### Increment 96 — CI 原始记录

- Go CI Run `50287990011`（#1610），Job `155110692317`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- Runner Diagnostic Run `50287989987`（#1224），Job `155110691959`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- 无 Go 测试输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 96 — CI 验证状态

- [x] 复核 Go CI #1610 / Runner Diagnostic #1224。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：482c395e673752dc2d247996666e173a18e5c3ce；计划：docs/plans/2026-12-18-parser-coverage-increment-96.md。
