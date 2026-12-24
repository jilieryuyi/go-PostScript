# Increment 3502 — Binary boolean payload domain audit

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

对照 PLRM Third Edition §3.14.1 的 binary boolean token（type 141）定义，穷举单字节 payload 的完整取值域，确认仅 0 与 1 被接受，其余值均稳定拒绝。

## 已完成

- [x] 核对 `lexer/binary.go:scanBinary`：0 解码为 false，1 解码为 true，大于 1 返回 LexError。
- [x] 在既有 `lexer/lexer_test.go` 新增 `TestLexBinaryBooleanAcceptsOnlyAssignedPayloadBytes`，覆盖 0–255 全部 256 个 payload 值。
- [x] 对 0/1 验证 Boolean 值、token end/cursor 以及后续 ASCII token 连续性。
- [x] 对 2–255 验证 Next()/All() 的错误类别、消息、位置和 cursor 一致性。
- [x] 需求矩阵新增 BT-13；无生产代码修改、无新增测试文件、无新增依赖。

## 验收结果

- [x] 用户反馈最新 main 全量 `go test ./... -count=1 -v -timeout 300s` 全部通过；type 141 全部 256 个 payload 值的正反向断言通过。
- [x] BT-13 已标记 verified；无生产代码修改、无新增测试文件。

## 验收标准

- 全部 256 个 payload byte 均有确定的正向或负向预期。
- `Next()` 与 `All()` 的错误和 cursor 行为一致。
- 不将单一 token 类型的全域测试等同于整体语言解析 100%。

## 状态

COMPLETED / 100% — type 141 的 256 个 payload 值全域测试通过用户本地全量 Go 测试验证。
