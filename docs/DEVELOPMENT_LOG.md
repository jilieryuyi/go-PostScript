

## 2026-12-18 — Parser BOS top-level recursion path isolation increment 94

- 扩展既有 `TestParseBinaryObjectSequenceHandlesMutualAndSharedArrayReferences`：两个顶层数组记录均引用对象表索引 0，索引 0 本身为自循环数组。
- 第一个顶层记录闭合自身循环后，第二个顶层记录必须重新展开索引 0，并仅在其嵌套递归访问时闭合循环。
- 测试仍集中在 `parser/parser_test.go` 既有函数，无新增测试函数或测试文件，无生产代码改动。
- 增量计划：`docs/plans/2026-12-18-parser-coverage-increment-94.md`。
- Go 测试、gofmt 和 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。
