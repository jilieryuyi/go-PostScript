

## 2026-12-18 Parser BOS 重复末尾空引用增量 98

- [x] 审查上一轮嵌套末尾空引用覆盖。
- [x] 增加两个不同数组记录引用同一末尾空区间的测试。
- [x] 验证两个空数组独立物化，且后续整数 73 不受影响。
- [x] 修改第一个 AST 空数组的 Children，验证第二个节点无 alias。
- [x] 测试复用既有 graph traversal 函数，无新增测试文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：9e3fb9eedc52f4919502642fbfbcd863da186aee；计划：docs/plans/2026-12-18-parser-coverage-increment-98.md。
