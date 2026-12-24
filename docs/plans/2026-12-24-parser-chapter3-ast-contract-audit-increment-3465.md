# Parser Chapter 3 语法与 AST 契约审计（Increment 3465）

日期：2026-12-24  
分支：main  
规范依据：Adobe, PostScript Language Reference, Third Edition, Chapter 3（重点 §3.2 Syntax、§3.3 Data Types and Objects、§3.5 Execution）；官方 PDF：https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## 结论摘要

- 静态审计 parser/parser.go 与 parser/parser_test.go。Parser 测试文件当前有 **639 个 Test 函数和 94 个 Fuzz 函数**（共 733 个顶层测试/模糊测试入口）；该数量不是规范条款覆盖率，也不是 Go statement coverage。
- Parser 采用结构化 AST：原子 token 保留 lexer.Token；方括号数组、花括号 procedure、字典分隔符形成复合节点；不在 Parser 阶段执行 PostScript 运算符或名称查找。
- 对 ASCII atoms、复合结构、嵌套/闭合、EOF、AST 执行属性、源码跨度、错误回滚、深度限制、token snapshot 和并发 Parse 缓存，均能找到实现与既有测试证据。
- 未发现足以支持修改生产代码的 Parser 语法偏差。本增量以审计矩阵和边界说明为交付，不为增加测试数量而重复添加同构测试。
- 用户已反馈当前 main 全量 go test ./... -count=1 -v -timeout 300s 全部通过；未重复执行。Parser 源码本轮未修改。
- **状态：VERIFIED / STATIC AUDIT COMPLETE / 100%（本增量审计范围内）**。这不表示完整 PostScript 语言兼容率为 100%。

## Parser 语法与 AST 矩阵

| PLRM 主题 | 实现位置 | 现有测试证据（代表性） | 结论 |
|---|---|---|---|
| §3.2 扫描 token 到原子 AST | parseObject、validateAtomPayload | TestParseAllAtomKinds、TestParseAtomKindsAndExecutionAttributes、TestParseRejectsMalformedAtomPayloads | 已覆盖；原子节点保留 token kind/text/value |
| Integer、Real、Boolean、Null、Mark | parseObject、validateAtomPayload | TestParseAcceptsFiniteRealBoundaries、TestParseBinaryBooleanAndHomogeneousArray、TestParseAtomKindsAndExecutionAttributes | 已覆盖；ASCII 与 binary 的 token 类别按 Lexer 契约区分 |
| Name、LiteralName、ImmediatelyEvaluatedName | parseObject 的 atom 分支 | TestParsePreservesEmptyAndImmediatelyEvaluatedNameValues、TestParseAllAtomKinds、TestParseEncodedSystemNamePreservesExecutableAttribute | 已覆盖；保留名称种类与执行属性，不在 Parser 中执行 name lookup |
| §3.2 Array syntax [ ... ] | parseComposite(ArrayNode, ArrayEnd) | TestParseTopLevelAndComposites、TestParseNestedComposites、TestParseASCIICompositeExecutableAttributes | 已覆盖；输出结构化 ArrayNode，数组为 literal；这是 AST 归一化，不表示执行 [ / ] 运算符 |
| §3.2 Procedure syntax { ... } | parseComposite(ProcedureNode, ProcedureEnd) | TestParseTopLevelAndComposites、TestParseDeepMixedCompositeTreePreservesOrder、TestParseASCIICompositeExecutableAttributes | 已覆盖；ProcedureNode executable，子节点顺序保留 |
| §3.2 Dictionary syntax << ... >> | parseDictionary | TestParseEmptyAndValidDictionaries、TestParseDictionaryPreservesOperandSequence、TestParseDictionaryOperandOrderAndNesting | 结构语法已覆盖；Parser 保留 operand 顺序，不在语法层强制偶数个 operand 或 key 类型 |
| 嵌套、兄弟复合对象与顺序 | parseComposite、parseDictionary | TestParseSiblingCompositesReuseDepthBudget、TestParseDeepMixedCompositeTreePreservesOrder、TestParseMixedCompositeEOFUnwindsAndCachesError | 已覆盖；节点顺序和层级保留 |
| 错配闭合符、额外闭合符 | parseComposite、parseDictionary、parseObject | TestParseMismatchedAndUnterminatedDelimiters、TestParseCompositeMismatchedClosersReportExactPosition、TestParseNestedFirstMismatchedCloserWinsAndRollsBack | 已覆盖；在首个错误 token 位置返回 SyntaxError |
| EOF、缺失 EOF、复合结构未闭合 | validateTokenStreamSourceOrder、parseComposite、parseDictionary | TestParseMissingEOFReportsEndPosition、TestParseUnterminatedCompositesReportEndPosition、TestParseRejectsMalformedEOFStreamContracts | 已覆盖；要求唯一 EOF 位于 token stream 末尾，未闭合结构报告流末位置 |
| 深度限制 | NewWithMaxDepth、parseComposite、parseDictionary | TestParseNestingLimit、TestParseCompositeDepthBoundary、TestCompositeDepthIsRestoredAfterEveryExit | 已覆盖；默认 256，非正数回退默认值，可显式配置；BOS 递归另列 3466 |
| AST 原子/复合执行属性 | Node.Executable、parseObject、parseComposite | TestParseAtomKindsAndExecutionAttributes、TestParseASCIICompositeExecutableAttributes、TestParseBinaryObjectSequencePreservesExecutableAttributes | ASCII executable Name、literal/immediate name、Procedure 与 Array 的属性有明确测试；BOS 对象位需在 3466 专项核对 |
| 源码位置与 token 顺序 | validateTokenStreamSourceOrder、validateTokenSourceSpan、validateOffsetCoordinateDelta | TestParsePreservesAtomSourcePositions、TestParseRejectsOverlappingAndOutOfOrderTokenSpans、TestParsePreservesByteOrientedUTF8AndLineEndingPositions | 已覆盖；拒绝负偏移、逆序/重叠 span 与不一致坐标；允许零值 synthetic positions |
| 失败原子性与 cursor 回滚 | parseComposite、parseDictionary、parseTokens | TestCompositeParsersRollbackCursorOnFailure、TestNestedCompositeFailureRollsBackEveryEnclosingCursor、TestParseFailureAfterSuccessfulRootsPreservesFailedCompositeBoundary | 已覆盖；失败不发布部分 Program，复合节点失败恢复进入位置 |
| token snapshot 与调用方隔离 | NewWithMaxDepth、cloneTokenValueWithSeen | TestParserCopiesInputTokens、TestNewDetachesMutableTokenPayloads、TestNewPreservesSharedSliceIdentity | 已覆盖；复制 token 记录并分离可变 payload，同时保留共享/重叠视图身份 |
| Parse 单次执行与并发缓存 | Parser.Parse、sync.Once | TestParseCachesSuccessfulResult、TestParseConcurrentCallsShareCachedResult、TestParseConcurrentCallsShareCachedFailure | 已覆盖；成功结果与错误均缓存；不是增量 token stream parser |
| BOS 与 homogeneous binary arrays | binaryObjectNodeWithResolverBudget、parseObject | 多组 TestParseBinaryObjectSequence...、TestParseHomogeneous... | Parser 侧存在广泛覆盖，但规范 framing/记录类型/引用图属于 Increment 3466 专项，不在本次判定完整 |

## AST 契约与明确边界

1. Program 是按输入顺序排列的顶层 Node 序列。
2. AtomNode 保留 lexer.Token；Node.Executable 由 token kind/encoded literal 标志确定。Parser 不解析 systemdict，也不执行名称。
3. ArrayNode 对 ASCII 方括号结构表达 literal array；ProcedureNode 表达 executable procedure；DictionaryNode 只保留 << 与 >> 内的 operand 序列。
4. Dictionary 的偶数 operand、键类型、重复键、容量和实际构造行为属于执行语义，不应在纯结构 AST 阶段擅自拒绝。现有 TestParseDictionaryPreservesOperandSequence 明确锁定这一契约。
5. Parse 要求完整 token stream 和末尾 EOF；不提供 Reader/chunk streaming API。
6. BOS 由 Parser 内部物化为 Node，但编码一致性需 Increment 3466 单独审计；本矩阵不提前宣称 BOS 完全符合。

## 审计中确认的限制/后续事项

- Parser 的 API 是 whole-stream parse：ParseSource([]byte) 先完整词法化，New([]lexer.Token) 接收完整 token slice 并要求末尾 EOF。当前没有流式 Reader 或分段 token 解析 API。
- AST 是语法结构表示，不是完整解释器：名称查找、数组构造运算符执行、字典键值检查、procedure 调用和对象执行属性的运行时效果由 Object/VM 层承担。
- ASCII parser 路径与 BOS 路径的结构映射不能仅凭共享 Node 类型推定完全等价；BOS 对象类型、属性位、引用图和 envelope 需独立对照 PLRM §3.14。
- 本增量没有重新采集 Go statement coverage；639 个 Test 与 94 个 Fuzz 入口不能替代规范矩阵完成度。

## 本增量修改清单

- 新增本审计文档；未修改 parser/parser.go 或 parser/parser_test.go。
- 未新增 Parser 测试文件；复用既有测试证据。
- 全量 Go 测试依据用户本轮反馈记为通过；没有重复执行。

## 验证状态

- [x] 静态核对 Parser 公共 API、Node/Program/SyntaxError 契约及解析主路径。
- [x] 将 639 个 Test、94 个 Fuzz 入口作为测试规模基线记录（不等同于规范覆盖率）。
- [x] 复核原子 token、Array/Procedure/Dictionary、嵌套、闭合符、EOF、深度、执行属性、错误位置和回滚测试证据。
- [x] 用户反馈全量 go test ./... -count=1 -v -timeout 300s 全部通过；未重复执行。
- **状态：VERIFIED / STATIC AUDIT COMPLETE / 100%（仅本次 Parser 语法/AST 审计范围）。**

## 下一步

Increment 3466：按 PLRM §3.14 专项审计 BOS framing、对象类型编码、数值/名称/字符串记录、属性位、数组引用/循环、长度/偏移和截断边界；保持 Parser AST 审计中 BOS 相关结论为“待专项核验”。
