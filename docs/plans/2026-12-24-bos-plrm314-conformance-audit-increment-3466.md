# BOS PLRM §3.14 编码符合性审计（Increment 3466）

日期：2026-12-24  
分支：main  
规范依据：Adobe, PostScript Language Reference, Third Edition, Chapter 3 §3.14（§3.14.1 Binary Token Encoding、§3.14.2 Binary Object Sequences、§3.14.3 Encoded System Names、§3.14.4 Number Representations）；官方 PDF：https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## 结论摘要

- 静态审计 lexer/binary.go、lexer/lexer.go、lexer/lexer_test.go、parser/parser.go 与 parser/parser_test.go。
- lexer/lexer_test.go 中与 BOS/Binary 相关的顶层测试入口为 **177 个 Test + 14 个 Fuzz**（按函数名 BOS/Binary 过滤）；这是测试规模统计，不是规范覆盖率。
- 已核对 binary token 128–159 的分派、四种 BOS token type、normal/extended header、8-byte object record、tag/unused fields、object type dispatch、string/name payload、array references、system-name references、byte order/real representations、source position 和 malformed input recovery。
- 现有实现对核心 BOS 结构有较广泛的边界验证。当前审计未发现可以仅凭静态证据确认的单一生产代码偏差，因此本增量不修改生产代码、不增加重复测试。
- **状态：VERIFIED / STATIC AUDIT COMPLETE / 100%（仅本次 BOS 编码静态审计范围）**。不代表所有 PLRM 3.14 扩展或所有主机 native-real ABI 均已互操作验证。

## PLRM §3.14 特性矩阵

| 规范主题 | 实现位置 | 现有测试证据（代表性） | 审计结论 |
|---|---|---|---|
| §3.14.1 binary token type 分派 | Lexer.scanBinary | TestLexBinaryTokenPrimitives、TestLexBinaryTokenErrors、TestLexReservedAndUnassignedBinaryTokenErrors | 已覆盖；识别已分配 token，保留未分配/保留类型错误 |
| 128–131 BOS 四种 token type | scanBinary、scanBinaryObjectSequence | TestLexBinaryObjectSequenceRealAcrossAllByteOrderVariants、TestLexBinaryObjectSequenceExtendedHeaderAcrossEncodings | 已覆盖；区分 big/little endian 与 IEEE/native real 标记 |
| normal header（4 bytes） | scanBinaryObjectSequence | TestLexBinaryObjectSequenceNormalHeaderMaximumByteLength、TestLexBinaryObjectSequenceNormalHeaderMaximumTopLevelCount | 已覆盖；top-level count 和 total byte length 边界 |
| extended header（8 bytes） | scanBinaryObjectSequence | TestLexBinaryObjectSequenceExtendedHeader、TestLexBinaryObjectSequenceExtendedHeaderTopLevelCountBoundaries、TestLexBinaryObjectSequenceExtendedHeaderLargeByteLength | 已覆盖；normal count sentinel 后读取扩展 count/size，拒绝零 count 和截断 |
| total size/header/payload framing | scanBinaryObjectSequence、binarySequenceLengthFits | TestLexBinaryObjectSequenceDeclaredSizeTokenBoundaries、TestLexBinaryObjectSequenceTruncatedPayloadBoundaries、TestLexBinaryObjectSequenceHeaderLengthAndCursorBoundaries | 已覆盖；总长度包含 header，payload 必须完整存在 |
| 8-byte object record 区域 | decodeBinaryObjectSequence | TestLexBinaryObjectSequenceParsesEntireRecordRegion、TestLexBinaryObjectSequenceRejectsPartialRecordRegion、TestLexBinaryObjectSequenceValidatesUnreachableMixedRecords | 已覆盖；记录区连续，部分记录/区域重叠拒绝；未引用记录仍进行解码结构校验 |
| top-level tag 与 subsidiary unused byte | decodeBinaryObjectSequence | TestLexBinaryObjectSequencePreservesTopLevelTag、TestLexBinaryObjectSequenceRejectsNonzeroSubsidiaryTagByte | 已覆盖；仅首记录第二字节作为序列 tag，后续记录该字节必须为 0 |
| object attribute bit / type code | decodeBinaryObjectSequence | TestLexBOSObjectExecutableAttributeMatrix、TestLexBinaryObjectSequenceExecutableBitAcrossSupportedObjectTypes | 已覆盖；最高位保存 literal/executable，低 7 位为 type |
| Null / Integer / Boolean / Mark | decodeBinaryObjectSequence | TestLexBinaryObjectSequenceValidMixedObjectTypes、TestLexBinaryObjectSequenceRejectsMalformedRecordFields | 已覆盖；未使用字段和值域有边界检查 |
| Real（IEEE / fixed-point） | decodeBinaryObjectSequence、scanBinary | TestLexBinaryObjectSequenceRealAcrossAllByteOrderVariants、TestLexBinaryObjectSequenceFixedPointSignedBoundaries、TestLexBinaryObjectSequenceRealIEEE754BitPatterns | 已覆盖；scale、signed payload、byte order 和 IEEE bit patterns |
| Name type 3：offset/length/system index | decodeBinaryObjectSequence | TestLexBinaryObjectSequenceNameExecutionAttributes、TestLexBinaryObjectSequenceResolvesSystemNameReferencesAcrossEncodings、TestLexBinaryObjectSequenceRejectsReservedZeroNameLength | 已覆盖；正长度为字符数据引用，0 保留，-1 为 system-name index |
| Immediately evaluated Name type 6 | decodeBinaryObjectSequence、Parser.binaryObjectNodeWithResolverBudgetDepthImpl | TestLexBinaryObjectSequenceImmediatelyEvaluatedNameObject、TestParseBinaryObjectSequenceNameAttributes | 已覆盖结构与属性位忽略；实际 dictionary-stack lookup 属于执行层 |
| String type 5 与共享字符数据 | decodeBinaryObjectSequence | TestLexBOSSharedStringPayloadAndEmptyStringOffsets、TestLexBinaryObjectSequenceSharedStringStorageWithDifferentLengths、TestLexBinaryObjectSequenceOverlappingStringAndNameStorageAcrossEncodings | 已覆盖；offset/length 范围和共享字符数据布局 |
| Array type 9 offset alignment/range | decodeBinaryObjectSequence | TestLexBOSArrayReferenceBoundariesAcrossEncodings、TestLexBinaryObjectSequenceArrayReferenceGraph、TestLexBinaryObjectSequenceArrayReferenceCannotEnterStringData | 已覆盖；8-byte 对齐、对象记录范围和不得进入字符数据区 |
| empty array/string special cases | decodeBinaryObjectSequence | TestLexBinaryObjectSequenceEmptyStringAndArrayIgnoreValueField、TestLexBOSArrayReferenceIntegerAndEmptyRangeBoundaries | 已覆盖；空对象不错误解释被忽略的 value 字段 |
| shared/self/mutual/cyclic references | decodeBinaryObjectSequence、Parser.binaryObjectNodeWithResolverBudgetDepthImpl | TestLexBOSNestedAndCyclicArrayReferenceGraphs、TestLexBinaryObjectSequenceArraySelfReferenceAndOverlappingRanges、TestParseBinaryObjectSequenceSupportsSharedAndMutualArrayReferences | 编码引用图已覆盖；Parser AST 的展开/循环闭合表示与运行期对象身份需结合 Object 层解释 |
| §3.14.3 encoded system names | scanBinary、decodeBinaryObjectSequence、SystemNameResolver | TestLexBOSSystemNameResolverEmptySuccessAndFailureMatrix、TestLexBOSRepeatedSystemNameResolutionIsPerObject、TestLexBinaryObjectSequenceResolvesFullUint32SystemNameIndices | 已覆盖；区分 binary token 8-bit index 与 BOS 32-bit unsigned index；Resolver 错误有保护 |
| §3.14.4 byte order and real format | scanBinary、decodeBinaryObjectSequence | TestLexBinaryObjectSequenceRealAcrossAllByteOrderVariants、TestLexBinaryObjectSequenceNativeRealUsesHostFormat、TestLexBinaryObjectSequenceRealIEEE754BitPatterns | IEEE 和本机 Go float32 表示路径有测试；native-real 跨非 IEEE 主机 ABI 的互操作未由当前测试证明 |
| malformed input/truncation/recovery | scanBinary、scanBinaryObjectSequence、decodeBinaryObjectSequence | TestLexBOSTruncationErrorsPreserveNextPosition、TestLexBOSDecodeErrorsPreservePayloadForRecovery、FuzzDecodeBinaryObjectSequenceRejectsMalformedPayloadsSafely | 已覆盖大量截断、非法字段和错误恢复边界 |
| mixed ASCII/Binary streams and source positions | Lexer.Next、advanceOpaque、scanBinaryObjectSequence | TestLexMixedASCIIAndBinaryEncodingContexts、TestLexBinaryObjectSequenceCRLFBoundaryPositions、TestLexBOSRecoveryContinuesIntoFollowingSequence | 已覆盖混合流、opaque payload 行列跟踪与 CRLF 跨边界 |

## 关键编码规则核对

1. BOS token type 128–131 分别标识 big/little endian 与 IEEE/native real 表示。
2. Normal header 使用 1-byte top-level count 和 2-byte total size；count sentinel 为 0 时读取 extended header 的 2-byte count 和 4-byte total size。
3. header 后为连续 8-byte records；第一条记录第二字节承载序列 tag，后续记录的 unused/tag byte 必须为 0。
4. record 首字节最高位为 literal/executable attribute，低 7 位为 object type。
5. Name length 按 signed int16 解释：正值引用 name bytes，0 是保留值，-1 表示 32-bit system-name index；其他负值拒绝。
6. Array reference offset 必须按 8-byte record 对齐，引用区间不得越过 object record 区域或进入最早字符数据 offset。
7. String/Name 数据允许共享或重叠引用；空 string/array 的 value 字段按规范忽略。
8. Immediately Evaluated Name 对应 //name；其自身 literal/executable attribute 不决定最终查找结果。Parser 保留该 token 类型，实际名称查找由执行语义层承担。
9. Binary object sequence 是 executable array；PLRM 规定其在直接扫描执行上下文中的 immediate execution 与 deferred context 行为不同。Parser 的 Node 表达结构/属性，不单独模拟执行时机。

## 明确限制与风险

- Binary token 147/148（Display PostScript encoded user-name extension）在当前实现中明确返回 unsupported；这是已知扩展缺口，不应计入已支持范围。
- Type 130/131 的 native-real 路径以 Go 的 native-endian float32 bit interpretation 为基础。当前测试验证当前 Go 运行平台表示，不足以证明与所有历史/非 IEEE 主机 ABI 的 native real format 互操作。
- PLRM 允许 BOS 数组存在共享、递归或自引用结构，同时指出这类结构破坏 ASCII/Binary interchangeability。Lexer 保留引用图；Parser AST 对共享分支作结构展开、对当前递归路径闭合为引用叶节点，不能仅凭 AST 树形视图宣称完整运行期对象身份语义。
- Parser 的 max depth 与 materialization-node budget 是安全实现限制；它们是实现资源限制，不是 PLRM 语法 token 限制。应在 API/兼容说明中单独披露。
- BOS 的真实设备/解释器互操作样例仍留给 Increment 3467；单元测试和人工编码 fixture 不能替代真实文件样例。

## 本增量修改清单

- 仅新增本审计文档；未修改 lexer/binary.go、parser/parser.go 或测试代码。
- 未新增测试文件；复用现有 177 个 BOS/Binary Test 与 14 个相关 Fuzz 入口作为证据。
- 用户本轮已反馈全量 Go 测试通过；未重复执行。

## 验证状态

- [x] 静态核对 BOS header、object record、type/attribute、character-data range、array references、system names 和 numeric representation 主路径。
- [x] 将相关 177 个 Test、14 个 Fuzz 入口映射至规范主题；该数字不等同于规范覆盖率。
- [x] 记录 Display PostScript 147/148 unsupported 与 native-real ABI 互操作边界。
- [x] 用户反馈全量 go test ./... -count=1 -v -timeout 300s 全部通过；未重复执行。
- **状态：VERIFIED / STATIC AUDIT COMPLETE / 100%（本次 BOS 编码静态审计范围）。**

## 下一步

Increment 3467：建立真实 PS/EPS/BOS 样例集，记录每个文件的公开来源、许可、格式类别、运行/解析预期和可复现命令；区分真实样例与人工构造边界 fixture。
