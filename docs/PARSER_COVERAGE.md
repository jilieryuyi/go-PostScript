## 2026-12-17 — main HEAD 7fd4ac3：Parser 覆盖率门禁与 Runner 复核

- 当前 `main` HEAD：`7fd4ac359fed8d4620c93d40847782aa25fa7baa`。
- 测试组织保持集中：Lexer `lexer/lexer_test.go` 171 个 Test/Fuzz 声明；Parser `parser/parser_test.go` 115 个 Test/Fuzz 声明。声明数量不代表执行次数或语句覆盖率。
- Go CI Run `50044083867` 第 3 次尝试 Job `154274690231` 失败，`runner_id=0`、`steps=[]`。Runner Diagnostic Run `50044083696` 第 3 次尝试中，Ubuntu Job `154274590253` 和 Windows Job `154274590711` 同样失败，均未分配 runner、没有步骤执行。
- CI 已配置独立 Lexer/Parser coverprofile、全量测试、race、fuzz、vet。当前没有 coverprofile 或 `go tool cover -func` 输出；覆盖率状态为**未测量**，不是 0%，也不能宣称已达到 100%。
- Parser 静态审查覆盖 EOF/尾随 token、复合结构/字典闭合、原子 payload 验证、BOS 类型与引用边界、循环引用和深度限制、token 快照克隆等路径。静态检查不能代替行覆盖率证据。
- 后续门禁：先获得可用 runner 并执行 `go test ./...`；分别采集 `go test -coverprofile=lexer.cover ./lexer` 和 `go test -coverprofile=parser.cover ./parser`；检查 `go tool cover -func` 输出，只针对真实未覆盖语句扩充既有测试文件，随后重新运行全套质量检查。