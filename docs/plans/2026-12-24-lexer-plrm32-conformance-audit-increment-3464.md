# Lexer PLRM §3.2 规范符合性审计（Increment 3464）

日期：2026-12-24  
分支：main  
依据：Adobe, *PostScript Language Reference, Third Edition*, Chapter 3 §3.2（尤其 §3.2.1–§3.2.2，印刷页 25–34）；官方 PDF：https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf

## 结论摘要

- 静态审计 lexer/lexer.go、lexer/binary.go 和 lexer/lexer_test.go。Lexer 测试文件包含 319 个顶层 Test 函数（这是测试入口数量，不是规范覆盖率或 statement coverage）。
- 已确认 ASCII 空白、注释、分隔符、数字、名称、字符串、Hex、ASCII85 和复合结构 token 的实现与测试证据总体较完整。
- 发现并修复一项明确的规范偏差：ASCII 源码中的 true / false 应是可执行 Name；它们在标准 systemdict 中关联 Boolean 值，不应由扫描器直接变成 Boolean token。
- 二进制编码中的 Boolean token（例如 binary token 141）仍然正确地产生 lexer.Boolean；本次没有改变该行为。
- 本轮仅完成静态检查和源码/测试调整，没有运行 Go 测试；状态为 **IMPLEMENTED / STATIC CHECK PASSED / VALIDATION PENDING**。不得据此声称运行时通过或语言兼容率达到某个百分比。

## 规范特性矩阵

| PLRM 条款/主题 | 实现位置 | 现有测试证据 | 审计结论 |
|---|---|---|---|
| §3.2.1 Scanner：逐 token 扫描、EOF | Lexer.Next, Lexer.All | TestLexerNextIncrementalAndStableEOF, TestLexAllTriviaReturnsSingleEOFAtFinalPosition, TestLexerErrorRecoveryAndEOFState | 已覆盖；Next 增量返回 token，All 在首个错误停止 |
| §3.2.2 Table 3.1：NUL、HT、LF、FF、CR、SP | isWhite, advance | TestLexAllWhitespaceAndCommentLineEndings, TestLexerByteClassifiersCoverEveryByte, TestLexFormFeedTerminatesComment | 已覆盖；字节分类穷举测试存在 |
| CR、LF、CRLF 位置与归一化 | advance, advanceOpaque, position | TestLexCRLFPositionAndOffsets, TestLexCROnlyCommentAndPosition, TestLexUTF8PositionsUseByteOffsetsAndColumns, TestAdvanceOpaqueMatchesEverySegmentation | 已覆盖；偏移按字节，行列按扫描规则维护 |
| §3.2.2 Comments：% 到下一个 newline 或 FF；注释作为空白 | skipSpaceAndComments | TestLexFormFeedTerminatesComment, TestLexCommentSeparatesAdjacentTokens, TestLexCommentSkipsBinaryTokenBytesAndTerminatesAtFormFeed, TestLexErrorRecoveryAcrossCommentsAndMixedLineEndings | 与规范一致；注释终止符包括 CR、LF、FF，CRLF 合并 |
| 特殊分隔符与 regular characters | isDelimiterOrSpace, scanWord, scanName | TestLexEveryDelimiterTerminatesLiteralName, TestLexExecutableNameKindsStopAtEveryDelimiter, TestLexerByteGrammarExhaustive, TestLexHighBytesOutsideBinaryTokenRangeRemainNameBytes | 已覆盖；128–159 字节由二进制 token 路径优先识别，其他高位字节作为 regular byte |
| §3.2.2 Signed integer / real / radix number | parseNumber, numericSyntax, realSyntax, radixDigits | TestLexPLRMNumberGrammarConformance, TestPostScriptRealExponentGrammarMatrix, TestLexEveryRadixDigitBoundary, TestLexIntegerRangeSemantics, TestLexDecimalExponentOverflowAndMalformedClassification | 已有广泛矩阵；整数超出实现范围转 real，radix 按无符号位模式解释；极限值仍需运行验证 |
| 数字 lookalike 回退为 Name | scanWord, numericSyntax | TestLexPLRMNumericLookalikesRemainNames, TestLexRejectsGoOnlyNumericFormsAsNumbers, TestLexPreservesMalformedRadixCandidatesAsNames | 已覆盖 |
| §3.2.2 executable Name、LiteralName、Immediately Evaluated Name | scanWord, scanName | TestLexEmptyAndImmediatelyEvaluatedNames, TestImmediatelyEvaluatedNameTokenText, TestLexNameHashSuffixesRemainLiteral, TestLexNameDelimiterBoundaries | 已覆盖；发现 true/false 特例偏差并在本增量修复 |
| §3.2.2 Literal Text Strings：括号嵌套、转义、八进制、未知转义 | scanString | TestLexNestedStringAndLineContinuation, TestLexEveryStringEscape, TestLexStringOctalEscapesExhaustive, TestLexStringOctalEscapeConsumesAtMostThreeDigits, TestLexStringEscapesEveryFollowingByte | 已覆盖 |
| 字符串中的 CR/LF/CRLF 与反斜线续行 | scanString, advance | TestStringLineEndingNormalization, TestLexStringLineContinuationPreservesSourcePositions, TestLexStringOctalAndLineContinuationBoundaries | 已覆盖 |
| §3.2.2 Hexadecimal Strings：忽略空白、奇数 nibble 补 0、非法字节 | scanHexString | TestLexHexStrings, TestLexHexStringsAcceptEveryPostScriptWhitespaceByte, TestLexHexErrorPointsAtInvalidByte, TestLexHexErrorPositionAfterCRLF | 已覆盖 |
| §3.2.2 ASCII Base-85 Strings（LanguageLevel 2） | scanASCII85, validateASCII85, decodeASCII85TokenWithCapacity | TestValidateASCII85Contract, TestLexASCII85PartialTuples, TestLexASCII85RejectsInvalidTupleBoundaries, TestLexASCII85AcceptsEveryPostScriptWhitespaceByte, TestASCII85DecodedCapacityBoundaries | 已覆盖；有输入合法性、tuple、溢出和容量保护 |
| §3.2.2 Array、Procedure、Dictionary 自定界 token | Next | TestLexBasicTokens, TestLexDelimiterBoundariesInsideNames, TestLexTokenTextAndPositions | Lexer token 层已覆盖；组合结构/匹配闭合由 Parser 阶段继续审计 |
| §3.2 ASCII 与 Binary token 混合边界 | Next, scanBinary, advanceOpaque | TestLexMixedASCIIAndBinaryToken, TestLexEveryBinaryIntroducerTerminatesWordAndName, TestLexBinaryPayloadPreservesExactOffsetsAndLineEndings, TestLexBinaryTokenIntroducersRemainDataInStringsAndComments | 基本交界已覆盖；Binary token / BOS 规范细节留到 Increment 3466 深审 |
| §3.14 Binary Object Sequence / system-name 编码 | lexer/binary.go | 多组 TestLexBinaryObjectSequence..., TestLexBOS..., TestPLRMSystemNameTable... | 测试量大，但不在本次 §3.2 审计中判定完整；Increment 3466 专项核验 |

## 本次确认并修复的规范偏差

PLRM §3.2.2 规定：不能解释为数字的 regular-character token 应作为 name；/ 和 // 分别引入 literal name 与 immediately evaluated name。PLRM §3.3.4 进一步说明，名称 true 和 false 在标准环境中关联 Boolean 值。它们不是 ASCII scanner 直接产生的 Boolean object。

原实现 scanWord 对原始词 true、false 有特殊分支，直接产生 Boolean token。已作最小修复：

1. 删除 scanWord 中 true/false 的硬编码分支；两者现在按普通 executable Name 输出。
2. 将 Lexer 测试 TestLexBooleanLiterals 调整为 TestLexBooleanWordsRemainExecutableNames，明确断言 true、false 为 Name。
3. 更新 Parser 端到端复合对象测试：ASCII true / false 现在应为可执行 Name；Binary Boolean token 仍保持 Boolean。
4. 未改变 lexer.Boolean 类型或 BOS/binary object Boolean 解码路径。

依据：PLRM §3.2.2（印刷页 27–34，尤其 Name 规则）和 §3.3.4（Boolean Objects）；官方 PDF 同上。

## 明确限制与后续核验

- Lexer.New([]byte) 要求调用方先提供完整 byte slice；Next 是 token 级增量扫描，不等于 Reader/chunk 级流式输入。此为当前 API 能力边界，暂不直接判定为语言语法错误；后续结合 Parser 与调用方架构评估是否需要 Reader API。
- Binary token 147/148（Display PostScript encoded user-name extension）当前明确返回 unsupported。该扩展支持范围需单独决策，不得算作核心 ASCII §3.2 已支持。
- 本次未核实全部 PLRM Appendix B implementation limits 与项目数值类型之间的兼容边界；只确认已有专门测试，需后续对照具体 limit。
- Parser 的 composite nesting、dictionary 语义、object attribute 和执行查找不是 Lexer 本次验收项。
- 语句覆盖率没有从可运行环境重新采集；319 个测试函数不代表 100% statement coverage。

## 本增量修改清单

- lexer/lexer.go：移除 ASCII true/false 的 Boolean 特例。
- lexer/lexer_test.go：更新对应测试名称和断言。
- parser/parser_test.go：更新 ASCII true/false 的 token 类型、值和 Executable 预期；二进制 Boolean 用例保留。
- 未新增测试文件，未改动 VM 生产代码。

## 验证状态

- [x] 静态确认 Lexer 不再对 ASCII true / false 做 Boolean 特例分支。
- [x] 静态确认 Lexer 测试仍有 319 个顶层 Test 函数，原测试入口已改为规范语义断言。
- [x] 静态确认 Parser 的 ASCII true/false 预期改为可执行 Name，二进制 Boolean 测试仍保留。
- [x] 用户反馈最新 main 的全量 go test ./... -count=1 -v -timeout 300s 全部通过；未重复执行。
- **状态：VERIFIED / 100%（Lexer §3.2 审计范围）。**

## 后续

Increment 3465 已完成 Parser Chapter 3 语法与 AST 契约审计，归档于 docs/plans/2026-12-24-parser-chapter3-ast-contract-audit-increment-3465.md。下一项为 Increment 3466：BOS PLRM §3.14 专项审计。
