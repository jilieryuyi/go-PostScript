

## 2026-12-18 Parser BOS 多层共享循环图增量 95

- [x] 审查既有 BOS 图遍历、重叠区间、共享引用和循环深度测试，避免重复单层用例。
- [x] 在既有图遍历测试中增加两个兄弟分支共享多层嵌套循环子图的菱形引用图。
- [x] 验证两个分支均完整展开，回边正确闭合为有限节点。
- [x] 修改一个分支的标量叶节点，确认另一个分支 AST 不受影响。
- [x] 测试集中在 parser/parser_test.go 既有函数，无新增测试文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：40094c64fec601ca659cb27dcb7f7ad6cf479560；计划：docs/plans/2026-12-18-parser-coverage-increment-95.md。
