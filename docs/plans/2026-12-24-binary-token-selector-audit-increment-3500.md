# Increment 3500 — Binary token representation selector audit

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

对照 PLRM Third Edition §3.14.1 / Tables 3.25–3.26 与 §3.14.4 / Table 3.13，验证 type 149 homogeneous number array 的 representation selector 全域：合法区间完整接受，所有未分配字节稳定拒绝。

## 规范范围

- Type 149 representation selector 合法范围为 0–49 与 128–177。
- 0–31 / 128–159：32-bit fixed-point，分别为 big-endian / little-endian。
- 32–47 / 160–175：16-bit fixed-point，分别为 big-endian / little-endian。
- 48 / 176：IEEE binary32；49 / 177：native real。
- 50–127 与 178–255 未分配，必须拒绝；不得把未分配值静默解释为其他编码。

## 本轮已完成

- [x] 核对 `lexer/binary.go:scanBinary` 的 type 149 selector 分支及既有全部合法 selector 测试。
- [x] 复核既有合法 selector exhaustive test 覆盖 0–49、128–177。
- [x] 在现有 `lexer/lexer_test.go` 增加 `TestLexHomogeneousNumberArrayRejectsEveryUnassignedRepresentation`，覆盖全部 156 个未分配 selector 字节。
- [x] 对每个未分配 selector 验证 `Next()` / `All()` 均返回相同 `LexError`、不产生 token，且 cursor 停留在 selector/count header 之后。
- [x] 在 `docs/POSTSCRIPT_PARSING_REQUIREMENTS.md` 增加 BT-11；提交 `4b638a16f61221fc9866393c3b992946f0fc5025`。
- [x] 只扩展既有 Lexer 测试文件；无新测试文件，无生产代码修改。

## 待完成

- [x] 用户反馈最新 main 全量 `go test ./... -count=1 -v -timeout 300s` 全部通过；BT-11 全部 156 个未分配 selector 的负向测试通过。
- [x] 现有截断矩阵已在 lexer/lexer_test.go 多处覆盖；本增量聚焦 selector 域，不重复扩张相同测试。

## 验收

- 全部合法 selector 已有正向 exhaustive 证据。
- 全部未分配 selector 156 个均有负向测试证据。
- 错误分类、Next/All 一致性和 cursor 位置均固定。
- 不将单项 selector 全覆盖等同于整体语言解析 100%。

## 状态

COMPLETED / 100% — 全部 100 个合法 selector 与 156 个未分配 selector 已有正反向测试证据；用户本地全量测试反馈通过。
