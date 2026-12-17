# 开发日志

## 2026-12-17 — 项目启动与首轮实现

### 基线

- 已建立项目目标与总体路线图：`docs/DEVELOPMENT_PLAN.md`。
- 本轮开始时仓库仅有 README 和开发计划文档，尚无 Go 源码或测试。
- 按计划在 `main` 分支直接开发。

### 本轮工作

- 建立架构边界与依赖方向：`docs/ARCHITECTURE.md`。
- 建立操作符能力矩阵初始索引：`docs/OPERATOR_SUPPORT.md`。
- 建立词法/语法能力矩阵：`docs/SYNTAX_SUPPORT.md`。
- 初始化 Go Module：`go.mod`（Go 1.22）。
- 实现 Lexer 首版：数字、名称与名称转义、注释、字符串（括号/十六进制/ASCII85）、定界符和源位置。
- 添加 Lexer 集中测试：`lexer/lexer_test.go`，覆盖名称转义、字符串转义、十六进制/ASCII85 字符串、行结束符归一化和错误输入。
- 实现 Parser 首版：顶层对象、数组、过程、字典的递归结构解析及错误检测，并加入可配置的复合结构最大嵌套深度（默认 256）。
- 添加 Parser 测试：`parser/parser_test.go`。

### 验证

- 已编写 Lexer/Parser 测试，但当前执行环境无法解析 github.com，无法克隆仓库到本地，因此本轮未能实际运行 `go test ./...`；不得将测试标记为通过。
- 需在可访问仓库的 Go 环境运行 `gofmt -w lexer parser`、`go test ./...`、`go vet ./...`，发现问题后优先修正。
- 当前能力矩阵为规划索引，未实现项目功能不得标记为 supported/conformant。

### 下一步

1. 在可联网 Go 环境格式化并运行 Lexer/Parser 测试，修复编译和行为问题。
2. 对照 PostScript Language Reference 核验数值、名称、字符串和定界符边界。
3. 完善 Parser 的对象语法与深度限制。
4. 进入 Object Model 设计与实现。


## 2026-12-17 — Parser 覆盖率专项推进

### 本轮工作
- Parser 遇到 lexer.Illegal token 时明确报错，避免将非法词法单元错误地当作普通原子对象。
- 扩展集中式回归测试 parser/parser_test.go，覆盖缺失 EOF、EOF 后残留 token、空 token 流、复合结构截断、各类错误闭合符、非法 token、空复合对象、字典键值对约束、深度边界及非正数深度配置。
- 保持同一模块测试集中在单个测试文件，不新增零散测试文件。

### 验证状态
- 已将实现与测试提交到 main。
- 当前连接器未返回该提交对应的 push workflow run；本轮没有可用的 Go 执行环境，因此尚未实际执行 gofmt、go test、go test -cover 或 go vet。
- 不将本轮测试标记为通过，也不宣称 Parser 已达到 100% 覆盖率。

### 下一步
1. 在 Go 环境执行 gofmt -w parser/parser.go parser/parser_test.go。
2. 执行 go test ./...，修复全部失败用例。
3. 执行 go test -coverprofile=coverage.out ./parser && go tool cover -func=coverage.out，逐项补齐 Parser 语句覆盖。
4. 同步增加 Lexer 的边界与错误路径测试，最终以语言语法/词法覆盖清单逐项核对 100% 目标。


## 2026-12-17 — 解析覆盖率优先与测试基线扩充

### 本轮工作
- 继续直接在 main 分支开发。
- Parser 原子 token 分支改为显式枚举 Integer、Real、Name、LiteralName、String；未知 token kind 不再被错误接纳为 Atom。
- 扩展 lexer/lexer_test.go：覆盖数值形式、radix 边界、全部字符串转义、十六进制/ASCII85 边界、空白与注释行结束、名称转义错误、Token 原文/位置及辅助函数边界。
- 扩展 parser/parser_test.go：覆盖全部原子 token 类型、未知 token kind、输入 token 快照及结构解析边界。
- 在现有模块测试文件内增加 Lexer/Parser Fuzz 测试，没有按功能拆分出大量零散测试文件。
- 新增 .github/workflows/ci.yml，在 main push / PR 时执行 gofmt 检查、go test ./...、go test -race ./...、go vet ./... 和覆盖率报告。
- 扩展 docs/SYNTAX_SUPPORT.md，将“语言语法项覆盖”与 Go 代码覆盖率明确分开，并列出尚待规范复核的检查项。

### 验证状态
- 本地容器已确认 Go 1.23.2 可用，但无法解析 github.com，无法通过 git clone 获取仓库，因此本地 go test 未执行。
- GitHub Actions 已触发；首个 CI run 在 job 启动前失败（无 steps / 无可读取日志），后续测试提交对应的 runs 已排队。当前不能将测试标记为通过。
- 下一步先取得 CI 可执行结果，修复测试/格式问题，再继续按 Adobe PostScript Language Reference 第三版逐项核验词法和语法产生式。


### 后续检查补充
- 复核现有 Parser 测试时发现顶层对象数量断言与输入中的五个对象不一致，已修正索引和数量断言。
- 补充了未知字符串转义、ASCII85 空白/零组、辅助十六进制解码错误路径，以及 Lexer/Parser Fuzz 种子。
- GitHub Actions 对多个 push 均创建了 run，但 job 以 failure 结束且没有分配 runner（runner_id=0、steps 为空、日志不可获取）；目前无法据此判断代码测试结果。需要恢复仓库可用的 Actions runner 后再验证。
- 当前不宣称 Lexer/Parser 测试通过，也不宣称语法覆盖率 100%；规范逐项复核仍是未完成工作。


## 2026-12-17 — PLRM 名称与数值语法修正

- 依据 Adobe《PostScript Language Reference》第三版第 3.2 节确认：`/` 是合法空 literal name；增加对应词法支持与测试。
- 依据第 3.2 节及第 3.12.2 节增加 `//name` immediately evaluated name Token，并让 Parser 保留该原子类型；字典查找/替换留给扫描语义层，不在纯结构 Parser 中执行。
- 修正数值识别：先校验 PostScript 数字语法，阻止 Go ParseFloat 接受 NaN、Inf、十六进制浮点数、下划线等非 PostScript 形式。
- 新增正反例覆盖：空 literal name、立即求值名称、严格整数/实数/radix 语法。
- 本轮尚未取得可执行的 CI runner，所有新增用例仍待 `go test ./...` 实际验证；语言规范矩阵保持未验收状态。

## 2026-12-17 — 名称语法一致性修正与回归测试

- 检查最新 main 时发现 Lexer 已支持空 literal name `/`，但旧错误用例仍把单独 `/` 列为非法输入；该断言与规范及当前实现冲突。
- 修正 `lexer/lexer_test.go`：移除过期错误断言，保留并集中覆盖 `/`、`//`、`/name`、`//name` 的 Token 类型和值；Kind.String 的 ImmediatelyEvaluatedName 分支也纳入测试。
- 核对 Parser 已显式接受 `ImmediatelyEvaluatedName`，并且现有 `parser/parser_test.go` 已覆盖该原子 Token；同步更新语法覆盖矩阵与开发状态说明。
- 测试文件继续按模块集中：Lexer 仅维护 `lexer/lexer_test.go`，Parser 仅维护 `parser/parser_test.go`。
- 验证限制：最新 GitHub Actions run 的 job 以 failure 结束，但返回 `runner_id=0`、`steps=[]`，未分配 runner，不能据此认定测试失败于代码，也不能认定测试通过。本轮没有可用的实际 Go 测试/覆盖率结果。
- 下一步：恢复可用 CI runner 后执行 `gofmt`、`go test ./...`、`go test -coverprofile=coverage.out ./lexer ./parser`、`go tool cover -func=coverage.out` 和 `go vet ./...`；按真实未覆盖语句继续补齐，规范项逐条核验完成前不宣称 100%。


## 2026-12-17 — 继续推进 PLRM 词法兼容性

### 代码与测试
- 新增 ImmediatelyEvaluatedName Token 类型；Lexer 识别 `//name`，Parser 保留为原子节点，不提前执行环境查找。
- 修正单独 `/` 的行为：依据 PLRM 3.2，它是合法空 literal name。
- 严格校验 PostScript 实数词法，防止 Go 的 NaN、Inf、十六进制浮点数、下划线数字被识别为 PostScript Real。
- 严格校验 radix 数字串为无符号且每个数字小于基数；大写 A-Z 统一处理。
- Radix 数值以无符号 64-bit 解析，再按 two's-complement 转换为 int64；超出 int64 的十进制整数在 float64 可表示时转为 Real。
- 扩展集中式 Lexer/Parser 测试，覆盖空 literal name、immediately evaluated name、严格数值形式、radix 边界、整数范围。
- CI 的格式化步骤改为在 Runner 上先 gofmt，再运行测试，避免未格式化源码使测试步骤无法启动。

### 验证
- 已触发 main 分支 GitHub Actions；当前 workflow job 仍以 failure 结束，job 无 steps / 无 runner 日志，无法确认测试是否启动。
- 本地环境无法从 GitHub 获取私有仓库源码，尚未执行本地 go test。
- 仍不宣称测试通过或解析覆盖率 100%；下一阶段继续逐项核对 PLRM 词法规则，并恢复可用的测试执行环境。


### 词法边界再补充
- 依据 PLRM 第三版 3.2 节：radix number 的数字串为无符号；实现改用 ParseUint 并将 64-bit 位模式按 two's-complement 映射到 int64。
- 十进制整数超出 int64 但仍可由 float64 表示时，按规范方向转换为 Real。
- 十六进制解码器增加输入长度严格校验，避免短输入导致越界访问，并移除逐字节临时切片分配。
- 对应测试仍集中在 lexer/lexer_test.go，没有增加零散测试文件。


### Parser 语法/执行语义边界修正
- 复核 PLRM 对 `<<` / `>>` 的描述后，移除 Parser 对字典操作数必须为偶数的语义校验。
- Parser 现在完整保留字典构造操作数序列；操作数配对、键类型和栈行为应由后续执行阶段负责。
- 将原来的“奇数元素应解析失败”测试改为“奇数操作数也能完成结构解析并保留节点”。


## 2026-12-17 — Parser 语义回归修复与 Lexer 边界扩展

### 本轮工作
- 修正 parser/parser_test.go 中遗留的错误断言：字典构造语法只保留操作数序列，奇数操作数/栈行为应在执行阶段验证，不应作为 Parser 结构错误。
- 增加 Parser 回归测试：空 literal name、空 immediately evaluated name 的原始值保留；字典操作数顺序与嵌套结构保留；SyntaxError 的源位置和诊断文本。
- 扩展 lexer/lexer_test.go：ASCII85 2/3/4 字符尾组、非法单字符尾组、z 只能位于 tuple 边界；注释分隔相邻 token；定界符与名称相邻；CRLF byte offset/line/column。
- 继续将同模块测试集中在 lexer/lexer_test.go 和 parser/parser_test.go，没有新增碎片测试文件。

### 验证状态
- 最新代码已提交 main。
- GitHub Actions 最新可见 job 在 runner 分配前失败（runner_id=0、steps 为空），没有执行日志；本地环境无法访问 GitHub 获取完整源码，因此本轮仍未取得可验证的 Go test/coverage 结果。
- 不把测试文件已提交等同于测试通过。下一步继续按 PLRM 逐项复核 ASCII85、name delimiter、numeric range 与 composite construction 语法，并恢复可运行的 CI/本地 Go 验证。


## 2026-12-17 — Lexer 错误位置与数字测试修正

- 修正十六进制字符串扫描错误位置：非法字符现在报告该字节本身的 byte offset/line/column，而不是消费字符后的下一个位置。
- 增加精确错误位置回归测试。
- 修正数字形式测试的边界分类：形如 16# 的内容同时涉及不完整 name escape，不能简单归类为“普通 Name”；增加 malformed radix-like name escape 的错误断言，避免错误地把词法非法输入当作合法名称。
- 本轮仍未取得可执行的 CI 结果，需在 Actions runner 恢复后完成测试验证。


### 本轮后续补充
- 增加 Lexer 十六进制字符串非法字节位置测试，并修正扫描器报告位置为非法字节自身。
- 调整“类似 radix 数字”的负例：含不完整 # 转义的 token 不能误判为普通 Name；专门增加不完整/非法 radix-like name escape 测试。
- CI 增加 Lexer 与 Parser 各 5 秒的 Fuzz smoke test，除常规单测、race detector、vet、覆盖率外持续检查随机输入健壮性。
- 对最新 Actions job 执行一次重跑；仍然在 Runner 分配前失败，步骤与日志均为空。此状态是 Actions 执行基础设施故障，不代表代码测试通过或失败。


## 2026-12-17 — 扩展 100% 解析目标至完整语言编码

- 对照 Adobe PLRM 第三版第 3.14 节确认：PostScript 不只有 ASCII 语法，还定义 Binary Token Encoding（132–149）与 Binary Object Sequence Encoding（128–131），LanguageLevel 2/3 程序允许 ASCII 与二进制编码混合。
- 因此当前 Lexer/Parser 首轮仅覆盖 ASCII 编码，不能称为完整 PostScript 语言解析 100%。已将 Binary Token、Binary Object Sequence、混合编码扫描纳入 docs/SYNTAX_SUPPORT.md 的未完成清单。
- 二进制实现需单独设计字节序/number representation、长度边界、system name table、homogeneous number array、normal/extended object-sequence header、对象引用 offset 与 malformed token 诊断；不能简单把 128–159 当作普通名称字节。
- 规范来源：Adobe《PostScript Language Reference》第三版，§3.14.1–§3.14.4（纸本页 158–171）；官方 PDF 在线版见 Adobe PLRM。
- CI 继续无法分配 runner；最近一次重跑同样没有执行 steps。尚无 go test / race / fuzz / coverage 的有效结果。


## 2026-12-17 — ASCII85 测试用例一致性修正

- 复核 Lexer 集中测试时发现，ASCII85 负例列表错误地将 `!!!!!z` 标记为非法，但同一测试又将其作为合法样例验证。
- ASCII85 的 `z` 零组允许出现在完整五字符组边界之后；因此从非法样例列表移除该输入，保留在合法边界测试中。
- 修改仅涉及现有 `lexer/lexer_test.go`，不新增测试文件，继续保持每个模块一个主要测试文件。
- 对应测试仍待 GitHub Actions runner 实际执行；不将修正提交等同于测试通过。


## 2026-12-17 — Lexer 数值范围错误路径补测

- 在现有 `lexer/lexer_test.go` 中增加超出 64-bit radix integer 范围与超出 float64 可表示范围的十进制整数用例。
- 验证目标是 Lexer 对“语法形态合法但实现数值范围无法表示”的输入返回 `*LexError`，而不是将其错误降级为 Name 或发生 panic。
- 测试仍按 Lexer 模块集中维护；本次未新增测试文件。
- 当前 Actions 的历史 job 在 runner 分配前失败且无执行 steps；本轮新增测试尚未取得可执行验证结果。

## 2026-12-17 — 数值语法辅助分支补测与状态文档校正

- 在 `lexer/lexer_test.go` 增加数值语法辅助函数的正反例：`numericSyntax`、`decimalDigits`、`signedDecimalDigits`、`radixDigits`、`realSyntax`。
- 覆盖符号、指数实数、基数边界、非法数字字符、空输入和不完整指数。
- 更正开发状态文档：Parser 不校验字典操作数数量或键类型，只保留 `<< ... >>` 对象序列。
- 对应 CI Run 60 仍以 failure 结束；job 没有可用 steps 记录，无法确认 Go 测试已启动。测试和覆盖率仍未得到实际执行验证。
## 2026-12-17 — Binary Token 首轮解析

- 依据 PLRM 第三版 3.14.1 新增 `lexer/binary.go`，实现 token type 132–144 与 149 的首轮解码：整数、定点数、IEEE/native 32-bit real、boolean、短/长字符串、homogeneous number array。
- Lexer 对 128–159 起始字节分派二进制编码；负载按长度整体消费，避免负载字节被错误地当作 token 引导符。
- ASCII name/number 的扫描边界识别 128–159；注释/字符串中的高位字节仍按上下文作为数据。
- Parser 增加 Boolean 原子对象和 homogeneous number array -> ArrayNode 的结构转换，并对伪造/错误 token payload 返回 SyntaxError。
- 集中测试覆盖整数端序、定点数、实数、布尔、短/长字符串、混合 ASCII/binary、截断数据、非法布尔/表示参数及 homogeneous array。
- 未实现范围明确保留：128–131 Binary Object Sequence；145/146 encoded system names；147/148 Display PostScript user-name extension。
- 当前 GitHub Actions 的 job 记录无 steps，runner 未实际运行；本轮代码尚未获得 go test、race、fuzz、vet 或覆盖率验证，不能标记通过。

- 补充 145/146 encoded system name 支持：Lexer 读取 index 并保留 literal/executable 属性为 `EncodedSystemName`，Parser 保留为原子对象；Appendix F 名称表替换仍未实现。147/148 是 Display PostScript 扩展，标准版明确不支持。

- 追加 Binary Token 回归边界：16/32-bit fixed-point 双端序、homogeneous array 的 16/32-bit fixed、IEEE/native real 及双端序、混合流中的 ASCII 数值边界、encoded system name index 和 binary payload 内 CRLF 的精确偏移/行列处理。
- 扩充错误输入：128–131 未实现的 object sequence、147/148 Display PostScript 扩展、150 未分配 token、无效 homogeneous-array representation 与截断头/负载。
- 最近的 CI run 97 仍未产生任何 job steps 或日志；不能据此确认 gofmt、编译或测试是否开始。

## 2026-12-17 — Lexer 名称边界与行结束回归扩展

- 移除 `scanName` 中始终为 true 的 `literal` 参数及不可达的 executable-name 分支；可执行名称仍由 `scanWord` 统一扫描，斜杠名称扫描只处理 literal/immediately-evaluated 两类。
- 在集中式 `lexer/lexer_test.go` 增加名称紧邻数组/过程/字典/字符串/注释定界符的边界用例，验证扫描器不会吞并相邻 token。
- 增加 CR-only 注释与行号测试，补充 PostScript CR 行结束行为回归。
- 本轮没有拆分测试文件，Lexer 测试仍集中在 `lexer/lexer_test.go`。
- 验证限制仍存在：GitHub Actions job failure 的 `runner_id=0` 且 `steps=[]`，runner 未启动，无法取得 go test、race、vet 或覆盖率结果。新用例尚未获得实际执行确认。
- 后续应在 runner 恢复后先执行 `gofmt` 与 `go test ./...`；如出现失败先修复测试/实现，再取得覆盖率报告。不得把 CI 未分配 runner 误报为代码测试失败或通过。

## 2026-12-17 — Binary Object Sequence 首轮实现

- 对照 Adobe PLRM 第三版 3.14.2（pp. 164–168）实现 token type 128–131。
- Lexer 新增 normal（4-byte）与 extended（8-byte）header 解析，读取 top-level object count 和整体长度；支持 128/130 big-endian、129/131 little-endian 的结构字段解释。
- 新增 `BinaryObjectSequence`、`BinaryObject`、`BinaryArrayReference` 数据结构，保留平坦对象记录表，避免复制对象图造成递归结构无限展开。
- 支持 null、integer、real（IEEE float32/fixed-point）、name、boolean、string、immediately evaluated name、array reference、mark。
- 对象记录校验包括：保留字节、未使用字段、未知 type code、布尔值、fixed-point scale、name signed length、字符串/名称 offset、数组 8-byte 对齐、数组范围及对象记录区/字符串区重叠。
- Parser 将 BOS token 转为顶层 ArrayNode，并展开数组引用指向的嵌套对象；递归引用保留为引用型叶节点，完整扁平图仍可从根 Token.Value 读取。
- 扩展集中式 `lexer/lexer_test.go` 和 `parser/parser_test.go`：normal/extended header、四种 BOS token type、大小端、整数/real/fixed、名称与字符串 offset、嵌套数组、空字符串/数组、null/mark、非法对象字段和截断头。
- 修正 BOS name length 必须按 signed int16 解释；`0xffff` 表示 system-name index，保留 32-bit index，不能错误限制为 Binary Token 的 8-bit index。
- 修正 binary payload 与后继 LF 跨 token 边界时 CRLF 行号被重复计数的问题。
- 测试仍未实际执行：GitHub Actions 的 job 当前返回 `steps=null`，日志下载端点也未提供 job log；本轮不能宣称 go test、gofmt、vet 或覆盖率通过。

- 后续补齐 BOS 对象类型回归：real IEEE/fixed-point、immediately evaluated name、空 string/array、system-name index（32-bit）、null/mark；Parser 覆盖 null/mark/encoded-name AST。
- Binary Object Sequence 的顶层数组按扫描器语义标记为 executable；嵌套对象的源位置继承 BOS token 的起止位置。
- 额外修正 Binary Token 145/146 的索引类型：token 本身的索引仍是 8-bit，BOS name object 的 system-name index 来自 32-bit value 字段，二者不能混用。
- CI 最新可见 Run 124（commit `2290481`）仍是 `failure`，job `steps=null`，日志端点返回 BlobNotFound；没有可用的编译或测试执行记录。

- 补充 Parser 对 BOS 数组引用的嵌套深度处理：计入当前外层 ASCII 复合对象和 BOS 顶层数组；循环引用先识别并保留为引用叶节点，不因递归展开深度误报。
- 新增测试覆盖 BOS 内嵌数组的 maxDepth 边界、BOS 嵌套在 ASCII 数组中的深度计数、数组自引用，以及 executable/literal/immediately-evaluated name 三种属性。
- 新增 BOS 对象区/字符串区交叠、top-level count 越界和 fixed-point scale 越界等 malformed sequence 用例。

- 为 Lexer fuzz corpus 增加有效 normal/extended BOS 与截断 header 样本；Parser 新增 `FuzzParserNeverPanics`，覆盖 ASCII 程序、BOS 标量对象和递归数组引用种子。

- 最新复核：GitHub Actions Run 146（HEAD commit `e688653c14d15804c0ceaddf78eaa10c2de44bff`）仍为 failure，job 的 `steps=null` 且 `logs_url=null`；当前没有可确认的 Go 编译或测试执行步骤。


## 2026-12-17 — Binary Object Sequence 记录区与数值表示校正

- 对照 Adobe PLRM 第三版 §3.14.2、§3.14.4 复核实现，发现 BOS real 的 fixed-point scale 是完整 16-bit length 值，不应套用 Binary Token 137 的 0–31 表示参数限制；已移除错误限制，并增加 scale 1、31、32、255、32768、65535 的测试。
- BOS native real 的 value 字段必须按宿主 native real 格式解码，不能复用 BOS 结构字段的 high/low byte order；已将 IEEE 与 native real 分开处理，增加 130/131 两种 token type 的 host-format 回归测试。
- Type 6（immediately evaluated name）若引用 system-name index，其 literal/executable 属性位按 PLRM 规定忽略；已修正 EncodedSystemName 表示并增加回归测试。
- 重构 BOS 记录区解析：不再只解析从 top-level array 可达的记录，而是扫描到最早 string/name payload offset（没有字符串时扫描到 token 末尾）；要求对象记录区按 8-byte 记录完整对齐，并验证全部 array reference 不越过该区域。
- 增加 extended header 中 256 个 top-level object 的测试，以及尾部 partial record、非对齐 string region、完整记录区和完整 fixed-point scale 测试。
- 测试仍未获得真实执行结果；GitHub Actions 最近的任务在 Runner 启动前失败，不能据此宣称 go test、gofmt、vet 或 coverage 通过。
- 规范依据：Adobe《PostScript Language Reference》第三版 §3.14.2–§3.14.4（PDF 第 165–170 页）。其中明确规定 real object 的非零 length 为 fixed-point scale，native real 与整数 byte order 是独立的 number-representation 选择，type 6 system-name 引用忽略属性位。


## 2026-12-17 — Encoded System Name resolver 接口

- 新增 SystemNameResolver / SystemNameResolverFunc 和 NewWithSystemNameResolver，允许宿主解释器将 system-name index 映射到普通名称对象。
- Binary Token 145/146 在配置 resolver 时于扫描期替换为 LiteralName/Name；无 resolver 时继续保留 EncodedSystemName，避免在缺少表数据时猜测索引含义。
- Binary Object Sequence type 3/6 的 system-name index 同样支持扫描期替换；type 6 按规范忽略 literal/executable 属性位，Parser 仍保留 ImmediatelyEvaluatedName 节点种类。
- resolver 对不存在的 index 返回 LexError；新增 Lexer 和 Parser 集中式回归测试覆盖 literal、executable、immediately-evaluated、未知索引和默认未解析引用。
- 内置 Appendix F 完整索引表尚未加入，因此当前是可注入解析机制，不宣称已完成默认 system-name table 支持。


## 2026-12-17 — 合并重复的 Parser Fuzz 入口

- 静态检查集中式 parser/parser_test.go 时发现本轮追加的 BOS fuzz 种子误用了已存在的 FuzzParserNeverPanics 函数名，形成重复声明，若执行 Go 编译会失败。
- 删除重复的第二个 fuzz 函数，将 BOS 标量与数组引用种子合并到原有 FuzzParserNeverPanics，保留每模块单一 fuzz 入口。
- 静态复查 lexer/lexer_test.go 与 parser/parser_test.go 的 Test/Fuzz 函数名，目前未发现重复声明。
- 该修复尚未获得编译或测试执行验证；Actions Run 168（HEAD commit 090f17b）仍在 runner 启动前失败，job steps 为空。后续仍需在 runner 恢复后执行 gofmt、go test ./...、race、fuzz、vet 与覆盖率。

- 后续补充 extended BOS header 的长度上限回归：8192 个顶层对象、整体长度 65544 bytes（超过 normal header 的 65535-byte 上限），验证 32-bit overall length 与 16-bit object count 的组合边界。测试仍未获得真实执行确认。
- 最新 Actions Run 171（commit `9dd962a`）仍为 failure，job steps/logs 为空，Runner 未执行 gofmt 或 Go 测试。


## 2026-12-17 — BOS tag 字段规范修正

- PLRM 第三版 §3.14.5 明确：只有顶层对象记录的第二字节承载 BOS tag；子记录的第二字节必须为 0。之前将所有记录的第二字节统一当作 reserved byte 校验，会错误拒绝合法的带 tag 输出对象序列。
- `BinaryObjectSequence` 增加 `Tag` 字段；解码首条顶层记录时提取 tag，其余记录仍严格要求 unused byte 为 0。
- 增加 tag=250、子记录非零 unused byte 的 Lexer 回归用例，以及 Parser 根 token 元数据保留用例。
- 规范来源：Adobe《PostScript Language Reference》第三版 §3.14.2 Figure 3.3、§3.14.5（tag 0–249 可供一般用途，250–255 保留；250 用于错误报告）。


## 2026-12-17 — BOS tag 与 native-real 交叉核对

- 修正 BOS 对象记录第二字节：顶层第一个对象记录的 byte 1 是 sequence tag，其他对象记录该字节必须为 0。`BinaryObjectSequence.Tag` 保存该 tag，Parser 根 Token.Value 保留元数据。新增 tag=250、非法 subsidiary tag 和 Parser 保留测试。
- 对照 PLRM §3.14.4 发现 homogeneous number array representation 177 是 native real 的低字节序编号变体，但 native real 本身不受 integer byte order 控制；之前代码错误地按 IEEE little-endian 解码。现对 representation 49/177 都使用 `binary.NativeEndian`，并把 177 测试夹具改为宿主 native bytes，增加两种表示的交叉测试。
- Appendix F 的标准索引表仍未内置；resolver 接口保持可选注入方式。实际测试仍未运行，需待 Actions runner 恢复后验证。
- 规范依据：Adobe PLRM 第三版 §3.14.2、§3.14.4、§3.14.5。


## 2026-12-17 — BOS 零长度 composite offset 校验

- 对照 PLRM 第三版 §3.14.2 的 string/array length 与 offset 语义，发现 length=0 时旧实现直接跳过 offset 检查，导致空 array 的非对齐/越界 offset 和空 string 的越界 offset 被接受。
- 修复空 array：无论长度是否为 0，均校验 offset 8-byte 对齐；统一在 object-record region 确定后校验其起点/范围不越界，并保留真实 `BinaryArrayReference.Offset`。
- 修复空 string：即使 length=0，也要求 offset 不超过 sequence payload 末端；offset 等于末端仍合法。
- 新增集中式 Lexer 回归测试覆盖合法/非法空数组和空字符串 offset。
- 普通对象记录第二字节仍按 §3.14.2 校验为 0；§3.14.5 中 `printobject` / `writeobject` 输出的顶层对象可携带 tag，subsidiary records 仍为 0。代码保留该 tag，不能将其误用于子记录。

- Parser 回归测试进一步验证：BOS 中合法的零长度数组被 materialize 为无子节点的 ArrayNode，且 AST token 保留 offset=1、length=0 的原始引用信息。

- 将空数组合法末端引用、空字符串越界引用和非对齐空数组引用加入 Lexer fuzz corpus；将合法空 subsidiary array 加入 Parser fuzz corpus，后续 fuzz 运行可优先探索这些边界。


## 2026-12-17 — 更正 BOS 零长度 composite offset 处理

- 重新核对 Adobe PLRM 第三版 §3.14.2（PDF page 168，lines 3405–3407）：当 string 或 array length 为 0 时，其 value 字段被明确规定为 disregarded。上一轮增加空对象 offset 校验是错误的过度约束，会拒绝规范允许的编码。
- 修正 `lexer/binary.go`：零长度 string 直接生成空字符串，不校验 raw value；零长度 array 生成零值 `BinaryArrayReference`，不检查对齐、不做范围引用，也不把该字段纳入数组引用检查。非零长度引用的严格校验保持不变。
- 修正集中测试：空 string/array 的 raw value 取 0、非对齐值、超出 token 的值和 `0xffffffff` 都应被忽略；Parser 测试验证空数组节点不保留无意义 offset。
- 为避免历史记录造成误解，之前关于“空 composite offset 必须校验/保留”的记录视为已被本条更正取代。

- Fuzz corpus 追加空 string/array 的 `0xffffffff` value 字段，确保随机变异前先覆盖规范明确要求忽略的极端值。


## 2026-12-17 — Binary Token 137 scale=0 类型修正

- PLRM 第三版 §3.14.1 明确规定：fixed-point number 的 scale 为 0 时，scanner 产生 Integer；scale 非零时产生 Real。旧实现对所有 type 137 一律返回 Real，造成数值相同但 PostScript 对象类型不兼容。
- 修正 Lexer：scale=0 返回 Integer/int64；scale>0 继续返回 Real/float64。
- Lexer 测试覆盖 32-bit/16-bit 与高字节优先/低字节优先四种零 scale 编码；Parser 测试验证四种编码均保留为 Integer AST atom。
- PLRM 依据：§3.14.1，Adobe 官方 PDF page 160（固定点数说明）。
- 尚未取得真实 Go test 执行结果。


## 2026-12-17 — Binary Token 137 / Homogeneous Number Array 边界测试

- 参照 Adobe PLRM 第三版 §3.14.1 与 §3.14.1 的 Table 3.26，补齐 Token 137 的 32/16-bit fixed-point scale 极值与两种字节序；零 scale 使用负数最小值确认有符号解释。
- Homogeneous Number Array 新增 representation 边界：0/31、32/47、48/49、128/159、160/175、176/177。0、32、128、160 应输出 Integer，其余有效编码输出 Real。
- 增加非法 representation（50、127、178、255）、空数组和后续 token 连续扫描用例。
- Parser 新增 homogeneous array 元素类型保真用例，覆盖四种 scale=0 编码与四种非零 scale 编码。
- 静态检查 Lexer 76 个、Parser 37 个 Test/Fuzz 函数名无重复。曾发现 Parser 测试新增了不必要的 reflect 引用，已改为标量直接比较；仍未执行 Go 编译。
- 最新 Actions job 仍无 steps/logs，不能据此认定测试通过。

- 在边界矩阵后补充 malformed input 测试：Binary Token 137 的保留 representation 必须报错；Homogeneous Number Array 的 8 种有效表示类别，在单元素和最大 16-bit 元素数下均拒绝截断数据。


## 2026-12-17 — Parser Binary Object Sequence 错误分支覆盖

- 集中补充 Parser 对 BOS 元数据与对象记录的防御性错误路径：nil/错误 payload、负数或超范围 top-level count、未支持对象类型、错误数组引用值、负偏移、越界引用。
- 增加 BOS 引用数组递归超过 maxDepth 的测试，并直接覆盖 Parser 已处于 maxDepth 时拒绝 BOS token 的分支。
- 所有新增用例均合并到既有 `parser/parser_test.go`，保持 Lexer/Parser 各自单一主要测试文件的组织方式。
- 验证限制：最新 Actions job 仍在 runner 分配前结束（runner_id=0，steps=[]），因此没有真实 Go 编译/测试/coverage 结果；本次仅记录测试代码变更，不将其视为通过。

## 2026-12-17 — Parser BOS 对象类型分派覆盖补充

- 在既有 `parser/parser_test.go` 中集中增加 BOS 全对象类型分派测试，覆盖 null、integer、real、name、boolean、string、immediately-evaluated name、array reference 与 mark 的 AST 节点映射。
- 测试断言同时检查 Lexer token kind 与 Parser NodeKind，避免仅执行分支而未验证结构结果。
- 未新增测试文件，继续保持 Parser 测试集中组织。
- 本次提交为测试覆盖补充；当前执行环境未运行 Go 工具链，因此不能宣称测试或 100% 覆盖率已达成。后续需以 `go test ./...`、`go test -coverprofile` 的实际结果为准。


## 2026-12-17 — Lexer token kind 与 resolver 边界覆盖

- 扩展既有 `TestKindString`，补齐 Boolean、HomogeneousNumberArray、EncodedName、BinaryObjectSequence、Null、Mark 六种 Token Kind 的 String 映射断言。
- 新增 nil `SystemNameResolverFunc` 的边界测试，验证 nil 函数返回未解析结果而不 panic。
- 继续将同模块测试集中放在 `lexer/lexer_test.go`，没有新增测试文件。
- 本轮仍以补齐可验证分支为目标；GitHub Actions 最近多次在 runner 分配阶段结束（runner_id=0、无 steps），尚未取得 Go 测试实际执行结果，不能据此宣称覆盖率提升数值或测试通过。


## 2026-12-17 — 保留及未分配 Binary Token 错误路径

- 在既有 `lexer/lexer_test.go` 集中增加 Binary Token 147–159 的错误路径表驱动测试。
- 147/148 分别验证 Display PostScript user-name 扩展被明确拒绝；150–159 逐项验证未分配 token 类型错误。
- 每个用例同时断言 `*LexError`、精确错误消息，以及跳过空白和换行后的起始位置（offset/line/column）。
- 没有新增测试文件，也没有改变语言支持范围。
- 当前 GitHub Actions Run 229 的 job 已结束但 `steps=null`、`logs_url=null`；日志下载也未返回可用日志。因此无法判断源码是否进入 runner 执行阶段，本轮新增测试尚未得到真实 Go 执行验证。

## 2026-12-17 — Binary Primitive 截断输入分支

- 在现有 `lexer/lexer_test.go` 增加表驱动测试，覆盖 Binary Token 132–149 的常见 primitive header/payload 截断路径。
- 补齐 133/135 little-endian integer、138/139/140 real、142 short string 长度与 payload、143/144 long string 长度头与 payload，以及 149 representation/count header 的短输入。
- 补充 137 合法 representation header 后缺少数值 payload 的情况。
- 该轮只扩展集中测试文件，不新增测试文件、不改变 Lexer 行为。
- 测试目前仍未在 Go runtime 中执行；新增用例的编译与通过状态、覆盖率变化均待 CI/本地真实执行确认。

## 2026-12-17 — Parser Binary Array Reference 负值校验

- 修复 `binaryObjectNode` 对 BinaryArrayReference 的边界校验：现在 Offset 或 Length 任一为负数都会返回结构错误。
- 原实现只在遍历子项时通过索引间接发现负 Offset；负 Length 则会令循环零次执行，错误地被接受为空数组。
- 在既有 `parser/parser_test.go` 增加负 Offset、负 Length、两者同时为负的表驱动回归测试。
- 未新增测试文件。实际 Go 测试与覆盖率仍待 runner 正常执行后确认。

## 2026-12-17 — Parser Binary Array Reference 范围与溢出校验

- 在负值校验基础上，增加引用范围验证：Offset 不得超过对象记录数量，Length 不得超过剩余对象记录数。
- 使用 `Length > len(objects)-Offset` 的形式检查，避免先计算 Offset+Length 引发整数溢出。
- 扩展既有 Parser 测试，覆盖空范围越界、长度越界和最大 int Offset 的溢出边界。
- 测试仍需 CI/本地 Go 工具链实际执行后才能确认结果。

## 2026-12-17 — Parser 递归与空范围引用回归用例

- 增加有效边界用例：零长度引用恰好位于对象记录末尾时应被接受。
- 增加自引用数组用例，确认递归引用以有限 AST 节点表示，不会无限展开。
- 与负值、越界和整数溢出用例合并维护在现有 `parser/parser_test.go`，未拆分测试文件。
- 当前 CI job 仍未提供步骤日志；本轮用例尚未得到实际执行验证。

## 2026-12-17 — Lexer 空扩展 BOS 边界

- 为四种 BOS token 编码（大端/小端、标准/本机实数）增加空扩展头测试。
- 验证扩展头声明 TopLevelCount=0、总长度为 8 时，Lexer 返回空对象序列并正确到达 EOF。
- 测试继续集中在 `lexer/lexer_test.go`；未拆分测试文件。

## 2026-12-17 — BOS 用户名长度保留值

- 在现有 BOS 畸形对象表格中补充 Name 对象长度字段为 0 的拒绝用例。
- 长度 0 是保留的用户名称编码；系统名称引用使用专门的 -1 编码，普通名称则应提供有效名称长度。
- 继续复用 `lexer/lexer_test.go` 的集中式表驱动测试。

## 2026-12-17 — Parser 互递归与共享数组引用

- 新增互相引用的两个数组对象，验证 AST 展开在循环边界处终止。
- 新增两个数组指向同一对象记录的场景，验证共享引用可以分别物化，不会被前一分支的访问路径状态污染。
- 用例合并维护在 `parser/parser_test.go`。
- 本轮只增加回归测试，没有声称修复运行时缺陷；仍需 CI/本地测试执行结果验证。

## 2026-12-17 — Parser 防御性错误路径补测

- 在现有 `parser/parser_test.go` 追加 `binaryObjectNode` 对负对象索引的直接错误测试，覆盖该防御性边界分支；同时验证 `SyntaxError.Error()` 在无有效源位置时的稳定格式。
- 未新增测试文件，继续集中维护 Parser 测试。
- 提交：`65295d907bdd96f18d903a5b0ebc3cb8362695f2`。
- 当前尚未取得该提交的 Go 测试执行结果；覆盖率数字仍未知，不宣称达到 100%。

- 验证跟进：测试提交对应 GitHub Actions Run 258 仍为 failure，job 返回 `runner steps=null`、`logs_url=null`；没有真实 Go 编译/测试输出。当前只能确认提交已推送，不能确认测试通过。

## 2026-12-17 — Binary Token payload 行号边界测试

- 在现有 `lexer/lexer_test.go` 增加 Binary Token 142 字符串 payload 行号测试。
- 覆盖 CRLF 完整位于 payload、CR 位于 payload 末尾且 LF 位于 payload 外、CR 后直接跟随下一个 token，以及 payload 内单独 LF。
- 验证 payload 按不透明字节消费的同时，后续 token 的行列位置仍正确；未新增测试文件。
- 提交：`f3d621f7bfa235cd4cda00397f9b5b7719ba6ee4`。
- GitHub Actions Run 263 已创建，当前 queued；测试执行结果和覆盖率尚未取得。

- CI 跟进：Run 263 首次执行及失败 Job 重跑后仍为 failure；重跑 Job ID 为 `154048546679`，仍返回 `steps=null`、`logs_url=null`。暂时无法取得任何 Go 测试执行证据，需先修复/恢复 Actions runner 执行链路。

## 2026-12-17 — CI 覆盖率报告可复核化

- 修改 `.github/workflows/ci.yml`：Lexer、Parser 分别生成 `lexer.cover`、`parser.cover`。
- 使用 `go tool cover -func` 输出逐函数覆盖率，并上传 Actions Artifact，便于定位未覆盖分支/函数。
- 保留现有 `go test ./...`、race、fuzz、vet 检查；暂不设置 100% 强制门槛，避免在尚未测得基线前制造无意义的 CI 阻断。
- 提交：`56b771322d8ea409cf8a4f63e146732e971460b7`。
- 先前 Run 263 的 job steps 仍为空，日志下载返回 BlobNotFound；本次 workflow 修改的实际运行结果待 Actions 触发后检查。

- CI 验证跟进：覆盖率 workflow 提交 `56b771322d8ea409cf8a4f63e146732e971460b7` 对应 Run 268 仍为 failure；Job ID `154048993945` 的步骤列表为空，日志下载返回 BlobNotFound。覆盖率产物尚未生成，不能推断测试或覆盖率结果。

## 2026-12-17 — CI 格式检查与手动触发能力

- 将原先 CI 中执行 `gofmt -w` 的步骤改为只检查格式；发现未格式化文件时明确失败并列出文件，不再静默修改 Runner 工作区。
- 增加 `workflow_dispatch`，允许从 GitHub Actions 页面手动触发验证。
- 为测试 Job 设置 20 分钟超时，避免异常 Runner/测试任务无限占用。
- 提交：`56e6091df1c46c41d71022dd6f8e9371fb176511`。
- 上一轮 Run 268 的 Job 重跑后曾重新进入 queued（Job ID `154049428517`）；尚未取得 steps、日志或测试结果。

## 2026-12-17 — CI Runner 镜像诊断

- 将 CI runner 从浮动的 `ubuntu-latest` 固定为 `ubuntu-24.04`，作为 Runner 分配/启动异常的诊断变量。
- 其余 Go 测试、race、fuzz、vet 和 Lexer/Parser 覆盖率步骤保持不变。
- 提交：`19602d2eb6957b98b78b16561e8de3c08ce16e33`。
- Run 273 的 Job 重跑后仍失败且无 steps/logs；当前仍没有测试通过或覆盖率数值证据。

- Runner 诊断结果：固定 `ubuntu-24.04` 后 Run 276（`49977390095`）仍为 failure，Job `154050040027` 依旧没有步骤记录；说明问题不能简单归因于 `ubuntu-latest` 镜像漂移。需继续从 GitHub Actions 服务/仓库 Runner 配置侧排查。

- 对 Run 280（`49977436538`）再次重跑 Job：新 Job `154050420269` 很快结束为 failure，步骤列表仍为空；日志下载返回 BlobNotFound 404。重跑没有产生可验证的测试输出，也没有覆盖率 Artifact。
- 仓库元数据确认默认分支为 `main`，当前连接账户具备 admin/push 权限；这只能确认仓库访问权限，不能证明 Actions runner 可用或 Actions 账单/策略状态正常。
- 暂不新增猜测性的 Parser/Lexer 测试或覆盖率门槛；在没有可执行测试结果/coverage profile 时，不能科学判断具体未覆盖分支。

## 2026-12-17 — 独立 Runner Smoke Test

- 新增 `.github/workflows/runner-diagnostic.yml`，只执行最小的 shell 命令（输出 runner 启动标记、`uname -a` 和 UTC 时间），不 checkout、不安装 Go、不运行项目测试。
- 将诊断 workflow 调整为每次推送到 `main` 都触发，以便与主 CI 独立对照。
- 目的：区分主 CI workflow 的步骤配置问题与 Hosted Runner 启动/执行链路问题。只有诊断 workflow 实际出现步骤和日志，才视为 Runner Smoke Test 成功。
- 当前主 CI 最近一次 Run 283（`49977607920`）仍失败且无 steps；本次独立诊断 workflow 的执行结果待确认。

- 独立 Smoke Test 已触发：Run 3（`49977651427`），Job `154050901530`；结果同样为 failure，`steps=[]`、`logs_url=null`。同一提交上的主 CI Run 285（`49977651508`）也失败且无 steps。
- 由于 Smoke Test 只有一个简单 shell step，且不 checkout、不安装 Go，现有证据表明故障发生在项目测试命令之前，不能归因于 Lexer/Parser 测试或 Go 依赖；更可能在 Actions Job/Runner 启动或账户/仓库 Actions 可用性层，但现有 API 信息不足以区分具体原因。
- 未获得任何测试执行或覆盖率结果；源码覆盖率状态仍未知。

## 2026-12-17 — Runner 诊断收敛

- 最新主 CI Run 288（`49977693687`）与 Runner Diagnostic Run 6（`49977693790`）均为 failure；对应 Job 分别为 `154051039486`、`154051040022`，两者 steps 均为空，日志下载均返回 BlobNotFound 404，Artifacts 均为空。
- 独立 Smoke Test 与主 CI 同时在任何 step 执行前失败，继续重复推送/重跑无法提供更多诊断价值。
- 将 `.github/workflows/runner-diagnostic.yml` 改为仅 `workflow_dispatch` 手动触发，保留最小 Runner 检查但不再随每次 main 推送额外触发失败 Job。
- 现有连接工具无法读取私有仓库的 Actions 设置/账单/组织策略，也没有可用的 Workflow Dispatch 调用能力；因此不能从本连接确认 Actions 是否被禁用、额度是否耗尽或 Runner 服务端状态。需要在 GitHub 仓库 Settings → Actions → General 检查 Actions permissions 与 Fork pull request workflow restrictions，并检查账户/组织 Actions minutes/billing 与任何 self-hosted runner 状态。
- Parser/BOS 深度分支经静态复核，已有顶层 BOS、嵌套数组、外层 ASCII composite、递归引用与超限引用测试；本轮未发现足以支持修改解析行为的新缺陷。
- 当前仍无真实 go test、race、fuzz、vet 或 coverage 结果；100% Lexer/Parser 覆盖率目标未验证、未达成声明。

## 2026-12-17 — Homogeneous Number Array 深度边界

- 静态审阅发现 Parser 的 `HomogeneousNumberArray` 分支未检查当前 composite depth；因此该二进制数组可在外层数组/Procedure/Dictionary 已达到 `maxDepth` 时绕过限制。BOS 分支已有对应检查，普通 ASCII composite 也有检查。
- 修复 `parser/parser.go`：在消费 HomogeneousNumberArray token 前检查 `p.depth >= p.maxDepth`，超限返回带 token 起始位置的 `SyntaxError`。
- 在同模块既有测试文件 `parser/parser_test.go` 新增 `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth`，验证外层数组深度 1 时拒绝、深度 2 时接受。
- 变更提交：`3acd8ac99e4ba2e698eddabb14f0dd867491bb08`（修复）；`24ac684023951178d17e38f0fd4fc0ee0a6bab0e`（测试）。
- 对应 CI Run 293（`49977950265`）仍在任何 step 执行前失败：Job `154051865394`，steps 为空，logs 下载返回 BlobNotFound 404，Artifacts 为空。该失败不能说明新测试通过或失败；当前仍无法运行 go test。

## 2026-12-17 — BOS Parser 错误位置完整性

- 静态审阅发现 `binaryObjectNode` 接收 BOS token 的 `start` 位置，但对象索引越界、未支持类型、无效数组引用、负偏移/长度、引用越界和递归深度超限等错误均未设置 `SyntaxError.Position`，导致调用方无法定位原始二进制 token。
- 修复：为 `binaryObjectNode` 增加统一的带位置错误构造，以上错误现在均携带 token 起始位置。
- 在既有 `parser/parser_test.go` 增加 `TestBinaryObjectNodeErrorsPreserveSourcePosition`，集中覆盖六类错误的位置保留。
- 提交：`1b56fc6f4d2538a1848636d5df0f71ae1992438b`（实现）；`2e3af048c2981d263c7c7d841d7e1ce994e1269b`（测试）。
- 最新代码提交对应 push workflow 暂未返回运行记录；之前 Run 293 仍在任何 step 执行前失败。当前变更尚未获得 go test、race、fuzz、vet 或 coverage 的实际验证。

## 2026-12-17 — Parser 缺失 EOF 的源位置诊断

- 静态审阅发现 Parser 对缺失 EOF 的 token stream 返回错误时没有携带位置，调用方无法定位截断点。
- 修复 `parser/parser.go`：token stream 缺少 EOF 时，若存在 token，使用最后一个 token 的 End 位置作为错误位置；空 token stream 保留零值位置。
- 在现有 `parser/parser_test.go` 增加 `TestParseMissingEOFReportsEndPosition`，验证行、列、字节偏移及错误消息。
- 测试仍集中在 Parser 模块现有测试文件，没有新增测试文件。
- 提交：`e886acdbd9fa70e9676ace01284216118ce6dfcb`（实现）；`066a1f4971bdb65701070906b1d4475a9848fd84`（测试）；`ad242df4c2f9b4dc2940b9fd6a2211ec58802d2f`（修正字节偏移断言）。
- 最新 CI Run 302（`49978386072`）已排队，尚未返回执行步骤或测试结果。当前不能宣称测试通过或覆盖率达标。
## 2026-12-17 — 修正缺失 EOF 测试输入

- 静态复核上一轮新增的 `TestParseMissingEOFReportsEndPosition` 时发现，测试源码把换行写成了字面量反斜杠加 `n`，与预期的第二行位置不一致。
- 已将 fixture 修正为真实 LF 换行；期望位置 Offset=8、Line=2、Column=6 与输入 `42\n/name` 的最后一个 Token End 对齐。
- 提交：`eea25ce63fcc3bf112987e4d05351c1fda5b5d91`。
- 此修正是测试输入纠错，不代表测试已实际执行；CI Runner 尚未提供步骤日志。
## 2026-12-17 — 未闭合复合对象的 EOF 定位

- 静态审阅发现 Parser 对未闭合数组、过程和字典始终报告开括号位置，未指向实际截断位置。
- 新增 `Parser.endPosition()`：优先使用当前 EOF token 的 Start；缺少 EOF 时回退到最后一个 token 的 End；空 token stream 返回零值位置。
- `parseComposite` 与 `parseDictionary` 统一使用截断位置报告未闭合结构。
- 在既有 `parser/parser_test.go` 增加数组、过程、字典在 EOF 存在/缺失两种情况下的位置回归测试。
- 提交：`3124520c0213c0e3bc361cda1b2e1fd1955a0be2`（实现）；`2ee4b181bedeeae2a06a146b22e8d203e4db7f03`（测试）。
- 测试尚未执行；当前 CI Runner 仍在 Job 初始化阶段失败，不能报告通过。


## 2026-12-17 — 复合对象内容后的 EOF 定位回归

- 扩展 Parser EOF 位置测试，覆盖包含多行内容的未闭合 Array、Procedure、Dictionary。
- 分别验证 EOF 存在时定位到 EOF.Start，以及移除 EOF 后定位到最后一个内容 Token.End；不再只验证空复合对象。
- 测试继续合并在 `parser/parser_test.go`，未新增测试文件。
- 提交：`0cf8046ae59a0abb5167ca08b387236eaed8eb72`。
- CI 是否实际运行仍需确认；当前历史 Run 的 Job 没有 Steps/日志，不能据此声称通过。


## 2026-12-17 — 校验 Parser 的 Homogeneous Number Array 载荷

- 发现 Parser 对手工构造或损坏的 `HomogeneousNumberArray` Token 将任意非 `float64` 元素都当作 Integer，可能把字符串、nil 或其他类型错误地纳入 AST。
- 现在仅接受 Lexer 解码器约定的 `int64` 与 `float64` 元素；其他动态类型返回带源位置的 `SyntaxError`。
- 在既有 `parser/parser_test.go` 增加字符串、nil、无符号整数三种非法元素回归用例。
- 实现提交：`133af41b9856f5b5ea86fd6b852e36f0fee25f6c`；测试提交：`832ad601eed0ebfc03f9c2ffb6aa433d43f1b2c8`。
- 本次提交尚未取得有效 CI 执行结果；此前 Runner 的失败记录没有步骤与日志，不作为测试结论。


## 2026-12-17 — 校验 Binary Object Sequence 对象载荷类型

- 发现 Parser 对外部构造或损坏的 `BinaryObjectSequence` 只校验对象类型码，却没有验证 `BinaryObject.Value` 与类型码是否匹配，可能把错误类型的值包装成 Integer、Real、Boolean、String 等 AST Token。
- 增加各支持对象类型的载荷类型校验：Null/Mark 必须为 nil；Integer 为 int64；Real 为 float64；Name/ImmediatelyEvaluatedName 为 string 或 EncodedSystemName；Boolean 为 bool；String 为 string；Array 为 BinaryArrayReference。
- 在既有 `parser/parser_test.go` 中集中增加 9 类类型错配用例。
- 实现提交：`951cb671a61a78c39aaac8df1ee88730850bc55d`；测试提交：`c14fe9776b1608dbd5e14fc02e978efe8637c0c2`。
- 尚未获得该提交对应的 CI Run；不能据此宣称测试通过。


## 2026-12-17 — BOS 名称执行属性 Parser 覆盖

- 在现有 `parser/parser_test.go` 增加 `TestParseBinaryObjectSequencePreservesNameExecutionAttributes`。
- 覆盖 BOS Name 的 literal/executable 属性、未解析 EncodedSystemName 的保留，以及 executable Name 与 ImmediatelyEvaluatedName 的 Token.Kind 映射。
- 未新增测试文件；本轮只补齐既有解析分支的集中回归用例，没有把测试提交误报为功能实现。
- 测试尚未获得有效 Runner 执行日志；不宣称编译、测试或覆盖率通过。
- 测试提交：`99fa44bae250e447b3382bf86894557fe706e7ce`。


## 2026-12-17 — BOS Name 数据区边界回归

- 扩展现有 `lexer/lexer_test.go` 的 `TestLexBinaryObjectSequenceRejectsMalformedInputs`，补充 Name 数据指向对象记录区、Name 字符串越过 sequence 末尾、Name 数据区起点未按 8 字节边界对齐三类非法输入。
- 这些用例针对 Name 与 String 共用数据区边界扫描的关键路径；没有新增测试文件，也没有改动实现代码。
- 测试提交：`f8f3bbd99f0416b17f0a0390eda453286fdaa6d6`。
- 尚未取得 Go 测试执行日志；不宣称测试通过或覆盖率达标。


## 2026-12-17 — BOS 共享 Name 存储回归

- 在 `lexer/lexer_test.go` 增加 `TestLexBinaryObjectSequenceSharedNameStorage`：两个 Name 对象指向同一字符数据区，验证合法共享存储不会被误判为记录区重叠。
- 用例同时在 BOS 后追加 ASCII Binary Token（32-bit integer），验证 BOS 按声明长度消费输入后，Lexer 能继续从正确边界扫描后续 token。
- 依据 PLRM 3.14：多个 name 对象共享同一字符串值不仅合法，而且被明确鼓励；Name/String 字符数据没有 8 字节对齐要求。参考 PLRM Binary Encoding Details。
- 提交：`2300d53c1c64002ddfe3cd0dd74ec759f8664b94`。
- 当前未取得可用的 CI step 日志；测试执行状态仍待验证。


## 2026-12-17 — BOS Name/String 共享数据区覆盖

- 新增 `TestLexBinaryObjectSequenceSharedNameAndStringStorage`，验证 Name 与 String 对象可以引用同一字符数据区间，并分别保留正确的字符串值。
- 与既有 `TestLexBinaryObjectSequenceSharedNameStorage` 配合，覆盖同类型 Name 共享以及跨 Name/String 类型共享两条正向路径。
- 测试集中在 `lexer/lexer_test.go`，未新增文件；本轮未修改解码器实现。
- 提交：`f9e66d2ec9d39ed5927d6c949afbe6eac6eab1d9`。
- Actions 未提供有效 step 日志，执行状态待验证。

## 2026-12-17 — Binary Object Sequence 内部计数防御分支

- 在 `lexer/lexer_test.go` 增加 `TestDecodeBinaryObjectSequenceRejectsNegativeTopLevelCount`，直接覆盖 BOS 解码器对负顶层对象数的防御性校验。
- 该值无法通过正常字节流头部表达，因此仅通过内部解码函数的单元测试覆盖；不改变 PostScript 输入语法。
- 测试仍合并在 Lexer 模块现有测试文件，没有新增测试文件。
- 该用例尚待 Go 工具链实际执行；由于近期 GitHub Actions Job 在 Runner 初始化前失败且 `steps=[]`，不能把提交视为测试通过，也不能据此宣称 100% 覆盖率。

## 2026-12-17 — Parser BOS 对象类型与索引边界

- 扩展 `parser/parser_test.go`：覆盖 BOS 未知对象类型 7、8、11、127，以及 `binaryObjectNode` 的负索引/上界索引。
- 维持 Parser 模块单文件集中测试，不新增测试文件。
- 仅完成测试代码提交；Actions 尚未执行测试步骤，待 CI Runner 恢复后运行 `go test ./...` 和 Lexer/Parser 覆盖率测量。

## 2026-12-17 — Parser BOS helper 防御性输入

- 修复 `binaryObjectNode` 对 nil sequence 的潜在 panic：现在返回 `SyntaxError`。
- nil recursion-path map 自动初始化，避免内部测试/调用者误传 nil 时在递归标记处 panic。
- 新增对应回归测试，集中追加至 `parser/parser_test.go`，未创建额外测试文件。
- 本次仅完成 GitHub 源码提交；CI runner 未启动测试步骤，尚无实际 go test / cover 结果。

## 2026-12-17 — Parser nil receiver 防护

- 为 `Parser.Parse` 增加 nil receiver 检查，并在 `parser/parser_test.go` 增加结构化错误回归测试。
- 保持 Parser 测试集中管理；该防御分支不冒充语言语法覆盖率。
- 尚未取得有效 CI 测试日志或覆盖率报告。

## 2026-12-17 — Parser 重复调用结果稳定性

- Parse() 增加一次性解析状态和结果缓存；重复调用不会重新遍历已消费的 token。
- 回归测试覆盖正常输入与未闭合数组输入的重复调用，失败结果必须保持失败且错误对象一致。
- 测试集中在 parser/parser_test.go；尚无实际 Go 测试/覆盖率结果。

## 2026-12-17 — Parser 并发重复调用安全

- 用 sync.Once 保护首次解析和结果缓存，使同一 Parser 实例的并发 Parse 调用安全。
- 新增并发回归测试，保持 Parser 测试集中在 parser/parser_test.go。
- 尚未取得 go test 或 race detector 的实际运行结果。

## 2026-12-17 — PostScript 字符串 CRLF 规范化修复

- scanString 对原始 CRLF 做成对消费，输出一个 LF；单独 CR 和 LF 行为保持一致。
- 现有 TestStringLineEndingNormalization 已覆盖 LF、CR、CRLF 三种输入，保持测试文件集中。
- 当前 Actions Runner 初始化故障仍阻断测试验证，尚无真实覆盖率数据。
- 扩展 `TestLexNestedStringAndLineContinuation`，将转义续行的 LF、CR、CRLF 组合纳入同一组回归测试。
- 测试提交：`aab3e2c303b7714be6bf183f5fe9daaa9f20b77a`。

## 2026-12-17 — ASCII85 空白字符兼容性

- ASCII85 输入先按 PostScript 空白定义过滤，再交由标准库解码器校验字符组与尾部数据。
- 回归测试仍集中在 `lexer/lexer_test.go`，验证混合空白不会改变解码内容。
- 需要有效 CI Runner 执行 `go test ./...` 后再确认通过状态。

## 2026-12-17 — ASCII85 尾组边界与完整消费校验

- `scanASCII85` 校验标准库解码器消费完整个过滤空白后的编码输入，避免忽略残余数据。
- 增加合法尾组长度和非法截断/零元组位置的回归测试，未新增测试文件。

## 2026-12-17 — 数字范围与基数边界回归

- 增加十进制整数转换、基数整数无符号位模式及溢出路径测试。
- 明确区分合法的实现范围外十进制整数（转为 real）与超出 real 表示范围的词法错误。


## 2026-12-17 — Binary Object Type Code 全范围拒绝测试

- Lexer 增加 BOS object type code 7–127 的穷举负例，排除标准已定义的 array（9）和 mark（10），确保所有未定义类型均被拒绝。
- Parser 对应的 binaryObjectNode 测试扩展为同一完整类型码范围，验证 AST 构建阶段不会静默接受未支持对象类型。
- 新用例继续集中在 lexer/lexer_test.go 与 parser/parser_test.go，没有新增测试文件。
- 当前 GitHub Actions Job 仍在 Runner 初始化前结束（steps 为空）；本次提交后仍需等待可执行 Runner 验证，不能标记测试通过或宣称覆盖率达标。


## 2026-12-17 — Parser 非法二进制载荷边界补齐

- 增加 typed-nil `*BinaryObjectSequence` 载荷测试，覆盖接口非 nil、底层指针为 nil 的防御分支。
- 增加 `parseObject` 直接接收 EOF token 的边界测试，确保内部对象解析入口不会将 EOF 误识别为普通原子。
- 测试仍集中在 `parser/parser_test.go`，不新增文件。
- CI 最近失败的 Job 均显示 `runner_id=0`、`runner_name` 为空、`steps=[]`，属于 Runner 分配前失败；GitHub job 日志下载接口也未提供可用日志。本环境无法在仓库远端直接执行 `go test`，因此本轮不宣称测试通过。


## 2026-12-17 — ASCII/Binary 混合编码上下文回归

- 在现有 `lexer/lexer_test.go` 增加集中式表驱动测试，覆盖 Binary Token 紧邻 ASCII 数字和名称、注释内部包含二进制 token 起始字节、括号字符串内部包含高位字节等上下文。
- 验证扫描器只在合法 token 边界切换编码：注释和字符串中的高位字节保持其上下文含义，ASCII name/number 遇到 128–159 起始字节时正确终止。
- 不新增测试文件。该测试尚待有效 Runner 实际执行；当前 Actions job 的 runner_id=0、steps=[]，仍无法取得 Go 测试结果。


## 2026-12-17 — Binary Token / BOS Fuzz 种子扩展

- 扩展现有 `FuzzLexerNeverPanics`：为 Binary Token 132–149 的整数、定点数、IEEE/native real、boolean、短/长字符串、system-name 和 homogeneous array 增加有效与边界种子。
- 扩展现有 `FuzzParserNeverPanics`：增加二进制原子对象、BOS normal/little-endian header、homogeneous array 与 ASCII/Binary 混合流种子。
- 沿用 lexer/lexer_test.go、parser/parser_test.go 中已有 Fuzz 函数，不新增测试文件。Fuzz 种子被加入不代表已经执行 fuzz campaign；仍需可用 Runner 实际运行并记录执行样本数。


## 2026-12-17 — BOS 对象类型与引用图 Fuzz Corpus

- 扩展现有 Lexer/Parser Fuzz corpus，为 PLRM BOS 支持的 object record 类型 0、1、2、3、4、5、6、9、10 分别增加结构化种子。
- 增加自引用数组、嵌套数组、共享子数组和数组指向整数记录的图结构种子，覆盖 record offset、length、对象物化及递归终止路径。
- 种子构造复用 lexer 测试文件内既有 `bosObject` / `bosNormal` helper，测试仍集中在两个模块测试文件，不新增文件。
- 这些种子仅扩充 fuzz 输入语料；尚未获得 Runner 实际执行结果，不能据此宣称 fuzz 或 go test 通过。


## 2026-12-17 — BOS normal header 最大长度边界

- 依据 PLRM §3.14.2（pp. 164–165），normal header 的总长度字段为 16-bit，最大可表示 65,535 bytes；超过该范围必须使用 extended header。
- 在现有 `lexer/lexer_test.go` 增加 `TestLexBinaryObjectSequenceNormalHeaderMaximumByteLength`，构造总长度恰为 65,535 bytes 的合法 BOS，验证头部长度、顶层对象数、记录数及末尾字符串数据。
- 此用例补齐 normal header 长度上界的正向边界；extended header 已有大于 65,535 bytes 的正向用例。未新增测试文件。
- 测试尚待可用 CI Runner 实际执行；不将测试代码提交等同于通过。


## 2026-12-17 — BOS 顶层对象数与扩展长度切换边界

- 新增 normal header 顶层对象数 255 的正向边界测试，逐项检查对象记录及最后一个对象值。
- 新增 extended header 总长度恰为 65,536 bytes 的正向测试，覆盖 normal header 16-bit 长度上限之后的最小扩展长度场景。
- 与已有 256 个顶层对象 extended header 测试、65,535 bytes normal header 测试形成相邻边界组。
- 测试集中追加至 `lexer/lexer_test.go`，未新增测试文件；等待 GitHub Actions Runner 实际执行。


## 2026-12-17 — Parser 空 BOS extended sequence 语义覆盖

- Lexer 已允许 extended header 表示 0 个 top-level objects；本轮补齐 Parser 层语义回归。
- 新增 `TestParseEmptyExtendedBinaryObjectSequence`，覆盖 token type 128–131（big/little endian、IEEE/native real 变体）的空序列。
- 验证 Parser 将合法空 BOS 物化为零子节点的 ArrayNode，并保留 token 中的 TopLevelCount 与 TotalSize 元数据。
- 测试集中放入 `parser/parser_test.go`，没有新增测试文件；仍需有效 Runner 执行确认。


### Empty BOS extended-header fixture 字节序修正

- 复核四种 BOS token type 的空 extended-header 用例时发现，原 Lexer 测试只为 little-endian 分支写入 8 字节总长度；big-endian fixture 错将长度编码为 `0x08000000`。
- 修正 `TestLexBinaryObjectSequenceAcceptsEmptyExtendedHeader`，按 token type 对 32-bit 总长度字段分别使用 big-endian / little-endian 编码。
- Parser 新增的对应测试已使用正确的双字节序构造方式。该修复属于测试 fixture 纠错，不代表此前 CI 失败原因已确定。


## 2026-12-17 — BOS 重叠数组引用范围

- 在 Lexer 与 Parser 集中测试中增加两个非完全相同的数组引用区间：第一个引用对象记录 `[1,3)`，第二个引用 `[2,4)`，两者共享一个对象记录。
- 验证 Lexer 保留两个独立 offset/length 引用；Parser 对两条引用分别展开，并保留共享目标记录的值。
- 该用例覆盖“数组引用区域允许重叠但不越界”的合法组合，与既有完全共享引用、互递归引用用例形成补充。
- 测试仍集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`，未新增测试文件。
- 需要有效 CI Runner 执行后才能确认测试通过；不以测试代码存在作为通过证据。


### BOS 部分重叠数组引用加入 Fuzz 种子

- 将本轮新增的 `[1,3)` / `[2,4)` 部分重叠数组图同时加入 `FuzzLexerNeverPanics` 与 `FuzzParserNeverPanics` 的初始种子。
- 使后续随机变异从一个合法、带共享记录的 BOS 图出发，重点扰动 offset、length、对象类型和边界字节。
- 没有新增 Fuzz 测试函数或测试文件，继续复用 Lexer/Parser 现有入口。

## 2026-12-17 — 高位字节名称解析边界

- 静态复核 Lexer 的名称终止条件后，补充 0xa0–0xff 高位字节作为普通名称内容的回归测试，并覆盖其与 Binary Token 132 的相邻边界。
- Parser 增加端到端测试，确认高位字节名称的 Token.Text、Token.Value 与 AST 原子节点均保留原始字节。
- 所有测试继续分别放在 lexer/lexer_test.go 和 parser/parser_test.go。
- 提交：d9598acf9c8cf1d78af6b15a23469650738cd9d1、26097efee0e0dd8fe895a989207ca815078a3d4a、64e808fbd5a7cd0275ae6d0572c672dfc24d4e07。
- 尚未获得真实 Go 测试与覆盖率执行结果；本轮仅确认代码写入 GitHub，不将测试标记为通过。

## 2026-12-17 — CI 验证跟进

- 高位字节 Parser 测试提交对应 Run 418（49983434806）失败；Job 返回 steps=null、logs_url=null，仍属于 Runner/Job 启动前故障，无法取得源码测试执行证据。
- 不重复重跑无步骤的失败 Job；后续优先恢复 Actions Runner 或取得可用 Go 本地执行环境，再继续按覆盖率报告补测。

## 2026-12-17 — 完整高位名称字节范围

- 将高位名称边界测试从少量样本扩展到完整 0xa0–0xff 范围，共 96 个字节；验证 Token.Text 与 Token.Value 保持原始字节，并验证二进制整数前后分词正确。
- 测试继续集中在 lexer/lexer_test.go。提交：322e9750acddf4490fa4c2a018e192a1681d9411。
- Actions Run 422 Job 没有可见步骤，日志不可用；本次改动仍需在可执行的 Go 环境中验证。

## 2026-12-17 — PostScript 注释 Form Feed 终止符

- 依据 PostScript Language Reference 第 3.2 节，注释应在 CR、LF 或 Form Feed 结束。Lexer 原先仅识别 CR/LF，导致 `% comment\fnext` 中 `next` 被错误吞掉。
- 修复 `lexer/lexer.go` 的注释扫描循环，并在 `lexer/lexer_test.go` 增加 Form Feed 边界回归测试（含列位置断言）。
- 相关提交：`85208e8`（修复）、`90cd970`（测试）、`bfa1389`（修正列位置断言）。Go 测试尚未获得可用 CI 执行结果。

## 2026-12-17 — 注释分隔符内容边界

- 新增 Lexer 回归测试，覆盖注释内 `()[]{}<>/%` 等所有语法分隔符，确认它们不会终止注释；Form Feed 才是终止点，并校验后续 Token 的字节偏移。
- 测试集中在 `lexer/lexer_test.go`。代码提交：`4f44c91af3ca4f47e0071e3d7ccef7f0355e01d8`。
- 重跑 Run 428 后 Job 依然没有步骤与日志，测试执行状态不可确认。

## 2026-12-17 — 注释内二进制引导字节

- 增加回归测试，遍历 `0x80–0x9f` 全部 Binary Token 引导字节，验证注释扫描必须优先于二进制 Token 识别，并在 Form Feed 后继续解析后续名称。
- 测试仍集中于 `lexer/lexer_test.go`。测试提交：`3564f66743ac0d86a4d2143902c58aa959976a3c`。
- 当前无法从执行环境克隆仓库（网络 DNS 不可用）；GitHub Actions Job 同样没有步骤与日志，因此不报告测试通过或覆盖率数字。

## 2026-12-17 — Binary Token 终止前置 ASCII 名称

- 增加 Lexer 回归测试：ASCII 名称后直接出现 Binary Token 132，必须将名称与二进制整数识别为两个独立 token，并检查二进制 token 的源位置。
- 依据 PLRM 第 3.12 节，128–159 范围的二进制 token 类型字节会终止前一个 ASCII 名称或数字 token。参考：Adobe PostScript Language Reference, §3.12（https://files.connor.zip/blog/resources/pdfs/adobe-postscript-language-reference.pdf）。
- 测试提交：`1bf6b90d3d1d8d8f1e2eda5f52fb1ff1fdcebe42`；测试文件保持集中在 `lexer/lexer_test.go`。
- CI 当前仍未提供可验证的步骤/日志，不能报告测试通过或覆盖率结果。

## 2026-12-17 — 前缀名称后的 Binary Token 边界

- 增加 `TestLexBinaryTokenTerminatesPrefixedNames`，对 `/literal` 与 `//immediate` 两种前缀名称分别验证紧随 Binary Token 132 时的 token 切分和偏移。
- 该测试补足普通可执行名称之外的词法边界情形，避免将 128–159 范围的二进制引导字节误并入前缀名称。
- 测试集中维护在 `lexer/lexer_test.go`，提交 `4d2db9fe2be6e3ec6ecbf5d8e372f3a05286a952`。
- 目前 GitHub Actions Job 无步骤和日志可检查，尚不能确认自动化测试实际运行。

## 2026-12-17 — 转义名称与二进制引导字节

- 新增 `TestLexEscapedNamesTerminateAtBinaryToken`，验证普通、字面及立即求值名称中的 `#xx` 转义后紧接 Binary Token 时，名称解码和 token 边界正确。
- 新增 `TestLexMalformedNameEscapeBeforeBinaryToken`，覆盖不完整名称转义在二进制 token 引导字节处终止时的错误类型和源位置。
- 所有测试仍放在 `lexer/lexer_test.go`；代码提交 `a9e705dc4c764b67c64f0c86e800bc770346cdaf`。
- 自动化运行仍无可用步骤与日志，测试通过情况及覆盖率保持未验证状态。

## 2026-12-17 — Parser BOS 载荷入口边界

- 扩展为 `TestParseBinaryObjectSequenceRejectsMalformedPayloads`，集中验证 nil interface、typed-nil、错误类型载荷、负顶层对象数及顶层对象数越界。
- 每个子用例都检查 SyntaxError 类型、统一错误消息和 Binary Object Sequence Token 的源位置。
- 测试归并在 `parser/parser_test.go`，代码提交 `77cfc63c9d7a9d935705c8e402c6d3f7de870965`。
- 自动化 CI 尚无可读取的 job steps/logs，测试执行与覆盖率仍待确认。

## 2026-12-17 — BOS 载荷错误诊断

- 加强 Parser 的 BOS 对象载荷类型错误测试，逐类断言九种对象类型的具体错误消息和 token 源位置。
- 测试保留在 `parser/parser_test.go`，提交 `8b7f96bf71bbdbafc31bd27b2461d8f7baf144a9`。
- CI job 尚无可读取 steps/logs，因此本次测试仍未取得可验证的运行结果。


## 2026-12-17 — Parser 并发失败缓存回归

- 在现有 `parser/parser_test.go` 增加 `TestParseConcurrentCallsShareCachedFailure`，与已有并发成功缓存测试形成对照。
- 通过 16 个并发调用验证同一个 Parser 在首次解析失败后，所有调用均获得同一个缓存的 SyntaxError，而不是重复遍历 token 或返回不同错误对象。
- 测试继续集中在 Parser 模块主测试文件，没有新增测试文件，也没有修改生产代码。
- 本次提交：`8a6ed2482f20e49d9654b5e9914e5c15845d1f22`。尚未取得可核验的 Go Runner 执行日志，不将该测试标记为通过；语言解析 100% 覆盖率仍未达成/未测量。


## 2026-12-17 — 解析覆盖率执行状态审计（CI Run 473）

- 复核当前 `main`：Lexer 测试集中在 `lexer/lexer_test.go`（包含 ASCII、Binary Token、BOS、混合编码、错误诊断与 Fuzz 种子）；Parser 测试集中在 `parser/parser_test.go`（包含复合结构、深度、BOS 对象图、输入快照、并发缓存与错误诊断）。没有新增零散测试文件。
- 最新提交 `aed322e1dd2e53d411508166b13d32fdb51040bf` 对应 Go CI Run 473（`49986649139`）：Run 为 failure，但 Job 返回 `steps=null`、`logs_url=null`，未提供 Runner 执行步骤。该状态不能证明代码测试失败，也不能证明测试通过。
- 当前仍无可核验的 `go test ./...`、`go test -race ./...`、`go vet ./...` 或 Lexer/Parser 语句覆盖率报告。不得把已编写测试的数量当成覆盖率，也不得宣称语言解析已达到 100%。
- 下一轮应优先恢复可执行的 Go 验证路径；取得真实覆盖率后，按 `go tool cover -func` 的未覆盖函数/语句回到现有两个测试文件补齐。规范语法项清单与 Go 语句覆盖率继续分别统计。


## 2026-12-17 — Lexer 换行状态清理

- 检查 `lexer/lexer.go` 的源位置推进逻辑，发现 `Lexer.pendingCR` 从未被赋值，`advance` 中对应的延迟 CR 分支不可达。
- 删除无效状态字段及不可达分支；现有 `advance` 仍直接将 CR 与紧随其后的 LF 合并为一次换行，保持 CR、LF、CRLF 的既有位置语义。
- 没有新增测试文件；换行行为继续由 `lexer/lexer_test.go` 中已有的 CR/LF、CRLF、二进制载荷边界测试覆盖。
- 代码提交：`1792c6af96b064c29232b583a0b62636949cb0ff`。尚未取得有效 Runner 日志，不能声称测试通过；本次修改需在 CI 恢复后验证。


## 2026-12-17 — Lexer 无错误路径与 Token 文本覆盖

- 将 `skipSpaceAndComments` 从无意义的 `error` 返回函数改为无返回值函数；该实现只推进空白与注释，不存在错误分支，调用方不再保留永远不会触发的错误检查。
- 在既有 `lexer/lexer_test.go` 集中补充所有 Token Kind 的 `String()` 映射（含未知 Kind 回退）以及 `LexError.Error()` 格式化断言。
- 代码提交：`0e714410dda2eb5b9b137281f424ab5c1bca86ad`、`86c69681e7a927a18fceaf51f821bacd46930995`。
- 验证限制：GitHub Actions job 仍未返回 steps/logs，当前环境也未能取得 Go 执行结果；新增测试和代码变更均未标记为已通过。语句覆盖率必须待有效 coverage profile 生成后再报告。


## 2026-12-17 — 修复二进制载荷跨边界 CRLF 状态回归

- 复查发现前一轮删除 `Lexer.pendingCR` 不完整：`lexer/binary.go` 的 `advanceOpaque` 仍依赖该字段，在二进制载荷恰好以 CR 结束且后续 ASCII 字节为 LF 时，需要将 LF 作为 CRLF 的第二个字节消费，避免重复增加行号。
- 恢复 `pendingCR` 字段及 `advance` 中对应的跨边界处理分支；保留 `advanceOpaque` 的载荷边界保护。
- 现有 `lexer/lexer_test.go` 的 `TestLexBinaryPayloadCRAtBoundaryWithFollowingLF` 已覆盖“CR 在载荷内、LF 在载荷外”的位置与 EOF 断言，无需拆分或新增测试文件。
- 修复提交：`e306667d4ed079011e5036cfc8b7158f72fe76a6`。
- 这是针对前一轮清理引入的编译回归修复。必须以该提交后的 Go CI 结果确认恢复；此前相关 CI failure 不可视为测试结论。

## 2026-12-17 — Parser 任意 Token 流 Fuzz 入口

- 在既有 `parser/parser_test.go` 新增 `FuzzParserArbitraryTokenStreams`，将任意输入字节映射为 Lexer Token Kind，构造异常 BOS / Homogeneous Number Array 载荷，并随机化复合嵌套深度。
- 与现有 `FuzzParserNeverPanics`（真实源代码经 Lexer）互补：新入口直接验证 Parser 对非法 Token Kind、错序结束符、EOF 后残余 token、错误载荷类型及缺失结构的防御能力。
- 测试仍集中在 `parser/parser_test.go`，没有增加测试文件；未修改生产解析逻辑。
- 本次提交：`8b941861c003533bcebc5767da6bf96758d9da4b`。尚未取得 Go 执行结果，不能将 Fuzz、编译或覆盖率标记为通过。

## 2026-12-17 — Parser Token 流 Fuzz 种子与有效载荷扩展

- 扩展既有 `FuzzParserArbitraryTokenStreams` 的语法种子，覆盖全部原子 Token 类别、合法嵌套复合结构、错配定界符、未知 Token Kind 和 EOF 后残留输入。
- 调整人工 Token 载荷生成：BOS 在合法/非法对象类型与值组合之间变化，包含可展开的数组引用；Homogeneous Number Array 在合法数值元素与非法元素之间变化，避免 Fuzz 入口只触发拒绝路径。
- 继续复用 `parser/parser_test.go`，没有新增测试文件或生产代码改动。
- 提交：`82a96782a054f983f958fdaf03815f29280a5603`。当前 GitHub Actions 仍未提供有效 Runner steps/logs，尚未取得编译、Fuzz 或覆盖率结果。

## 2026-12-17 — Parser Token 流 Fuzz 接入 CI

- 复核发现新增的 `FuzzParserArbitraryTokenStreams` 尚未被 CI 执行；原 workflow 只运行源代码入口 `FuzzParserNeverPanics`。
- 更新 `.github/workflows/ci.yml`，将源代码 Fuzz 与任意 Token 流 Fuzz 拆为两个独立步骤，均运行 5 秒。
- 提交：`7add93816d00db5555d74916fdd473be71e9d85b`。
- 本次 workflow 变更尚未取得有效 Runner 步骤与日志；不能将 CI 配置存在视为 Fuzz 已运行。

## 2026-12-17 — Parser BOS Fuzz 元数据与引用边界扩展

- 扩展 `FuzzParserArbitraryTokenStreams` 中 BOS payload 生成：TopLevelCount 现在覆盖负数、0、合法边界及超过对象记录数的值。
- 数组引用覆盖自引用、有效子记录、记录表末尾零长度引用和越界引用，使 Fuzz 同时探索递归环、空范围与错误路径。
- 保持 Parser 测试集中于 `parser/parser_test.go`，未新增测试文件，也未改变生产解析行为。
- 提交：`cd2177c56828639f04f32c355e15ede77e79cd7d`。仍未取得 Go Fuzz 实际执行日志。

## 2026-12-17 — 修正 Parser BOS Fuzz 载荷选择器

- 复核发现原 Fuzz 生成器使用当前字节同时决定 Token Kind 与 BOS 载荷，因此 BOS 分支内的对象类型/计数/引用选择器事实上固定，无法达到预期的多形态探索。
- 改为使用后续输入字节独立驱动 BOS 对象类型、TopLevelCount 和数组引用选择；增加有效数组引用种子（BOS 后跟选择值 117），并保留非法元数据种子。
- 变更仅限 `parser/parser_test.go`，没有新增测试文件或生产代码改动。
- 提交：`58ee89ad663533e6d80c9f088ec4acd375825f4f`。CI 尚待取得有效 Runner 执行日志。

## 2026-12-17 — Lexer Fuzz 源区间不变量

- 审计现有 `FuzzLexerNeverPanics`：其种子已独立覆盖 BOS 支持对象类型、共享/循环数组引用及二进制 Token 家族，未发现与 Parser Fuzz 相同的 Token Kind/载荷选择器耦合。
- 在同一 Fuzz target 中增加成功扫描结果不变量：Token 源偏移单调不回退、区间合法且不越过输入长度、行列坐标为正数、EOF 起止偏移均精确等于输入长度。
- 仅修改既有 `lexer/lexer_test.go`，未新增测试文件或改动生产代码。
- 提交：`cf58bad331ce3b93043373498fbd5481425f4756`。尚未取得有效 CI 执行日志。

## 2026-12-17 — Lexer Fuzz 坐标与原文一致性

- 在既有 `FuzzLexerNeverPanics` 中继续增加成功扫描 Token 的坐标单调性检查（行列不倒退）、Token.End 不早于 Token.Start，以及非 EOF Token.Text 必须与原始输入对应字节区间完全一致。
- 这些约束覆盖普通词法 token、转义字符串、换行归一化、二进制 token/载荷等成功扫描路径的共同输出契约；仍集中维护于 `lexer/lexer_test.go`。
- 提交：`04bd868bdd99f2eed67514395a07aa02584452d5`。尚未取得 Go 执行日志和覆盖率数据。

## 2026-12-17 — Parser BOS 共享与循环引用回归

- 在集中测试文件 `parser/parser_test.go` 增加共享子数组与自循环数组的对象图回归：共享记录分别从两个根节点展开，循环边截断为有限的空数组节点。
- 增加嵌套数组深度边界测试，验证恰好达到 maxDepth 可通过、超过限制时报错。
- 本次仅新增测试，不修改生产实现；提交：`4c5e549e6a74c13db8f13ac27c876701e7d1becf`。
- 测试执行与覆盖率待 CI 有效日志确认。

## 2026-12-17 — Parser Token Fuzz 增加 AST 结构不变量

- `FuzzParserArbitraryTokenStreams` 不再只检查解析过程是否 panic；对成功解析结果进一步递归验证 AST：
  - 成功结果必须返回非 nil Program。
  - Atom 节点不得包含子节点，且 Token Kind 必须属于原子类型。
  - Array / Procedure / Dictionary 节点的起始 Token Kind 必须匹配其节点类型。
  - 所有子节点递归满足相同约束。
- 修改仍集中在 `parser/parser_test.go`，不增加测试文件、不改变生产代码。
- 代码提交：`da63cd6fec6c85ecb7e11212db5b0b274fc6d550`。

## 2026-12-17 — 源码 Fuzz 增加混合复合结构与 AST 深度断言

- 为 `FuzzParserNeverPanics` 增加多层数组、过程、字典混合嵌套的确定性种子，确保语法有效的深层复合结构可重复进入 Fuzz corpus。
- 对成功解析结果增加 AST 非 nil、节点类型/起始 Token 类型一致、Atom 无子节点及 AST 深度不超过默认限制（256）的递归断言。
- 变更仅修改 `parser/parser_test.go`，继续集中维护 Parser 测试文件。
- 代码提交：`3c30a52e62d90428a0b7612f1cdd5281f7555089`。CI 执行结果待确认。

## 2026-12-17 — Parser 顶层兄弟复合对象深度预算回归

- 新增 `TestParseSiblingCompositesReuseDepthBudget`，在 maxDepth=1 下连续解析数组、过程、字典、含原子对象的 BOS 以及 Homogeneous Number Array。
- 验证前一个顶层复合对象结束后，深度计数正确恢复，不会错误累积并拒绝后续同级对象。
- 测试集中维护于 `parser/parser_test.go`，未修改生产代码。
- 代码提交：`b07d3fbebd66729aea7c88473a66c8c0f7eaa867`。


## 2026-12-17 — Parser 测试去重审计

- 对照现有测试清单发现 nil receiver、Token 快照复制、成功结果缓存和未知 Token Kind 已有对应测试；撤销本轮重复用例，保持 parser/parser_test.go 紧凑。
- 后续以真实覆盖率报告为依据补齐未命中分支，避免仅增加重复测试数量。
- CI 当前仍未获得 Runner 分配（runner_id=0，steps 为空），没有可信 Go 测试或覆盖率结论。


## 2026-12-17 — CI 覆盖率报告采集前移

- 发现原 workflow 将 Lexer/Parser 覆盖率采集放在 Race、Fuzz、Vet 之后；任一扩展检查失败都会阻断覆盖率步骤，降低定位解析器未覆盖代码的可观测性。
- 将两模块的独立 `go test -coverprofile` 步骤移至基础 `go test ./...` 之后，并分别设置 always/continue-on-error；覆盖率报告与 artifact 上传也改为尽力执行，缺失 profile 时给出 warning。
- 未调整生产解析逻辑、未增加测试文件；Parser/Lexer 测试仍集中在各自主测试文件。
- CI 配置提交：`0d6730cff2e7085787c7645731d09fd3035164ce`。需要后续有效 Runner 证明实际生成 profile；覆盖率数值和 100% 目标仍未验证。


## 2026-12-17 — Parser BOS 数组引用校验去重

- 审查 `binaryObjectNode` 发现 Type 9 的 `BinaryArrayReference` 在对象类型验证阶段已完成类型断言，进入 ArrayNode 物化分支又重复断言一次；后一个失败分支在当前控制流下不可达。
- 改为在首次校验时保存引用，物化阶段复用已验证值，减少重复判断与不可达覆盖率噪声；不改变对错误 payload 的拒绝行为。
- 既有集中测试覆盖 Type 9 错误 payload、负 offset/length、越界范围、空范围、自引用、共享引用和嵌套深度。
- 代码提交：`13555d314b6d80b70f8fb2b74b286d048a8f575f`。当前未获得 Go 实际执行结果，仍不能宣称测试通过或覆盖率达标。


## 2026-12-17 — Lexer 测试去重

- 审计发现 `TestKindString` 与 `TestKindStringNamesEveryTokenKind` 的测试数据和断言完全相同，均覆盖所有已定义 Kind 及 `Kind(255)` 的默认字符串。
- 删除重复的 `TestKindStringNamesEveryTokenKind`，保留 `TestKindString`，减少无增量的测试维护成本，符合测试集中、避免冗余的要求。
- 代码提交：`6f06d27530303b7778f839a594407ffbf5fdde5c`。尚未获得 Runner 实际执行结果。


## 2026-12-17 — Lexer opaque CRLF 跨段回归

- 在 `lexer/lexer_test.go` 中新增 `TestAdvanceOpaquePreservesCRLFAcrossSegments`，验证 `advanceOpaque` 分段消费时 CR/LF 跨段仍计为一个换行，并验证 CR 后接非 LF 时下一字节按新行第 2 列计数。
- 该测试针对 `advanceOpaque` 内 `pendingCR` 的设置与消费路径；与已有 token 边界测试互补，不另建测试文件。
- 提交：`6f0ac0cf47cfbaa9307673b2f8a9dff9462fd6b1`。尚未执行 Go 测试，不能据此声称覆盖率提升已由运行数据确认。


## 2026-12-17 — opaque CRLF 状态矩阵扩展

- 将 opaque 分段测试扩展为 CR/LF、CR/普通字节、CR/CRLF 三组输入，并在每个 segment 后断言 `pendingCR` 的精确状态。
- 此矩阵针对 CR 状态跨 segment 延续、被非 LF 字节打断后重新处理 CR，以及连续换行计数的边界；不改变生产代码。
- 测试仍集中于 `lexer/lexer_test.go`。提交：`1bed9e91cdec276e89395e7d4a9e051d06438cd9`、`8e3824eeb144c968ae96f6941c63e556cdeb67ed`。尚未执行 Go 测试。


## 2026-12-17 — 数值转换范围边界回归

- 新增 `TestParseNumberIntegerRangeAndOverflow`，用表驱动方式覆盖有符号 64 位整数边界、超界十进制整数的 float64 回退、radix 64 位无符号边界与溢出，以及极大十进制数的浮点溢出拒绝。
- 继续将 Lexer 数值测试集中维护在 `lexer/lexer_test.go`，没有创建零散测试文件。
- 提交：`f2a09ce9f6cbdb59cbb2b411532bc6a1a8cea4e1`。尚未执行 Go 测试。


## 2026-12-17 — Parser 复合对象深度计数回归

- 新增直接调用 `parseComposite` / `parseDictionary` 的回归测试，覆盖成功、错配结束符、未闭合 EOF 三种返回路径，确保 defer 清理深度计数。
- 测试集中追加至 `parser/parser_test.go`，未增加分散文件。
- 提交：`eb7eb0ee2a0105ab3ab66adb3c21b357a1d3492a`；未声称测试已运行。


## 2026-12-17 — BOS 引用路径回滚回归

- 新增递归展开失败后的路径清理测试，使用一个有效数组引用指向不支持的对象类型，确保 `binaryObjectNode` 错误返回后不会污染复用的 path map，并保留调用方已有标记。
- 测试追加到 `parser/parser_test.go`；无生产代码变更。
- 提交：`e0ac0fb57848a4235086a31d010c842f89ca706b`；测试未执行。

## 2026-12-17 — Parser CRLF 复合对象源码位置回归

- 在既有 `parser/parser_test.go` 新增 `TestParseCompositeTokenSpansAcrossCRLF`，验证 CRLF 多行输入中数组起始符、literal name 和括号字符串的 Token 原文、字节偏移、起止行列。
- 测试针对 Parser 保留 Lexer Token 源位置的契约，继续集中维护 Parser 单一测试文件，没有新增测试文件或修改生产解析逻辑。
- 提交：`4c15e6a7be78fc9107b6107048ece615ae00e068`；随后修正 literal name 列号预期：`cd7dc020f08454ad73934940a5651d5a95a25f56`。
- 最新 CI Run 571 的 Job 在 Runner 分配前失败（`runner_id=0`、`steps=[]`），本测试尚未获得 Go 工具链执行验证；不能据此报告测试通过或覆盖率提升。

## 2026-12-17 — Parser 保留 Binary Object Sequence 执行属性

- 对照 PLRM 第三版 §3.14.2 审计发现：Lexer 已将 BOS 对象记录的 executable/literal 位保存在 `BinaryObject.Executable`，但 Parser 物化 AST 时，数组对象和字符串对象没有将该属性带入 AST；这会丢失后续执行阶段所需的信息。
- 为 `Node` 增加 `Executable` 元数据：BOS 顶层序列标记为 executable；BOS 数组和字符串按对象记录属性保留；BOS 普通名称仍由 Name/LiteralName token kind 表达；ASCII procedure 标记 executable、ASCII bracket array 保持 literal。
- 在 `parser/parser_test.go` 增加 `TestParseBinaryObjectSequencePreservesExecutableAttributes` 与 `TestParseASCIICompositeExecutableAttributes`，覆盖二进制数组/字符串/名称属性和 ASCII 数组/过程属性。
- 提交：`d7f4f7c650aaf8bdb3c5c0d791d87ce3b5802940`（实现）、`73bd12cfa3fec4aa1022ba4cc8f878ff7e521c36`（回归测试）。Go 测试尚未由有效 Runner 执行验证。

## 2026-12-17 — Encoded System Name 执行属性补齐

- 复查执行属性修复时发现 Binary Token 145/146 的 `EncodedName` 走普通原子节点分支，`EncodedSystemName.Literal` 尚未映射到 AST 的 `Node.Executable`。
- Parser 现按 `Literal` 反向恢复 executable 属性；增加 `TestParseEncodedSystemNamePreservesExecutableAttribute` 覆盖 literal/executable 两种编码名称。
- 提交：`2f40e998c00048ed7301c169c85ca13b5c577e9c`（实现）、`177215050292247480064a65bb7e41afe10bdcc9`（测试）。
- 本轮所有 Parser 测试仍集中于 `parser/parser_test.go`；CI Runner 未实际执行 Go 命令，结果待验证。


## 2026-12-17 — BOS Encoded System Name 执行属性一致性修复

- 复核 binaryObjectNode 后发现：Type 3 对象在未配置 SystemNameResolver 时以 lexer.EncodedSystemName 保存 literal/executable 位，但 Parser 仍从通用 BinaryObject.Executable 字段推导 AST 属性，导致 AST 与 encoded payload 的语义不一致。
- 修复 Parser：当 payload 为 EncodedSystemName 时，以 !Literal 作为 Node.Executable 的权威来源；普通已解析名称仍沿用对象记录属性。
- 在既有 parser/parser_test.go 增加 TestParseBinaryEncodedSystemNameUsesLiteralAttribute，使用互相矛盾的通用标志与 payload 标志，确保不会再次错误依赖通用字段。
- 代码提交：实现 8ab2754d671ec26eae81c63fff1b6715d80c9519；集中测试 afffe18fedf22e3bfd242e77ee05d3b3fa5333bd。
- 两次新触发 CI 均在 Runner 分配前失败（job runner_id=0、steps=[]），没有 Go 命令执行日志。本次修复与测试尚未取得运行验证；不报告为测试通过，也不宣称覆盖率提升。


## 2026-12-17 — Parser Atom Token 矩阵审计

- 在现有 parser/parser_test.go 增加 TestParseAtomKindsAndExecutionAttributes，集中覆盖 parseObject 接受的全部 Atom token 类别，并验证 executable/literal 属性：整数、实数、Name、LiteralName、ImmediatelyEvaluatedName、String、Boolean、EncodedName（literal/executable/非预期 payload）、Null、Mark。
- 增加 TestParseRejectsUnknownTokenKind，验证未知 token kind 的错误消息与源码位置。
- 未新增测试文件，继续按模块集中维护。
- 提交：422d05cd1c7a84d6076a6ac1e9917834d612612a。
- 验证限制：最近多次 Actions job 没有可用 steps/runner 记录，日志下载返回 BlobNotFound；本轮提交后仍需等 CI Runner 实际启动，当前不声称测试通过或覆盖率达标。


## 2026-12-17 — Parser 测试名称冲突复核

- 对 parser/parser_test.go 的全部测试函数名进行静态检查，发现新增加的未知 Token 错误位置测试与既有 TestParseRejectsUnknownTokenKind 重名。
- 已将新增用例重命名为 TestParseRejectsUnknownTokenKindPreservesPosition，避免 Go 测试包因重复函数声明无法编译。
- 复核结果：当前 parser/parser_test.go 共 93 个 Test/Fuzz 函数名，无重复名称。
- 修正提交：5eb2a423380c2484dfc6342148f40eccf360212e。
- 注意：这是基于源码的静态检查，不等同于 go test；GitHub Actions 最新 run 仍在 Runner/Job 执行步骤产生前失败，未提供可用 steps，尚无测试通过或覆盖率报告。


## 2026-12-17 — Parser 复合结构入口防御性校验

- 审计发现 parseComposite 与 parseDictionary 直接索引 p.tokens[p.pos]，其内部调用通常由 parseObject 保证前置条件，但直接调用空 Parser 或错误入口 Token 会发生越界 panic，且入口节点类型不匹配时缺少明确的 SyntaxError。
- 为两个复合结构解析入口增加 nil Parser、空 Token 流、错误 opener 检查；parseComposite 另校验 NodeKind 仅允许 ArrayNode / ProcedureNode。
- 在既有 parser/parser_test.go 新增 TestCompositeParserEntryGuards，覆盖上述 7 种异常入口，不增加测试文件。
- 相关提交：ad2cb8f（入口保护）、58ed009（回归测试）、fcf8d6a 与 1a71972（测试 import / 表格格式整理）。
- 当前只能确认代码与测试用例已写入 main；尚未在可执行 Go 环境运行 gofmt/go test。GitHub Actions 仍未返回可用 job steps，不能声称测试通过或覆盖率提高。


## 2026-12-17 — Parser 复合结构分隔符契约校验

- 延续入口审计，发现 parseComposite 虽校验 NodeKind 与 opener，但没有校验调用方传入的 closing Token 是否与节点类型匹配；内部错误调用可能将不一致的分隔符契约带入解析循环。
- 增加 ArrayNode 必须使用 ArrayEnd、ProcedureNode 必须使用 ProcedureEnd 的入口校验，错误时返回 SyntaxError。
- 在 parser/parser_test.go 的 TestCompositeParserEntryGuards 中增加两个反向错误 closer 场景；仍集中在原测试文件，不新增测试文件。
- 代码提交：2a1906b；回归测试提交：db27503。
- 当前未取得 Go 工具链实际执行结果；GitHub Actions Job 仍未返回可检查的 steps，不能声称测试通过或覆盖率达标。


## 2026-12-17 — Parser 原子对象入口 nil 防护

- 静态审计发现 parseObject 与 parseComposite / parseDictionary 的入口保护不一致：内部直接以 nil receiver 调用 parseObject 会在 current() 处 panic。
- parseObject 现在先检查 nil receiver，并返回统一的 SyntaxError("nil parser")。
- 将 nil receiver 回归断言合并进现有 TestParseObjectWithoutTokens，不新增测试函数或文件，保持模块测试集中。
- 代码提交：388864f；测试提交：f0eb940。
- 当前 GitHub Actions Runner 仍未提供可执行步骤；本轮没有真实 Go 测试与覆盖率结果。


## 2026-12-17 — Parser 内部遍历入口 nil 防护补充

- 延续内部入口一致性审计，发现 parse() 被直接以 nil receiver 调用时仍会在 current() 处 panic，尽管公开 Parse() 已有保护。
- parse() 现在在访问解析状态前检查 nil receiver，并返回 SyntaxError("nil parser")。
- 将回归断言追加到既有 TestParseObjectWithoutTokens，不增加测试函数或文件。
- 代码提交：10483dc；测试提交：977d649。
- GitHub Actions 仍未提供 Runner steps / 可下载日志，本轮无法获得 Go 测试和覆盖率实测结果。


## 2026-12-17 — Lexer 公共入口 nil receiver 防护

- Lexer API 审计发现 Next() 未检查 nil receiver；通过 nil *Lexer 调用 Next() 或 All() 会 panic。
- Next() 现在在访问扫描状态前返回 LexError("nil lexer")；All() 复用 Next() 的统一保护。
- 在现有 lexer/lexer_test.go 中新增单个入口回归测试，同时验证 Next() 与 All()，未新增测试文件。
- 代码提交：e19475d；测试提交：3b0285e。
- 本轮仍未取得 Actions Runner 的实际步骤/日志，Go 测试与覆盖率尚未实测。


## 2026-12-17 — BOS immediately evaluated name 属性语义修正

- 对照 Adobe《PostScript Language Reference》第三版 §3.14.3（Encoded System Names）复核发现：Binary Object Sequence 的 Type 6 immediately evaluated name 不应继承普通 encoded name 的 literal/executable 属性；规范明确该属性对 Type 6 的最终结果没有影响。
- 修复 `parser.binaryObjectNode`：仅 BOS Type 3 普通名称从 `EncodedSystemName.Literal` 推导 `Node.Executable`；Type 6 始终不将该位映射为节点执行属性，同时保留 `ImmediatelyEvaluatedName` token 和索引 payload。
- 扩展既有 `TestParseBinaryEncodedSystemNameUsesLiteralAttribute`，在同一测试中覆盖 Type 3 两种属性，以及 Type 6 两种互相矛盾的通用执行标志/编码属性；没有新增测试函数或测试文件。
- 实现提交：`418430b6c8a123168380a9755ad60565ccb189d4`；测试提交：`cdbe3124343b20305c61a42959e3d0c739d2490b`。
- 验证限制：GitHub Actions 最近 Job 在 Runner 分配前失败（`runner_id=0`、`steps=[]`）；本次 Go 测试、race、vet 和覆盖率尚未实际执行。不得将测试用例已提交等同于测试通过。


## 2026-12-17 — BOS Type 6 Lexer 属性回归

- 在现有 `lexer/lexer_test.go` 集中增加 `TestLexBOSImmediatelyEvaluatedSystemNameIgnoresAttribute`。
- 覆盖 Type 6 系统名称索引在 executable 标志为 0/1 时的两条路径：不配置系统名称解析器时均保留相同索引且不产生 literal 属性；配置解析器时均解析为相同名称。
- 不新增测试文件；测试尚待可用 Runner 执行。
- 测试提交：`c669e782517764c57930da9d4929c64bc92b9ca0`。

## 2026-12-17 — BOS Type 6 Parser 集成回归

- 补充 Parser 集成回归：系统名称解析器将 Type 6 索引解析为普通名称后，AST 仍保留 `ImmediatelyEvaluatedName`，且节点不得变为 executable；测试沿用 `parser/parser_test.go` 的既有用例 `TestParseResolvedBinaryObjectSequenceNames`。提交：`38e1a98e395ffb153ed83c4ba8897d268f54f509`。

## 2026-12-17 — BOS 普通名称属性矩阵补充

- 扩展既有 `TestParseBinaryObjectSequencePreservesNameExecutionAttributes`：增加 Type 3 literal 普通名称，以及 executable 位为 1 的 Type 6 普通字符串名称；验证 Type 3 保留属性、Type 6 AST 始终为 `ImmediatelyEvaluatedName` 且不继承 executable 位。测试仍集中在 `parser/parser_test.go`。提交：`c20f1dfab4d07d42b2847371b1db300f1d62af8b`。


## 2026-12-17 — BOS 系统名称索引边界
- 扩展系统名称 resolver 边界测试：对 BOS Type 3 与 Type 6 分别传入最大 `uint32` 索引（`0xffffffff`），验证 resolver 收到的索引不发生截断/符号转换，且可正常解析。测试合并在既有 `lexer/lexer_test.go`。提交：`3c77b8ab9e7b2b43cf292a0ce557e39cd36cb23c`。


## 2026-12-17 — BOS 共享数据区重叠覆盖
- 新增 `TestLexBinaryObjectSequenceOverlappingStringAndNameStorageAcrossEncodings`：在 BOS Type 5 字符串与 Type 3 名称之间构造合法的部分重叠数据区（字符串 `abcd`、名称引用后缀 `cd`），覆盖 128/129/130/131 四种 BOS token 编码，并验证解码值、token 类型和总长度。测试继续归并在 `lexer/lexer_test.go`。提交：`a175165287a74d9bcaa14b0e0738025382decb0d`。


## 2026-12-17 — BOS 非单调数据偏移审计
- 新增 `TestLexBinaryObjectSequenceFindsEarliestSharedDataOffset`：验证对象记录按非单调顺序引用字符串数据区时，解码器仍以最早偏移确定记录区边界；覆盖四种 BOS 编码。测试数据采用第一条记录指向后段、第二条记录回指数据区起点的布局，验证记录计数与两个引用值。测试集中维护在 `lexer/lexer_test.go`。提交：`d6d6b575d7e2738e4e7d0adc7569421f6829cf09`。


## 2026-12-17 — BOS 字符串子区间共享
- 新增 `TestLexBinaryObjectSequenceSharedStringStorageWithDifferentLengths`：验证两个 Type 5 字符串可引用同一数据区中的不同长度重叠子区间（`abcd` 与 `cd`），并覆盖四种 BOS token 编码。测试归并于 `lexer/lexer_test.go`。提交：`f00bc025d3f815700368d97ba46d7c34b4cc7169`。


## 2026-12-17 — BOS 字符串序列末尾边界
- 新增 `TestLexBinaryObjectSequenceStringEndingAtSequenceBoundary`：验证 Type 5 字符串从对象记录区之后开始，并且最后一个字节恰好是 BOS 序列最后一个字节时可被完整解码；覆盖 128/129/130/131 四种编码。测试集中维护于 `lexer/lexer_test.go`。提交：`a9d3b06598fb6e8fd118d7d2818246b11dde3045`。


## 2026-12-17 — Form Feed 与 PostScript 注释边界
- 修复注释终止规则：Form Feed（FF，`\\f`）仍是 PostScript 空白，但不终止 `%` 注释；注释仅在 CR、LF 或 CRLF 结束。新增 `TestLexFormFeedDoesNotTerminateComment`，同时验证 FF 在注释外仍可分隔 token。实现提交 `e0065e9f7dad6d518701534248561647c9f476a6`，回归测试提交 `713c4295e6021235dc1fbc2f63a6708765ad955b`。


## 2026-12-17 — Parser 内部入口与位置辅助函数回归

- 新增 `TestParserInternalBoundaryHelpers`，集中验证 nil Parser 直接调用内部 `parse`、`parseObject` 的错误契约；验证 `current()` 在空流与有效 token 的行为；验证 `endPosition()` 对空流、当前 token 和流结束位置的处理。
- 测试沿用 `parser/parser_test.go`，没有拆分测试文件。功能测试提交：`251082ef3194c2e8928dbba5c667b037e4192ff4`；排版整理提交：`8b644123e4bb738c5266a76a131be147da265649`。
- Run 704 重跑后仍在 Runner/steps 创建前失败（runner ID=0、steps 为空、无可下载日志）；因此本轮没有 go test 或覆盖率执行证据。下一步优先恢复 CI Runner 可观测性，再按实际 cover profile 补齐遗漏语句。


## 2026-12-17 — 修正 BOS 名称属性矩阵测试断言

- 审查 `TestParseBinaryObjectSequencePreservesNameExecutionAttributes` 时发现：测试输入的 `TopLevelCount` 为 6，期望矩阵有 6 个元素，循环也访问 6 个子节点，但 AST 子节点数量断言错误写成 4，导致测试会在矩阵逐项断言前失败。
- 已将子节点数量断言修正为 6；未修改 Parser 生产逻辑，测试仍集中在 `parser/parser_test.go`。
- 提交：`302230d306faabb70600c6b7183a7b79ddeb569c`。
- 尚未取得 Go 工具链实际执行结果；GitHub Actions Runner 近期在分配/创建 steps 前失败，不能宣称本测试或全量测试已通过。


## 2026-12-17 — Lexer / Parser 覆盖率攻坚状态复核（Run 716）

- 核对最新 main HEAD `93d0a4737df7671939c88c402ed923b5acc4822e` 的 Go CI：Run 716（`50002624357`）失败；Job `test` 返回 `runner_id=0`、`steps=null`、`logs_url=null`，没有任何可核验的测试步骤或日志。
- CI workflow 已配置 gofmt 检查、全量测试、Lexer/Parser 独立 cover profile、race、三组 fuzz 与 vet；但 Runner 未启动，不能将 workflow 失败归因为源码问题，也不能声称任何检查已通过。
- 复核 Parser 解析入口和 BOS 物化测试组织，维持 `parser/parser_test.go` 单文件集中；Lexer 对应测试维持 `lexer/lexer_test.go`，不新增零散测试文件。
- 当前没有覆盖率 profile，因此本轮不以静态推断补写生产逻辑或报告百分比。恢复 Runner 后，第一优先级是运行 `go test ./...` 与两个独立 cover profile，再按未覆盖语句补测至 100%。


## 2026-12-17 — Runner Smoke Test 自动触发修正

- 审计 `.github/workflows/runner-diagnostic.yml` 时发现其触发器实际只有 `workflow_dispatch`，与历史记录所述的 main push 自动诊断不符。
- 已补充 main push 触发，继续保留 workflow_dispatch。Smoke Test 保持最小化，以区分 Hosted Runner 启动故障与项目 Go workflow 配置问题。
- 提交：`9362f7164e51d0ad4f5f05409d0f16b03e289115`。提交后即时查询尚无关联 run；待后续检查实际 Runner 执行状态。


## 2026-12-17 — Parser nil BOS 序列防御分支补测

- 复核 `binaryObjectNode` 的错误路径后，发现 nil sequence 入口尚缺少直接回归用例；在既有 `TestBinaryObjectNodeErrorsPreserveSourcePosition` 表中增加 `nil-sequence` 场景，校验 `*SyntaxError` 与源位置保持。
- 继续复用 `parser/parser_test.go`，不拆分测试文件；未修改生产解析逻辑。
- 测试提交：`dd0772cea95685a4fbc7459e4354c5445aefa3f4`。
- 最近 Go CI Run 749 的 Job 未分配可执行 Runner（`steps=null`、`logs_url=null`），本次测试尚无实际执行结果；覆盖率未测量，100% 目标仍未验证。


## 2026-12-17 — Lexer / Parser 全量分支复核与 CI Run 752 复查

- 再次交叉检查 Lexer、Parser 生产代码和集中测试文件，逐类核对 token 分派、复合结构边界、EOF、深度、BOS 记录类型与引用、数字/名称/字符串编码及二进制数据边界。已有测试覆盖面广，但没有实际 coverprofile，不能把静态测试清单等同于 100% 语句覆盖率。
- 本轮未发现可凭静态证据确认的生产逻辑缺陷，因此不做无依据的代码改动，也不增加重复用例。
- 复查 Go CI Run 752（`50006263337`）与 Runner Diagnostic Run 40（`50006263286`）：两个 Job 均在 step 初始化前失败，`steps=null`、`logs_url=null`，无可下载测试日志、无覆盖率结果。
- 当前阻塞仍是 GitHub Actions Runner 启动/分配；本轮没有实际执行 `gofmt`、`go test ./...`、race、fuzz、vet 或 cover。100% 语句覆盖率目标保持未验证。


## 2026-12-17 — Go CI Run 754 与本地执行环境复核

- 对最新 `main` 提交触发的 Go CI Run 754、Runner Diagnostic Run 42 进行复核：两个 Job 均未生成 steps 或日志链接，无法证明任何 Go 测试实际执行。
- 尝试本地浅克隆仓库以绕过 Actions Runner，但当前容器 DNS 无法解析 `github.com`，克隆失败；因此没有执行 `go test ./...`。
- 静态复核 Lexer 的词法入口、数字语法、字符串与编码扫描、二进制 Token/BOS 解码及其集中式测试。没有 coverprofile 时不把静态检查当作覆盖率证据，也不猜测补写测试或改动解析逻辑。
- 下一步仍以恢复可执行环境为先，随后采集 Lexer/Parser 分开的 coverprofile，按真实未覆盖语句补测。


## 2026-12-17 — 重试 GitHub Actions 失败 Job（Run 756 / 44）

- 检查 `.github/workflows/ci.yml`，确认已覆盖 gofmt、全量 Go tests、Lexer/Parser 独立语句覆盖率、覆盖率 Artifact、race、Lexer/Parser fuzz 和 vet；未发现遗漏验证步骤。
- 对 Go CI Run 754 与 Runner Diagnostic Run 42 执行 failed-job rerun。重试产生 Run 756（Go CI）和 Run 44（Runner Diagnostic），但两个 Job 仍在执行步骤初始化前失败，`steps=null`、`logs_url=null`。
- 本轮没有获得可用 Go 测试结果或覆盖率数据，也没有修改生产源码。当前阻塞已进一步确认在 Runner 执行启动阶段，而不是某个已运行的 Go 测试断言。
- 后续优先恢复 Actions Runner 或可联网的本地 Go 执行环境，再以实际 coverprofile 驱动补测。


## 2026-12-17 — Runner 初始化失败的进一步证据（Run 758 / 46）

- 读取 Run 758 的原始 Job API：`runner_id=0`、`runner_name` 为空、`steps=[]`，Job 仅持续约 2 秒即结束；Runner Diagnostic Run 46 也没有任何执行步骤。
- Run 758 没有生成 Artifact，Lexer/Parser 覆盖率文件未产生。可用读取接口未能获取 Check Run 的 annotation 内容。
- 当前阻塞可明确定位为 GitHub Actions Job 在 Runner 分配/启动前失败，而非 Go 源码测试断言失败。没有据此修改生产代码。


## 2026-12-17 — Runner 标签隔离实验（Run 761 / Diagnostic Run 49）

- 为排除 `ubuntu-24.04` 标签特异性问题，仅将独立 Runner Diagnostic 工作流的 `runs-on` 改为 `ubuntu-latest`；正式 Go CI 仍保持 `ubuntu-24.04`，未改变项目测试环境。实验提交：`ab05ab59d342f8684f82c35d5af9bd2c4433c8d8`。
- Diagnostic Run 49（`50007145477`）最终 failure；原始 Job API 显示 `runner_id=0`、`runner_name` 为空、`steps=[]`，约 19 秒后结束。Go CI Run 761（`50007145633`）同样 failure，Job `runner_id=0`、`steps=[]`，约 2 秒结束。
- 两种 Runner 标签下的独立 smoke test 与 Go CI 均未分配 Runner，标签差异未能解决故障；失败仍发生在 Runner 分配/启动步骤之前。Job 日志下载接口返回 BlobNotFound，未产生可用执行日志或覆盖率 Artifact。
- 本轮未执行 Go 测试、race、fuzz、vet 或覆盖率采集；Lexer / Parser 100% 语句覆盖率仍未验证。下一步检查仓库/账户 Actions Hosted Runner 可用性、额度与策略设置，或恢复可联网的本地 Go 执行环境，再继续覆盖率攻坚。


## 2026-12-17 — Runner 标签实验后续推送复核（Run 763 / Diagnostic Run 763）

- 复核 `main` 最新开发记录提交触发的 Go CI Run `50007335257` 与 Runner Diagnostic Run `50007335237`。Go CI Job `154147973183` 和诊断 Job `154147973265` 均 failure；原始 Job API 仍显示 `runner_id=0`、`runner_name` 为空、`steps=[]`，没有执行步骤。
- 诊断工作流已使用 `ubuntu-latest`，正式 Go CI 使用 `ubuntu-24.04`；两者在相同推送下仍同时无法分配 Runner。故可排除单一 Runner 标签导致的故障，但无法仅凭当前接口确定账户额度、组织策略或 GitHub Hosted Runner 服务端哪一项具体原因。
- 尝试读取仓库 Actions permissions / runners 管理 API，当前 GitHub 连接不允许访问这些管理端点；无法代替仓库管理员查看或更改账户/仓库设置。
- 当前 `main` 生产源码没有新增修改。本轮仍未执行 gofmt、`go test ./...`、race、fuzz、vet，也未生成 Lexer/Parser coverprofile。100% 语句覆盖率未验证。
- 后续应由仓库管理员在 GitHub Settings → Actions 检查 Actions 权限、Runner 可用性与账户使用限制；一旦 Runner 恢复，先获取完整测试日志和 `lexer.cover` / `parser.cover`，再按真实未覆盖语句补测。


## 2026-12-17 — Windows Hosted Runner 交叉验证（Diagnostic Run 764）

- 将独立诊断工作流 `.github/workflows/runner-diagnostic.yml` 的 Runner 标签从 `ubuntu-latest` 改为 `windows-latest`，并将 smoke step 改为 PowerShell，仅输出 Runner OS、架构与 UTC 时间；正式 Go CI `.github/workflows/ci.yml` 未改变，仍使用 `ubuntu-24.04`。
- 诊断提交：`ec338d6afc49fed0d78fad5e951564f217d06f48`。Windows Diagnostic Run `50007635697`，Job `154148968992` 最终 failure；原始 Job API 显示 `runner_id=0`、`runner_name` 为空、`steps=[]`，没有进入 PowerShell step。
- 结合此前 `ubuntu-24.04`、`ubuntu-latest` 两种 Linux 标签下的失败，当前已观察到 Linux 与 Windows Hosted Runner 都未能分配。证据进一步指向仓库/账户级 Hosted Runner 调度或策略问题，而非 Go 版本、项目测试或某个 Linux 镜像标签；仍不能仅凭当前数据断言具体账户额度或策略原因。
- 本轮没有执行 Go 测试、race、fuzz、vet 或覆盖率采集；Lexer/Parser 100% 语句覆盖率仍未验证。下一步需由仓库管理员检查 Actions 账单/使用限制、组织与仓库 Actions policy、GitHub Status，并确认是否允许 GitHub-hosted runners。


## 2026-12-17 — Hosted Runner 故障复跑与官方状态核对

- 对 Go CI Run `50007689562` 执行 failed-job rerun（attempt 2），重试后仍失败。新 Job `154149466665` 的原始 API 数据仍为 `runner_id=0`、`runner_name` 为空、`steps=[]`，确认没有启动 Go CI 测试步骤。
- 同日 Runner Diagnostic Run `50007690154` 也失败，Job `154149152693` 同样没有 Runner 和步骤。此前 Linux（`ubuntu-24.04`、`ubuntu-latest`）与 Windows（`windows-latest`）标签交叉测试均未分配成功。
- 核对 GitHub 官方状态页：截至本次检查，GitHub.com 显示 All Systems Operational，Actions 标记 Operational，12 月 17 日没有公开事件记录。官方状态正常不排除单账户/仓库级策略、额度、区域或未公开的局部 Runner 容量问题；当前证据不足以断言根因。
- 公开社区中有 12 月 17 日 Hosted Runner 长时间无法启动的用户报告，但仅作为旁证，不作为本仓库根因证明。
- 本轮未执行 Go 源码测试、Race、Fuzz、Vet，也没有生成 Lexer/Parser coverprofile。解析覆盖率仍无可验证数据。
- 下一步优先由仓库所有者检查 Actions 账单与额度、组织/仓库 Actions 策略、Runner group 可用范围，并向 GitHub Support 提供 Run `50007689562` / Job `154149466665` 与 Diagnostic Run `50007690154` / Job `154149152693`，要求核查 Runner assignment failure。不要继续通过无差别更换标签或堆叠测试来掩盖基础设施阻塞。


## 2026-12-17 — Go CI Run 770 第二次尝试复核

- 对 Go CI Run 770（`50007836038`）执行 failed-job rerun，GitHub 接受重试并生成 attempt 2。
- attempt 2 的 Job `154150115289` 于启动后约 3 秒失败；原始 Job API 仍为 `runner_id=0`、`runner_name` 为空、`steps=[]`。因此本次重试仍未分配 Runner，也没有执行 gofmt、`go test ./...`、race、fuzz、vet 或覆盖率采集。
- 当前没有新的 coverprofile，不能据此补写“覆盖率缺口”测试，也不能宣称 Lexer/Parser 达到 100%。生产解析器保持不变，避免在没有测试反馈时引入未经验证的语法行为修改。
- 下一步需要仓库所有者检查 GitHub Actions 的 Hosted Runner 使用限制、仓库/组织策略和 Runner group；获得可执行环境后，第一时间运行全量测试并生成 Lexer、Parser 独立覆盖率报告。


## 2026-12-17 — Linux 与 Windows Runner 同时未分配的复核

- 最新提交 `5bba3358b5c4dcc611c0ccae68e7c6c60f500a9e` 同时触发 Go CI Run `50008139950` 和 Runner Diagnostic Run `50008140008`。
- Linux Go CI Job `154150665131`（`ubuntu-24.04`）与 Windows 诊断 Job `154150666151`（`windows-latest`）均在约 2 秒内失败；两者均为 `runner_id=0`、空 `runner_name`、`steps=[]`。
- 两种不同 Hosted Runner 标签在同一提交上同时失败，进一步排除单一操作系统镜像标签是充分解释；但不能据此断言额度或策略的具体根因。
- 仍未执行任何 Go 测试或覆盖率采集。本轮不改解析器实现，不增加未经覆盖率证据指导的重复用例。
- 仓库管理员应优先检查账户/组织 Actions 使用限制、仓库 Actions policy、Runner group 授权，并向 GitHub Support 提供上述两个 Run/Job ID。


## 2026-12-17 — Parser 覆盖率攻坚复核（main HEAD 00f1b77）

- 本轮确认工作分支为 `main`，HEAD 为 `00f1b77a76d9f2a15af071560c1bc1cad64b486e`；Parser 测试仍集中在 `parser/parser_test.go`，Lexer 测试仍集中在 `lexer/lexer_test.go`，没有新增零散测试文件。
- 对 `parser/parser.go` 的入口、Token 分派、复合结构/字典、深度限制、EOF/源位置、BOS 对象物化及数组引用递归/边界等分支进行静态复核；现有集中测试已覆盖大量防御分支。本轮没有发现可证明的解析语义缺陷，因此不做猜测性生产代码修改，也不重复堆叠等价测试。
- 最新 Go CI Run 772（`50008368220`）与 Runner Smoke Run 60（`50008368059`）均失败。对应 Job `154151406712` 与 `154151406189` 均为 `runner_id=0`、`runner_name=""`、`steps=[]`，从启动到失败约 2 秒；没有进入 checkout、gofmt、`go test ./...` 或覆盖率采集步骤。
- 因此本轮没有可用的 Go 测试结果，也没有 `lexer.cover` / `parser.cover`。Lexer / Parser 100% 语句覆盖率仍是明确目标，但当前数值未验证；不能把静态分支审查或 CI Runner 初始化失败写成测试通过。
- 下一步优先恢复 GitHub Actions Runner 或可联网 Go 执行环境，运行完整测试并生成独立 coverprofile；再根据真实未覆盖语句补测。测试仍按模块集中维护，避免拆分出大量小文件。


## 2026-12-17 — 最新 main 提交的 CI 与本地执行通道复核（HEAD 7607d2a）

- 最新 `main` HEAD 为 `7607d2ac791539c3f84b7046a2540a7fd6c83ebb`。该提交仅更新开发记录，没有改动 Lexer/Parser 生产代码或测试文件。
- 对该 HEAD 自动触发的 Go CI Run 774（`50009187431`）和 Runner Diagnostic Run 62（`50009187518`）复核：Go CI Job `154154144434`、诊断 Job `154154144177` 均为 `runner_id=0`、空 runner_name、`steps=[]`，约 2 秒结束；仍未分配 Runner。
- 再尝试从执行容器浅克隆仓库以运行本地 Go 测试，失败原因为 DNS 无法解析 `github.com`。因此当前既没有 GitHub Runner 执行通道，也没有本地网络克隆通道。
- 静态审查 Parser 94 个测试函数及实现入口，现有用例已覆盖多类解析错误、复合结构、BOS 对象与数组引用边界。没有 coverprofile 时，无法证明具体剩余未覆盖语句；本轮不增加推测性测试、不修改解析语义。
- Lexer / Parser 100% 语句覆盖率仍未验证。解除阻塞后应首先运行 `go test ./...`、分别生成 `lexer.cover` 与 `parser.cover`，再按报告精确补齐；测试继续集中在各自模块现有测试文件。


## 2026-12-17 — Go CI 774 重试结果

- 对 Go CI Run `50009187431` 执行了一次 GitHub Actions failed-jobs 重试（run_attempt 2）。重试后的 Job `154155580444` 再次在约 2 秒内结束，`runner_id=0`、`runner_name=""`、`steps=[]`，结论仍为 failure。
- 重试没有进入 checkout、setup-go 或任何 Go 命令；因此它没有产生新的测试、覆盖率、race、fuzz 或 vet 结果。
- 本轮不提交未经执行验证的解析器/测试改动。持续阻塞的证据已从单次失败扩展为多次自动运行及一次手动重试均未分配 Runner。


## 2026-12-17 — BOS Parser 分支测试补充（main）

- 在现有 `parser/parser_test.go` 中集中新增 `TestBinaryObjectNodeRecordValidation` 与 `TestBinaryObjectNodeArrayGraphBoundaries`，没有创建新的测试文件。
- 新用例覆盖二进制对象记录的 Null / Integer / Real / Name / Boolean / String / ImmediatelyEvaluatedName / Mark 类型分派、错误 payload、未知类型、数组引用负偏移/负长度/越界、递归环及深度边界。
- 提交：`78d581f`（新增测试）；随后提交 `e5b3102` 修正负索引测试 fixture。
- 本次 Go CI Run `50010450662`（Go CI）与 Run `50010450649`（Runner Diagnostic）均失败；Job `154158508433` 与 `154158508137` 的步骤列表均为空。未进入 Go 命令执行阶段，不能据此确认新增测试通过。
- Lexer / Parser 100% 语句覆盖率仍未验证。后续必须先恢复 Runner 或本地 Go 执行环境，再运行 `gofmt`、`go test ./...`、独立 Lexer / Parser coverprofile；根据真实未覆盖行继续补齐。
- 约束继续保持：在 `main` 开发；同模块测试集中维护；不通过堆积测试文件制造表面覆盖率。


## 2026-12-17 — Parser 测试去重与覆盖审计（main）

- 重新按 Parser 实现入口与 94 个测试函数逐项审计，发现上一轮追加的 BOS 对象分派、数组引用边界用例与既有测试（包括 `TestParseBinaryObjectSequenceMaterializesEverySupportedObjectKind`、`TestBinaryObjectNodeRejectsInvalidPayloadShapes`、`TestBinaryObjectNodeSharedAndCyclicReferences` 等）存在明显重复。
- 已从 `parser/parser_test.go` 删除重复追加的两组测试，保留既有更完整的集中测试集；没有拆分测试文件，也没有修改解析器生产逻辑。删除提交：`10b6c44`。
- 本次提交触发 Go CI Run `50010760721`（Run 783）和 Runner Diagnostic Run `50010760691`（Run 71）；Job `154159544766` 与 `154159544478` 均失败，未获得可用步骤记录，继续表现为 Runner 初始化/分配阻塞。
- Parser 当前测试函数数仍为 94。静态审计不等于覆盖率证明；当前仍没有有效 Go 测试结果或 Parser coverprofile。下一步必须先恢复执行通道，再以真实 coverprofile 精确定位未覆盖语句，避免继续添加重复测试。


## 2026-12-17 — Go CI 单 Job 重试复核

- 对最新 Go CI Run `50011087351` 的测试 Job `154160627815` 发起单 Job 重试；GitHub 接受重试请求，但新 Job `154161405039` 很快再次失败。
- 新 Job 的步骤列表仍为 `steps=[]`，日志归档返回 BlobNotFound；未进入 checkout、setup-go、gofmt、go test 或 coverage 命令。
- 本次重试没有产生新的测试结果或覆盖率数据。该结果进一步确认当前失败发生在 Runner 启动/分配之前，而不是 Go 代码测试失败。
- 目前不继续反复重试或堆积未经执行的测试。需要先恢复仓库的 GitHub-hosted runner 使用权限/额度或提供可联网 Go 执行环境。


## 2026-12-17 — 双平台 Runner 启动故障复核（main）

- 当前复核基准提交：`0b0265c81fe609b5f6e595be0df0e728cdae62bf`。
- 同一提交触发的 Go CI Run `50011386721`（`ubuntu-24.04`）和 Runner Diagnostic Run `50011386716`（`windows-latest`）均失败；对应 Job `154161627067`、`154161627423` 的步骤列表均为空。
- 两个不同宿主系统均未进入第一步执行，进一步排除单一 OS 镜像或 Go 工具链步骤导致失败的可能；现有证据仍不足以断言具体账户配额原因，需由仓库/组织管理员检查 Actions 使用额度、策略及托管 Runner 可用性。
- 本次没有改动解析器实现或测试文件。没有可运行的 Job、源码执行环境或有效 coverprofile，因此不报告测试通过或覆盖率数值。
- 恢复执行通道后的验收顺序保持不变：格式检查、`go test ./...`、Lexer 与 Parser 独立 coverprofile、按未覆盖语句补测，之后再执行 race、fuzz 与 vet。


## 2026-12-17 — Actions 历史运行批量统计

- 查询仓库 Actions Runs API 的全部 9 页（共 868 条运行记录，时间范围约为 2026-12-17 03:23–08:35 UTC）：868 条均为 `failure`，成功数为 0。
- 抽查较早、居中和最新的 Go CI Job（`154017078206`、`154020415986`、`154162076245`），均没有可用步骤记录；与此前 Ubuntu / Windows 双平台空步骤现象一致。
- 这说明故障并非最近一两个提交偶发引起，已持续覆盖本日所查的全部 868 次 Actions 运行。API 记录只能证明工作流失败与缺少步骤信息，不能单凭此断言是额度耗尽；账户/组织策略与托管 Runner 服务仍需管理员侧确认。
- 未改动 Lexer / Parser 生产代码及测试文件。继续避免在无法执行的情况下猜测覆盖率或增加重复用例。


## 2026-12-17 — Lexer / Parser 第二轮静态边界审查（main）

本轮重新从生产代码逐项核对关键解析路径，并与集中测试名称及语法矩阵交叉检查：

- Lexer：复核 `Next` 分派、普通词/名称边界、`#xx` 名称解码、括号字符串嵌套与转义、CR/LF/CRLF 归一化、十六进制字符串、ASCII85、注释终止符、PostScript 空白集合、实数语法及 radix 数值边界。
- Binary Lexer：复核 128–131 BOS 分派、132–146 与 149 二进制 token 处理、二进制负载隔离、system-name resolver 路径及 native-endian 分支。
- Parser：复核顶层 EOF 约束、复合结构闭合符、字典操作数序列保留、深度限制、BOS 对象类型校验、数组引用范围和递归环处理。
- 将以上实现入口与 `lexer/lexer_test.go` 的 131 个测试函数、`parser/parser_test.go` 的 94 个测试函数以及 `docs/SYNTAX_SUPPORT.md` 对照。没有发现足以在缺少执行验证时安全修改的明确生产代码缺陷；本轮不增加重复测试，也不做猜测性重构。
- 该审查仅为静态审查，不代表完整 PLRM 规范符合性，也不能替代语句覆盖率。Lexer / Parser 100% 覆盖率仍未验收。

执行通道复核：
- 最新 Go CI Run `50011736727` 的 Job `154162784899` 与 Runner Diagnostic Run `50011736729` 的 Job `154162784848` 均失败，API 返回的 steps 为 null；没有证据表明任何 Go 命令已执行。
- 仍不通过无证据的重复重试来制造进度。恢复 Go runner 或提供可执行环境后，按独立 coverprofile 流程定位未覆盖语句。


## 2026-12-17 — Binary 编码与 Parser AST 边界复核（main）

- 当前 main HEAD（审查开始时）为 `76133efc9096957ed629eb1c396bc44ab0f542f3`；Lexer/Parser 集中测试文件未变化，分别为 131 / 94 个测试函数。
- 复核 `lexer/binary.go` 的 Binary Token 132–149：整数符号扩展、fixed-point scale 选择、IEEE/native real 分支、boolean 负载、短/长字符串长度、system-name resolver、homogeneous-array representation 与 payload 截断边界。
- 复核 BOS 128–131：normal/extended header、token byte order、top-level count、8-byte record 扫描、tag/unused byte、各 object type 负载、name/string 数据区最早偏移、数组引用范围及零长度字段处理。
- 复核 Parser 对 BOS 与 homogeneous number array 的 AST 构造：复合深度检查、整数/实数元素类型保留、BOS 数组引用递归路径和引用边界。
- 本轮未发现新的、能仅凭静态证据确认的生产代码缺陷；不做推测性修改，也不增加与现有用例等价的测试。当前 SYNTAX_SUPPORT 中仍明确列出 Appendix F 内置 system-name table、147/148 扩展及完整混合编码样本等未完成项，因此不能将现有实现称为完整 PostScript 语言覆盖。
- 最新 Go CI Run `50012105582` Job `154164030079` 与 Runner Diagnostic Run `50012105911` 均失败，Job API 的 runner/steps 信息没有可执行步骤；日志请求返回 BlobNotFound。Go 1.23.2 容器没有仓库工作副本，且此前 GitHub DNS 访问失败，因此本轮仍未运行 gofmt、go test、race、fuzz、vet 或 coverage。
- 结论：本轮是静态边界复核，不是测试验收；Lexer/Parser 100% 语句覆盖率仍未测量。解除 Runner/仓库访问阻塞后，必须先取得独立 coverprofile，再按实际未覆盖语句推进。


## 2026-12-17 — Appendix F 标准系统名称表接入

- 新增 `lexer/system_names.go`，实现可选的 `PLRMSystemNameTable` resolver，按 Adobe *PostScript Language Reference*, Third Edition, Appendix F 提供的索引映射解析标准系统名称。
- 精确覆盖 Appendix F 的两个已分配区间：0–225（226 项）与 256–480（225 项）；226–255 为原表未分配区间，resolver 对其返回 `ok=false`。保留索引 48/49 均映射到 `cvs` 的规范表项，不擅自去重。
- 不改变 `New` 的默认行为：默认仍保留未解析的 `EncodedSystemName`；需要扫描期替换时，调用方显式传入 `PLRMSystemNameTable{}` 或自定义 resolver。这样既提供标准表，也保留嵌入式解释器覆盖名称环境的能力。
- Lexer 集中测试新增索引边界、未分配索引、重复名称、145/146 literal/executable token、BOS type 3/6 系统名称解析用例。Lexer 测试函数现为 134 个，仍集中于 `lexer/lexer_test.go`。
- 代码/测试已提交，但 GitHub Actions 最新运行尚未提供可验证结果；当前没有本地仓库副本，因此尚未执行 gofmt、go test 或 coverage。不能将新增测试标记为通过，也不能宣称解析覆盖率达标。
- 规范依据：Adobe PLRM 第三版 Appendix F（索引 0–480，含 226–255 空缺）及 §3.14.3（扫描时名称替换、未定义索引错误、literal/executable 属性）。详见项目语法支持矩阵。


- Appendix F resolver 提交后的 Go CI Run `50012677453` 与 Runner Diagnostic Run `50012677383` 均已结束为 failure；Job `154165966472` / `154165966442` 仍返回 `steps=null`，没有 Go 测试执行证据。新增系统名称测试目前仍未运行。


## 2026-12-17 — Parser 覆盖率审计续记（main HEAD 673d960）

- 静态复核当前 Parser 主实现及集中测试：`parser/parser_test.go` 保持单文件组织，当前包含 94 个测试函数；Lexer 测试继续集中于 `lexer/lexer_test.go`。复核范围包括 token 分类、复合对象/字典、深度边界、BOS payload 校验、数组引用图、错误位置和 Parser 缓存并发路径。
- 最新 Go CI Run 803（`50014252561`）对应 Job `154171285529`；Job API 返回 `runner_id=0`、空 runner_name、`steps=[]`。Runner Diagnostic Run 91（`50014252473`）也失败。没有进入 checkout、setup-go 或测试步骤的证据。
- 当前没有有效 `lexer.cover` / `parser.cover`，本地环境也没有该仓库源码工作副本可供真实运行。因而不推算覆盖率，不把静态审查当作测试通过，不为追求数字而堆叠等价用例。
- 本轮仅更新开发状态记录，没有改动 Lexer / Parser 生产代码或测试代码。后续必须先恢复 Runner 或可访问仓库的 Go 执行环境，再用独立 coverprofile 精确定位未覆盖语句，目标仍为 Lexer 与 Parser 各自 100% 语句覆盖。


## 2026-12-17 — 最新 Lexer / Parser 测试盘点

- 重新统计仓库当前测试文件：`lexer/lexer_test.go` 含 135 个测试/模糊测试函数，`parser/parser_test.go` 含 96 个；此前状态中记录的 Parser 94 个函数已过时。两模块测试仍分别集中在单文件中。
- 最新 Go CI Run 806（`50014524476`）Job `154172190582` 与 Runner Diagnostic Run 94（`50014524538`）Job `154172191319` 均未提供执行步骤（`steps=null`）。再次尝试从执行容器访问 GitHub，DNS 仍无法解析 `github.com`。
- 本轮完成 Lexer 主扫描与 BOS 解码路径、Parser 测试组织及语法支持记录的静态盘点；没有发现足以在无法运行测试时安全修改的确定性缺陷，因此没有改动生产代码或盲目添加用例。
- 未运行 gofmt、go test、race、fuzz、vet；没有生成独立 coverprofile。Lexer / Parser 100% 语句覆盖率仍未测量。执行通道恢复后必须按覆盖率报告补测，不以测试函数数量代替覆盖率。


## 2026-12-17 — Go CI 重试结果

- 针对 Go CI Run 808（Run ID `50014779465`）执行了单 Job 重试。重试 attempt 2 仍以 failure 结束，Job ID 更新为 `154173370004`，Jobs API 仍返回 `steps=null`，日志下载端点返回 BlobNotFound；未获得 checkout、Go 安装或测试命令的执行记录。
- 同一提交对应的 Runner Diagnostic Run 96（Run ID `50014779468`）也失败。由于两个不同 workflow 分别使用 `ubuntu-24.04` 与 `windows-latest`，均没有步骤记录，现有证据更符合 GitHub-hosted runner 分配/启动层面的共同阻塞；但不能仅凭这些 API 响应断言账户额度或具体平台根因。
- CI workflow 本身已配置基线 `go test ./...`、Lexer/Parser 独立 coverage profile、race、fuzz 与 vet。当前缺的是 runner 实际启动，而不是缺少覆盖率采集步骤。
- 本次重试未产生测试或覆盖率证据；不修改 CI 命令、不报告测试通过。需要在 GitHub Actions 页面检查仓库/账户 runner 可用性与 billing/usage 限制，或在可访问私有仓库的本地 Go 环境执行同一套命令。


## 2026-12-17 — Runner 启动层复核与源码静态检查

- 最新 main 基线：`28ec305be2097d87bd8c2f9d931fd15a674099fe`。最新 Go CI Run 810（`50014946071`）与 Runner Diagnostic Run 98（`50014946085`）均失败。分别读取 Job Steps API，Go Job `154173611697` 和 Windows smoke-test Job `154173611988` 均返回空步骤数组；没有可供分析的测试日志。
- Runner Diagnostic 工作流仅在 Windows Runner 启动后输出 OS、架构与 UTC 时间；其空步骤意味着连第一条 smoke-test 命令都没有开始。结合 Ubuntu Go CI 同样无步骤，进一步确认故障发生在工作流 job 执行前/runner 启动阶段；当前 API 证据仍不足以定位具体账户配额或 GitHub 服务端原因。
- 再次静态审查 `lexer/lexer.go` 与 `lexer/binary.go`：核对源 token 分派、数字语法校验、字符串/十六进制/ASCII85、二进制数值、定长数组及 Binary Object Sequence 入口。未在无运行验证条件下发现可安全确认的新生产代码缺陷；不以猜测方式改写解析逻辑。
- CI 已有 gofmt、全量测试、独立 lexer/parser coverprofile、race、三组 fuzz 和 vet 步骤，但 runner 没有启动，所有这些步骤均未执行。覆盖率仍无可用数据，100% 目标未验收。
- 下一步应优先在 GitHub Actions 页面检查 runner 可用性/服务状态，或在可访问私有仓库的机器运行 `go test ./...` 与两个包的独立 coverage 命令。恢复执行后依据 `go tool cover -func` 的逐函数结果补齐遗漏，不按猜测增加测试。


## 2026-12-17 — Parser 覆盖率攻坚续审（main）

- 基线：`1440f1d0c763a30a33136c5de82cfb6bc4888c9e`。重新读取 `parser/parser.go`、`parser/parser_test.go`、`lexer/lexer.go`、`lexer/binary.go`、`lexer/lexer_test.go` 与 `.github/workflows/ci.yml`。
- Parser 审查覆盖 token 分类与执行属性、顶层 EOF 约束、复合结构/字典边界、源位置、嵌套深度、BOS 对象类型与 payload、数组引用边界及递归图、均质数值数组元素类型、缓存结果和并发 Parse 入口。Lexer 测试仍按模块集中维护，没有为单个场景拆分文件。
- CI workflow 已包含完整测试和覆盖率采集命令，当前问题不在缺少 coverage step。最新 Go CI Run `50015091868` 的 Job `154175930411` failure 且无执行 steps；Runner Diagnostic Run `50015091945` 同样失败。测试步骤未启动，故没有新的测试或覆盖率数据。
- 本轮没有改动解析器生产代码或测试文件：缺少可运行的 coverprofile 时，无法可靠识别遗漏语句，继续堆叠推测性测试会增加重复用例而不能证明覆盖率提升。
- 结论：这是一次静态审计与执行通道复核，不是测试验收。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。Runner 恢复后，按实际 coverprofile 定点补测，并继续保持每个模块的测试集中存放。


### 2026-12-17 — 最新 Go CI Job 重试复核

- 基于当前 main HEAD `89943612265a33041f552df44ffeb68a201f4493`，对 Go CI Run `50016082296` 的失败 Job `154177429674` 发起单 Job 重试；GitHub 接受重试后生成 Job `154178288784`。
- 重试 Job 曾进入 `queued`，随后以 `failure` 结束；Jobs API 仍返回 `steps=null`，没有 checkout、setup-go 或测试命令的执行记录。
- 本次重试没有生成测试日志或 coverage artifact；Lexer / Parser 覆盖率仍无有效数据，100% 语句覆盖率未验收。该结果不能归因于 Go 测试失败。
- 本轮只复核并记录 CI 执行状态，没有改动解析器生产代码或测试代码；继续保持 Parser 与 Lexer 测试分别集中在各自模块测试文件。


## 2026-12-17 — 齐次数值数组 EOF 断言修正与 Appendix F 状态校准

- 在 `lexer/lexer_test.go` 的 `TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive` 中修正 EOF 检查：100 个 PLRM assigned representation cases 现在复用同一 Lexer，先读取 Binary Token 149，再断言后续读取为 EOF。此前错误地创建新 Lexer 并再次断言首 token，不能验证流结束边界。
- 更新 `docs/SYNTAX_SUPPORT.md`：明确 `PLRMSystemNameTable` 已实现 Appendix F 的已分配索引 0–225、256–480；索引 226–255 未分配。该 resolver 需由调用方通过 `NewWithSystemNameResolver` 显式注入，默认 `New` 不改变原有延迟解析行为。
- 测试函数总数不变，仍集中于 `lexer/lexer_test.go` 和 `parser/parser_test.go`，没有新增测试文件。
- 提交：测试修正 `eb8fcbb456ed9539a82ec58b2afd553a76e84470`；语法矩阵修正 `2feeca544d2c6e5964d4b1b8a16fcdcfeb299a75`。
- 对最新 Go CI Run `50020323029` 与 Runner Diagnostic Run `50020323032` 发起失败 Job 重试；GitHub 接受重试，但两个 workflow 的 Job 随后仍 failure 且 `steps=null`。没有 Go 命令执行证据，也没有 coverage artifact。
- 本轮未运行 gofmt、go test、race、fuzz、vet；100% 语句覆盖率与规范语法覆盖目标均未验收。后续需先恢复 Runner 或取得可访问私有仓库的本地执行环境，再用实际报告定点补测。


## 2026-12-17 — PLRM 数字词法边界扩展

- 扩展现有 `TestLexPLRMNumberGrammarConformance`，补充带正号实数、无整数部分小数、带指数的小数点尾数、大小写 radix 数字及 2/36 进制边界。
- 扩展现有 `TestLexPLRMNumericLookalikesRemainNames`，验证孤立符号、不完整指数、非法 radix 前缀/数字等不符合 PostScript 数字语法的词素仍按名称处理。
- 所有用例均放入原有 `lexer/lexer_test.go`，未新增测试文件，测试函数数量不变。此次是语法边界测试增强，不宣称覆盖率已提高或测试已通过。
- 提交：`78b6ce4fc2706e51eb2fbdd67761f1faaead6145`。
- 本轮仍未取得可执行 Runner 结果；需在 CI 真正启动后确认这些边界用例及全量测试。


## 2026-12-17 — 数字产生式与字典结构边界扩展

- 扩展 `lexer/lexer_test.go` 现有 PLRM 数字语法矩阵：覆盖 `.0`、带符号小数、尾随小数点、指数与小数点组合、零指数、radix 8/10/36、十进制前导零等合法形式；测试仍归并在原 Lexer 测试文件。
- 扩展 `parser/parser_test.go` 既有 `TestParseDictionaryPreservesOperandSequence`：除奇数操作数外，增加非名称键、复合对象操作数及多个未配对操作数。明确 Parser 只保留 `<< ... >>` 的结构和顺序，不提前执行字典构造阶段的键类型/键值数量校验。
- 本批提交：Lexer `693ea52f4d0cf92610aacff41d41562168530e1d`；Parser `a6d1969c511e85d2b15c13ed77d1b5876bebd8f4`。
- 尚未获得可执行 Go Runner 结果；没有运行 gofmt、go test、race、fuzz、vet，也没有 coverage profile。本轮只记录测试扩展，不宣称测试通过或覆盖率达标。


### Parser 测试文件边界复核

- 在扩展 `TestParseDictionaryPreservesOperandSequence` 后复核测试清单时，发现编辑操作把紧邻的 `TestParseRejectsUnknownTokenKind` 声明与上一函数的闭合括号粘连，导致该测试函数未被独立识别。已修正声明换行，并重新核对 Lexer/Parser 测试函数数量分别为 144/98，与修改前一致。
- 修正提交：`e1b6900c4eb3babf5b9281f2c822ef22aa3fe857`。该修正仅恢复测试源文件结构；仍需真实 Go Runner 执行编译与测试确认。


## 2026-12-17 — ASCII85 全量空白字节回归

- 新增 `TestLexASCII85AcceptsEveryPostScriptWhitespaceByte`，分别覆盖 PostScript scanner whitespace 的六种字节：NUL、HT、LF、FF、CR、SP，验证它们在 ASCII85 数据段内均被忽略，`z` 零组简写仍解码为四个零字节。
- 同时断言 token.Text 保留原始编码字节，且 EOF offset 精确落在 `~>` 之后。测试集中放入 `lexer/lexer_test.go`，没有增加测试文件。
- 提交：`271d7370340f474134bf9a21f2eaf6708b18245e`。当前未取得可执行 Go Runner 结果，不能据此宣称测试通过或覆盖率达标。


## 2026-12-17 — ASCII85 非标准简写拒绝用例

- 扩展既有 `TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples`：明确拒绝 btoa 的 `y` 零空格简写（PostScript ASCII85 不定义该简写），并覆盖非终止符形式 `~x`。
- 继续复用 `lexer/lexer_test.go` 的现有 ASCII85 测试，不新增文件。
- 提交：`0af4c717400ee546b607b4f39cf0198b299188b0`。本轮只增加规范边界断言，未修改解码实现；仍需真实 Go 执行结果验证。


## 2026-12-17 — PostScript 名称中的 C1 字节边界

- 发现 `isDelimiterOrSpace` 将 `0x80–0x9F` 误判为分隔/空白字节。这与 PostScript 的 ASCII 空白及 delimiter 集合不符，也违反 Lexer 注释中“非 ASCII 字节在名称中保留”的既定行为。
- 修正为仅使用 PostScript scanner whitespace 和明确 delimiter 字符判断边界；补充 `TestLexNamesPreserveC1Bytes`，同时覆盖可执行名称、字面名称、原始 token 文本。
- 实现提交：`c8b5fe16eaf3c99e586e266327d4a53b7a44368b`；测试提交：`f3032323b8a13c6b5de3e2ff17818b4b7ddaa709`（后续断言健壮性调整另有提交）。
- 尚未获得实际 Go 测试执行结果；必须通过真实运行和覆盖率报告验证后，才能确认修复。


## 2026-12-17 — 名称转义与 C1 字节上下文测试

- 修订 C1 字节测试的输入边界：`0x80–0x9F` 在 token 起始位置是二进制 token 引导字节；只有在名称已经开始后，才验证这些字节作为名称内容保留。避免把二进制 token 语法与名称内部字节混为一谈。
- 新增名称 `#xx` 转义解码测试：转义后的 `/`、括号、空格、NUL 不应反过来成为源码 token 边界；覆盖可执行名称、字面名称和立即求值名称。
- 新增非法转义错误位置测试，检查错误定位在名称 token 起始位置。
- 测试提交：`8fcee85e2eac4824de924d2465d00d22ba01873f`。
- 以上为测试扩展；当前环境仍未实际执行 Go 测试，不能据此声称测试通过或覆盖率达到目标。


## 2026-12-17 — Parser 名称对象属性保真

- 在现有 `parser/parser_test.go` 中新增 `TestParsePreservesNameExecutionAndDecodedBytes`，验证解析器对可执行名称、字面名称、立即求值名称的 token kind、解码后字节、原始源码文本及 `Node.Executable` 属性均予以保留。
- 用 `#2F`、`#20`、`#00` 覆盖转义分隔符、空格和 NUL，确认 Lexer 解码结果能完整进入 AST，而不会在 Parser 阶段被重新解释或丢失。
- 测试提交：`d210e2d276fa409764e9e2cf19fdc6eb028ea02b`。
- 本轮仅新增测试；没有可用的本地 Go 执行环境证据，CI 也需进一步确认是否实际执行测试，不报告通过或覆盖率数字。

## 2026-12-17 — 修复 BOS 顶层节点数回归断言

- 审查 `parser/parser_test.go` 中的 `TestParseBinaryObjectSequenceHandlesMutualAndSharedArrayReferences`，发现断言期望 `len(root.Children) == 6`，但输入元数据 `TopLevelCount == 4`，而 Parser 只应将前四条记录作为顶层数组元素；原断言与 BOS 头部定义矛盾，必然失败。
- 将断言改为与 `seq.TopLevelCount` 对照，并在失败信息中输出实际/预期值。没有修改 Parser 实现逻辑。
- 另外检查了其他 BOS 顶层节点数断言和数组引用重叠用例；暂未发现同类计数不一致。此为静态审查，不能替代实际执行。
- 修复提交：`2802d041bc8de2bc8c0311185215388b003de043`。
- 当前测试函数数：Lexer 149，Parser 100。测试数量不等于覆盖率。
- 本次提交对应 Go CI Run `50025123175` 和 Runner Diagnostic Run `50025123190` 均失败；三个 Job 的 `steps` 与 `logs_url` 仍为 null，未启动测试步骤。完整 `go test ./...` 和覆盖率报告仍未取得。

## 2026-12-17 — Comment terminator and parser inventory re-audit

- Rechecked PLRM third edition §3.2 against `skipSpaceAndComments` and the focused comment tests: comments terminate at newline or form feed. The existing lexer implementation and tests agree with the specification; no source change was warranted.
- Rechecked literal-string line-ending normalization and escaped CR/LF continuation against §3.2. Existing implementation normalizes CR, LF, and CRLF to one LF and removes escaped line continuations; focused tests already cover all three line-ending forms.
- Recounted the current centralized test files: Lexer 149 Test/Fuzz functions; Parser 100. Updated the inventory table above. Counts are not statement/branch coverage percentages.
- Latest inspected runs for main `c2a46e9d0abb32bc2df7e2ea45f3aa022b4f47b6`: Go CI Run `50025198451` / Job `154208482365`; Runner Diagnostic Run `50025198445` / Jobs `154208482125` and `154208482562`. All failed with `steps=null` and `logs_url=null`; no Go test command was observed.
- Full test execution and Lexer/Parser coverage profiles remain unavailable. Do not report a coverage percentage or passing result without an actual run.


## 2026-12-17 — Form Feed 注释规则历史结论更正

- 再次对照 Adobe《PostScript Language Reference》第三版 §3.2：注释包含从 `%` 到下一个 newline 或 Form Feed 的所有字符。Form Feed 是注释终止符，同时在注释外仍是空白字符。
- 因此，早期记录中“Form Feed 不终止注释”的说法错误；当前 `lexer/lexer.go` 的 `skipSpaceAndComments` 和 `lexer/lexer_test.go` 中的终止符用例符合第三版规范。无需修改生产代码或测试。
- 已同步更正 `docs/SYNTAX_SUPPORT.md` 的注释规则矩阵和历史说明。参考：PLRM Third Edition §3.2（Syntax / Comments）。
- 本次为文档纠错，不构成 Go 测试通过或覆盖率验收；当前 Actions runner 仍未执行测试步骤。


## 2026-12-17 — main 最新提交 Runner 复核与解析覆盖率审计

- 检查 main 当前 HEAD：`a47354155439d592abbdde33f444d92a5c1e2c17`。Lexer 与 Parser 的测试仍分别集中在 `lexer/lexer_test.go`、`parser/parser_test.go`，未新增测试文件。
- 该提交对应 Go CI Run `50027369494` / Job `154215967469`，Runner Diagnostic Run `50027369487` / Jobs `154215967354`、`154215967799`。三个 Job 均 failure 且 `steps=null`；日志下载返回 BlobNotFound。没有证据表明 runner 执行过 checkout、Go 测试、coverage、race、fuzz 或 vet。
- 再次静态审查 Lexer 文本扫描、二进制 token/BOS 解码以及 Parser 对象构造、名称执行属性、数组引用与深度控制。未发现足以证明为缺陷的新问题；在没有可运行验证的情况下，不修改生产解析逻辑、不堆叠猜测性测试。
- 本轮未执行 gofmt、go test、race、fuzz、vet，也没有有效 coverprofile。Lexer / Parser 100% 语句覆盖率仍未测量、未验收；CI 失败属于 runner 启动前阻塞，不代表 Go 测试失败。
- 后续执行顺序：恢复 runner 或 Go 执行环境 → 全量测试 → 分包覆盖率采集 → 按 coverprofile 定点补测 → race/fuzz/vet。测试继续按模块集中维护。


## 2026-12-17 — GitHub Actions failed-job retry

- 对 Go CI Run `50027369494` 与 Runner Diagnostic Run `50027369487` 执行 failed-job retry，GitHub 接受重试请求。
- Go CI attempt 2 Job `154217500930` 再次 failure，Jobs API 仍返回 `steps=null`、`logs_url=null`；Runner Diagnostic attempt 2 同样未提供可执行步骤。未观察到 Go test / coverage 命令执行。
- 重试仅验证了 runner 启动阻塞仍存在，不构成源码测试结果。Lexer / Parser 覆盖率保持未测量；没有新增测试文件或改动解析实现。

## 2026-12-17 — Latest main audit (commit a152b61)

- Re-read the current `main` source and package tests after the latest parser token-kind regression commit. The consolidated test inventory is Lexer 152 Test/Fuzz functions in `lexer/lexer_test.go` and Parser 101 in `parser/parser_test.go`; tests remain grouped by module and no test files were added.
- The latest Go CI run is `50030550806` (attempt 2), job `154228217750`. It concluded with failure before runner allocation: `runner_id=0`, `steps=[]`. This provides no evidence that checkout, Go tests, race, fuzz, vet, or coverage collection executed.
- A local shallow clone was also attempted, but this environment could not resolve `github.com`; no local Go command could run. Therefore lexer/parser statement coverage remains **unmeasured** and no pass/fail claim is made about the current source.
- Static review confirms the recent parser tests now cover unknown token kinds and retain the existing malformed-payload, binary-reference, recursion-path, and depth-boundary suites. Without an executable coverage profile, adding speculative tests would not identify the remaining uncovered statements. Next action is to restore an executing runner or Go workspace, collect independent package coverage profiles, and target only measured gaps.

## 2026-12-17 — Runner retry follow-up

- Retried Go CI run `50032985460` (attempt 2); it again completed as `failure` before any job steps were exposed (`steps=null`). No coverage artifacts were produced. The job log endpoint returned no stored log, so the precise infrastructure error is unavailable.
- The independent Runner Diagnostic run `50032985348` also failed for both `ubuntu-latest`-class Ubuntu and `windows-latest` jobs. This corroborates an Actions runner provisioning/availability blocker across operating systems, rather than a parser test failure.
- No source or test behavior is changed based on an unverified infrastructure symptom. The existing module-local test layout remains unchanged. Parser and lexer coverage percentages remain unmeasured until a runner executes the coverage steps.
