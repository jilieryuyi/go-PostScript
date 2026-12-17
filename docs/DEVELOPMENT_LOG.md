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
- 启动 Lexer 首轮实现。

### 验证

- 代码尚未形成可在 GitHub 远端直接执行的本地测试结果；提交后需在可运行 Go 环境执行 `go test ./...`。
- 当前能力矩阵为规划索引，未实现项目功能不得标记为 supported/conformant。

### 下一步

1. 完成 Lexer 核心 token 与字符串扫描。
2. 补齐 Lexer 表驱动测试和错误测试。
3. 在本地运行测试并修正。
4. 进入 Parser 设计与实现。
