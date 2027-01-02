# Increment 3504 — Binary encoded system-name index-domain audit

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

对照 PLRM Third Edition §3.14.1 与 Appendix F，审计 Binary Token types 145/146 的单字节索引域、literal/executable 属性，以及 resolver 缺省和配置时的行为。

## 已完成

- [x] 核对 `lexer/binary.go:scanBinary`：type 145/146 各携带一个无符号索引字节；无 resolver 时保留 `EncodedSystemName`。
- [x] 核对 PLRM Appendix F：单字节可表达索引 0–255；0–225 已分配，226–255 未分配；Appendix F 后续 256–480 的名称不可能由这些单字节 token 直接索引。
- [x] 在既有 `lexer/lexer_test.go` 新增 `TestLexBinarySystemNameIndexByteDomainExhaustive`，对两种 token 类型分别覆盖全部 256 个索引。
- [x] 验证无 resolver 时所有索引均作为 `EncodedSystemName` 保留，索引值与 literal 标志准确，且后续 token 连续解析。
- [x] 验证使用 `PLRMSystemNameTable` 时 0–225 均成功解析，226–255 均返回明确的 undefined-index LexError；type 145 得到 LiteralName，type 146 得到 Name。
- [x] BT-07 规范矩阵已补充全域测试证据；无生产代码修改、无新增测试文件、无新增依赖。

## 待完成

- [ ] 等待用户本地 `go test ./... -count=1 -v -timeout 300s` 反馈；不重复执行用户已报告通过的测试，不参考 CI。
- [ ] 通过后将 BT-07 本轮索引域证据标记 verified，并继续审计 binary token 类型与 PLRM 词法语法边界。

## 验收标准

- type 145/146 的 256 个索引字节均有无 resolver 行为证据。
- 标准 PLRM resolver 对 0–225 接受、对 226–255 拒绝。
- 两种 token 的 literal/executable 属性始终正确。
- 不将单个 Binary Token 子范围通过等同于整体语言解析 100%。

## 状态

IN PROGRESS / 80% — 全域测试与规范追踪已提交，等待用户本地全量测试验证。
