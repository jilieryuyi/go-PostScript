# Increment 3506 — Binary Token signed 32-bit payload sampling

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

补强 PLRM §3.14.1 type 132/133 signed 32-bit integer 两种端序的数值解释证据。完整 32-bit payload 域包含 2^32 个值，不适合在常规全量测试中穷举，因此采用固定种子、可复现的全周期 LCG 样本，并保留精确 signed min/max 边界测试。

## 已完成

- [x] 在既有 `lexer/lexer_test.go` 增加 `TestLexBinaryInt32DeterministicPayloadSamples`。
- [x] type 132 big-endian 固定种子抽样 65,536 个 payload。
- [x] type 133 little-endian 固定种子抽样 65,536 个 payload。
- [x] 对每个样本验证 signed int32 -> int64 数值、Binary Token 结束偏移及后续 ASCII 整数 token 连续性。
- [x] 保留既有最小值/最大值端点测试；明确本增量是确定性抽样而非 2^32 全域穷举。
- [x] BT-01 证据已更新；BT-06/BT-07 的先前“等待验证”状态同步改为用户反馈全量测试通过。
- [x] 无生产代码修改、无新增测试文件、无新增依赖。

## 待完成

- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；收到通过反馈后不重复执行。
- [ ] 后续继续推进 P3 Binary Token 与 P4/P5 规范差距，不将抽样描述为穷举。

## 验收标准

- 每种端序至少 65,536 个可复现样本。
- 每个样本的有符号值、消费偏移和后续 token 均正确。
- 端点测试继续覆盖 -2^31 与 2^31-1。
- 矩阵清楚区分 exhaustive 与 sampled evidence。

## 状态

IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。

## 提交

- 测试：`1d36be3069f9020479d14c7d5f75e1810ec86406`


## Follow-up correction
The deterministic sample test also uses `Lexer.All()`; its expected token count was corrected from two to three, with an explicit terminal EOF assertion. Numeric, offset and trailing-token checks remain unchanged. Rerun validation is pending.


## Follow-up: explicit token-stream validation
The test now calls `Lexer.Next()` three times and validates binary integer, trailing ASCII integer and EOF directly, instead of asserting aggregate `Lexer.All()` length. Numeric, offset, and payload coverage remain intact. Latest main test validation is pending. Commit: `e43c63d7fe7da4e5e6e1c8d18ba9e18ecdba7350`.
