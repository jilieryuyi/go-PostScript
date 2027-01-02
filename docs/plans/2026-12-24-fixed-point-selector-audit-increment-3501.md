# Increment 3501 — Fixed-point binary token selector audit

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

对照 PLRM Third Edition §3.14.1 / Table 3.12，验证 standalone fixed-point Binary Token（type 137）的 representation selector：合法区间完整接受，所有未分配字节稳定拒绝。

## 规范范围

- 合法 selector：0–47 与 128–175。
- 0–31 / 128–159：32-bit fixed-point，big-endian / little-endian。
- 32–47 / 160–175：16-bit fixed-point，big-endian / little-endian。
- 未分配 selector：48–127 与 176–255，共 160 个值；必须拒绝。

## 已完成

- [x] 核对 `lexer/binary.go:scanBinary` type 137 分支。
- [x] 既有 `TestLexFixedPointRepresentationCodesExhaustive` 覆盖全部 96 个合法 selector。
- [x] 在既有 `lexer/lexer_test.go` 增加 `TestLexFixedPointRejectsEveryUnassignedRepresentation`，覆盖全部 160 个未分配 selector。
- [x] 每个值均检查 `Next()` / `All()` 的 LexError 分类、消息与位置一致性，以及 cursor 停留在 selector 后的位置。
- [x] 在解析规范矩阵增加 BT-12；提交 `ffa84826abd6cd240b62a49a0cd55e41c95790aa`。
- [x] 无生产代码修改、无新增测试文件、无新增依赖。

## 验收结果

- [x] 用户反馈最新 main 全量 `go test ./... -count=1 -v -timeout 300s` 全部通过；type 137 的 96 个合法 selector 与 160 个未分配 selector 测试通过。
- [x] BT-12 状态提升为 verified；未修改生产代码、未新增测试文件。

## 验收

- 96 个合法 selector 全部有正向 exhaustive 测试。
- 160 个未分配 selector 全部有负向 exhaustive 测试。
- `Next()` 与 `All()` 错误和 cursor 行为一致。
- 不将单一编码 selector 的全覆盖等同于整体语言解析 100%。

## 状态

COMPLETED / 100% — 96 个合法与 160 个未分配 selector 全域测试通过用户本地全量 Go 测试验证。
