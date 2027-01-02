# 二进制 Token 扫描器入口状态防护增量计划 2026-12-18-20

> 目标分支：`main`
> 范围：`lexer/binary.go` 的 `scanBinary` 内部入口状态
> 测试组织：复用 `lexer/lexer_test.go` 中既有 `TestScanBinaryEntryGuards`，未新增测试文件。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P20-01 | 审查 scanBinary 入口 nil / EOF / offset / introducer 防护 | 已完成 | 对照 scanBinaryObjectSequence 的边界检查 |
| P20-02 | 为负偏移与超出输入长度增加显式错误 | 已完成 | 非法 offset 在 peek 前返回 LexError |
| P20-03 | 将两个非法 offset 用例并入现有扫描器 guard 测试 | 已完成 | 覆盖负值、超过 len(src)，并验证状态不被修改 |
| P20-04 | 回读核对生产代码与测试修改 | 已完成 | GitHub main 文件回读确认 |
| P20-05 | 执行 Go 测试 / 获取 CI 证据 | 未完成 | 当前执行环境尚无实际测试结果 |
| P20-06 | 更新增量计划与滚动文档 | 已完成 | 计划、状态、日志归档 |

## 代码变更

1. `lexer/binary.go`：`scanBinary` 在调用 `eof` / `peek` 前检查 `off < 0 || off > len(src)`，返回带调用位置的 `LexError`。
2. `lexer/lexer_test.go`：扩展现有 `TestScanBinaryEntryGuards`，覆盖负偏移与超出输入长度；记录预期偏移值以验证失败路径不消费输入。

提交：
- `3b1e5a81aa4fb25d47d0b77e7952998d3fe8dea9` — production guard
- `68733fd59f00730c18acfcbd156fe8cb943de88c` — initial test cases
- `a0e6a11d69c28a4a374ce690f2d85563a9067104` — assert original invalid offsets remain unchanged

## 验证状态

- 已从 GitHub 回读 `binary.go` 与 `lexer_test.go`，确认 guard 和两个用例存在。
- 本轮没有可用本地仓库副本；容器此前无法解析 github.com，不能声称执行了 go test。
- 最近一次 CI 重试仍然在 job 启动前失败（steps/logs 为空）；新代码提交对应的 CI run 尚未返回可用结果。
- Lexer / Parser coverprofile 未生成，100% 语句覆盖率未验收。

## 下一步

优先获取可执行的 CI job / coverage artifact；继续逐模块审查时，以可证明的未覆盖分支为准，不做重复测试堆积。
