# Increment 3503 — Binary string length-domain audit

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

对照 PLRM Third Edition §3.14.1，审计 Binary Token string types 142–144 的长度字段宽度、无符号解释、字节序、精确载荷消费与截断行为。

## 已完成

- [x] 核对 `lexer/binary.go:scanBinary`：type 142 使用无符号 8-bit 长度；type 143 使用 big-endian uint16；type 144 使用 little-endian uint16。
- [x] 在既有 `lexer/lexer_test.go` 新增 `TestLexBinaryStringLengthDomainsAndPayloadBoundaries`。
- [x] type 142 穷举全部 256 个长度值（0–255），验证原始字节载荷、token end/cursor 和后续 token 连续性。
- [x] type 143/144 覆盖长度 0、1、255、256、32767、32768、65534、65535，验证大小端、无符号边界、精确载荷和后续 token 连续性。
- [x] 对非空长字符串边界长度验证少一个载荷字节时返回 LexError，且 cursor 停留在长度头之后、不消费残缺载荷。
- [x] 需求矩阵 BT-06 已扩展记录；无生产代码修改、无新增测试文件、无新增依赖。

## 验收结果

- [x] 用户反馈最新 main 全量 `go test ./... -count=1 -v -timeout 300s` 全部通过；type 142 的 256 种长度值及 type 143/144 的 16-bit 边界组合通过。
- [x] BT-06 的长度边界证据已由本轮用户测试反馈验证；无生产代码修改、无新增测试文件。

## 验收标准

- type 142 的全部 256 个长度编码均有正向解析证据。
- type 143/144 的关键 16-bit 边界在两种字节序下均有正向证据。
- 长度声明与实际载荷不符时稳定拒绝，且不吞掉后续输入。
- 不将 Binary String 子范围测试通过等同于整体语言解析 100%。

## 状态

COMPLETED / 100% — Binary String types 142–144 的长度边界与载荷消费测试通过用户本地全量 Go 测试验证。
