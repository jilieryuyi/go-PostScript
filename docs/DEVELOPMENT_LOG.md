

## 2026-12-18 — Parser BOS recursion path successful-exit cleanup increment 96

- 扩展既有 `TestBinaryObjectNodeCleansReferencePathAfterFailure`，保留原有子节点错误返回后的路径清理断言。
- 新增成功展开数组到标量的场景：调用结束后仅保留调用方预置 sentinel，不残留本次访问的索引。
- 新增双节点循环通过 back-edge 正常闭合的场景：正常返回后同样只保留调用方 sentinel。
- 测试集中在 `parser/parser_test.go` 既有函数，无新增测试文件、无生产代码改动。
- 增量计划：`docs/plans/2026-12-18-parser-coverage-increment-96.md`。
- Go 测试、gofmt 和 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。
