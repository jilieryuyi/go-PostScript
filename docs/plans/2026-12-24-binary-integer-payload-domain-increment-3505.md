# Increment 3505 — Binary Token 8-bit / 16-bit integer payload-domain audit

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

对照 PLRM Third Edition §3.14.1，穷举标准 Binary Token type 136（signed 8-bit）、134（signed 16-bit big-endian）和 135（signed 16-bit little-endian）的全部原始 payload 值，验证有符号解释与连续流边界。

## 已完成

- [x] 核对 `lexer/binary.go:scanBinary`：type 134/135 将 16-bit payload 解释为有符号整数；type 136 将单字节解释为有符号整数。
- [x] 在既有 `lexer/lexer_test.go` 增加 `TestLexBinaryIntegerPayloadDomainsExhaustive`，不新增测试文件。
- [x] type 136 穷举全部 256 个 payload byte。
- [x] type 134/135 各穷举全部 65,536 个 payload word，分别验证 big-endian / little-endian。
- [x] 每个输入验证 Integer 类型、精确 int64 值、Binary Token 结束偏移，以及紧随其后的 ASCII 整数 token 连续性。
- [x] 更新 `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` 的 BT-02 证据记录。
- [x] 静态复核新增测试仅覆盖既有解码契约，不修改生产代码、不增加依赖。

## 待完成

- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；收到通过反馈后不重复执行。
- [ ] 通过后将 BT-02 本增量证据标记 verified，并继续审计剩余 Binary Token / PLRM 词法边界。

## 验收标准

- type 136 全部 256 个原始值均按 signed int8 解释。
- type 134/135 各自全部 65,536 个原始值均按 signed int16 解释，端序无误。
- 每个编码均准确消费 payload，且后续 ASCII token 不丢失、不合并。
- 不将本增量完成等同于整体语言解析 100%。

## 状态

IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。

## 提交

- 测试：`3b2c38973ff2be51eba5e5c6de8e8c6c7aab1811`


## Follow-up correction
The exhaustive stream uses `Lexer.All()`, whose contract includes the terminal EOF token. The expected sequence is therefore three tokens (binary integer, trailing ASCII integer, EOF), not two. The regression assertions were corrected to check all three explicitly; the exhaustive payload domain and numeric assertions are unchanged. User-reported failure prompted this fix; rerun validation is pending.


## Follow-up: explicit token-stream validation
The test now calls `Lexer.Next()` three times and validates binary integer, trailing ASCII integer and EOF directly, instead of asserting aggregate `Lexer.All()` length. Numeric, offset, and payload coverage remain intact. Latest main test validation is pending. Commit: `e43c63d7fe7da4e5e6e1c8d18ba9e18ecdba7350`.
