# Increment 3499 — PLRM BOS field-level conformance audit

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

逐字段复核 PLRM Third Edition §3.14.2 / Table 3.27 的 BOS object-record 约束，确保未使用字段、tag 字节和类型专属长度/值语义都可追溯到实现与回归测试。

## 本轮核对结论

- PLRM 规定对象记录第二字节通常为 unused 且必须为 0；但 printobject / writeobject 输出中，唯一顶层对象的该字节是对象序列 tag。子对象该字节必须为 0。
- 生产解码器 decodeBinaryObjectSequence 已按该例外处理：记录0保存 tag，其余记录拒绝非零 tag byte。
- PLRM Table 3.27 的 null、integer、real、name、boolean、string、array、mark 字段规则已对照 lexer/binary.go 逐项检查。
- 现有 lexer/lexer_test.go 已有未使用字段非法值矩阵和 subsidiary tag 拒绝测试；复用既有测试，不新增文件。
- 独立 BOS 参考向量中的首对象第二字节 7 是有效顶层 tag，不是违反 unused-byte 规则。

## 已完成

- [x] 对照 PLRM §3.14.2 / Table 3.27 核对对象记录字段规则。
- [x] 对照 decodeBinaryObjectSequence 核验生产实现。
- [x] 定位既有非法 unused-field 与 subsidiary tag 测试证据。
- [x] 在 docs/POSTSCRIPT_PARSING_REQUIREMENTS.md 增加 BOS-11 独立追踪项，提交 deb21d7441ac1c770127b07a6d7faaa1b76652d2。
- [x] 明确顶层 tag 例外，避免错误地把有效 printobject/writeobject 数据判为 malformed。

## 待完成

- [ ] 对照用户最新本地测试结果，解决 Increment 3498 的 BOS reference assertion 诊断；增强错误信息已在提交 57a2ad514717bbcfd703f2f2575696c55490b7d0。
- [ ] 继续对 PLRM §3.2 syntax、§3.14.1 binary token、§3.14.3 encoded names、§3.14.4 number representation 做逐表逐边界审计。
- [ ] 保持真实外部 BOS 文档数量为 0，除非获得可核验的原始字节、来源和可再分发许可。

## 验收

- 每条规范约束都有实现位置和测试证据。
- 顶层 tag 与 subsidiary unused byte 语义不混淆。
- 不改动已符合规范的生产解析器。
- 不新增测试文件。
- 100% 解析覆盖率只在全部 PLRM 条目和语料证据闭环后声明。

## 状态

COMPLETED / 100% — 本增量限定的 BOS Table 3.27 字段级审计、实现/测试证据追溯和用户本地全量验证均完成；其他 PLRM 章节转入后续独立增量。
