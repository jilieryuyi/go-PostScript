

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
