

## 2026-12-17 — main HEAD 3af4ba6：Parser 覆盖率门禁复核

- 当前 `main` HEAD：`3af4ba68f0ee79960eed7d8d82f04208dfc11b0f`。
- 当前测试组织：`lexer/lexer_test.go` 171 个 Test/Fuzz 声明；`parser/parser_test.go` 115 个 Test/Fuzz 声明。两模块各自集中在一个测试文件中。声明数量不代表执行数量或语句覆盖率。
- 最新 Go CI Run `50042258075`（Job `154267671129`）失败，`runner_id=0`、`steps=[]`；同一提交的 Runner Diagnostic Run `50042258079` 在 Ubuntu Job `154267694873` 和 Windows Job `154267695343` 上也都未分配 runner，均无步骤执行。
- CI 已配置独立 Lexer/Parser coverprofile、全量测试、race、fuzz、vet。当前没有任何 coverprofile 或 `go tool cover -func` 输出；覆盖率状态为**未测量**，不是 0%，也不能宣称已达到 100%。
- Parser 静态审计已覆盖 EOF/尾随 token、复合结构/字典闭合、原子 payload 验证、BOS 类型与引用边界、循环引用和深度限制、token 快照克隆等代码区域。静态检查不能代替行覆盖率证据。
- 后续门禁：先在真实 Go runner 上执行 `go test ./...`；分别采集 `go test -coverprofile=lexer.cover ./lexer` 和 `go test -coverprofile=parser.cover ./parser`；检查 `go tool cover -func` 输出，只针对真实未覆盖语句扩充既有测试文件，随后重新运行全套质量检查。