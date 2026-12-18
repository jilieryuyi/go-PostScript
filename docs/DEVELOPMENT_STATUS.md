

## 2026-12-18 Parser BOS 嵌套空边界引用增量 97

- [x] 审查已有精确末尾空引用与对象图测试，确认本轮测试组合场景。
- [x] 增加嵌套引用 offset 等于 object table 长度且 length 为 0 的场景。
- [x] 断言空子数组不产生子节点，且后续兄弟整数 73 不受影响。
- [x] 测试复用既有 graph traversal 函数，无新增测试文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：131fdd503b047b291d8bbf11f047e4701f36ae64；计划：docs/plans/2026-12-18-parser-coverage-increment-97.md。
