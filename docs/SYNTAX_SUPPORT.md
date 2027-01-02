# PostScript 词法与语法覆盖矩阵

> 状态：核心语言解析需求矩阵 59/59 项均已有实现与断言级测试映射；用户于 2026-12-24 报告最新 main 的 `go test ./... -json -timeout=300s` 全部通过。该结论不依赖 CI。  
> 解析覆盖与执行语义分开统计；外部 BOS 文档样本与变异 fuzz 活动分别作为语料/健壮性门禁，不混入语法覆盖率分母。

## 状态定义

沿用开发计划：not-started、specified、implemented、tested、conformant、unsupported。

## 词法范围

| 特性 | 说明 | 状态 |
| --- | --- | --- |
| Whitespace | 空格、制表、换行及规范定义的空白 | implemented |
| Comments | `%` 至下一个 newline（CR、LF、CRLF）或 Form Feed（FF）结束 | implemented |
| Integer | 十进制整数及符号 | implemented |
| Real | 小数、指数形式 | implemented |
| Radix number | `base#digits` 形式及基数范围检查 | implemented |
| Executable name | 普通名称 token | implemented |
| Literal name | `/name` 形式，包含空名称 `/` | implemented |
| Immediately evaluated name | `//name` 形式（LanguageLevel 2/3） | implemented |
| Parenthesized string | 嵌套括号字符串、转义和八进制转义 | implemented |
| Hexadecimal string | `<...>` 字符串及空白/奇数 nibble 处理 | implemented |
| ASCII85 string | `<~...~>` 形式、空白、`z` 零组、2–4 字符尾组及非法尾组 | implemented |
| Array delimiters | `[`、`]` | implemented |
| Procedure delimiters | `{`、`}` | implemented |
| Dictionary delimiters | `<<`、`>>` | implemented |
| Delimiter errors | 非法或不匹配定界符 | implemented |
| Source positions | byte offset、line、column | implemented |
| Binary token encoding | 标准 PostScript 类型 132–146 与 149 已实现，含整数/定点/实数/布尔/字符串、system-name index、可选 resolver 与 homogeneous number array；147/148 属 Display PostScript 扩展，明确作为范围外 unsupported | implemented |
| Binary object sequence | 已实现 128–131 normal/extended header、完整连续对象记录区扫描、数值/名称/布尔/字符串/mark/null、数组引用、native real、top-level tag 保留、native real host-format 解码，以及包含零长度数组/字符串在内的 offset/边界校验；可注入 PLRMSystemNameTable 完成 Appendix F 名称解析 | implemented |
| Mixed ASCII/binary scanner | 已实现 128–159 起始字节分派、二进制负载隔离、ASCII name/number 边界及 BOS 后续 token 扫描；集中测试覆盖混合流、注释/字符串上下文、opaque payload 和后续 token 连续性；外部 BOS-bearing 文档样本独立跟踪于 CORPUS-03 | implemented |

## 语法范围

| 特性 | 说明 | 状态 |
| --- | --- | --- |
| Flat program | 顶层对象序列 | implemented |
| Procedure | 嵌套过程体 | implemented |
| Array construction | 数组语法结构 | implemented |
| Dictionary construction | 保留 `<< ... >>` 操作数序列；键值数量/类型由执行阶段验证 | implemented |
| Literal/executable distinction | 保留对象执行属性 | implemented |
| Nested composites | 任意合法嵌套结构及深度限制 | implemented |
| Empty composites | 空数组、空字典、空过程 | implemented |
| Malformed input | 未闭合字符串/复合结构、孤立结束符 | implemented |
| Diagnostics | 稳定错误类别和源位置 | implemented |

## 当前实现记录

- Lexer 首版已提交：支持空白/注释、整数/实数/基数数值、名称（`#` 是普通名称字符，不存在 PDF 式 `#xx` 解码）、括号字符串、十六进制字符串、ASCII85 字符串、数组/过程/字典定界符和源位置。
- Parser 首版已提交：支持顶层对象序列、数组、过程、字典嵌套及结构错误检测。
- 历史基线说明：上述功能最初仅标记为 implemented，测试尚未在当时的执行环境运行。后续 CI 已执行 Lexer/Parser 测试与覆盖率门禁；当前证据和待验收项以本文末尾的日期化验证快照为准。

## 解析覆盖率专项要求

- 目标：Lexer 与 Parser 的语言解析代码覆盖率达到 100%，以 go test -coverprofile / go tool cover -func 的实际输出为准。
- Parser 已扩展集中式回归用例，覆盖非法 token、token 流边界、闭合符错误、复合结构深度及字典键值约束。CI #3528 的 Parser Go 语句覆盖率门禁为 100.0%；但完整测试因一项测试 helper 断言错误失败，该断言已在提交 `a58e0b30` 修正，等待 CI #3529 验证。
- 同一模块测试集中放置，优先扩展 parser/parser_test.go 与 lexer/lexer_test.go，避免按测试场景拆分出大量文件。

## Lexer 首轮实现边界

首轮实现覆盖表中标记为 implemented 的词法和结构解析项。仍需按规范核验数值边界、字符串转义细节、名称编码、复合对象语义及错误行为；当前状态不代表已通过测试或达到规范符合性。


## 100% 解析覆盖率目标（执行基线）

本项目将“语言解析 100%”定义为**规范语法项覆盖**，而不是单纯的 Go 语句覆盖率。每一项都必须同时具备：规范依据、合法输入、非法输入/边界输入、解析结果断言或错误诊断断言。不能将 Lexer/Parser 的 Go 代码覆盖率直接等同于 PostScript 语言覆盖率。

### Lexer 语法项检查清单

- [x] PostScript 空白字节：NUL、HT、LF、FF、CR、SP。
- [x] % 行注释及 LF/CR/CRLF 行结束；注释作为 token 间空白分隔。
- [x] 十进制整数、正负号、实数、小数点前后省略数字、指数形式及整数超出 int64 后转实数。
- [x] 2–36 进制 radix integer、无符号数字约束、数字越界和 64-bit two's-complement 位模式。
- [x] Executable name、literal name（包括空名称 /）、immediately evaluated name（//name）、`#` 普通字符语义及畸形名称。
- [x] 嵌套括号字符串、标准转义、未知转义、八进制转义、行续接和行结束归一化。
- [x] 十六进制字符串：空字符串、空白、奇数 nibble、非法字符的精确错误位置和未终止输入。
- [x] ASCII85 字符串：标准数据、z 零组、空白、2–4 字符尾组、非法单字符尾组、非法 z 位置和未终止输入。
- [x] 数组、过程、字典的开始/结束定界符及孤立 ) / >。
- [x] Token 原文、byte offset、line、column 和 EOF；包含 CRLF 偏移/行列边界。
- [x] 已对照 Adobe PostScript Language Reference 第三版 §3.2.2、§3.14.1、§3.14.2 完成 ASCII lexical conventions、Binary Token 与 Binary Object Sequence 的逐项追溯审计；见本文 Increment 1523–1525 矩阵。
- [x] 已为审计范围内的词法产生式建立正例、反例和边界回归；对应测试集中在 lexer/lexer_test.go。
- [x] 使用真实 PostScript 样本补充语法回归集，并记录样本来源和许可：testdata/postscript/doretree.ps，作者于 2000-02-23 明确声明公有领域；见 testdata/postscript/README.md。
- [x] Binary Token Encoding：132–146 与 149 已实现并有集中测试；145/146 可通过 PLRMSystemNameTable 解析 Appendix F 已分配索引，默认仍保留 index/literal 属性；147/148 为 Display PostScript 扩展，不纳入标准版范围。
- [x] 实现 Binary Object Sequence（token type 128–131）首轮解析：normal/extended header、四种数值表示选择、对象记录、嵌套数组引用、字符串/名称 offset 与 malformed sequence 校验；已在 CI #3821/#3823/#3825 的完整测试、覆盖率、Race、Fuzz、Vet 门禁中验证。
- [x] 已完成 ASCII 与 binary 混合扫描基础验证：binary token 对前一 ASCII name/number 的终止、注释/字符串内高位字节行为、opaque payload 隔离，以及基于公有领域 Dore Tree 真实文档的混合编码变体（两个 ASCII 整数替换为 type-136 binary token，完整 AST 与源码位置一致）。
- [x] 已纳入原生混合 ASCII/Binary Token 样本 `testdata/postscript/lcd_binary.ps`，并有 Dore Tree 派生变体覆盖 AST 与位置一致性；更广泛的外部样本扩充作为语料质量改进，不阻塞已实现语法项。

### Parser 语法项检查清单

- [x] 顶层程序对象序列及空程序。
- [x] Integer、Real、Boolean、Null、Mark、Name、LiteralName、ImmediatelyEvaluatedName、String 原子对象；支持 Binary Object Sequence 内嵌数组引用及其 AST 展开。
- [x] Array、Procedure、Dictionary 三类复合对象。
- [x] 复合对象任意组合嵌套及空复合对象；字典操作数序列完整保留，键值数量/类型不在 Parser 阶段校验。
- [x] 孤立结束符、错误配对、未闭合结构、缺失 EOF、EOF 后多余 token。
- [x] 非法/未知 token kind 和可配置嵌套深度边界。
- [x] 保留原始 Token，区分 executable name 与 literal name。
- [x] 已审计 Parser 对 PLRM 源结构、复合对象、编码对象和实现深度限制的边界；DSC 文档注释仍作为注释处理，不作为额外语言语法。
- [x] 已明确并测试语法/运行时语义边界：字典操作数奇偶与键类型由执行阶段验证；Parser 仅保留结构和对象属性。

### 覆盖率报告规则

- go test -cover ./...：只报告 Go 代码语句覆盖率。
- Lexer/Parser 表驱动测试：报告已覆盖的词法/语法清单项。
- Fuzz 测试：报告运行时长、执行样本数和发现的问题，不替代规范用例。
- 只有规范清单复核完成、所有适用项均有测试并通过，才能将语言解析覆盖率标记为 100%。

当前状态（历史规则，状态以 2026-12-20 快照为准）：CI #3528 已取得 Lexer/Parser 语句覆盖率 100.0% 的证据，但完整测试/Race 因测试断言失败；修复提交 `a58e0b30` 的 CI #3529 仍待执行。规范逐项复核、真实 PS/EPS 样本与混合编码回归仍未完成，因此不得宣称语言解析覆盖率已达到 100%。


## 2026-12-17 规范对照补充：名称与数值语法

对照 Adobe《PostScript Language Reference》第三版第 3.2 节（Syntax）及第 3.12.2 节（Immediately Evaluated Names）后，修正并扩展以下语法：

- 单独的斜杠 `/` 是合法的空 literal name，不应作为词法错误。
- `//name` 是 immediately evaluated name，作为独立 Token 保留；Parser 将其作为原子对象保存，不在解析阶段执行字典查找。
- 数字识别先执行 PostScript 十进制语法校验，再调用 Go 数值转换，避免 Go 特有的 NaN、Inf、十六进制浮点数和下划线数字被错误识别为 PostScript 数字。
- Radix number 的 base 必须是无符号十进制整数且处于 2..36；number 按指定基数解释。

规范依据：Adobe《PostScript Language Reference》第三版，3.2 节 pp. 28–31、3.12.2 节 pp. 121–122。立即求值名称的字典查找/替换属于扫描期语义，当前 Parser 只保留语法信息，后续 Runtime/Scanner integration 再实现查找与替换。


### 本轮规范核验补充（PLRM 第三版）
- Slash-only token `/` 已按规范作为空 literal name 接受。
- `//name` 已作为独立 immediately evaluated name token 保留；名称查找和替换不属于结构 Parser。
- 数值语法已与 Go 的 ParseFloat 接受范围解耦；只接受 PostScript 十进制 real 形式。
- Radix number 的数值串按无符号数字处理，并按 64-bit two's-complement 解释结果。
- 以上仍需 CI 实际执行和覆盖率测量后，才可从 implemented/test-written 升级到 tested。


### Parser 语法与执行语义边界
PostScript 中 `<<` 与 `>>` 是执行时构造字典的特殊操作符。Parser 只保留两者之间的对象/操作数序列；奇数个操作数、键对象类型等问题交给执行阶段按操作数栈和字典操作规则报告，不能误判为词法/结构语法错误。


## 规范范围补充：二进制语言编码

PLRM 第三版明确规定 PostScript 有三种语言编码：ASCII、Binary Token Encoding 和 Binary Object Sequence Encoding；LanguageLevel 2/3 扫描器可在同一程序中混合识别这些编码。当前实现已覆盖 ASCII、Binary Token Encoding（标准类型 132–146、149）及 Binary Object Sequence（128–131）的首轮解码路径，并具备部分混合扫描边界处理；但混合编码真实文件回归、PLRM 逐项规范复核和实际测试执行仍未完成，因此不能把当前实现称为完整 PostScript 语言解析覆盖。

- Binary token encoding：PLRM 3.14.1，token type 132–149；整数、定点数、实数、布尔、短/长字符串、编码系统名称及 homogeneous number array。
- Binary object sequence：PLRM 3.14.2，token type 128–131；包含 normal/extended header、8-byte object records、子数组和字符串数据区。
- Mixed encoding：PLRM 3.14 对 ASCII 与 binary 混合扫描、token boundary 和高位字节上下文有明确规则。

后续 100% 验收分两层报告：ASCII lexical/syntactic productions；LanguageLevel 2/3 binary encoding productions。两层都完成并通过后，才能宣称 PostScript language parsing 100%。


## 2026-12-17 Binary Token 首轮实现

- 新增 `lexer/binary.go`，按 PLRM 3.14.1 分派二进制 token。
- 已实现 token type 132–136 整数、137 定点数、138–140 32-bit real、141 boolean、142–144 短/长字符串、149 homogeneous number array。
- Lexer 将 128–159 作为编码起始字节；二进制负载按指定长度整体消费，不将负载内的高位字节再次解释为 token 起始符。
- ASCII name/number 在 128–159 字节处终止；字符串和注释内部的高位字节保持数据。
- Parser 将 Boolean 保留为原子对象，将 homogeneous number array 转换为 ArrayNode，并保留原始 token。
- 尚未实现 128–131 Binary Object Sequence、145/146 encoded system names；147/148 Display PostScript 扩展暂报明确错误。
- 历史记录（2026-12-17）：当时 GitHub Actions runner 尚未执行；已由 2026-12-21 的 CI #3821/#3823 结果取代。


### Encoded System Name 当前处理

- Binary token 145/146 已读取一个字节的 system-name index，并保留 literal/executable 属性为 `lexer.EncodedSystemName`。
- Parser 将其保留为原子节点，避免在缺少系统名称表时错误丢弃或拒绝结构。
- 这只是语法/编码层面的引用保留；PLRM 要求扫描时替换为系统名称表中的普通名称对象。Appendix F 表和无效 index 的 `systemN` 诊断仍待接入 Runtime/Scanner context。
- Binary token 147/148 属于 Display PostScript 扩展，不纳入标准 PostScript 第三版支持范围。


## 2026-12-17 Binary Object Sequence 首轮实现

依据 PLRM 第三版 3.14.2（pp. 164–168）实现：

- Token type 128–131：normal header（4 bytes）与 extended header（8 bytes）；按 token type 选择结构字段的字节序以及 IEEE/native real 的 32-bit 表示。
- 解析整体长度和 top-level object count；确保头部、对象记录及整个 token 均在输入边界内。
- 解码 8-byte object records：null、integer、real（IEEE/fixed-point）、name、boolean、string、immediately evaluated name、array reference、mark。
- 校验 reserved byte/unused fields、对象类型、boolean 值、fixed-point scale、signed name length、字符串/名称 offset、数组 8-byte 对齐和数组/字符串区域重叠。
- BinaryObjectSequence 保留平坦对象记录表和数组 offset 引用；Parser 将其解析为顶层 ArrayNode，并展开可表示的嵌套数组。递归引用保留为引用型叶节点，避免无限 AST 展开；原始平坦对象图仍在根 Token.Value 中。
- 标准 PLRM 对象类型不包含 Ghostscript 的 type 15 dictionary extension，因此当前不接受该扩展。
- 已在集中式 lexer/lexer_test.go、parser/parser_test.go 增加 normal/extended header、四种 token type、大小端、数组引用、字符串/名称 offset、对象类型和错误边界用例。实际测试执行仍待 runner 恢复。


## 2026-12-17 — BOS 零长度 composite value 字段规范

- PLRM §3.14.2 明确规定：string 或 array 的 length 为 0 时，value 字段被忽略。Lexer 将空 string 规范化为 `""`，空 array 规范化为零值 `BinaryArrayReference`；不检查被忽略字段的对齐或边界。
- 非零长度 string/array 仍严格执行 offset 区域、8-byte 对齐及范围检查。
- 回归测试覆盖空数组/空字符串 value 字段为 0、非对齐值、越界值及最大 uint32 时均被忽略。
- 更早提交中“空 composite offset 必须验证并保留”的处理及对应测试已经被纠正，不再代表当前实现。
- BOS tag 的解释按 PLRM 区分：普通 object record 的第二字节为 unused/0；`printobject` / `writeobject` 输出的顶层对象可在该位置携带 sequence tag，subsidiary records 仍必须为 0。


## 2026-12-17 — Binary Token 137 / Homogeneous Number Array representation 边界

- Binary Token 137 的 fixed-point 表示覆盖 scale=0 与最大 scale：32-bit scale 0..31、16-bit scale 0..15，分别验证高字节优先和低字节优先；scale=0 产生 Integer，非零 scale 产生 Real。
- Homogeneous Number Array (149) 覆盖有效 representation 边界 0、31、32、47、48、49、128、159、160、175、176、177；其中 0/32/128/160 产生整数元素，其余有效 representation 产生实数元素。
- 覆盖保留/无效 representation、零元素数组以及零元素数组后紧跟 ASCII token 的 token 边界。
- Parser 回归验证 homogeneous array 的整数/实数元素类型不丢失。实际 Go 测试仍需 runner 执行确认。


### 2026-12-17 BOS Type 6 规范补充

- Type 3 encoded system name：literal/executable 属性决定普通名称对象的执行属性。
- Type 6 immediately evaluated name：保留独立 token 分类；其编码中的 literal/executable 位不影响最终查找结果，因此 Parser 的 `Node.Executable` 不继承该位。
- 对应回归用例并入 `parser/parser_test.go` 的 `TestParseBinaryEncodedSystemNameUsesLiteralAttribute`。用例尚未获得有效 CI Runner 执行验证。


### BOS Type 6 Lexer attribute 回归

- Type 6 system-name index 的 literal/executable 位应被忽略：无 resolver 时 `EncodedSystemName.Literal` 固定为 false；有 resolver 时两种 attribute bit 均解析到同一名称。
- 回归测试：`lexer/lexer_test.go` 中 `TestLexBOSImmediatelyEvaluatedSystemNameIgnoresAttribute`。

### BOS Type 6 Parser 集成约束

- 补充 Parser 集成回归：系统名称解析器将 Type 6 索引解析为普通名称后，AST 仍保留 `ImmediatelyEvaluatedName`，且节点不得变为 executable；测试沿用 `parser/parser_test.go` 的既有用例 `TestParseResolvedBinaryObjectSequenceNames`。提交：`38e1a98e395ffb153ed83c4ba8897d268f54f509`。

### BOS 普通名称属性矩阵

- 扩展既有 `TestParseBinaryObjectSequencePreservesNameExecutionAttributes`：增加 Type 3 literal 普通名称，以及 executable 位为 1 的 Type 6 普通字符串名称；验证 Type 3 保留属性、Type 6 AST 始终为 `ImmediatelyEvaluatedName` 且不继承 executable 位。测试仍集中在 `parser/parser_test.go`。提交：`c20f1dfab4d07d42b2847371b1db300f1d62af8b`。


### BOS 系统名称索引边界
- 更正此前错误的边界预期：BOS 名称对象的 value 字段按有符号 32 位整数读取，符号位为 1 的值是负索引，不能作为有效系统名称索引传给 resolver。
- `lexer/lexer_test.go` 验证最大非负索引 `0x7fffffff` 可完整传递给 resolver，并覆盖 Type 3/Type 6 对 `0x80000000`、`0xffffffff` 负索引的拒绝。


### BOS 字符串与名称共享数据区
- 新增 `TestLexBinaryObjectSequenceOverlappingStringAndNameStorageAcrossEncodings`：在 BOS Type 5 字符串与 Type 3 名称之间构造合法的部分重叠数据区（字符串 `abcd`、名称引用后缀 `cd`），覆盖 128/129/130/131 四种 BOS token 编码，并验证解码值、token 类型和总长度。测试继续归并在 `lexer/lexer_test.go`。提交：`a175165287a74d9bcaa14b0e0738025382decb0d`。


### BOS 非单调数据偏移
- 新增 `TestLexBinaryObjectSequenceFindsEarliestSharedDataOffset`：验证对象记录按非单调顺序引用字符串数据区时，解码器仍以最早偏移确定记录区边界；覆盖四种 BOS 编码。测试数据采用第一条记录指向后段、第二条记录回指数据区起点的布局，验证记录计数与两个引用值。测试集中维护在 `lexer/lexer_test.go`。提交：`d6d6b575d7e2738e4e7d0adc7569421f6829cf09`。


### BOS 字符串共享子区间
- 新增 `TestLexBinaryObjectSequenceSharedStringStorageWithDifferentLengths`：验证两个 Type 5 字符串可引用同一数据区中的不同长度重叠子区间（`abcd` 与 `cd`），并覆盖四种 BOS token 编码。测试归并于 `lexer/lexer_test.go`。提交：`f00bc025d3f815700368d97ba46d7c34b4cc7169`。


### BOS 字符串恰好结束于序列边界
- 新增 `TestLexBinaryObjectSequenceStringEndingAtSequenceBoundary`：验证 Type 5 字符串从对象记录区之后开始，并且最后一个字节恰好是 BOS 序列最后一个字节时可被完整解码；覆盖 128/129/130/131 四种编码。测试集中维护于 `lexer/lexer_test.go`。提交：`a9d3b06598fb6e8fd118d7d2818246b11dde3045`。


### 注释与 Form Feed 边界（历史记录更正）

- 此处早期记录中“Form Feed 不终止注释”的结论不正确，现予以更正。依据 Adobe《PostScript Language Reference》第三版 §3.2，注释从 `%` 延续至下一个 newline 或 Form Feed；CR、LF、CRLF 作为换行序列处理。
- 当前实现与集中测试均按 Form Feed 终止注释处理；FF 在注释外仍是普通空白。历史提交号仅用于追溯，不代表旧结论正确。

## 2026-12-17 — 注释边界测试统一（更正后的规范）

- 注释内的普通定界符和 Binary Token 引导字节均作为注释内容；扫描在 Form Feed 或换行符处恢复。
- 测试集中在 `lexer/lexer_test.go`，覆盖 FF 后恢复扫描、CR/LF/CRLF 行位置，以及 FF 在注释外分隔 token。
- 清理 Lexer 中未被赋值的 `pendingCR` 状态分支，CRLF 由 `advance` 在消费 CR 时作为单一换行处理，避免保留不可达状态。
- 测试仍集中在 `lexer/lexer_test.go`。本次通过 GitHub 文件提交完成，当前环境未执行 Go 测试；须以 CI 结果为准，不宣称测试通过或覆盖率达标。


## 2026-12-17 — 二进制负载跨段 CRLF 状态修复

- 复核发现：CRLF 状态不能从 Lexer 中整体删除。普通 ASCII 扫描可在 `advance` 中一次消费 CRLF，但二进制字符串/对象序列负载必须严格按负载长度消费，不能越界吞掉负载之后的 LF。
- 恢复 `pendingCR`，并让普通 `advance` 在紧接着的 LF 到来时只消费该字节、不重复增加行号；`advanceOpaque` 在 CR 恰好位于负载末尾时保留状态。
- `lexer/lexer_test.go` 已有 `TestAdvanceOpaquePreservesCRLFAcrossSegments` 与 `TestLexBinaryPayloadCRAtBoundaryWithFollowingLF`，覆盖 CR/LF 跨负载边界、CR 后非 LF、CRLF 完全位于负载内和 EOF 边界。
- 这是对前一轮“删除不可达 pendingCR”修改的纠正：该状态在二进制负载跨段场景仍然可达，不能移除。提交 `afebc96` 恢复跨段状态处理。
- 当前未获得 GitHub Actions 执行记录，不能宣称测试通过；需以 CI 实际结果为准。


### BOS Extended Header 的 top-level count 下限

- PLRM 第三版 §3.14.2 将 binary object sequence 定义为包含一个或多个对象的单一 token；extended header 中 16-bit top-level count 为 0 不代表空数组，而是非法序列。
- Lexer 在 normal/extended header 中均拒绝零 top-level count；空数组仍可通过一个 top-level array object（Type 9，length 0）表示。Parser 也对外部构造或损坏的 `BinaryObjectSequence` 元数据执行相同的非零约束，避免接受 Lexer 不可能产生的空 BOS token。
- 将原先接受空 extended BOS 的测试改为覆盖 128/129/130/131 四种编码均拒绝零对象数，保持测试集中于 lexer/lexer_test.go。


### BOS Type 2 的 32-bit fixed-point scale 限制

- PLRM §3.14.2 表 3.27 规定 Type 2 的 length=0 表示浮点数，非零表示 fixed-point scale；§3.14.1 对 32-bit fixed-point 的 scale 定义为 0–31。
- 修复此前将任意 uint16 length 当作 scale 的宽松行为：Type 2 length 大于 31 现在报 malformed BOS；0 仍表示 IEEE/native float，1–31 仍表示 32-bit fixed-point。
- `lexer/lexer_test.go` 的 `TestLexBinaryObjectSequenceAccepts32BitFixedPointScaleBoundary` 验证合法边界 1/31；`TestLexBinaryObjectSequenceRejectsMalformedInputs` 增加 32 和 65535 的非法输入。测试文件不拆分。



### BOS 名称对象的保留长度编码

- PLRM 第三版 §3.14.2 明确规定 Type 3/6 名称对象的 length 按 16 位有符号整数解释：正值表示名称文本长度，`-1` 表示系统名称索引，`0` 是保留的 Display PostScript 扩展编码。第二版曾将零长度定义为 Display PostScript 用户名称索引；该行为不属于本项目以第三版为基准的标准解析范围。
- 标准 PostScript BOS 不将 length=0 解释为用户名称表索引；Lexer 对 Type 3 和 Type 6 的该编码统一报错。系统名称索引仍由 `SystemNameResolver` 支持。
- 回归测试集中在 `lexer/lexer_test.go`，同时覆盖两种名称对象类型。


## Encoded system names — Appendix F

- Added `PLRMSystemNameTable`, an opt-in resolver for the standard system-name indices listed in Adobe *PostScript Language Reference*, Third Edition, Appendix F.
- The table covers assigned indices 0–225 and 256–480. Indices 226–255 are intentionally unassigned in the published table; all other unknown indices return `ok=false`.
- The resolver can be passed to `NewWithSystemNameResolver`. The default `New` behavior continues to preserve unresolved `EncodedSystemName` references, allowing callers to defer name resolution or provide an interpreter-specific table.
- Binary token literal/executable attributes remain controlled by token types 145/146, independently of the canonical table entry.
- Appendix F mapping tests cover the beginning/end of both assigned ranges, the intentional gap, duplicate `cvs` entries, and binary-token resolution. These tests have been added but not yet executed in a Go runtime.


## 2026-12-17 — Appendix F resolver 状态核对

- 核对当前源码 `lexer/system_names.go`：`PLRMSystemNameTable` 已内置 Appendix F 已分配名称索引 0–225 与 256–480，226–255 保持未分配；Lexer 的 145/146 binary name token 与 BOS Type 3/6 均可通过注入该 resolver 解析。
- 修正本矩阵中“内置 Appendix F table 尚未提供/待补齐”的过时描述。该表是可选 resolver，并非默认启用：调用方需通过 `NewWithSystemNameResolver` 显式注入。
- 复核 `TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive` 时发现原有 EOF 断言误用了新 Lexer 的首个 token，实际没有验证同一输入流消费后的 EOF。本轮修正为复用同一 Lexer 并断言第二次 `Next()` 返回 EOF；测试仍归并于 `lexer/lexer_test.go`，未增加测试文件。
- 本次修改尚未由 Go Runner 执行；不报告测试通过或覆盖率数据。


## 2026-12-17 — 二进制编码范围说明纠偏

- 修正“当前 Lexer/Parser 首轮只实现 ASCII”的过时总述。当前代码已实现标准 Binary Token Encoding（132–146、149）与 Binary Object Sequence（128–131）的首轮解析，并覆盖部分 ASCII/binary 混合边界。
- 修正混合编码矩阵中“Appendix F 内置名称表仍待完成”的描述：`PLRMSystemNameTable` 已存在，但通过 `NewWithSystemNameResolver` 显式注入，默认 Lexer 不自动启用。
- Binary Token 147/148 属于 Display PostScript 扩展，仍明确列为标准 PostScript 第三版范围之外；混合编码真实 PS/EPS 样本与完整规范复核仍未完成。
- 本次只纠正文档范围与状态，不改变解析实现；GitHub Actions 重试仍未启动 runner，因此不报告测试通过或覆盖率数据。


### 2026-12-18 — Homogeneous Number Array Native Real 字节序

PLRM 第三版 §3.14.1 表 3.26 将表示码 177 映射为 49（32-bit Native Real）；§3.14.4 规定 Native Real 使用宿主机原生实数格式，字节序选择与该格式无关。因此表示码 49 和 177 的实数负载均按 `binary.NativeEndian` 解码。表示码 177 的低位优先规则用于相应的 header/count 及适用的整数/定点负载，不能套用到 Native Real 负载。集中回归用例在 `lexer/lexer_test.go` 的 `TestLexHomogeneousNumberArray` 中构造 177 header，并以 NativeEndian 编码其实数负载。


---

## 2026-12-20 — 当前验证状态快照（增量 1375）

本节为当前状态快照，优先于本文前面的首轮开发基线及历史性“尚未执行”描述；历史记录保留用于追溯，不再代表当前 CI 状态。

- CI #3528（源码 `3f835d4`）已实际执行：Lexer 与 Parser Go 语句覆盖率门禁均通过，均为 **100.0%**；Lexer Fuzz、Parser source Fuzz、Parser arbitrary-token Fuzz 和 `go vet` 均通过。
- #3528 的普通测试和 Race 测试因 `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity` 中 W-rooted 断言跳过中间 Z 节点而失败。该问题已在现有 `parser/parser_test.go` 修正，提交 `a58e0b30`。
- CI #3529（源码 `a58e0b30`）目前仍为 Queued，尚无 Runner 步骤；修复尚未获得 CI 验证。
- **100.0% Go 语句覆盖率不等于 PostScript 语言规范覆盖率。** PLRM 词法产生式、ASCII/Binary 混合编码真实样本及 LanguageLevel 2/3 全面符合性仍按清单逐项推进。
- 因此当前状态为：语句覆盖率门禁已实证通过；完整测试、Race 和语言规范符合性尚未全部验收。不得宣称项目整体 CI 全绿或语言解析 100% 完成。


## 2026-12-20 — CI 状态更正（增量 1375）

- #3529 的 Runner 已实际执行；普通测试、gofmt、Lexer/Parser 100.0% 语句覆盖率门禁、Race、三个 Fuzz 任务和 Vet 的步骤结果均为 success。
- 但 #3529 整个 workflow 的最终 conclusion 为 cancelled，因此不得把整个 workflow 描述为 CI success。此处仅说明各已执行步骤成功。
- 当前源码提交 `a76429f` 的验收运行是 #3539，仍为 queued 且尚无 Runner/步骤。Increment 1374 仍未获得最终 CI 验收。
- 语言规范逐项核验及真实 PS/EPS 混合编码样本仍未完成；Go 语句覆盖率不能替代规范符合性。


## 2026-12-20 — PLRM §3.2 ASCII 词法审计映射（Increment 1376）

本轮检查 `lexer/lexer.go` 与集中测试 `lexer/lexer_test.go`，将现有实现和回归证据建立如下映射。此表是当前代码/测试证据索引，不代表已完成 PLRM 全部规范符合性认证。

| 规范区域 | 实现入口 | 已有集中回归用例 |
|---|---|---|
| 空白与注释 | `isWhite`、`skipSpaceAndComments`、`advance` | `TestLexAllWhitespaceAndCommentLineEndings`、`TestLexFormFeedTerminatesComment`、`TestLexCROnlyCommentAndPosition`、`TestLexCommentSeparatesAdjacentTokens` |
| 十进制与 radix 数值 | `scanWord`、`parseNumber`、`numericSyntax`、`realSyntax`、`radixDigits` | `TestLexPLRMNumberGrammarConformance`、`TestLexNumericRangeAndRadixBoundaries`、`TestLexEveryRadixDigitBoundary`、`TestLexEveryLegalRadixDigitValue`、`TestLexDecimalExponentOverflowAndMalformedClassification` |
| 名称与 `#` 普通字符语义 | `scanWord`、`scanName` | `TestLexEmptyAndImmediatelyEvaluatedNames`、`TestLexHashIsOrdinaryPostScriptNameCharacter`、`TestLexNameHashSequencesAreNotByteEscapes`、`TestLexMalformedHashSequencesRemainNameData`、`TestLexEveryDelimiterTerminatesLiteralName` |
| 嵌套字符串与转义 | `scanString`、`advance` | `TestLexNestedStringAndLineContinuation`、`TestLexEveryStringEscape`、`TestLexStringOctalEscapesExhaustive`、`TestLexStringLineContinuationPreservesSourcePositions`、`TestLexTruncatedOctalStringEscapesReachStableEOF` |
| 十六进制字符串 | `scanHexString` | `TestLexHexStrings`、`TestLexHexStringsAcceptEveryPostScriptWhitespaceByte`、`TestLexHexErrorPointsAtInvalidByte`、`TestLexHexErrorPositionAfterCRLF` |
| ASCII85 字符串 | `scanASCII85`、`validateASCII85`、`decodeASCII85Token` | `TestLexASCII85PartialTupleBoundaries`、`TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples`、`TestLexASCII85AcceptsEveryPostScriptWhitespaceByte`、`TestLexASCII85TerminatorAndEOFBoundaries` |
| 定界符、位置与恢复 | `Next`、`isDelimiterOrSpace`、`token`、`advance` | `TestLexDelimiterBoundariesInsideNames`、`TestLexTokenTextAndPositions`、`TestLexCRLFPositionAndOffsets`、`TestLexErrorsLeaveDeterministicNextState`、`TestLexerErrorRecoveryAndEOFState` |

审计结论：当前复核没有发现足以支持新增源码补丁的具体 §3.2 缺陷；既有集中测试已覆盖上述主要边界，因此没有增加重复测试，也没有新增测试文件。仍未完成的规范逐项证明、真实 PS/EPS 样本语料及 ASCII/Binary 混合编码符合性继续保持未完成状态。源码审阅与 Go 语句覆盖率均不能替代完整规范符合性验证。


## PLRM Binary Object Sequence audit tracking (Increment 1377)

Primary normative source: Adobe *PostScript Language Reference*, Third Edition, §3.14.2–§3.14.4 (printed pages 164–171), especially Figure 3.3 and Table 3.27. The official Adobe-hosted PDF is linked here: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf.

The next audit will trace normal/extended headers, BOS token type number formats, 8-byte records and tag, defined object codes and reserved fields, character-data and array-reference ranges, empty composites, shared/cyclic arrays, system-name substitutions and immediately evaluated names. This tracking entry does not claim full conformance. See `docs/plans/2026-12-20-plrm-binary-object-sequence-audit-increment-1377.md`.


## 2026-12-20 — Binary Object Sequence 规范审计进度（Increment 1377）

对照 Adobe PostScript Language Reference, Third Edition, §3.14.2–§3.14.4（印刷页 164–171），复核 BOS framing、普通/扩展头、四种 token 数值格式、8 字节对象记录、top-level tag、Table 3.27 定义对象类型、保留字段、字符数据/数组引用边界、空 composite、共享/循环数组、system-name 与立即求值名称语义。现有 lexer/lexer_test.go 已覆盖本轮审阅的主要边界矩阵；本轮未确认需要修复的规范缺陷，故未修改源码或增加测试文件。完整 CI #3539 及独立真实 PS/EPS 样本验证仍未完成。


## ASCII/Binary mixed-stream lexical audit (Increment 1378)

PLRM Third Edition §3.2 and §3.14.1–§3.14.2 audit evidence is mapped to the existing consolidated tests: mixed ASCII/binary tokens, introducers inside comments and parenthesized strings, word/literal/immediately-evaluated name termination, escaped names, exhaustive high-byte name behavior, reserved introducers, proper-prefix truncation and stream continuity. No new conformance defect was established. No Go source or test file was changed. Local execution was unavailable because the container could not resolve github.com; hosted CI #3539 remains queued. See `docs/plans/2026-12-20-ascii-binary-mixed-stream-audit-increment-1378.md`.


## Homogeneous Number Array (Token 149) — Increment 1379

PLRM Third Edition §3.14 specifies that a homogeneous number array token produces a **literal array object**. Parser AST materialization already leaves `Node.Executable` false for `lexer.HomogeneousNumberArray`. The existing source-to-AST regression `TestParseBinaryBooleanAndHomogeneousArray` now explicitly asserts this attribute. Test remains grouped in `parser/parser_test.go`; no new test file or production-code change. CI #3540 for source SHA `858443f` is queued; see `docs/plans/2026-12-20-homogeneous-number-array-literal-attribute-increment-1379.md`.


## BOS Type 6 immediately evaluated names — Increment 1380

Type 6 records remain `ImmediatelyEvaluatedName` regardless of the encoded executable/literal flags. A configured system-name resolver may replace the encoded index with a canonical string, but it does not change the Type 6 token kind or make the AST node executable. Resolver misses retain the original `EncodedSystemName`; a successful empty-string resolution remains distinguishable from a miss. Existing regression coverage is consolidated in `parser/parser_test.go`. See `docs/plans/2026-12-20-bos-type6-immediately-evaluated-name-audit-increment-1380.md`. CI #3540 for source SHA `858443f` is still queued; this audit is not a test-run result.


## BOS name signed-length lower boundary — Increment 1381

PLRM Third Edition §3.14.2 defines the name-object length as a signed 16-bit integer: positive values encode inline name lengths, zero is reserved, and -1 selects a system-name index. The decoder interprets the field as `int16`. The consolidated lexer test `TestDecodeBinaryObjectSequenceRejectsInvalidSystemNameReferences` now explicitly covers `0x8000` (-32768) as the lower signed boundary, alongside `0xfffe` (-2). No production change or new test file was needed. CI #3541 for source SHA `3c27121` is queued; see `docs/plans/2026-12-20-bos-signed-name-length-lower-bound-increment-1381.md`.

## BOS shared character-data offsets — Increment 1382

The decoder validates offset/length pairs with subtraction-based unsigned bounds checks and tracks the earliest non-empty name/string payload offset to establish the fixed-width object-record region independently of record traversal order. Existing lexer tests cover identical, contained, partially overlapping, adjacent, cross-type Name/String, Type 3/Type 6 shared-name, reverse-ordered and unaligned ranges, empty-string ignored offsets, and exact payload-end boundaries across BOS encodings 128–131. Parser tests cover UTF-8 byte-length metadata, empty/resolved/unresolved names and Type 3/6 token attributes. No uncovered defect was established; no source patch or duplicate test was added. CI #3541 for source SHA `3c27121` remains queued with no steps executed. Plan: `docs/plans/2026-12-20-bos-shared-character-data-offset-audit-increment-1382.md`.


## 2026-12-20 validation snapshot — Increment 1426 / CI #3605

- CI #3605 (run `50610800931`, source SHA `615f51702bb4a876f8722ddc2bb06a9b69fafa38`) completed successfully: formatting, full tests, Lexer/Parser 100.0% Go statement coverage, coverage gate, Race, Lexer Fuzz, Parser source Fuzz, arbitrary-token-stream Fuzz, and Vet all passed.
- This confirms the current implementation's automated Go validation gates; it does not by itself establish 100% PostScript language-specification coverage.
- Increment 1427 adds representative end-to-end `ParseSource` cases for Level 1-style page output, Level 2-style page-device dictionary setup and Level 3-style DeviceN color-space syntax. These are authored integration examples, not a licensed real-world PS/EPS corpus or certified PLRM conformance suite.
- Real-world PS/EPS corpus validation and a complete PLRM production-by-production audit remain open. Do not promote the overall language parsing status to 100% until those criteria are satisfied.


## EPS / DSC source integration examples — Increment 1428

- The grouped parser integration test now includes an authored EPS-style page description with DSC header/bounding box/page/trailer comments and a vector path / graphics-state operator sequence (`gsave`, `newpath`, `moveto`, `lineto`, `closepath`, `setgray`, `fill`, `grestore`).
- This verifies only lexical/structural acceptance and AST atom positions through `ParseSource`; it does not validate graphics semantics, rendering behavior, or complete EPS interoperability.
- Source commit: `65203bdcc17e68ed0a153b6afc23543b5a67859e`. Hosted CI #3608 is pending. CI #3607 for the prior revision reported a formatting failure, so no green validation claim is made for these integration additions.


## Parser integration fixture formatting follow-up

- CI #3607/#3609 identified a gofmt-only failure in the table-driven integration test; Lexer and Parser statement coverage gates both passed in those runs, but baseline tests were skipped due to formatting.
- Root cause: gofmt aligns keyed fields within each individual struct-literal element, not globally across the test table. The final per-element alignment correction is commit `97b981bdcaf4c7cb32c8ce012b43288870ba9645`.
- A minimal equivalent snippet passes local Go 1.23.2 gofmt. Full-file and full-workflow confirmation is pending CI #3610 (run `50611725639`).


## Representative source fuzz corpus — Increment 1429

- `FuzzParseSourcePublicAPIParity` now seeds four valid authored sources (Level 1 page output, Level 2 page-device dictionary, Level 3 DeviceN color space, and an EPS vector page) plus two malformed near-neighbor sources (unterminated procedure and mismatched dictionary/array closer).
- The existing fuzz oracle compares the public source API to the explicit Lexer → Parser pipeline, checks error parity/no partial AST on failure, and validates recursive AST invariants on success.
- These seeds improve regression diversity but are not an Adobe-certified conformance suite or a substitute for a real-world PS/EPS corpus.
- Source commit: `3bcbfc0906cd3a0e8995b0ed03f28ebe95c61e25`. CI #3611 (run `50611979298`) is queued; validation for this new revision is pending.


## Mixed ASCII/binary public source integration — Increment 1430

- Added public `ParseSource` tests with ASCII objects before and after a Binary Object Sequence, and with ASCII names before and after a binary integer token.
- Assertions verify top-level ordering, BOS array materialization, binary integer value, trailing ASCII token recovery, and strictly increasing byte offsets across opaque binary spans.
- These are integration regressions for two representative mixed-stream patterns; they do not claim exhaustive mixed-encoding conformance.
- Source commit: `0f8ee188a7bc88ce4012c0f75a7a073d0eaa62e5`. CI #3613 (run `50612265891`) passed gofmt, full tests, 100% Lexer/Parser statement coverage and gate, Race, all Fuzz targets, and Vet.


## Opaque binary payload source-span integration — Increment 1431

- Mixed ASCII/BOS and ASCII/binary-integer public source tests now assert non-overlapping source spans using token Start/End offsets.
- A binary string integration case includes delimiters `[]{}<>`, comment marker `%`, slash, CRLF and high-bit bytes `0x80/0x9f`. It asserts exact byte preservation and the next ASCII token's byte offset, line and column.
- This checks scanner payload opacity and physical position accounting for one representative binary string; it does not replace the PLRM's full mixed-encoding conformance suite.
- Source commit: `a99bff45fda2e8c4b20f9fe2ba196273b8a3249c`. CI #3614 (run `50612537867`) passed gofmt, full tests, 100% Lexer/Parser statement coverage and gate, Race, all Fuzz targets, and Vet.


## Mixed ASCII/BOS endianness matrix — Increment 1432

- The public mixed-source `ParseSource` integration test now covers all four BOS token variants: 128 (big-endian), 129 (little-endian), 130 (big-endian native-real format), and 131 (little-endian native-real format).
- Each case verifies ASCII objects before and after the BOS token, decoded object value, and non-overlapping source byte spans.
- This extends integration coverage across all four BOS header/record byte-order variants; it is not a complete BOS object-type conformance suite.
- Source commit: `a1995520c39616bd7952313c348ee4e30b9157cd`. CI #3615 (run `50612863517`) passed gofmt, full tests, 100% Lexer/Parser statement coverage and gate, Race, all Fuzz targets, and Vet.


## Sequential mixed BOS stream state isolation — Increment 1433

- A single public `ParseSource` input now places four BOS sequences (token types 128–131) consecutively between ASCII prefix/suffix names.
- Each BOS carries a distinct integer payload; the integration test checks independent AST roots, source ordering, and non-overlapping byte spans across all top-level nodes.
- This tests sequential token-state isolation for the four header variants; it does not imply complete BOS conformance.
- Source commit: `143b303e6aeb782efbc8a0f636b278d49e9a72ec`. CI #3616 pending; validation not yet confirmed.


## Public-source BOS byte-order and composite-depth matrix — Increment 1434

- Added twelve end-to-end cases through `ParseSourceWithMaxDepth`, covering BOS token variants 128–131 inside ASCII arrays, procedures and dictionaries.
- Each combination verifies rejection at max depth 2 and acceptance at the exact max depth 3 boundary, including the nested array reference and integer payload.
- This specifically cross-checks byte-order handling against shared ASCII/BOS composite-depth accounting; it is not a complete BOS conformance claim.
- Source commit: `35773cafefbacaaaab7f10de71f2ea8ba615343e`. CI #3617 (run `50613409386`) exposed a test-only gofmt and dictionary-child assertion issue; corrected in commits `e4674b36e1eb4d25fbaf31ad2ea8eab27642c392` and `de01aa700014a7873123c7b357c416fee475f850`. CI #3619 (run `50613646814`, source SHA `de01aa700014a7873123c7b357c416fee475f850`) passed gofmt, full tests, 100% Lexer/Parser statement coverage and gate, Race, all Fuzz targets, and Vet.


## Public-source BOS cyclic-reference byte-order matrix — Increment 1435

- Added source-level two-node Type 9 cycle coverage for BOS token types 128–131 using `ParseSourceWithMaxDepth`.
- All four cases verify cycle closure is rejected at maxDepth 3 and accepted at maxDepth 4; the AST terminates in a finite leaf retaining the original array-reference metadata.
- ASCII prefix and suffix names remain intact around the BOS sequence.
- This is a focused cyclic-reference integration matrix, not a complete recursive object graph conformance claim.
- Source commit: `d373b0ef2668555027b196f2bae94e06f1a91e1e`; CI #3620 found a test-only expected-reference-offset mismatch, corrected in `2a4470d3a1533499cee2bc168e5b4e9b9fdceaaf`. CI #3621 (run `50614314370`) passed gofmt, full tests, 100% Lexer/Parser statement coverage and gate, Race, all Fuzz targets, and Vet.


## Public-source BOS shared-array byte-order matrix — Increment 1436

- Added end-to-end cases for BOS token types 128–131 where two top-level Type 9 arrays share the same target record.
- Each case verifies the two sibling AST arrays independently expand to integer 42 and have distinct child storage.
- ASCII prefix/suffix ordering is checked around the BOS root.
- This covers a representative shared-reference DAG across four BOS byte-order variants, not every possible object-graph topology.
- Final source commit: `431056590c24a5e8464b227757c84d47e8577133`; CI #3623 (run `50614650673`) passed gofmt, full tests, 100% Lexer/Parser statement coverage and gate, Race, all Fuzz targets, and Vet.

## 2026-12-20 — Nested composite atom integration (Increment 1452)

- Added a public `ParseSource` regression combining the principal ASCII atom kinds (integer, real, boolean, null, mark, executable/literal/immediately-evaluated names, literal string, hexadecimal string) within a nested array, procedure and dictionary/array value.
- The test asserts decoded token kinds/values, executable-name metadata, composite AST shape and source-slice identity for atom tokens.
- The same valid source is included in `FuzzParseSourcePublicAPIParity` seeds.
- This strengthens combined integration evidence; it does not replace the pending PLRM production-by-production review or licensed real-world PS/EPS corpus.
- Source commit: `1b599c221587ea7556323eb1905f2ff19d7adaba`; hosted CI validation pending.

## 2026-12-20 — Increment 1452 validation snapshot

- CI #3650 (`50639089973`, source SHA `d01f8ee2e917034b303c6abb4a3f7d8ca939c581`) passed gofmt, full tests, Lexer/Parser 100.0% Go statement coverage and gate, Race, all configured Fuzz targets, and Vet.
- The nested composite atom-kind regression and public API parity fuzz seed are validated. ASCII `null` and `mark` are asserted as executable names, consistent with scanner output.
- This is an integration-test milestone only; PLRM lexical-production review and real-world PS/EPS corpus validation remain open. Do not claim 100% language-specification parsing coverage.

## 2026-12-20 — Nested numeric-form integration (Increment 1453)

- Added a public `ParseSource` regression combining signed decimal integers, integer-to-real promotion, decimal reals, exponent-only and decimal-exponent reals, and radix integers in bases 8, 16, and 36.
- The numeric operands are nested in an array, procedure, and dictionary, with comment/CRLF trivia between roots. Assertions cover AST kinds/values, literal-name metadata, exact token source slices, and byte-offset/line/column positions.
- Added the valid source to `FuzzParseSourcePublicAPIParity` seeds. Existing tests remain consolidated in `parser/parser_test.go`; no production code was changed.
- Source commit: `5b404b33bbad18c1ced218bf919057e522f1b190`; hosted CI validation pending. This is an integration milestone, not a claim of complete PLRM conformance.

## 2026-12-20 — Increment 1453 validation snapshot

- CI #3652 (`50639603669`, source SHA `6e93bd12f76b97c6d1195b7a54175b2a8dd8ed28`) passed gofmt, full tests, Lexer/Parser 100.0% Go statement coverage and gates, Race, all configured Fuzz targets, and Vet.
- The nested public-source numeric matrix covers signed decimal integer, decimal integer promotion to real, decimal real, exponent-only and decimal-exponent real forms, and radix integers across bases 8/16/36 with CRLF/comment trivia and exact source-position assertions.
- This is an integration-test milestone, not a claim of complete PLRM conformance or exhaustive real-world PS/EPS corpus validation.

## 2026-12-20 — Increment 1454 ASCII85 integration validation

- Added public `ParseSource` integration coverage for ASCII85 text payloads, zero shorthand, partial tuples, and nested array/procedure/dictionary positions; decoded byte values and token source spans are asserted.
- Added malformed ASCII85 public-source coverage verifying lexical error propagation and no partial AST publication.
- CI #3654 (`50639957108`, source SHA `88af509f516e72078bfd30b93ff9e6e1c3f39322`) passed gofmt, full tests, Lexer/Parser 100.0% Go statement coverage and gates, Race, all configured Fuzz targets, and Vet.
- This is focused integration evidence, not a declaration of complete ASCII85/PLRM conformance across all interpreter environments.

## 2026-12-20 — Increment 1455 mixed encoded-string integration validation

- Added one nested public `ParseSource` regression combining hexadecimal strings, ASCII85 strings, and an escaped literal string in array, procedure and dictionary contexts.
- Assertions cover decoded byte values, string token kind and non-executable attributes, exact token spelling/source slices, and byte-offset/line/column spans.
- Added malformed hexadecimal input following a valid encoded string; verified that `ParseSource` returns the original `*lexer.LexError` and no partial Program. Added valid and malformed cases to the existing public API parity Fuzz seeds.
- CI #3657 (`50640673721`, source SHA `da1ab1e74fbbbeed750b73b659ae02637fc1dfa1`) passed gofmt, full tests, Lexer/Parser 100.0% Go statement coverage and gates, Race, all configured Fuzz targets, and Vet.
- This is focused integration validation, not a claim of complete PLRM conformance.

## 2026-12-20 — Increment 1456 whitespace/comment integration validation

- Added a byte-oriented public `ParseSource` integration regression combining all six legal PostScript whitespace bytes (NUL, HT, LF, FF, CR, SPACE) with comments and CR, LF, and CRLF line endings.
- The sample places hexadecimal and ASCII85 strings in nested array, procedure and dictionary structures, and verifies AST operands, decoded payloads, exact source slices, byte offsets, and line/column positions.
- CI #3661 (`50641619893`, source SHA `07e76682081c4b3794471901f83127574de42adb`) passed gofmt, full tests, Lexer/Parser 100.0% Go statement coverage and gates, Race, all configured Fuzz targets, and Vet.
- This is integration evidence for trivia handling, not a claim of complete PLRM conformance.



## 2026-12-21 validation snapshot — CI #3821

- Source SHA: `7a0ab559d86a38fbd8cdfe2a41c2bbc27133611d`.
- CI run `50680784590` completed successfully: gofmt, `go test ./...`, Lexer/Parser 100.0% Go statement-coverage gates, Race, all three configured Fuzz targets, `go vet ./...`, and coverage/diagnostics artifact uploads passed.
- Increment 1522 added an original EPS/DSC integration sample through public `ParseSource`; this demonstrates one representative mixed document structure only.
- The successful Go CI and this sample do not establish 100% PLRM lexical/syntactic conformance. The unresolved checklist items below remain open until a specification-to-test audit is completed.
- Next audit: PLRM Third Edition Section 3.2.2, archived as Increment 1523.



## Increment 1523 — PLRM 3.2.2 ASCII scanner traceability audit

Normative baseline: Adobe *PostScript Language Reference*, Third Edition, §3.2.2, pp. 26–33. This table maps each lexical area to implementation and existing regression evidence. The listed tests are consolidated in `lexer/lexer_test.go`; no separate test files are required.

| PLRM rule | Implementation | Existing regression evidence | Audit result |
|---|---|---|---|
| Whitespace bytes NUL, HT, LF, FF, CR, SP; CRLF is one newline (§3.2.2, pp. 26–27) | `isWhite`, `advance`, `advanceOpaque` in `lexer/lexer.go` | `TestLexAllWhitespaceAndCommentLineEndings`, `TestLexCRLFPositionAndOffsets`, `TestLexCROnlyCommentAndPosition`, `TestAdvanceOpaquePreservesCRLFAcrossSegments` | Covered |
| Ten delimiters and regular-character rule (§3.2.2, p. 27) | `isDelimiterOrSpace`, `scanWord`, `scanName` in `lexer/lexer.go` | `TestLexHashDoesNotEscapeNameDelimiters`, `TestLexHighBytesOutsideBinaryTokenRangeRemainNameBytes`, `TestLexNamesPreserveNonASCIIBytesAndBytePositions`, `TestLexEveryHighBitNameByteBeforeEveryBinaryIntroducer` | Covered; binary introducers 128–159 are dispatched by the mixed-encoding scanner |
| Comments end at CR/LF/CRLF/FF and separate adjacent tokens (§3.2.2, p. 27) | `skipSpaceAndComments` in `lexer/lexer.go` | `TestLexFormFeedTerminatesComment`, `TestLexCommentSeparatesAdjacentTokens`, `TestLexCROnlyCommentAndPosition`, `TestLexCommentResumesScanningAfterFormFeed` | Covered |
| Signed integer, real, radix 2–36 grammar and numeric lookalikes (§3.2.2, p. 28) | `parseNumber`, `numericSyntax`, `realSyntax`, `radixDigits` in `lexer/lexer.go` | `TestLexPLRMNumberGrammarConformance`, `TestLexPLRMNumericLookalikesRemainNames`, `TestPostScriptRealExponentGrammarMatrix`, `TestLexEveryRadixDigitBoundary`, `TestLexEveryLegalRadixDigitValue`, `TestLexNumericValuesOutsideImplementationRange` | Covered for grammar and documented implementation-range policy |
| Literal strings, nested parentheses, escapes, unknown escapes, raw newline and CR/LF/CRLF continuation, octal overflow (§3.2.2, pp. 29–30) | `scanString` in `lexer/lexer.go` | `TestLexEveryStringEscape`, `TestLexStringOctalEscapesExhaustive`, `TestLexStringOctalEscapeConsumesAtMostThreeDigits`, `TestLexStringLineContinuationPreservesSourcePositions`, `TestLexStringEscapesEveryFollowingByte`, `TestLexNestedStringAndLineContinuation` | Covered |
| Hex strings: hex alphabet, all legal whitespace, odd final nibble, malformed and unterminated input (§3.2.2, p. 31) | `scanHexString` in `lexer/lexer.go` | `TestLexHexStringsAcceptEveryPostScriptWhitespaceByte`, `TestLexHexStringAdjacentTokenBoundaries`, `TestLexHexErrorPositionAfterCRLF`, `TestLexHexStrings` | Covered |
| ASCII base-85 strings (LanguageLevel 2), malformed tuple/trailing groups and whitespace (§3.2.2, p. 31) | `scanASCII85`, `validateASCII85`, `decodeASCII85Token` in `lexer/lexer.go` | `TestLexASCII85AcceptsEveryPostScriptWhitespaceByte`, `TestLexASCII85RejectsVerticalTabAsWhitespace`, `TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples`, `TestLexASCII85TerminatorAndEOFBoundaries`, `TestLexASCII85PartialTupleBoundaries` | Covered for scanner grammar and decoder validation |
| Executable, literal and immediately evaluated names; empty `/`; name punctuation and numeric-looking names (§3.2.2, p. 32) | `scanWord`, `scanName` in `lexer/lexer.go` | `TestLexRadixAndNames`, `TestLexEmptyAndImmediatelyEvaluatedNames`, `TestLexEveryDelimiterTerminatesLiteralName`, `TestLexExecutableNameKindsStopAtEveryDelimiter`, `TestLexNameHashSequencesAreNotByteEscapes`, `TestLexNamesPreserveNonASCIIBytesAndBytePositions`, `TestLexEveryBinaryIntroducerTerminatesAllNameForms` | Covered |
| Array, procedure and dictionary delimiters and their distinct construction behavior (§3.2.2, pp. 32–33) | `Next` in `lexer/lexer.go`; structural assembly in `parser/parser.go` | `TestLexStrings`, `TestParseRepresentativePostScriptSourcePrograms`, `TestParseSourceEndToEnd`, `TestParseSourceRepresentativeEPSProgram` | Covered as lexical/structural syntax; execution semantics are intentionally out of scope for Lexer/Parser |

### Audit conclusion

- The in-scope PLRM §3.2.2 lexical categories are represented in implementation and consolidated regression tests. The test names above were checked against the current `lexer/lexer_test.go` / `parser/parser_test.go` sources.
- No confirmed missing lexical production was found in this pass; therefore no speculative test or production-code change was made in Increment 1523.
- Implementation-specific name length limits are not imposed by the scanner; PLRM treats name length as an implementation limit (see Appendix B), so this is not a missing lexical grammar production.
- The binary token introducer range is audited separately under PLRM §3.14; Display PostScript token types 147/148 remain explicitly unsupported extensions, not standard PLRM LanguageLevel 3 syntax.
- This audit closes the §3.2.2 traceability pass, but does not claim all of PostScript parsing is 100% conformant. The §3.14 binary encoding audit and remaining Parser-level conformance checks remain open.



## Increment 1524 — PLRM 3.14.1 Binary Token Encoding traceability audit

Normative baseline: Adobe *PostScript Language Reference*, Third Edition, §3.14.1 and Table 3.25 (pp. 158–161), with Table 3.26 for homogeneous number-array representation (pp. 162–163). Binary Object Sequence token types 128–131 are tracked separately under §3.14.2.

| Token type(s) / rule | Implementation | Existing regression evidence | Audit result |
|---|---|---|---|
| 132/133: signed 32-bit integer, big/little endian | `scanBinary` in `lexer/binary.go` | `TestLexBinaryTokenPrimitives`, `TestLexBinaryIntegerSignedBoundaries`, `TestLexBinaryObjectSequenceNumericSignedBoundariesAcrossEncodings`, `TestLexBinaryIntegerTruncatedPayloadCursor` | Covered |
| 134/135: signed 16-bit integer, big/little endian; 136: signed 8-bit integer | `scanBinary` in `lexer/binary.go` | `TestLexBinaryTokenPrimitives`, `TestLexBinaryIntegerSignedBoundaries`, `TestLexBinaryPrimitiveTokensRejectEveryTruncatedHeaderAndPayload` | Covered |
| 137: fixed-point selector, signed payload, scale-zero integer conversion, 16/32-bit and endian variants | `scanBinary` in `lexer/binary.go` | `TestLexFixedPointRepresentationCodesExhaustive`, `TestLexBinaryFixedPointRepresentationBoundaries`, `TestLexBinaryFixedPointRejectsReservedRepresentations`, `TestLexBinaryFixedPointTruncatedPayloadCursor`, `TestLexBinaryObjectSequenceFixedPointSignedBoundaries` | Covered |
| 138/139: IEEE-754 binary32 big/little endian; 140: native real | `scanBinary` in `lexer/binary.go` | `TestLexStandaloneBinaryRealIEEE754Boundaries`, `TestLexStandaloneBinaryRealTruncatedPayloadCursor`, `TestLexBinaryTokenPrimitives` | Covered |
| 141: boolean payload 0/1 only | `scanBinary` in `lexer/binary.go` | `TestLexBinaryTokenPrimitives`, `TestParseBinaryBooleanAndHomogeneousArray` | Covered |
| 142: one-byte length string; 143/144: two-byte big/little-endian length strings; payload is opaque data | `scanBinary` and `advanceOpaque` in `lexer/binary.go` | `TestLexBinaryTokenPrimitives`, `TestLexBinaryPrimitiveTokensRejectEveryTruncatedHeaderAndPayload`, `TestLexBinaryPayloadPreservesExactOffsetsAndLineEndings`, `TestLexBinaryTokenIntroducersRemainDataInStringsAndComments` | Covered |
| 145/146: literal/executable encoded system-name index (0–255) | `scanBinary`, `SystemNameResolver` and `PLRMSystemNameTable` in `lexer` | `TestLexBinaryTokensResolvePLRMSystemNames`, `TestPLRMSystemNameTableExhaustiveAssignedRanges`, `TestBinaryTokenSystemNameResolutionAndOpaqueLineAccounting`, `TestParseBinaryEncodedSystemNameUsesLiteralAttribute` | Covered; unresolved references remain explicit without a resolver, by API design |
| 147/148: reserved Display PostScript extension values | `scanBinary` in `lexer/binary.go` | `TestLexReservedAndUnassignedBinaryTokenErrors`, `TestParseSourceRejectsMalformedStandaloneBinaryPrimitivesAcrossContexts` | Correctly rejected as unsupported non-standard extensions |
| 149: homogeneous number array; 4-byte header, count, all assigned fixed/IEEE/native representations and payload bounds | `scanBinary` in `lexer/binary.go`; AST materialization in `parser/parser.go` | `TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive`, `TestLexHomogeneousNumberArrayRepresentationBoundaries`, `TestLexHomogeneousNumberArraySignedIntegerRepresentationBoundaries`, `TestLexHomogeneousNumberArrayRealIEEE754BitPatterns`, `TestParseHomogeneousArrayPreservesIntegerAndRealElementKinds`, `TestParseSourceHomogeneousNumberArraysPreserveValuesAndSpans` | Covered |
| 150–159: unassigned token types | `scanBinary` default branch in `lexer/binary.go` | `TestLexReservedAndUnassignedBinaryTokenErrors`, `TestParseSourceRejectsMalformedStandaloneBinaryPrimitivesAcrossContexts` | Correctly rejected |
| Binary token payloads are consumed opaquely; introducers 128–159 terminate a preceding ASCII word/name but remain data inside string/comment/payload contexts | `Next`, `scanWord`, `scanName`, `scanBinary`, `advanceOpaque` in `lexer` | `TestLexEveryBinaryIntroducerTerminatesAllNameForms`, `TestLexEveryHighBitNameByteBeforeEveryBinaryIntroducer`, `TestLexBinaryTokenIntroducersRemainDataInStringsAndComments`, `TestLexBinaryTokenTruncationAndStreamContinuity`, `TestParseSourceMixedASCIIAndBinaryPrograms` | Covered |

### Audit conclusion

- All standard assigned binary token forms in §3.14.1 (132–146 and 149) have implementation and regression-test evidence in the current consolidated Lexer/Parser test files.
- Reserved 147/148 Display PostScript extensions and unassigned 150–159 are explicitly rejected rather than misrepresented as standard LanguageLevel 3 support.
- No missing standard token production or untested payload class was identified in this audit; no speculative source/test change was made.
- Binary Object Sequence 128–131 is not included in this audit; it remains the next separate §3.14.2 target.
- This audit is a traceability result, not a claim that the entire PostScript LanguageLevel 3 parser or runtime is conformant.



## Increment 1525 — PLRM 3.14.2 Binary Object Sequence traceability audit

Normative baseline: Adobe *PostScript Language Reference*, Third Edition, §3.14.2 (pp. 163–168), with number representation details from §3.14.4 (pp. 169–170).

| BOS rule | Implementation | Existing regression evidence | Audit result |
|---|---|---|---|
| Token types 128–131 select big/little endian and IEEE/native real variants | `scanBinaryObjectSequence`, `decodeBinaryObjectSequence` in `lexer/binary.go` | `TestLexBinaryObjectSequenceNormalHeaderAndNestedArray`, `TestLexBinaryObjectSequenceExtendedHeader`, `TestLexBinaryObjectSequenceExtendedHeaderAcrossEncodings`, `TestLexBinaryObjectSequenceRealAcrossAllByteOrderVariants`, `TestParseSourceBOSSharedArrayReferencesAcrossByteOrders` | Covered |
| Normal 4-byte header and extended 8-byte header; top-level count and total sequence byte length | `scanBinaryObjectSequence` in `lexer/binary.go` | `TestLexBinaryObjectSequenceNormalHeaderMaximumByteLength`, `TestLexBinaryObjectSequenceNormalHeaderMaximumTopLevelCount`, `TestLexBinaryObjectSequenceExtendedHeaderAt65536Bytes`, `TestLexBinaryObjectSequenceExtendedHeaderTopLevelCountBoundaries`, `TestLexBinaryObjectSequenceHeaderLengthAndCursorBoundaries`, `TestLexBinaryObjectSequenceTruncatedHeaderBoundaries` | Covered |
| Eight-byte object record layout, supported object types, signed values, booleans, null/mark, name/string/array records | `decodeBinaryObjectSequence` in `lexer/binary.go` | `TestLexBinaryObjectSequenceValidMixedObjectTypes`, `TestLexBinaryObjectSequenceRemainingObjectTypes`, `TestLexBinaryObjectSequenceExecutableBitAcrossSupportedObjectTypes`, `TestLexBinaryObjectSequenceRejectsEveryUndefinedObjectTypeCode`, `TestLexBinaryObjectSequenceRejectsMalformedRecordFields` | Covered |
| Real number format and fixed-point scale; token-specific byte order/native real selection | `decodeBinaryObjectSequence` in `lexer/binary.go` | `TestLexBinaryObjectSequenceNativeRealUsesHostFormat`, `TestLexBinaryObjectSequenceRealIEEE754BitPatterns`, `TestLexBinaryObjectSequenceFixedPointSignedBoundaries`, `TestParseBinaryRealIEEE754BitPatternsEndToEnd` | Covered |
| String/name character-data offsets, lengths, exact-end boundaries, unaligned data offsets, and shared/overlapping storage | `binaryPayloadRangeFits`, `decodeBinaryObjectSequence` in `lexer/binary.go` | `TestLexBinaryObjectSequenceStringAndNameOffsets`, `TestLexBinaryObjectSequenceAcceptsUnalignedStringOffset`, `TestLexBinaryObjectSequenceAcceptsUnalignedStringDataRegion`, `TestLexBinaryObjectSequenceCharacterDataRegionBoundaries`, `TestLexBinaryObjectSequenceSharedAndOverlappingCharacterData`, `TestLexBinaryObjectSequenceCrossTypeSharedPayload`, `TestLexBinaryObjectSequenceCharacterDataExactEndBoundary` | Covered |
| Array reference offsets, 8-byte alignment, ranges, shared/cyclic graphs and recursion | `BinaryArrayReference`, `decodeBinaryObjectSequence` in `lexer/binary.go`; graph materialization and depth/budget preflight in `parser/parser.go` | `TestLexBinaryObjectSequenceArrayReferenceGraph`, `TestLexBinaryObjectSequenceArraySelfReferenceAndOverlappingRanges`, `TestLexBinaryObjectSequenceRecursiveOverlappingArrayReferences`, `TestLexBinaryObjectSequenceArrayReferenceValidationBoundaries`, `TestParseBinaryObjectSequenceSupportsSharedAndMutualArrayReferences`, `TestParseBinaryObjectSequenceRecursiveArrayReference`, `TestParseBinaryObjectSequenceSharedSubgraphDepthUsesEveryPath`, `TestParseBinaryObjectSequenceExpansionBudgetStopsSharedDAG` | Covered |
| Top-level tag retained; subsidiary unused tag bytes must be zero | `decodeBinaryObjectSequence` in `lexer/binary.go` | `TestLexBinaryObjectSequencePreservesTopLevelTag`, `TestLexBinaryObjectSequenceRejectsNonzeroSubsidiaryTagByte`, `TestParseBinaryObjectSequencePreservesTagMetadata` | Covered |
| Truncation, malformed records, declared-size boundaries, cursor and following-token recovery | `scanBinaryObjectSequence`, `advanceOpaque` in `lexer/binary.go` | `TestLexBinaryObjectSequenceTruncatedPayloadBoundaries`, `TestLexBinaryObjectSequenceTruncatedPayloadRecoveryAcrossEncodings`, `TestLexBinaryObjectSequenceTruncationRecovery`, `TestLexBinaryObjectSequenceMalformedRecordRecoveryAcrossEncodings`, `TestParseObjectBinaryPayloadFailuresPreserveCursor`, `TestParseObjectBinaryPayloadSuccessConsumesExactlyOneToken` | Covered |
| BOS mixed with ASCII and different binary encodings in one stream | `Next`, `scanBinaryObjectSequence`, `advanceOpaque` in `lexer`; `ParseSource` in `parser` | `TestParseSourceMixedASCIIAndBinaryPrograms`, `TestParseSourceBOSSharedArrayReferencesAcrossByteOrders`, `TestParseSourceBOSCyclicReferencesAcrossByteOrders`, `TestLexBinaryObjectSequenceExtendedHeaderAcrossEncodings` | Covered |

### Audit conclusion

- BOS normal/extended framing, all four token encodings, supported record types, number formats, character-data ranges, array-reference graphs, tags, and malformed/truncated recovery have traceable implementation and regression evidence.
- The decoder validates the complete contiguous object-record region, including subsidiary records, and the Parser separately validates/materializes reachable array-reference graphs with depth and expansion budgets.
- The audit found no missing PLRM §3.14.2 rule that justifies a new test or production-code change in this increment; existing regression coverage is already extensive and remains grouped by module.
- Implementation safety limits (maximum parser nesting and materialization budget) are explicit runtime safeguards; they do not alter the binary record grammar.
- This audit does not claim complete PostScript LanguageLevel 3 conformance; operator execution, graphics, fonts, filters, and real-world document compatibility remain separate workstreams.



## Increment 1526 — PLRM Parser structure and syntax/semantics boundary traceability

Normative baseline: Adobe *PostScript Language Reference*, Third Edition, §3.2.2 (pp. 32–33), §3.3.2 (literal/executable attributes), and §3.12.2 (immediately evaluated names). The Parser constructs a structural AST; it does not execute operators.

| PLRM rule / boundary | Implementation | Existing regression evidence | Audit result |
|---|---|---|---|
| Top-level scanned object sequence and empty/trivia-only source | `ParseSource`, `Parser.parse`, `parseTokens` in `parser/parser.go` | `TestParseSourceEndToEnd`, `TestParseSourceEmptyAndTriviaOnly`, `TestParseSourceTopLevelTriviaPreservesRootSpans`, `TestParseSourceTopLevelTriviaPreservesFailureAtomicity` | Covered |
| `[ ]` array structure: ordered children, nesting, empty arrays, literal array attribute | `parseObject`, `parseComposite` in `parser/parser.go` | `TestParseTopLevelAndComposites`, `TestParseNestedComposites`, `TestParseEmptyNestedCompositeStructures`, `TestParseASCIICompositeExecutableAttributes`, `TestParseCompositeTokenSpansAcrossCRLF` | Covered |
| `{ }` procedure scanning: ordered children, nesting, empty procedures, executable array attribute | `parseComposite` in `parser/parser.go` | `TestParseASCIICompositeExecutableAttributes`, `TestParseCompositeExecutableAttributesAreLocal`, `TestParseDeepMixedCompositeTreePreservesOrder`, `TestParseEmptyProcedureTriviaPreservesDelimiterAndRootBoundaries` | Covered |
| `<< >>` dictionary structure: preserve operand order and nested values; dictionary object is literal | `parseDictionary` in `parser/parser.go` | `TestParseDictionaryOperandOrderAndNesting`, `TestParseDictionaryPreservesOperandSequence`, `TestParserDictionaryPreservesStructuralOperands`, `TestParseEmptyAndValidDictionaries` | Covered |
| Dictionary operand parity and key types are runtime construction/operator semantics, not structural Parser syntax | `parseDictionary` deliberately appends operands without pair/type checks | `TestParseDictionaryPreservesOperandSequence` (odd count and non-name key), `TestParserDictionaryPreservesStructuralOperands` (empty, odd, mixed key types, nested values) | Correctly deferred to execution layer |
| Executable names, literal names, and immediately evaluated names remain distinct; Parser does not perform dictionary lookup for `//name` | atom handling in `parseObject`; optional encoded system-name resolver path | `TestParsePreservesEmptyAndImmediatelyEvaluatedNameValues`, `TestParseSourceWithSystemNameResolverPreservesNameAttributes`, `TestParseSourceWithSystemNameResolverPreservesUnresolvedBOSNames`, `TestParseSourceASCIIAndBOSType3NameSemanticEquivalence` | Covered; name lookup/execution remains outside structural parsing |
| Delimiter ownership, mismatch, unmatched closing tokens, and EOF diagnostics | `parseComposite`, `parseDictionary`, `parseObject` | `TestParseMismatchedAndUnterminatedDelimiters`, `TestParseUnexpectedClosingDelimiters`, `TestParseCompositeMismatchedClosersReportExactPosition`, `TestParseUnterminatedCompositeKindsReportTheirOwnBoundary`, `TestParseCrossedMixedCompositeClosersReportExactTokenAndRollback` | Covered |
| Source positions and exact composite spans across CRLF/mixed newline trivia | `validateTokenSourceSpan`, `parseComposite`, `parseDictionary` | `TestParseCompositeTokenSpansAcrossCRLF`, `TestParseCompositeTokensPreserveExactSourceSpans`, `TestCompositeDiagnosticsTrackMixedNewlineSourcePositions`, `TestParseNestedCompositeTriviaPreservesSourceSpans` | Covered |
| Configured nesting limit and parser state rollback on success/failure | `Parser.maxDepth`, `parseComposite`, `parseDictionary`, `Parse` preflight | `TestParseCompositeDepthBoundary`, `TestParseCompositeKindsHonorExactDepthBoundaries`, `TestCompositeDepthIsRestoredAfterEveryExit`, `TestCompositeParsersRollbackCursorOnFailure`, `TestNestedCompositeFailureRollsBackEveryEnclosingCursor` | Covered; limit is a documented safety constraint, not a grammar production |
| BOS/homogeneous arrays integrate as scanner-produced object forms without bypassing enclosing composite depth/order | `parseObject`, BOS materializer and homogeneous-array branch in `parser/parser.go` | `TestParseBinaryObjectSequenceDepthAcrossNestedASCIIComposites`, `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth`, `TestParseSourceBOSInsideNestedDictionaryArrayProcedure`, `TestParseSourceASCIIBOSCrossNestedCompositesPreserveOrder` | Covered |

### Audit conclusion

- The Parser preserves top-level order, composite nesting, token attributes, source spans, and deterministic structural diagnostics for all reviewed ASCII constructs.
- Dictionary operand count and key types are intentionally not validated by the Parser. PLRM describes `<<` and `>>` as operators that construct a dictionary when executed; the AST therefore preserves the operand sequence for the future execution layer.
- `//name` is preserved as an immediately evaluated-name token; lookup/substitution is a scanner/runtime-context operation and is not fabricated by the structural Parser.
- Configured maximum depth and BOS materialization budgets are explicit safety limits. They do not redefine the lexical grammar.
- All cited test names were verified in `parser/parser_test.go`. No missing structural Parser case was found; no speculative code/test change was made.
- This closes the reviewed Parser syntax/semantics boundary, not VM operator semantics, full execution conformance, or graphics/document compatibility.


## 2026-12-21 validation snapshot — CI #3825

- Source SHA: `ad214dc1380677ecbf1715a0ae7b178eadab6ad0`.
- CI run `50681869574` completed successfully with all 17 steps: gofmt, full tests, 100.0% Lexer/Parser statement coverage gates, Race, three Fuzz targets, Vet, and coverage/diagnostics uploads.
- The public-domain `doretree.ps` fixture was parsed through public `ParseSource`; the regression is in `parser/parser_test.go`.
- The real-world fixture is ASCII-only. Real-world mixed ASCII/binary corpus validation remains open.


## 2026-12-21 validation snapshot — CI #3827

- Source SHA: `28adea6ad4e7bcd40d19deef042e2987d2318387`.
- CI run `50682407384` completed successfully with all 17 steps: gofmt, full tests, 100.0% Lexer/Parser statement-coverage gates, Race, all three Fuzz targets, Vet, and coverage/diagnostics uploads.
- The public-domain Dore Tree source and its mixed ASCII/binary variant both pass public `ParseSource`; the mixed test confirms two binary type-136 operands preserve the original AST and source positions.
- A natively authored external Level 2/3 mixed-encoding PS/EPS corpus remains an open follow-up; the controlled Dore Tree variant does not claim to replace it.


## 2026-12-24 — Language Parsing 100% master roadmap

The authoritative strategic plan is `docs/POSTSCRIPT_PARSING_100_PERCENT_ROADMAP.md`. The target is PLRM Third Edition / PostScript LanguageLevel 3 syntax, including ASCII, standard Binary Token Encoding, Binary Object Sequence Encoding, and mixed streams. Display PostScript token types 147/148 and DSC metadata are explicitly outside the standard language syntax denominator.

The current matrix supports a substantial implementation and audit baseline (PLRM ASCII lexical audit Increment 1523, Binary Token audit 1524, Parser structure audit 1526, BOS audits 1377/1525). This is not yet a verified 100% language syntax claim. The known open items are native external BOS corpus, broader real-world mixed-encoding files, reconciliation of historical matrix statuses, final normative difference audit, and reproducible corpus/coverage reporting. Do not publish a numeric syntax percentage until the full normative item denominator has been reconciled.

Lexer/Parser conformance is now the highest active priority. New VM operator work is paused after Increment 3495 pending validation; continue parsing milestones P0–P8 first.


## Increment 3496 — stable PLRM requirement inventory

The stable-ID traceability inventory is maintained in [POSTSCRIPT_PARSING_REQUIREMENTS.md](POSTSCRIPT_PARSING_REQUIREMENTS.md). It contains 66 in-scope audit rows (ASCII 12, Parser 11, Binary Token 13, BOS 18, mixed/API 5, corpus 4, reference vectors 2, robustness 1) across ASCII lexical rules, structural Parser rules, standard Binary Token forms, BOS records, mixed-stream/API behavior, corpus, and robustness. The detailed historical audit tables above remain the source for full implementation and regression-test references.

Inventory completion is not a conformance percentage. Native external BOS corpus and broader real-world mixed-encoding corpus remain open; no language parsing 100% claim is made.


### Increment 3566 — PostScript name `#` semantics correction

PLRM Third Edition §3.2.2 (printed p. 27) defines regular characters as all characters other than whitespace and delimiters; §3.2.2 (printed pp. 31–32) describes names as sequences of regular characters and does not define PDF-style `#xx` byte decoding. Therefore `#` remains ordinary PostScript name data, except where a complete token is recognized as radix-number syntax (`base#digits`). Earlier checklist/table wording that called `#xx` a PostScript name escape was incorrect and is corrected above. No lexer production change is required.


File-form `token` scanner parity: `vm/operator.go` no longer performs a PDF-style `#xx` decode after scanning. `TestTokenOperatorFileFormConsumesAndPreservesPLRMDelimiters` asserts literal and executable names preserve the raw `#xx` spelling. Increment 3566 commits c96168849c518aa0a82bc7e7d0d24606b790c7f6 and fcc85bbdeb0d8022cd2207c75712fec902bcc8be; accepted after subsequent user-reported latest-main `go test ./... -count=1 -v -timeout 300s` pass. This acceptance is test validation, not by itself final PLRM conformance.


## Increment 3578 — PLRM §3.14.1 Table 3.25 / Table 3.26 field-by-field audit

Normative source: Adobe, *PostScript Language Reference*, Third Edition, §3.14 (pp. 156–163), §3.14.1 and Table 3.25 (pp. 158–160), Figure 3.2 and Table 3.26 (pp. 161–162), plus §3.14.3/Appendix F for encoded system names and §3.14.4 for numeric representations.

| PLRM field / token | Implementation correspondence | Audit result |
|---|---|---|
| Scanner dispatch 128–131 | `scanBinary` delegates to `scanBinaryObjectSequence` | Correctly routes to BOS decoder; BOS is separately inventoried. |
| 132/133, 4-byte signed integer, high/low byte first | `binary.BigEndian` / `binary.LittleEndian`, cast through `int32` | Signed two's-complement interpretation and byte order match Table 3.25. |
| 134/135, 2-byte signed integer; 136, 1-byte signed integer | `int16` / `int8` conversion | Width and signed interpretation match Table 3.25. |
| 137, fixed-point selector | Selector ranges 0–31, 32–47, 128–159, 160–175 | Width, scale and byte-order mapping match Table 3.25; scale 0 produces Integer, nonzero scale produces Real. All remaining selector values reject. |
| 138/139/140, IEEE big-endian / IEEE little-endian / native real | `Float32frombits` after declared endian or `NativeEndian` read | Correctly separates standard IEEE byte order from host-native real. |
| 141, boolean byte | Accepts only 0 and 1 | Assigned values map false/true; all other byte values reject. |
| 142/143/144, short/long BE/LE strings | Unsigned 8-/16-bit lengths and exact opaque payload reads | Length widths and byte order match Table 3.25; payload is literal data and is not rescanned as tokens. |
| 145/146, literal/executable system-name index | Optional resolver; unresolved encoded-name representation retained without resolver | Literal/executable distinction and 0–255 index domain match Table 3.25; table mapping is tracked under §3.14.3 / Appendix F. |
| 147/148, Display PostScript reserved extension | Explicit unsupported-token error | Not silently accepted as standard LanguageLevel 3 syntax. |
| 149, homogeneous number array header | Three bytes after token type: representation selector + unsigned 16-bit count | Total four-byte header and count byte order match Figure 3.2 / Table 3.26. |
| 149 selector 0–31 / 32–47 | 32-/16-bit fixed point, high-order byte first | Correct width and scale mapping. |
| 149 selector 48 / 49 | IEEE standard real / native real | Correctly distinguishes IEEE and native formats. |
| 149 selector 128–177 | Same as selector minus 128 with low-order byte first, except native real uses host-native format | Correctly handles low-order-first integer/fixed/IEEE forms and native-real selectors 177. |
| 149 array values and AST | Literal `HomogeneousNumberArray` token materialized as literal array elements | Scale-zero fixed-point selectors produce integer elements; other selectors produce real elements, matching Table 3.26. |
| 150–159 | Default unassigned-type rejection | Every unassigned type rejects as required by Table 3.25. |

### Evidence boundaries

- Selector domains for type 137 and type 149 are exhaustively tested across all 256 selector bytes.
- Type 141's full 256-byte boolean payload domain is exhaustively tested.
- Type 142 string length and all 256 possible payload byte values are exhaustively tested; types 143/144 exercise 16-bit length boundaries and opaque payload behavior.
- Type 134/135 raw 16-bit payload domains and type 136 raw 8-bit payload domain are exhaustive.
- Type 132/133 32-bit numeric payloads use signed endpoints and 65,536 deterministic samples per byte order, not all 2^32 values.
- IEEE binary32 payloads use selected representation boundaries/special values, not all 2^32 bit patterns.
- No production defect or additional test gap was demonstrated in this field-by-field pass. Existing tests are retained; no duplicate tests were added.

### Conclusion

The current implementation branches correspond to the normative Table 3.25 / Table 3.26 field definitions for standard Binary Tokens. This is an assertion-level audit result for §3.14.1, not final LanguageLevel 3 conformance closure: mixed external corpus, sustained fuzz execution and final cross-section PLRM reconciliation remain open.


## Increment 3579 — PLRM §3.14.2 / Table 3.27 BOS record and tag-scope audit

Normative source: Adobe, *PostScript Language Reference*, Third Edition, §3.14.2 (printed pp. 163–167), Figure 3.3 (p. 164), Table 3.27 (p. 166), and structured-output description for `printobject` / `writeobject` (pp. 173–174).

| Normative field | Requirement | Implementation / result |
|---|---|---|
| Header | Normal header supports up to 255 top-level objects and 65,535 total bytes; extended form is used beyond those limits. | Existing header parser and BOS-02 tests cover normal/extended boundaries, all four token variants and cursor behavior. |
| Record size / layout | Each object is 8 bytes: type/attribute, second byte, 16-bit length, 32-bit value; numeric fields follow sequence byte order. | Decoder uses exact 8-byte records and selected endian helpers. |
| Type / attribute | High bit is executable attribute; low 7 bits are object type. | All 128 low-seven-bit type codes × both executable states × four encodings are covered; nine assigned codes accepted, unassigned codes rejected. |
| Second byte | Normally unused and required to be zero. | Subsidiary records already reject nonzero values. Audit found the first record was unconditionally treated as a tag, even when the top-level array contained multiple objects. |
| Structured-output tag | `printobject` / `writeobject` emit a top-level array with exactly one element; its second byte carries the sequence tag. Only that top-level object receives a tag; subsidiary objects' second bytes remain zero. | Corrected decoder: retain first-record byte as `Tag` only when `topCount == 1`; otherwise require zero. Added four-encoding regression for multi-object roots. |
| Null / mark | Length and value are unused and must be zero. | Existing validation rejects nonzero fields. |
| Integer | Length unused/zero; value is signed 32-bit. | Existing signed interpretation and unused-length checks retained. |
| Real | Length 0 selects floating point; nonzero scale selects fixed point. | Existing implementation accepts 0–31 and rejects 32–65535; signed fixed-point value decoded with sequence byte order. |
| Name / immediately evaluated name | Signed 16-bit length: positive means character-data length/offset; 0 reserved; −1 system-name index; other negative values reserved. | Existing complete signed 16-bit domain tests and resolver behavior retained. |
| Boolean | Length unused/zero; value exactly 0 or 1. | Existing validation rejects invalid length/value combinations. |
| String | Unsigned 16-bit element count; value is character-data offset; zero count disregards offset. | Existing range checks and zero-length exception retained. |
| Array | Unsigned 16-bit element count; value is 8-byte-aligned object-record offset; zero count disregards offset. | Existing alignment, range, shared/cyclic reference and zero-length tests retained. |

### Defect found and corrected

`decodeBinaryObjectSequence` previously preserved `record[1]` as a tag whenever `i == 0`, regardless of the declared top-level object count. PLRM's structured-output rule is narrower: `printobject` and `writeobject` produce a top-level array containing one object, and only that object carries the tag. In a multi-object top-level array, the first record's second byte is an ordinary unused field and must be zero.

Changed the condition to `i == 0 && topCount == 1`; every other record second byte, including the first record of a multi-object root, must be zero. Added `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject` to the existing consolidated `lexer/lexer_test.go`, covering nonzero rejection and zero acceptance across all four BOS token variants. Existing 256-value tag preservation tests remain valid for the one-element structured-output form.

### Evidence and limits

- PLRM page 165 establishes the general second-byte zero rule.
- PLRM page 173 explicitly limits the structured-output tag to the one top-level object written by `printobject` / `writeobject`, and requires subsidiary second bytes to remain zero.
- Table 3.27 field constraints are mapped to existing exhaustive/boundary tests in the BOS-01..18 matrix.
- The user-reported latest-main full `go test ./... -count=1 -v -timeout 300s` pass was received before this change. The new regression has not yet been executed locally; do not mark this fix validated until the user reports a post-change test result.

### Conclusion

The earlier conclusion in this audit was superseded by the Increment 3587 normative recheck: the Tag exception applies only to the single-object top-level array emitted by `printobject`/`writeobject`. A multi-element top-level root must keep the first record's second byte zero. The decoder and exhaustive fixtures were corrected accordingly; local validation remains pending.


## Increment 3580 — PLRM §3.14.2 immediate versus deferred BOS execution audit

Normative source: Adobe, *PostScript Language Reference*, Third Edition, §3.14.2 (p. 163), with the general direct/indirect executable-array rule in §3.5.3–§3.5.5 (pp. 48–51).

### Normative distinction

- A BOS is represented as one executable array token.
- When encountered in a directly executed file, the interpreter performs an implicit `exec` rather than pushing the array as data.
- This immediate treatment does not apply when scanning occurs in an already deferred context, including a BOS nested in ASCII `{ ... }` or consumed by `token`.
- Once the enclosing procedure is invoked, its BOS element is encountered in normal procedure execution and the executable array semantics apply at that point.
- The scanner must finish the entire BOS before the interpreter executes any of its elements; VM allocation mode at scan time applies to the whole composite graph.

### Existing implementation and evidence

| Context | Existing path | Existing evidence | Audit result |
|---|---|---|---|
| BOS at top-level source | Parser creates an executable array node; object conversion preserves it; `Interpreter.Execute` expands the executable array directly. | `TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure` (top-level subtest). | Immediate execution represented. |
| BOS nested in ASCII procedure | Parser retains BOS as a child of the procedure; object conversion keeps the child executable array; the enclosing procedure itself remains a literal operand until invoked. | `TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure` (procedure subtest). | Execution deferred until procedure invocation; no special parser rewrite needed. |
| BOS consumed by file `token` | `operatorFileToken` scans and returns the BOS object plus true; it does not submit the returned object for execution. | `TestTokenFileOperatorBOSByteOrdersAndExtendedHeader`. | BOS returned as data, as required for token context. |
| BOS embedded in mixed source | Lexer/Parser retain one-token BOS boundaries and continue with following ASCII tokens. | `TestParseSourceMixedASCIIAndBinaryPrograms`, `TestParseObjectBinaryPayloadSuccessConsumesExactlyOneToken`. | Lexical/token boundary covered; external corpus remains open. |

### False-positive investigation

A static review initially suggested that BOS nested in a procedure might be executed too early. The existing end-to-end test disproves that concern: the top-level procedure object is pushed as data; its BOS child is not scheduled until the procedure is explicitly invoked. The existing VM dispatch path therefore already expresses the required deferral boundary. An exploratory metadata change was reverted in full; no parser/object/VM source change remains from this audit.

### Result and limits

- No production defect was demonstrated; no production code or test source change retained.
- BOS-10 remains `open-evidence` because synthetic mixed-stream and execution-context tests do not replace a qualifying independently authored native BOS PS/EPS document with original bytes and redistributable rights.
- This is an execution-context audit of the BOS token path, not proof of full VM conformance, complete `token` operator conformance, or overall LanguageLevel 3 closure.


## Increment 3581 — PLRM §3.14.2 scanner ordering and VM allocation-mode boundary

Normative source: Adobe, *PostScript Language Reference*, Third Edition, §3.14.2 (p. 163): the scanner completes the entire BOS before execution, and the VM allocation mode in effect at scan time determines the allocation space of the BOS array and all composite objects in its graph.

### Scanner-before-execution

- `Lexer.scanBinaryObjectSequence` consumes the complete header, object table and character-data payload before returning one `BinaryObjectSequence` token.
- Parser materializes the complete reachable object graph before returning the BOS node.
- Interpreter dispatch occurs after parse/conversion; existing `TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure` and BOS truncation/atomicity tests support the ordering boundary.
- This is a parser/scanner property and is represented by the current single-token boundary; no production change was needed.

### VM allocation mode

- Inspected `vm/vm.go`, `vm/execution.go`, and `object/object.go` for execution-context state and composite object conversion.
- Repository-wide GitHub code searches for `AllocationMode`, `LocalVM`, `GlobalVM`, `local VM`, `global VM`, and `allocation mode` returned no matches.
- Current `ExecutionContext` models operand/dictionary/execution stacks, execution budget, and runtime state, but no local/global VM allocation mode or allocation-mode snapshot is represented in the reviewed VM/object interfaces.
- Consequently, the PLRM local/global allocation-mode-at-scan-time rule is not demonstrated by the current implementation. This is a VM memory-management capability gap, not a lexical grammar or parser syntax gap.

### Scope decision

- Do not add a new parser requirement ID or lower the language syntax coverage result solely because VM memory allocation modes are not implemented; keep parser conformance and full interpreter/VM conformance as separate acceptance tracks.
- Preserve this as an explicit VM roadmap item. A future VM implementation must snapshot the active allocation mode before BOS composite materialization and apply it consistently to the root array, subsidiary arrays and strings.
- No production code or test source changes in this increment; no unsupported claim that local/global VM semantics pass.


## Increment 3582 — PLRM §3.14.2 shared object-graph identity audit

Normative source: Adobe, *PostScript Language Reference*, Third Edition, §3.14.2 (pp. 166–167): string/array records carry offsets into shared BOS data regions; multiple references to the same composite value and recursive arrays are permitted; multiple name objects referring to the same string value are explicitly encouraged.

### Array identity and cycles

- Lexer preserves array reference descriptors as `(offset, length)` rather than recursively copying the graph.
- Parser expands reachable records with a path-local cycle detector; cycle-closing edges remain array nodes and are subject to the same depth limit.
- `object.Convert` keys its BOS array identity cache by `(sequence pointer, offset, length)`, publishes an empty `*object.Array` before converting children, and closes recursive references onto that placeholder.
- Per-object executable attributes remain on each `object.Object`; shared array value identity is carried by the shared `*object.Array` payload.
- Existing evidence includes `TestParseBinaryObjectSequenceSupportsSharedAndMutualArrayReferences`, `TestParseBinaryObjectSequenceRecursiveArrayReference`, `TestParseBOSArrayReferenceGraphsEndToEnd`, `TestInterpreterPreservesBOSSharedArrayIdentity`, `TestInterpreterPreservesBOSRecursiveAndSharedArrayMutation`, and `TestConvertScopesBOSArrayIdentityCacheToOwningSequence`.

### String character-data identity boundary

- `decodeBinaryObjectSequence` currently resolves type-5 string offsets immediately to Go `string` contents (`obj.Value = string(payload[offset:offset+length])`). The `BinaryObject` payload does not retain the original string offset/length reference as identity metadata.
- Parser atom nodes retain the string contents; `object.Convert` produces `StringKind` objects with Go string payloads. The conversion context has a BOS array identity cache, but no corresponding string-reference identity cache.
- `normalizeRuntimeObject` turns each Go string payload into a fresh `object.String`. Therefore two distinct BOS string records that refer to the same non-empty character-data range will currently become separate runtime string backing objects.
- PLRM §3.14.2 permits multiple references to the same composite value and explicitly encourages multiple name objects to refer to the same string value. The current representation therefore does not demonstrate preservation of shared BOS string backing identity.

### Classification and next action

- This does not invalidate lexical decoding of each string's bytes, offset, length or bounds; those remain covered by BOS-05 tests.
- It is a Parser/Object/VM composite-value identity question, not a grammar/token-recognition gap. Do not alter the 66-row syntax denominator or claim the VM semantics are conformant.
- Track as an explicit object-model gap. Before changing representation, add a minimal two-string same-offset BOS fixture and establish the observable alias behavior expected by the PLRM; then preserve reference metadata through Lexer → Parser → object conversion and test `put` mutation visibility.
- No production code or test source changed in this audit.


## Increment 3583 — BOS executable-attribute matrix fixture correction

### Reported failure

User reported 1,024 failures from `go test ./... -count=1 -v -timeout 300s`, all surfaced at `TestLexBOSObjectExecutableAttributeMatrix` with `object 0 has non-zero unused tag byte`.

### Root cause

The test matrix builds a multi-object top-level BOS containing all assigned object types × both executable-bit states. Its first record incorrectly set `record[1] = 0xfa` and expected `seq.Tag == 0xfa`. Under the Increment 3579 PLRM tag-scope correction, the second byte is a tag only for a one-object top-level sequence; in a multi-object root it is an unused field and must be zero. The production decoder is correct; the fixture contradicted the normative rule.

### Fix

- Removed the non-zero first-record second byte from the multi-object attribute matrix; all records now leave the unused byte zero.
- Changed the matrix expectation to `seq.Tag == 0`.
- Kept single-object tag coverage in `TestLexBinaryObjectSequencePreservesTopLevelTag` and `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject`.
- No production code weakened or changed.

### Validation

- The targeted full-suite failure report was accepted as the baseline; the corrected test has not yet been run locally in this session.
- Do not mark the fix validated until the user reports a post-fix local test result.
- CI ignored.

### Next

Increment 3584: continue the planned same-offset BOS string-reference fixture and verify shared string identity semantics through Lexer → Parser → object conversion → VM, keeping parser syntax coverage separate from runtime aliasing semantics.


## BOS shared name-string reference semantics — Increment 3584

PLRM Third Edition §3.14.2 explicitly encourages multiple Name objects to reference the same string value because names are unique by definition. Added `TestInterpreterPreservesSharedBOSNameStringReference` in the existing `vm/vm_test.go`: two literal BOS Name records use the exact same character-data offset and length, then pass through `parser.ParseSource`, `object.Convert`, and VM execution; the trailing `eq` must produce true. This validates preserved name spelling/uniqueness across the pipeline. It is not a claim that Type-5 mutable String objects alias one another, and it does not establish the separate VM allocation-mode behavior. No production change or new test file. Local test validation pending; CI ignored.

## Increment 3587 — BOS Tag scope correction

PLRM Third Edition §3.14 states that `printobject` and `writeobject` produce a top-level array containing one object and that its Tag is stored in that object's otherwise-unused second byte. The generic BOS record description in §3.14.2 requires the second byte to be zero. Therefore:

- `topCount == 1`: record 0 may carry the sequence Tag; all subsidiary records must have second byte zero.
- `topCount > 1`: every top-level record and subsidiary record must have second byte zero.
- `TestLexBinaryObjectSequenceRecordTagByteDomainExhaustive` now sweeps all Tag values only for `topCount == 1`; its subsidiary-byte sweep uses a real array reference to a subsidiary integer.
- `TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject` continues to verify rejection of nonzero first-record bytes for multi-object roots.
- Increment 3586's unconditional record-0 Tag interpretation was incorrect and is superseded. Corrective source/test commits are recorded in `DEVELOPMENT_STATUS.md`.
- Validation pending user local test results; CI ignored.


## 2026-12-24 — Increment 3600 解析覆盖矩阵复核

- 核心解析范围为 ASCII 12 + Parser 11 + Binary Token 13 + BOS 18 + Mixed/API 5 = 59 项。
- 59 项均已有实现与断言级测试映射；用户报告最新 main 的完整 `go test ./... -json -timeout=300s` 全部通过。
- BOS-10 混合 ASCII/Binary Token/BOS 连续流已有合成回归覆盖；外部原生 BOS 文件缺口只保留在 CORPUS-03，不再重复计作实现缺口。
- 标准 Binary Token 类型 132–146、149 已实现；147/148 为范围外 Display PostScript 扩展。
- 此结论不代表穷举所有 32 位数值载荷，也不代表外部语料或变异 fuzz 门禁完成。CORPUS-03 与 ROBUST-01 独立保持开放。


## Increment 3601 — latest-main validation and denominator reconciliation

- User-reported `go test ./... -json -timeout=300s` passed completely; accepted as the current full-suite checkpoint, without rerunning.
- The stable requirement inventory contains 66 traceability rows: 59 core parser rows (ASCII 12, Parser 11, Binary Token 13, BOS 18, Mixed/API 5), plus corpus 4, reference vectors 2 and robustness 1. These are separate counts, not a syntax coverage percentage.
- This latest pass supersedes stale historical 'local validation pending' notes for the revision tested. Keep historical chronology but rely on the latest validation checkpoint.
- The remaining blockers to a defensible 100% language-parsing claim are the final PLRM production-by-production difference audit and qualifying real-world PS/EPS corpus evidence. Native external BOS documents remain zero.
- ROBUST-01 still requires six actual mutation fuzz runs; ordinary full-suite success only covers registered seeds.


## Increment 3602 — PLRM §3.2.2 ASCII syntax audit

- Rechecked the existing ASCII lexical matrix against PLRM Third Edition §3.2.2, pp. 27–31: Table 3.1 whitespace, CR/LF/CRLF, comments, ten delimiters, regular characters, decimal/radix numbers, literal/hex/ASCII85 strings, and literal/immediately-evaluated names.
- Confirmed current test mappings cover the specified distinctions, including one-to-three-digit octal escapes with high-order overflow ignored, escaped newline continuation, odd hexadecimal nibble zero-padding, and PostScript `#` name-byte behavior (not PDF escaping).
- No missing lexical production was found; no speculative code change or duplicate test added. This is a scoped §3.2.2 desk-audit result, not final whole-language conformance.
- Next audit: PLRM §§3.3 and 3.12.2 object attributes/name binding boundary, then binary §3.14 recheck.


## Increment 3603 — PLRM object attributes and immediately evaluated names

- ASCII name syntax is represented distinctly: executable names, literal names (/name) and immediately evaluated names (//name) have separate token kinds. Parser preserves the //name marker as a non-executable atom; it does not invent a dictionary lookup without an execution environment.
- Procedure syntax {...} is executable; bracket arrays and dictionaries are literal. Object conversion preserves these attributes. BOS ordinary Name type 3 preserves its literal/executable flag; BOS Type 6 remains an immediately evaluated-name marker and ignores the record executable bit.
- Name equality/canonical dictionary-key behavior is based on exact case-sensitive name bytes; literal/executable attributes do not create different name identities. Go pointer interning is not required for this semantic contract.
- Scope limitation (not a parser syntax gap): PLRM §3.12.2 requires //name and BOS Type 6 to be looked up in the active dictionary stack and replaced by the associated value at scan time, without executing that value. Current Lexer/Parser preserves the marker because it has no dictionary-stack context; file-form token currently returns the marker as ImmediateNameKind. Track the environment-dependent substitution as a separate VM/interpreter integration item, not as a missing grammar production or a reason to change the 59-row core parser denominator.
- No source/test change was justified in this desk audit. Next: continue the §3.14 binary encoding difference audit.


## Increment 3604 — PLRM §3.14 binary representation audit

- Rechecked Binary Token types 132–149 against PLRM Third Edition §3.14.1 Tables 3.25–3.26 and Figure 3.2. The type-137 and type-149 selector partitions, endian/real-format combinations, fixed-point scale mapping, signed payload interpretation, string length framing, boolean domain, encoded-name indices, and unassigned/reserved token handling match the normative tables.
- Type 149 uses unsigned 16-bit element count with byte order determined by the selector; its literal-array materialization and scale-zero integer selectors (0, 32, 128, 160) are covered. Existing selector tests classify all 256 possible selector bytes for types 137 and 149.
- Rechecked BOS normal/extended headers, total-length framing, token-type representation variants, 8-byte records, Table 3.27 fields, name/string offsets, array alignment/ranges, signed name-length sentinel, shared character storage and graph references against §§3.14.2–3.14.4.
- Rechecked Appendix F system-name table boundaries: 0–225 and 256–480 assigned, 226–255 absent; Binary Token indices are one byte, BOS indices are unsigned 32-bit. Existing table and resolver tests cover published entries and missing indices.
- Structured-output Tag exception is confined to a one-element top-level sequence; only the first record carries it, subsidiary records have zero unused byte. Values 250–255 are reserved at the application protocol level; parsing preserves tag metadata without claiming error-report handling.
- No binary syntax/field mismatch was established; no source change or duplicate test was justified.
- Separate integration items remain: active-dictionary lookup for //name/BOS Type 6, runtime setobjectformat scanner enable/disable mode, and BOS implicit execution/allocation mode. They are not missing structural grammar productions.
- This is a scoped §3.14 desk audit, not final 100% conformance. CORPUS-03 and ROBUST-01 remain open.


## Increment 3605 — Scanner comment-boundary consistency

- Corrected the VM string-form `token` binary-prefix probe to stop comments at Form Feed as well as CR/LF, matching the core Lexer and file-form token scanner.
- Added one regression to existing `vm/vm_test.go`: binary int32 immediately after an FF-terminated comment must leave a following closing delimiter in the returned remainder.
- This is scanner integration behavior, not a new grammar production. Validation is pending user local test results; CI ignored.
