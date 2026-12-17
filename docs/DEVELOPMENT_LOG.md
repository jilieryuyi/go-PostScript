# 开发日志

## 2026-12-17 — 项目启动与首轮实现

### 基线

- 已建立项目目标与总体路线图：`docs/DEVELOPMENT_PLAN.md`。
- 本轮开始时仓库仅有 README 和开发计划文档，尚无 Go 源码或测试。
- 按计划在 `main` 分支直接开发。

### 本轮工作

- 建立架构边界与依赖方向：`docs/ARCHITECTURE.md`。
- 建立操作符能力矩阵初始索引：`docs/OPERATOR_SUPPORT.md`。
- 建立词法/语法能力矩阵：`docs/SYNTAX_SUPPORT.md`。
- 初始化 Go Module：`go.mod`（Go 1.22）。
- 实现 Lexer 首版：数字、名称与名称转义、注释、字符串（括号/十六进制/ASCII85）、定界符和源位置。
- 添加 Lexer 集中测试：`lexer/lexer_test.go`，覆盖名称转义、字符串转义、十六进制/ASCII85 字符串、行结束符归一化和错误输入。
- 实现 Parser 首版：顶层对象、数组、过程、字典的递归结构解析及错误检测，并加入可配置的复合结构最大嵌套深度（默认 256）。
- 添加 Parser 测试：`parser/parser_test.go`。

### 验证

- 已编写 Lexer/Parser 测试，但当前执行环境无法解析 github.com，无法克隆仓库到本地，因此本轮未能实际运行 `go test ./...`；不得将测试标记为通过。
- 需在可访问仓库的 Go 环境运行 `gofmt -w lexer parser`、`go test ./...`、`go vet ./...`，发现问题后优先修正。
- 当前能力矩阵为规划索引，未实现项目功能不得标记为 supported/conformant。

### 下一步

1. 在可联网 Go 环境格式化并运行 Lexer/Parser 测试，修复编译和行为问题。
2. 对照 PostScript Language Reference 核验数值、名称、字符串和定界符边界。
3. 完善 Parser 的对象语法与深度限制。
4. 进入 Object Model 设计与实现。
