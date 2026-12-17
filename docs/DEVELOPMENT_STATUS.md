# 开发状态

## 当前阶段

**优先阶段：PostScript 词法与语法解析覆盖率。**

- 主开发分支：main
- Go module：github.com/jilieryuyi/go-PostScript
- Go 版本基线：1.22
- 测试组织：按模块集中，同一模块原则上维护一个主要测试文件。

## 已有实现

- Lexer：ASCII 数字、名称及转义、注释、括号/十六进制/ASCII85 字符串、定界符和源位置；Binary Token 已支持 132–149（147/148 Display PostScript extension 除外），145/146 支持可选 SystemNameResolver 扫描期替换；Binary Object Sequence 已支持 128–131 的 normal/extended 头部、完整连续对象记录区扫描、数组引用、IEEE/native real（含 homogeneous array representation 49/177）、top-level tag 保留与字符串数据区边界校验；Appendix F 标准系统名称表已新增可选 PLRMSystemNameTable resolver（0–225、256–480；226–255 未分配），默认仍允许调用方自定义 resolver；未配置 resolver 时保留显式 EncodedSystemName 索引。
- Parser：顶层对象序列、整数/实数/布尔/null/mark/名称/literal name/immediately evaluated name/字符串原子对象、数组/过程/字典递归结构、homogeneous number array、Binary Object Sequence 及嵌套数组引用展开、闭合符校验和深度限制；字典只保留操作数序列。
- Parser 对非法词法 token 明确报错。

## 本轮测试扩展

- 文件：parser/parser_test.go
- 覆盖范围：非法 token、缺失 EOF、EOF 后残留 token、截断复合结构、错误闭合符、空复合对象、字典操作数顺序与嵌套结构、嵌套深度边界。
- 100% 覆盖率：目标，尚未测量达成。
- 名称语法回归：修正 `/` 空 literal name 的旧错误断言；`//name` 和 `//` 的 Token 分类、值及原文由集中测试覆盖。
- 测试执行：尚未验证。当前没有可用的 Go 执行结果，不得将测试视为通过。

## 验收命令

```sh
gofmt -w lexer parser
go test ./...
go test -coverprofile=coverage.out ./lexer ./parser
go tool cover -func=coverage.out
go vet ./...
```

## 下一步

1. 实际运行全量测试并修复失败。
2. 以覆盖率报告为依据补齐 Parser 每条未覆盖语句和分支。
3. 对照 PostScript Language Reference 逐项核对词法与语法边界。
4. 达成并验证解析覆盖率目标后，再扩大解释器与运行时实现。

## 2026-12-17 — 数值语法辅助分支补测

- 在现有 `lexer/lexer_test.go` 增加 `numericSyntax`、`decimalDigits`、`signedDecimalDigits`、`radixDigits`、`realSyntax` 的正反例与边界用例。
- 覆盖十进制符号、指数实数、基数边界、非法数字字符、空输入及不完整指数等分支。
- 修正文档对 Parser 的描述：Parser 不校验字典操作数数量或键类型，只保留 `<< ... >>` 对象序列，运行时负责语义检查。
- 本次仍未获得 GitHub Actions 的实际执行结果，不能标记测试通过或宣称覆盖率达标。

## Binary Token 当前边界

- 已有首轮解码：132–136 整数、137 定点数、138–140 实数、141 布尔、142–144 字符串、149 homogeneous number array。
- 未完成：145/146 encoded system names 的 Appendix F 名称表扫描期替换；147/148 Display PostScript user-name 编码不纳入标准 PostScript 3 支持。
- 混合流目前已支持 binary token byte 终止前一 ASCII name/number，以及 binary string payload 的不透明读取；仍需更全面的 PLRM 交错编码测试。
- 本阶段测试已写入集中测试文件，但 Actions runner 未运行测试步骤；测试状态仍为未验证。


- 145/146 binary encoded system name 已读取并保留 index 与 literal/executable 属性，Parser 可将其作为原子节点；系统名称表扫描期替换仍待实现。


## 2026-12-17 Binary Object Sequence 进展

- 新增 `BinaryObjectSequence` token payload，保留头部类型、top-level count、整体长度和扁平对象记录。
- Lexer 实现 128–131 normal/extended header 解析、整数/浮点字段字节序、对象类型与结构引用解码。
- 已覆盖的对象类型：null、integer、real、name、boolean、string、immediately evaluated name、array、mark；数组通过 offset/length 引用后续记录。
- Parser 将 Binary Object Sequence 转成 ArrayNode，递归展开数组引用；递归环以引用型叶节点保留，根 token 中的扁平对象图完整保留。
- 已增加集中式 Lexer/Parser 正反例、大小端、extended header、字符串区/数组区边界和非法对象字段测试。
- 目前仅代码与测试已提交，Actions runner 仍未执行步骤；尚无编译、测试或覆盖率通过证据。


## 最新验证状态（2026-12-17）

- 最新可见 GitHub Actions：Run 258，测试提交 `65295d907bdd96f18d903a5b0ebc3cb8362695f2`。
- Job `test` 结果为 failure，但 GitHub job 返回 `steps=null`、`logs_url=null`，没有任何 step 级执行记录。Run 258 对应测试提交同样未提供 runner steps 或日志，不能确认源码是否被执行。
- 因此当前仍不能判断是源码编译失败、测试失败，还是 runner 分配/启动基础设施故障；不得将其标记为代码测试失败或通过。
- 本轮新增 Lexer BOS fuzz seeds 与 Parser no-panic fuzz target，尚未实际执行。


## 2026-12-17 — Binary Object Sequence tag 校正

- 对照 PLRM 第三版 §3.14.5（Structured Output）及 Figure 3.3，修正 BOS 第一条顶层对象记录的第二字节处理：它不是普通 reserved byte，而是整个 sequence 的 tag；只有后续 subsidiary object records 的第二字节必须为 0。
- `BinaryObjectSequence` 新增 `Tag byte`，Lexer 保留顶层 tag，Parser 根 Token.Value 保留该元数据。
- 增加 tag=250（标准错误报告 tag）Lexer 测试、subsidiary record 非零 unused byte 拒绝测试和 Parser 元数据保留测试。
- 测试仍未实际执行，当前不能宣称编译/测试通过。

- Binary Object Sequence 的 top-level tag 已保留；homogeneous number array 的 native real representation 49/177 均按宿主原生 real 格式读取，不能把 177 当作 IEEE little-endian。


## 2026-12-17 — BOS 空对象 offset 校验

- Lexer 现在对 length=0 的 array 仍检查 8-byte offset 对齐和记录区末端边界，并保留 offset；length=0 的 string 仍检查 offset 不超过 sequence 末端。
- 集中测试覆盖空 array 的合法末端引用、未对齐引用、越过记录区引用，以及空 string 的合法/非法末端偏移。
- 该修复尚未获得真实 Go 测试执行结果。

- Parser 集中测试新增 BOS 零长度数组引用 AST 断言，确认合法的空数组 offset 保留为 `BinaryArrayReference`，且不会被错误归一化为 offset 0。

- Fuzz 种子已补充 BOS 空字符串/空数组 offset 边界；Lexer 与 Parser 仍各保留一个集中 fuzz target。


## 规范更正（2026-12-17）

- 已纠正零长度 BOS composite 处理：PLRM §3.14.2 明确规定 string/array length 为 0 时 value 字段 disregarded。当前 Lexer 忽略空 string/array 的 value 字段；只对非零长度引用执行 offset 校验。此前文档中声称空对象 offset 必须验证、并保留空数组 offset 的记录已被本次更正取代。
- Parser 对空数组引用呈现为空 ArrayNode；其 token payload 中的 `BinaryArrayReference` 为零值，不承诺保留被规范忽略的 value 字段。
- 本轮真实 Go 测试仍未运行。

- Lexer 与 Parser fuzz corpus 已加入空 array 的 `0xffffffff` offset；Lexer 另加入空 string 的 `0xffffffff` offset。按 PLRM §3.14.2，这些字段在 length=0 时必须忽略。


## 2026-12-17 — Binary Token 137 整数类型修正

- 对照 PLRM §3.14.1：16/32-bit fixed-point binary token 的 scale 为 0 时，扫描结果必须是 Integer；scale 非零时才是 Real。
- Lexer 现在按 scale 选择 token kind；增加 32-bit/16-bit、high-order/low-order byte first 四种 scale=0 回归测试。
- Parser 增加对应类型保持测试，确认整数不会在 AST 中被错误提升为 Real。
- 本轮变更尚未获得真实 Go 测试执行结果。


## 2026-12-17 — Binary number representation 边界覆盖

- Lexer 新增 8 组 Binary Token 137 边界用例，覆盖 16/32-bit、两种字节序、scale=0 负数最小值与最大 scale。
- Lexer 新增 12 组 Homogeneous Number Array 有效 representation 边界用例，覆盖 fixed-point scale 边界、IEEE real、native real、两种字节序。
- 新增 HNA 保留 representation 拒绝测试，以及 length=0 后继续解析后续 ASCII token 的边界测试。
- Parser 新增 HNA 元素类型保真测试，确认 scale=0 为 Integer、非零 scale 为 Real。
- 测试函数名静态重复检查：Lexer 76 个、Parser 37 个，均无重复；这不是编译或测试通过证明。
- GitHub Actions runner 仍返回空 steps/logs，真实 Go 测试结果未取得。

- 后续补充 Token 137 非法 representation（48、127、176、177、255）拒绝测试；Homogeneous Number Array 对 8 种表示类别均增加 count=1 与 count=65535 的截断 payload 测试。


## 2026-12-17 — Parser 防御性分支覆盖补充

- 在集中式 `parser/parser_test.go` 增加 Binary Object Sequence 畸形元数据用例：nil/错误 payload 类型、负 top-level count、top-level count 超出记录数。
- 增加对象 materialize 错误分支：未支持对象类型、错误数组引用 payload、负数组偏移、超出记录区的数组引用。
- 增加引用数组递归深度超限，以及 Parser 当前已处于复合深度上限时拒绝 BOS 的用例。
- 本轮只补充解析器错误路径回归测试，没有拆分测试文件。由于 Actions Runner 仍未分配（最近 job 的 runner_id=0、steps=[]），本轮测试尚未获得真实执行结果；不宣称编译、测试或 100% 覆盖率通过。


## 2026-12-17 — 最新 Lexer 覆盖补充

- `lexer/lexer_test.go` 新增 Binary Token 147–159 错误路径测试：147/148 扩展 token 拒绝，150–159 未分配 token 拒绝。
- 所有用例校验错误类型、错误消息和源位置；未增加测试文件。
- 覆盖率仍未测量，不能宣称 Lexer/Parser 已达到 100%。
- 最新 Actions Run 229 job 没有 steps 或可下载日志；真实测试执行状态未知。验收仍以本地或 CI 实际执行 `go test ./...` 及 `go test -coverprofile=coverage.out ./lexer ./parser` 为准。

## 2026-12-17 — Binary Primitive 截断边界补充

- Lexer 集中测试新增 Binary Token primitive 的短 header / 短 payload 表驱动用例，覆盖整数、IEEE/native real、定点数、短/长字符串和 homogeneous array header。
- 继续遵守每个模块集中维护测试文件的约束。
- 覆盖率尚未测量；本轮测试尚未取得实际 Go 执行结果，不能视为通过。

## 2026-12-17 — Parser Binary Array Reference 边界修复

- Parser 现在拒绝 BinaryArrayReference 的负 Offset 和负 Length，避免负 Length 被静默解释为空数组。
- 已增加集中式 Parser 回归测试；尚未取得 CI 实际执行日志，不能将其标记为测试通过。

## 2026-12-17 — Binary Array Reference 防御性范围检查

- Parser 拒绝负 Offset/Length，并对非负范围执行无溢出边界检查。
- 回归测试覆盖负值、越界空引用、越界长度与最大 int 溢出输入。
- 当前未获得实际 Go 测试执行结果，解析覆盖率仍未测量，不宣称达到 100%。

## 2026-12-17 — Parser 引用边界与递归用例

- 已覆盖负值、越界、整数溢出，以及合法的末尾零长度引用。
- 已增加自引用数组有限展开的回归用例。
- CI 仍返回无 steps 的失败 Job；测试执行和 Lexer/Parser 覆盖率均未确认。

## 2026-12-17 — Lexer 空扩展 BOS

- 已补充四种扩展 BOS 编码的零对象/零顶层元素合法输入。
- Parser 递归引用边界测试已同步补充。
- 当前 GitHub Actions job 仍未提供可读取的测试步骤与日志；实际通过状态及覆盖率待验证。

## 2026-12-17 — BOS Name 编码边界

- 新增 Name 对象保留长度编码（Length=0）拒绝用例。
- 空扩展 BOS 与 Parser 递归/空范围引用测试均已纳入现有模块测试文件。
- 当前 CI job 无可读取步骤；未获得测试执行与覆盖率证据。

## 2026-12-17 — Parser 引用图回归覆盖

- 已覆盖自引用、互递归引用、多个数组共享同一目标记录，以及零长度末尾引用。
- 测试集中在现有 Parser 测试文件。
- CI Job 近期持续没有步骤日志，尚不能确认新增用例已执行；覆盖率仍待可复现报告。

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

## 2026-12-17 — Parser EOF 诊断补充

- 缺失 EOF 时，Parser 现在以最后一个 token 的 End 位置报告截断点；空 token stream 无法推导源位置，仍使用零值位置。
- 回归测试：`parser/parser_test.go` / `TestParseMissingEOFReportsEndPosition`。
- 最新提交：`ad242df4c2f9b4dc2940b9fd6a2211ec58802d2f`。
- CI Run 302（`49978386072`）queued；实际测试和覆盖率结果待 Runner 执行后确认。
## 2026-12-17 — EOF 测试 fixture 纠正

- `TestParseMissingEOFReportsEndPosition` 使用真实换行符，确保源位置断言验证第二行末尾，而非字面反斜杠字符。
- 提交：`eea25ce63fcc3bf112987e4d05351c1fda5b5d91`；执行结果待 CI。
## 2026-12-17 — 未闭合结构错误位置

- 未闭合 Array/Procedure/Dictionary 现在定位到 EOF 起点；缺失 EOF 时定位到最后一个 Token 的 End。
- 回归用例集中在 `parser/parser_test.go`，覆盖三种复合结构及 EOF 存在/缺失两种情况。
- 最新提交：`2ee4b181bedeeae2a06a146b22e8d203e4db7f03`；CI 实际执行待确认。


## 2026-12-17 — Parser 多行复合对象 EOF 回归

- 增加多行未闭合 Array、Procedure、Dictionary 的 EOF 与缺失 EOF 位置断言。
- 覆盖嵌套内容后的 EOF 位置，测试集中于 `parser/parser_test.go`。
- 提交：`0cf8046ae59a0abb5167ca08b387236eaed8eb72`；测试执行结果待 CI Runner 提供有效日志。


## 2026-12-17 — Homogeneous Number Array 载荷校验

- Parser 现在严格验证同质数值数组元素类型，仅接受 `int64` 和 `float64`，避免损坏 Token 被静默解释成整数。
- 非法元素回归测试已合并至 `parser/parser_test.go`。
- 最新代码提交：`832ad601eed0ebfc03f9c2ffb6aa433d43f1b2c8`；CI 执行结果待有效 Runner 日志确认。


## 2026-12-17 — Binary Object Sequence 对象载荷校验

- Parser 对 Binary Object Sequence 的各对象类型增加 Value 动态类型校验，阻止类型码与载荷不匹配的数据进入 AST。
- 新增 9 类错误载荷回归测试，统一放在 `parser/parser_test.go`。
- 最新测试提交：`c14fe9776b1608dbd5e14fc02e978efe8637c0c2`；CI 状态待有效执行记录确认。


## 2026-12-17 — BOS Name execution attribute

- Parser 集中测试补齐 BOS type 3/6 的名称执行属性分支：literal/executable Name、未解析系统名称引用及 ImmediatelyEvaluatedName。
- 测试文件仍集中在 `parser/parser_test.go`。
- 提交：`99fa44bae250e447b3382bf86894557fe706e7ce`。
- 本轮测试未获得有效 CI step 日志；实际执行与覆盖率仍未验证。


## 2026-12-17 — BOS Name 数据区边界覆盖

- Lexer 集中测试新增 Name 数据与对象记录区重叠、Name 数据范围超出 sequence、Name 数据区起点未对齐三种非法输入。
- 测试继续合并在 `lexer/lexer_test.go`，未新增测试文件。
- 提交：`f8f3bbd99f0416b17f0a0390eda453286fdaa6d6`。
- 当前无可用 Runner step 日志；测试执行和解析覆盖率仍未验证。


## 2026-12-17 — BOS 共享 Name 存储

- 新增两个 Name 对象共享同一字符区间的正向回归测试。
- 同一测试验证 BOS 后续接续普通二进制整数 token 时，Lexer 能正确恢复扫描边界。
- 规范依据：PLRM 3.14 允许并鼓励多个 Name 对象共享同一字符串值。
- 测试提交：`2300d53c1c64002ddfe3cd0dd74ec759f8664b94`。
- 未获得有效 Actions step 日志，尚不能报告测试通过或解析覆盖率数字。


## 2026-12-17 — BOS Name/String 共享数据区

- 新增 Name 与 String 对象指向同一字符区间的正向测试，和 Name/Name 共享用例一起覆盖共享存储。
- 测试集中于 `lexer/lexer_test.go`。
- 测试提交：`f9e66d2ec9d39ed5927d6c949afbe6eac6eab1d9`。
- 尚无可读取的 Actions step 日志，不能确认测试通过。

## 2026-12-17 — Parser BOS 对象类型与索引边界

- 在 `parser/parser_test.go` 集中补充未知 BOS 对象类型（7、8、11、127）拒绝用例，覆盖 `binaryObjectNode` 类型映射的 unsupported 分支。
- 补充直接调用对象物化函数时负索引和越界索引的拒绝用例。
- 这些测试覆盖内部防御性边界，不代表 PostScript 新增语法产生式；测试尚待实际执行。
- 当前 Actions Runner 初始化失败，未取得测试日志和覆盖率报告，不能标记为 tested 或宣称 100%。

## 2026-12-17 — Parser BOS helper 防御性输入

- `binaryObjectNode` 增加 nil sequence 检查，避免内部调用在解引用对象表时 panic，并返回结构化 `SyntaxError`。
- 对 nil recursion-path map 进行惰性初始化，使独立调用与递归入口都保持安全。
- 在 `parser/parser_test.go` 增加 nil sequence 拒绝和 nil path 正常物化测试；仍集中在 Parser 单一测试文件。
- GitHub Actions 当前在 runner 初始化前失败，测试执行状态未知，不能宣称通过或覆盖率达标。

## 2026-12-17 — Parser nil receiver 防护

- `(*Parser)(nil).Parse()` 现在返回 `SyntaxError{Message: "nil parser"}`，避免公共解析入口因 nil receiver panic。
- 在现有 `parser/parser_test.go` 增加 nil receiver 回归测试，不新增测试文件。
- 该项是 API 防御性行为，不计作 PostScript 语法产生式覆盖。
- Actions Job 仍未进入执行步骤，尚无实际测试和覆盖率证据。

## 2026-12-17 — Parser 重复调用结果稳定性

- 修复同一 Parser 实例解析失败后再次调用 Parse() 可能从已消费 token 继续、错误地返回成功的问题。
- Parser 现在缓存首次解析的 Program 或 error；重复调用返回同一结果，避免部分消费状态泄漏。
- 在现有 parser/parser_test.go 增加成功结果缓存和失败结果缓存测试，不新增测试文件。
- 该变更尚待 Go 测试执行验证；Actions Runner 近期存在初始化失败，不能预先声称测试通过。

## 2026-12-17 — Parser 并发重复调用安全

- 将 Parse 结果缓存改为 sync.Once，避免多个 goroutine 并发调用同一 Parser 时对解析状态、结果和错误产生数据竞争。
- 在现有 parser/parser_test.go 增加 16 个并发调用的回归测试，检查所有调用共享同一 Program 且无错误。
- 需要在可用 CI Runner 上执行 go test -race ./... 验证；当前 Runner 初始化故障仍可能阻断实际执行。

## 2026-12-17 — PostScript 字符串 CRLF 规范化修复

- 修复字符串字面量原始 CRLF 被解码为两个 LF 的问题；CR、LF、CRLF 统一解码为单个 LF。
- 复用现有 lexer/lexer_test.go 的 TestStringLineEndingNormalization，既有 CRLF 断言直接覆盖回归，无需增加测试文件。
- 尚待有效 Runner 执行 go test ./... 与 Lexer 覆盖率；不能以已有测试代码代替实际执行结果。
- 同步扩展现有 `TestLexNestedStringAndLineContinuation`，覆盖反斜杠后 LF、CR、CRLF 三种续行形式；测试仍位于 `lexer/lexer_test.go`。
- 测试提交：`aab3e2c303b7714be6bf183f5fe9daaa9f20b77a`。

## 2026-12-17 — ASCII85 空白字符兼容性

- `scanASCII85` 在解码前移除 PostScript 词法定义的全部空白字节（NUL、HT、LF、FF、CR、SPACE），避免仅依赖标准库对 CR/LF 的特殊处理。
- 扩展 `lexer/lexer_test.go` 中的 ASCII85 测试，覆盖混合 NUL、TAB、FORM FEED 与普通空格，并验证实际解码结果。
- 本轮代码与测试已推送；当前尚未取得真实 Go 测试执行结果或覆盖率数据。

## 2026-12-17 — ASCII85 尾组边界与完整消费校验

- ASCII85 解码后显式检查输入消费长度，拒绝未被解码器消费的尾随编码数据。
- 新增 `TestLexASCII85PartialTupleBoundaries`，覆盖空输入、2/3/4/5 字符尾组、非法单字符尾组及组内 `z`。
- 测试继续集中在 `lexer/lexer_test.go`；当前仍需有效 CI Runner 实际执行后才能确认通过。

## 2026-12-17 — 数字范围与基数边界回归

- 新增 `TestLexNumericRangeAndRadixBoundaries`，覆盖 int64 正负边界、十进制整数溢出转 real、64 位基数位模式、二进制 64 位全 1、36 进制上界。
- 覆盖实数指数溢出和超出 64 位的基数整数，要求词法错误而非静默截断。
- 对照 Adobe PLRM：基数数字是无符号数值，不接受可选符号；本轮未改变已符合该规则的实现。
- 测试仍集中于 `lexer/lexer_test.go`，尚待有效 CI Runner 执行验证。

## 2026-12-17 — 高位字节名称边界

- 在 lexer/lexer_test.go 增加高位字节名称边界用例：验证 0xa0–0xff 不属于 Binary Token 引导字节范围，应作为普通名称字节保留。
- 同一用例验证普通名称与 Binary Token 132 相邻时能够正确分词，并检查二进制整数载荷及后续高位字节名称。
- 在 parser/parser_test.go 增加端到端回归用例，确认 Lexer 产生的高位字节名称在 AST 中保留原始字节和值。
- 测试仍集中在现有模块测试文件，没有新增测试文件。
- 本次变更尚未取得 Go 测试执行结果；不得据此宣称通过或覆盖率达标。下一步需恢复可用的本地/CI Go 执行环境，再生成 Lexer/Parser 覆盖率报告。

## 2026-12-17 — 高位字节回归提交的 CI 状态

- 测试提交 64e808fbd5a7cd0275ae6d0572c672dfc24d4e07 对应 Go CI Run 418（49983434806），结果为 failure。
- Job test（154069756359）仍返回 steps=null、logs_url=null；没有证据表明 Runner 已开始执行 checkout、gofmt 或 Go 测试命令。
- 因此本次高位字节测试的编译/执行结果未知，不能归类为测试失败，也不能归类为通过。Lexer/Parser 覆盖率仍未取得。

## 2026-12-17 — 完整高位名称字节范围

- 扩展 Lexer 回归测试，遍历 0xa0–0xff 全部 96 个字节，验证它们作为 PostScript 名称字节时原样保留；同时覆盖与二进制整数 Token 相邻的边界。
- 继续复用 lexer/lexer_test.go，不新增测试文件。
- 先前 CI Run 422（49983520102）Job 在 steps 为空时失败，日志接口返回 BlobNotFound；目前 Actions 仍未提供可验证的源码执行结果。

## 2026-12-17 — 注释换页符边界修复

- 对照 PostScript Language Reference 第 3.2 节发现：注释在 CR、LF 或 Form Feed（FF，0x0c）处终止；此前 Lexer 只在 CR/LF 终止注释，会把 FF 后面的有效程序文本吞入注释。
- 修复 `skipSpaceAndComments`，将 FF 纳入注释终止符；FF 本身仍按 PostScript 空白字符处理。
- 在 `lexer/lexer_test.go` 增加 `TestLexCommentTerminatesAtFormFeed`，验证注释前后名称分离、EOF 和源位置；未新增测试文件。
- 本次源码与测试已提交 main。测试尚待具备可用步骤/日志的 Go CI Runner 验证。

## 2026-12-17 — 注释内容分隔符边界测试

- 新增 `TestLexCommentConsumesAllDelimitersUntilFormFeed`，验证注释中的括号、方括号、花括号、尖括号、斜杠和百分号均作为普通注释内容处理，不会提前结束注释；只有 Form Feed 才结束该注释。
- 测试放在既有 `lexer/lexer_test.go`，未新增测试文件。
- 重跑 Go CI Run 428 后，Job 仍返回 `steps=null`、`logs_url=null`；无法确认测试命令是否执行。当前新增测试也尚未获得可验证的执行结果。

## 2026-12-17 — 注释中的二进制 Token 字节边界

- 新增 `TestLexCommentSkipsBinaryTokenBytesUntilFormFeed`，将 Binary Token 引导字节范围 `0x80–0x9f` 全部放入注释，确认词法器不会在注释内部误启动二进制 Token 解码，并在 Form Feed 后恢复正常扫描。
- 测试集中在既有 `lexer/lexer_test.go`，没有新增测试文件。
- 本次只增加回归测试；由于当前执行环境无法连接 GitHub 克隆仓库，且 GitHub Actions 近期 Job 持续返回空步骤和空日志，尚无可验证的 Go 测试结果。

## 2026-12-17 — ASCII 名称与 Binary Token 的相邻边界

- 新增 `TestLexBinaryTokenTerminatesPrecedingASCIIName`，验证 `name` 后紧跟 Binary Token 132 时，扫描器必须先结束 ASCII 名称，再按二进制整数解码后续 token，并校验 token 起始位置。
- 该行为由 PostScript Language Reference 第 3.12 节明确规定：128–159 范围的 Binary Token 引导字节会终止前一个 ASCII 名称或数字 token。
- 测试仍集中于 `lexer/lexer_test.go`，没有增加测试文件。新增测试提交：`1bf6b90d3d1d8d8f1e2eda5f52fb1ff1fdcebe42`。
- 本轮未获得可验证的 Go 测试执行结果；CI Job 的步骤与日志字段仍为空。

## 2026-12-17 — Binary Token 与前缀名称边界

- 新增 `TestLexBinaryTokenTerminatesPrefixedNames`，覆盖 `/literal` 与 `//immediate` 两类前缀名称紧接 Binary Token 132 的情况。
- 验证名称 token 类型和值、后续二进制整数值及其字节偏移，确保二进制引导字节终止名称扫描，不被吞入名称内容。
- 测试仍集中在 `lexer/lexer_test.go`。代码测试提交：`4d2db9fe2be6e3ec6ecbf5d8e372f3a05286a952`。
- CI 目前仍未提供可核验的 job steps 或日志，因此本轮不报告测试通过或覆盖率数值。

## 2026-12-17 — 转义名称与 Binary Token 边界

- 新增 `TestLexEscapedNamesTerminateAtBinaryToken`，覆盖普通名称、Literal Name、Immediately Evaluated Name 中的 `#xx` 转义紧接 Binary Token 132 的情形，校验解码值、token 类型及二进制 token 起始偏移。
- 新增 `TestLexMalformedNameEscapeBeforeBinaryToken`，验证不完整 `#` 转义在 Binary Token 引导字节处结束时仍被报告为词法错误，并检查错误位置。
- 测试集中维护在 `lexer/lexer_test.go`。测试提交：`a9e705dc4c764b67c64f0c86e800bc770346cdaf`。
- CI 尚未提供可检查的 job steps/logs，本轮没有可核验的自动化测试或覆盖率结果。

## 2026-12-17 — Parser 的 BOS 载荷入口校验

- 将原先仅覆盖 typed-nil 的测试扩展为 `TestParseBinaryObjectSequenceRejectsMalformedPayloads` 表驱动测试。
- 覆盖 nil interface、typed-nil 指针、错误载荷类型、负 TopLevelCount，以及 TopLevelCount 超过对象记录数；同时验证错误类型、错误消息和原始 Token 起始位置。
- 测试仍集中在 `parser/parser_test.go`。代码提交：`77cfc63c9d7a9d935705c8e402c6d3f7de870965`。
- 当前 CI Job 仍缺失 steps/logs，无法据此确认自动化测试或覆盖率结果。

## 2026-12-17 — BOS 对象载荷错误诊断断言

- 加强 `TestParseBinaryObjectSequenceRejectsMismatchedObjectPayloadTypes`：针对 null、integer、real、name、boolean、string、immediately evaluated name、array 和 mark 九类对象，分别断言具体错误消息及 BOS Token 源位置。
- 这让测试不仅确认失败，还能防止对象类型分派错误被统一错误或错误位置掩盖。仍集中在 `parser/parser_test.go`。
- 测试提交：`8b7f96bf71bbdbafc31bd27b2461d8f7baf144a9`。CI 尚未提供可核验的步骤和日志，测试执行状态未确认。


## 2026-12-17 — Homogeneous Number Array 空数组与深度边界

- 在现有 `parser/parser_test.go` 增加 `TestParseEmptyHomogeneousArrayAtDepthLimit`。
- 验证空 `[]any{}` 载荷能生成空 `ArrayNode`，并确认顶层 Homogeneous Number Array 在 maxDepth=1 时可合法解析。
- 测试继续集中在 Parser 模块测试文件，没有新增测试文件。
- 本次提交后仍需检查 GitHub Actions 是否真正进入执行步骤；没有有效 Go Runner 结果前，不报告测试通过或覆盖率达标。


## 2026-12-17 — Binary Payload CRLF 跨边界位置测试

- 扩展 Lexer 源位置边界覆盖：新增 `TestLexBinaryPayloadCRAtBoundaryWithFollowingLF`。
- 验证二进制字符串载荷以 CR 结束、载荷外紧跟 LF 时，CRLF 仍只计为一次换行；后续名称的 byte offset、line、column 均准确。
- 测试集中于既有 `lexer/lexer_test.go`，不新增测试文件；本轮仅补充回归测试。
- 需要有效 Go Runner 执行后才能确认测试通过；覆盖率仍以实际报告为准。


## 2026-12-17 — Binary Payload 换行边界矩阵

- 将单一 CR/LF 跨载荷边界测试扩展为表驱动矩阵，覆盖 CR 在载荷末尾后接 LF、CR 后接普通名称、LF 在载荷末尾、CRLF 完整位于载荷内，以及 CR 位于输入末尾。
- 同时校验后续 Token 的 byte offset、line、column 与 EOF 位置，避免仅验证换行计数而漏掉偏移错误。
- 沿用 lexer/lexer_test.go 原有测试函数，不增加测试文件；本轮未修改生产代码。
- 等待 Go CI 提供真实执行结果后再确认通过状态；覆盖率仍未宣称达标。


## 2026-12-17 — 空 BOS 数组的深度边界

- 在既有 `parser/parser_test.go` 增加 `TestParseEmptyBinaryObjectSequenceAtDepthLimit`。
- 验证 TopLevelCount 为 0、对象记录为空的 Binary Object Sequence 可在 maxDepth=1 时解析为无子节点的 ArrayNode。
- 与 Homogeneous Number Array 的空数组深度边界测试形成对照，确保两种二进制复合数组的根节点深度语义一致。
- 测试集中维护在 Parser 模块文件，不增加测试文件；尚待有效 Go Runner 结果确认执行状态。


## 2026-12-17 — 空 BOS 引用数组的深度边界

- 在现有 `parser/parser_test.go` 增加 `TestParseEmptyBOSArrayReferenceDepthBoundary`。
- 构造顶层对象引用一个长度为零、起始位置恰好位于对象表末尾的数组，验证边界合法性。
- 验证该空引用数组仍然是嵌套复合对象：maxDepth=1 拒绝，maxDepth=2 接受；并检查 AST 子节点类型、空子项和引用元数据。
- 继续集中维护 Parser 测试文件；未修改生产代码。测试执行状态仍需有效 CI 日志确认。


## 2026-12-17 — Parser 输入快照契约

- 在既有 `parser/parser_test.go` 增加 `TestNewSnapshotsTokenSliceBeforeParsing`。
- 验证 `New` 创建 Parser 后，调用方修改原 token slice 的元素，不会改变后续解析出的 token 种类和值。
- 该测试锁定 Parser 构造函数文档承诺的 slice-copy 行为，防止调用方复用 Lexer token 缓冲区时引入隐蔽的解析结果变化。
- 仅增加测试与进度记录，未修改生产逻辑；需以可读取的 CI 日志或本地测试输出确认执行结果。


## 2026-12-17 — Parser Token Stream 边界诊断断言

- 强化既有 `TestParseTokenStreamBoundaries`，不再只检查“是否报错”。
- 分别断言空流/缺少 EOF、EOF 后存在多余 Token、数组/过程/字典未闭合的具体 SyntaxError 消息。
- 同时检查这些人工构造 Token 流的错误位置为零值，明确锁定 EOF 缺失与复合对象截断的诊断契约。
- 测试仍集中在 `parser/parser_test.go`；未修改生产代码。等待 CI 或本地真实测试输出。


## 2026-12-17 — Binary Token 截断诊断断言

- 强化 `TestLexBinaryPrimitiveTokensRejectEveryTruncatedHeaderAndPayload`，覆盖 int32/int16、float32、boolean、短/长字符串、fixed-point 和 homogeneous-array 的截断输入。
- 每个用例现在都验证错误类型为 `*LexError`、错误位置准确指向二进制 token 起点，并确保诊断消息非空。
- 测试继续集中在 `lexer/lexer_test.go`，没有增加新的测试文件。
- 本次仅更新测试与开发记录；尚未取得本地执行结果或可读取的 CI 日志。


## 2026-12-17 — Binary Object Sequence 诊断上下文断言

- 强化既有 `TestLexBinaryObjectSequenceRejectsMalformedInputs`：对每类损坏 BOS 输入断言返回 `*LexError`。
- 进一步锁定错误位置必须指向 BOS token 起点，错误消息必须保留 `binary object sequence:` 上下文前缀。
- 覆盖截断 header、长度异常、非法对象记录、引用越界、字符串/name 区域重叠等已有负向样例。
- 未增加测试文件；本次修改仍需 CI 实际执行验证。


## 2026-12-17 并发解析缓存回归补充

- Parser 测试新增并发失败缓存用例：16 个 goroutine 同时调用同一失败 Parser，断言所有调用共享同一 `SyntaxError`。
- 测试与既有成功路径并发缓存用例共同覆盖 `sync.Once` 的成功/失败两种结果路径。
- 测试文件仍集中在 `parser/parser_test.go`，没有新增测试文件。
- 当前仍缺少有效 Go Runner 执行日志；未确认编译、测试、race detector 或覆盖率报告结果。不得将语言解析覆盖率标记为 100%。


## 2026-12-17 — 当前解析覆盖率验证状态（CI Run 473）

- 当前主线：`main`；最新文档审计提交：`4ffbdced83fe78de39331ade1f696fa061b5ea08`。
- 测试组织符合约束：Lexer 相关用例集中于 `lexer/lexer_test.go`，Parser 相关用例集中于 `parser/parser_test.go`；未拆分出更多同模块测试文件。
- CI Run 473（`49986649139`）显示 workflow failure，但 job 的 `steps` 和 `logs_url` 均为空，未分配/未报告可检查的执行步骤。不能据此判定源码测试失败或通过。
- **覆盖率状态：未测量，不是 100%。** 目前没有可核验的 Go 语句覆盖率、race、vet 结果。
- 下一步验收命令仍为：
  - `gofmt -l $(find . -name '*.go' -not -path './vendor/*')`
  - `go test ./...`
  - `go test -race ./...`
  - `go vet ./...`
  - `go test -coverprofile=lexer.cover ./lexer && go tool cover -func=lexer.cover`
  - `go test -coverprofile=parser.cover ./parser && go tool cover -func=parser.cover`
- 获得实际报告后，只针对真实未覆盖分支扩展现有模块测试文件；语言语法清单覆盖与 Go 代码语句覆盖继续分开验收。


## 2026-12-17 — Lexer 换行状态清理

- 删除从未被赋值的 `pendingCR` 字段及其不可达分支，避免维护无效状态；CRLF 合并仍由 `advance` 的直接处理逻辑完成。
- 修改：`lexer/lexer.go`；沿用既有集中式换行测试，不新增测试文件。
- 提交：`1792c6af96b064c29232b583a0b62636949cb0ff`。
- 验证状态：等待 Go CI 的实际步骤与日志。当前解析语句覆盖率仍未测量，不能标记为 100%。


## 2026-12-17 — Lexer Token Kind 与错误格式补测

- 清理 `skipSpaceAndComments` 的无效 error 返回值，明确该函数只负责跳过空白和注释。
- 在集中测试文件 `lexer/lexer_test.go` 中补齐 `Kind.String()` 所有已定义 token kind、未知 kind 回退及 `LexError.Error()` 格式化断言。
- 相关提交：`0e714410dda2eb5b9b137281f424ab5c1bca86ad`、`86c69681e7a927a18fceaf51f821bacd46930995`。
- 最新 CI Run 480（提交 `86c6968`）仍返回 failure，但 GitHub API 未提供 job steps 和日志（均为 null）；无法判断是代码测试失败还是 Runner/日志服务异常。未取得有效 Go 测试和覆盖率报告，不得宣称通过或达到 100%。


## 2026-12-17 — 二进制载荷 CRLF 跨边界回归修复

- 已恢复 `Lexer.pendingCR` 与 `advance` 的配套处理。该状态被 `lexer/binary.go:advanceOpaque` 使用，用于正确处理 CR 位于二进制载荷末尾、LF 位于载荷之后的跨边界 CRLF。
- 既有集中测试 `TestLexBinaryPayloadCRAtBoundaryWithFollowingLF` 覆盖该情形及后续 token/EOF 位置。
- 修复提交：`e306667d4ed079011e5036cfc8b7158f72fe76a6`。
- 先前 `pendingCR` 删除造成的 CI failure 可能与该编译错误相关；仍须以修复后真实 CI 日志确认，当前不能报告测试通过或覆盖率数值。

## 2026-12-17 — Parser 任意 Token 流 Fuzz 补充

- 在 `parser/parser_test.go` 增加独立于 Lexer 的 `FuzzParserArbitraryTokenStreams`，随机构造 token kind、异常二进制对象序列载荷、异常 homogeneous array 载荷和不同 maxDepth，补充直接针对 Parser API 的健壮性入口。
- 测试文件仍只有模块集中式组织，不新增测试文件；本次不修改生产代码。
- 提交：`8b941861c003533bcebc5767da6bf96758d9da4b`。
- 最新可检查 CI Run 475（`49987012769`）仍为 failure；Job `test` 的 `steps=null`、`logs_url=null`。当前无法确认是 Runner 启动问题还是代码问题，不能据此声称测试失败或通过。
- **覆盖率仍未测量，绝非 100%。** 下一步必须取得可执行的 Go 环境或有效 Actions 日志，再运行完整测试、race、vet、Fuzz 和 Lexer/Parser 独立覆盖率报告。

## 2026-12-17 — Parser Fuzz 有效路径补充

- `parser/parser_test.go` 的 `FuzzParserArbitraryTokenStreams` 已扩展有效/非法 token 流种子，并在 BOS/HNA 载荷中同时构造可成功物化与应拒绝的数据形态。
- 本次提交：`82a96782a054f983f958fdaf03815f29280a5603`。测试仍集中在 Parser 单一主测试文件。
- 仍无可核验 Go 执行结果；不得把 Fuzz 种子扩展等同于 Fuzz 已运行，也不得报告 100% 覆盖率。

## 2026-12-17 — Parser Token 流 Fuzz 纳入 CI

- `.github/workflows/ci.yml` 现分别执行 `FuzzParserNeverPanics`（源代码→Lexer→Parser）和 `FuzzParserArbitraryTokenStreams`（直接 Token 流→Parser）。
- workflow 提交：`7add93816d00db5555d74916fdd473be71e9d85b`。待 Runner 正常启动后验证两项 Fuzz 是否实际执行。
- 当前仍没有可核验的 Go 测试、Fuzz、race、vet 或 coverage 结果；100% 目标未测量。

## 2026-12-17 — BOS Fuzz 边界增强

- 任意 Token 流 Fuzz 现对 BOS TopLevelCount 生成负值、空序列、合法计数和越界计数；数组引用生成自引用、合法子引用、末尾空引用及越界引用。
- 代码提交：`cd2177c56828639f04f32c355e15ede77e79cd7d`。未新增测试文件。
- 尚未获得有效 Go Fuzz/测试日志，覆盖率仍未测量。

## 2026-12-17 — BOS Fuzz 载荷选择器修正

- 修复任意 Token 流 Fuzz 的选择器耦合问题：BOS Token Kind 固定为 17 时，原先由同一字节导出的元数据无法变化；现在后续字节独立选择对象类型、顶层计数和数组引用。
- 增加可成功物化的 BOS 数组引用种子；提交：`58ee89ad663533e6d80c9f088ec4acd375825f4f`。
- 尚无实际 Go 测试/Fuzz/覆盖率数据，不能据此宣称测试通过或覆盖率达标。

## 2026-12-17 — Lexer Fuzz 区间不变量

- `FuzzLexerNeverPanics` 新增成功扫描 Token 的源偏移/区间/坐标检查，以及 EOF 必须精确位于源输入末尾的检查。
- Lexer Fuzz 种子已覆盖主要二进制 Token/BOS 对象图形态，当前未发现选择器耦合问题。
- 提交：`cf58bad331ce3b93043373498fbd5481425f4756`。实际测试、竞态、Vet 与覆盖率仍待有效 Runner 结果确认。

## 2026-12-17 — Lexer Fuzz 坐标与 Token 原文校验

- 成功扫描结果现额外校验 Token 坐标单调、结束坐标不早于开始坐标、Token.Text 与原始输入区间一致；此前的偏移边界及 EOF 末尾约束保留。
- 提交：`04bd868bdd99f2eed67514395a07aa02584452d5`。CI 执行与覆盖率尚未获得可核验证据。

## 2026-12-17 — Parser BOS 对象图回归测试

- 新增共享引用重复展开、自循环引用有限截断、嵌套数组深度边界测试，均集中于 `parser/parser_test.go`。
- 提交：`4c5e549e6a74c13db8f13ac27c876701e7d1becf`。当前没有可信的测试执行和覆盖率结果。

## 2026-12-17 — Parser AST Fuzz 不变量

- 任意 Token 流 Fuzz 对成功解析的 AST 增加递归结构检查，覆盖节点类型、起始 Token 类型及 Atom 无子节点约束。
- 代码提交：`da63cd6fec6c85ecb7e11212db5b0b274fc6d550`。实际执行结果待 CI 可用 Runner 验证。

## 2026-12-17 — 源码 Fuzz 混合复合 AST 校验

- `FuzzParserNeverPanics` 新增数组/过程/字典交错嵌套种子，并校验成功解析 AST 的节点类型一致性、Atom 叶节点约束和默认深度上限。
- 代码提交：`3c30a52e62d90428a0b7612f1cdd5281f7555089`。尚未获得实际 Go 执行和覆盖率数据。

## 2026-12-17 — Parser 同级复合对象深度预算

- 新增同级复合对象回归测试，覆盖 Array、Procedure、Dictionary、BOS 和 Homogeneous Number Array 在 maxDepth=1 时依次解析。
- 验证深度计数在每个顶层复合对象结束后释放；代码提交：`b07d3fbebd66729aea7c88473a66c8c0f7eaa867`。
- 尚未获得有效 Runner 测试结果及覆盖率报告。


## 2026-12-17 — Parser 测试去重审计

- 对照现有 parser/parser_test.go 的测试清单，确认 nil receiver、Token 切片快照、Parse 成功缓存和未知 Token Kind 均已有同等测试覆盖；本轮撤销重复用例，避免无效膨胀测试文件。
- Parser 测试仍集中在单一模块文件。下一步应以实际覆盖率报告定位未命中分支，而不是继续堆叠重复用例。
- 最新 CI Job 未分配 Runner（runner_id=0，steps 为空），当前无法据此获得可信覆盖率。


## 2026-12-17 — 覆盖率报告前移

- 调整 `.github/workflows/ci.yml`：Lexer 与 Parser 覆盖率采集移至基础测试之后、Race/Fuzz/Vet 之前，避免扩展检查失败时完全丢失覆盖率数据。
- Lexer、Parser 覆盖率分别运行且设置 `if: always()` / `continue-on-error`，尽可能独立生成 profile；报告与 artifact 上传也允许在前序步骤失败后执行。
- 当前提交尚未获得 Runner 执行结果，不能据此声称 profile 已生成或覆盖率已测量。


## 2026-12-17 — 覆盖率采集前移后的 CI 重试

- CI 配置与文档已推送至 `main`；最新提交 `8b967a512742a67c80090943f620c3e989844316` 对应 Run 526（`49990516900`）第二次尝试仍在 Job 启动前失败。
- Job `154092880400` 的 `runner_id=0`、`steps=[]`，没有日志或 Go 命令执行记录；不能据此判断 YAML/Go 测试结果，也未产生可验证覆盖率。
- 下一步需在 Actions Runner 恢复后确认覆盖率步骤是否独立生成 Lexer/Parser profile，再按函数/语句报告补齐缺失路径。


## 2026-12-17 — BOS 数组引用校验去重

- `binaryObjectNode` 在对象类型校验阶段一次性验证并保存 Type 9 的 `BinaryArrayReference`，后续数组物化复用该值，删除重复且在正常控制流下不可达的二次类型断言错误分支。
- 未改变合法/非法载荷的接受规则；现有 `TestParseBinaryObjectSequenceRejectsMismatchedObjectPayloadTypes` 与数组引用边界测试覆盖相应校验行为。
- 代码提交：`13555d314b6d80b70f8fb2b74b286d048a8f575f`。Go 测试与覆盖率仍需有效 Runner 实际执行确认。


## 2026-12-17 — BOS 引用重构后的 CI 状态

- 最新 main HEAD `fa9c7b2263811d04a3d495eec8f838bc79341239` 已触发 Run `49990802104`；Job `154093718507` 在启动后立即失败，`runner_id=0`、`steps=[]`。
- 没有 Go 命令执行记录，故本次重构尚未获得编译/测试验证，也没有新的覆盖率报告。后续仍需 Runner 可用后验证。


## 2026-12-17 — Lexer 测试去重审计

- 对照 `TestKindString` 与 `TestKindStringNamesEveryTokenKind`，确认二者覆盖相同的 Kind 值、期望字符串和未知 Kind 默认值，属于完全重复测试。
- 删除后者，保留前者的完整枚举覆盖；没有删除独有断言，也没有新增测试文件。
- 代码提交：`6f06d27530303b7778f839a594407ffbf5fdde5c`。CI Runner 仍需实际执行以确认完整测试结果。


## 2026-12-17 — Lexer 去重提交后的 CI 结果

- 最新 main HEAD `daeb181b026e5d86fc2eaa33b46b75c304a3424b` 对应 Run `49990986838` / Job `154094333355`。
- Job 在启动阶段失败：`runner_id=0`、`steps=[]`，未执行 checkout、Go 测试或覆盖率采集。
- Lexer 测试函数数从 103 降为 102（保留全部独立断言）；这只是源码静态计数，不代表测试通过或覆盖率结果。


## 2026-12-17 — Lexer opaque CRLF 跨段边界测试

- 为 `advanceOpaque` 增加集中式回归测试，分别覆盖 CR 位于一个 opaque segment 末尾、下一个 segment 以 LF 开始，以及下一个 segment 以普通字节开始两种后续情况。
- 断言第一段结束时的 offset/line/column、CRLF 待处理状态，以及第二段完成后的最终坐标，直接覆盖 `pendingCR` 跨多次 opaque 消费的分支。
- 测试位于既有 `lexer/lexer_test.go`，未新增文件。提交：`6f0ac0cf47cfbaa9307673b2f8a9dff9462fd6b1`。
- 尚未获得 Go 执行结果；CI Runner 状态待本次提交后复查。


## 2026-12-17 — opaque CRLF 回归提交后的 CI

- 最新 main HEAD `ecfe5b3557d9cfd0b4db218247ac13c71e56d03e` 对应 Run `49991215269` / Job `154095058383`。
- Job 启动即失败，`runner_id=0`、`steps=[]`；未执行 checkout、Go 测试、Race、Fuzz、Vet 或覆盖率采集。
- 新增回归测试已确认存在于 main 源码，但尚未通过 Go 工具链执行验证。


## 2026-12-17 — 扩展 opaque CRLF 跨段状态矩阵

- 扩展 `TestAdvanceOpaquePreservesCRLFAcrossSegments`，增加 CR 后紧接 CRLF 的连续分段场景；逐段断言 `pendingCR` 状态，最终验证两个换行事件及 offset/line/column。
- 保留在 `lexer/lexer_test.go` 单文件集中管理，没有新增测试文件。
- 代码提交：`1bed9e91cdec276e89395e7d4a9e051d06438cd9`；随后细化逐段状态断言：`8e3824eeb144c968ae96f6941c63e556cdeb67ed`。
- Go 测试尚未执行；需等待 CI runner 正常启动后获取真实结果。


## 2026-12-17 — 扩展 CRLF 测试后的 CI 状态

- 最新 main HEAD `0586b37ffcd2c9cc57188c4a72c265cd6edb6bbe` 对应 Run `49991410942` / Job `154095706888`。
- Job 在 runner 分配前失败：`runner_id=0`、`steps=[]`。没有执行 checkout、gofmt、Go 测试或覆盖率命令。
- 本轮新增测试尚未获得执行验证；CI 故障仍属于 runner 基础设施层面，不能归因于代码测试失败。


## 2026-12-17 — Lexer 数值转换范围边界测试

- 在既有 `lexer/lexer_test.go` 新增 `TestParseNumberIntegerRangeAndOverflow`，集中覆盖 int64 最大/最小值、超出 int64 后转 float64、radix uint64 最大位模式、radix uint64 溢出，以及十进制浮点转换溢出。
- 该测试补充 `parseNumber` 中 ParseInt 成功/失败、ParseUint 成功/失败及 ParseFloat 成功/失败的边界路径；未新增测试文件，也未修改生产代码。
- 提交：`f2a09ce9f6cbdb59cbb2b411532bc6a1a8cea4e1`。尚未取得 Go 执行结果，不能据此报告覆盖率数字。


## 2026-12-17 — 数值边界测试提交后的 CI

- 最新 main HEAD `4b88dd990a032fa9f963cb7887c206cd5df8b83c` 对应 Run `49991568233` / Job `154096216298`。
- Job 仍在 Runner 启动前失败：`runner_id=0`、`steps=[]`；没有执行 checkout、gofmt、Go 测试或覆盖率采集。
- 新增数值边界测试已确认位于 main，但尚未由 CI 或本地 Go 工具链执行验证。


## 2026-12-17 — Parser 复合对象深度清理路径

- 在既有 `parser/parser_test.go` 新增 `TestCompositeDepthRestoredAfterDirectParse`，对数组与字典的成功解析、遇到不匹配结束符、遇到 EOF 未闭合等路径，断言递归深度计数在返回后恢复为 0。
- 继续复用 Parser 模块现有测试文件；未新增测试文件，未修改生产代码。
- 提交：`eb7eb0ee2a0105ab3ab66adb3c21b357a1d3492a`。测试尚未由 Go 工具链执行。


## 2026-12-17 — BOS 引用路径失败清理

- 在既有 `parser/parser_test.go` 新增 `TestBinaryObjectNodeCleansReferencePathAfterFailure`：根数组引用递归展开到不支持的子对象时，验证错误返回后当前递归路径 map 已撤销本层标记，同时保留调用方预置的路径项。
- 覆盖 `binaryObjectNode` 中递归引用路径的 defer 清理分支；未修改生产代码、未新增测试文件。
- 提交：`e0ac0fb57848a4235086a31d010c842f89ca706b`。未执行 Go 测试。

## 2026-12-17 — Parser CRLF 源位置回归

- `parser/parser_test.go` 已增加 CRLF 多行复合结构位置测试，覆盖数组、名称、字符串 Token 的原文、offset、line、column。
- 测试集中规则保持不变：不拆分新测试文件。
- 相关提交：`4c15e6a7be78fc9107b6107048ece615ae00e068`、`cd7dc020f08454ad73934940a5651d5a95a25f56`；开发日志提交：`6a2769d9d5c41646cdf09a1fd1b4f5d66a67d046`。
- CI 最新 Job 在 Runner 启动前失败，`runner_id=0` 且无 steps；尚无 Go 测试与覆盖率实测结果。

## 2026-12-17 — Binary Object Sequence executable/literal 属性

- Parser AST `Node` 新增 `Executable` 字段，保留 BOS 对象记录中数组与字符串的执行属性；BOS 根数组标记 executable，名称继续通过 Name/LiteralName token kind 区分。
- ASCII procedure 节点标记 executable，方括号数组节点标记 literal。
- 回归测试已集中追加至 `parser/parser_test.go`。实现提交 `d7f4f7c650aaf8bdb3c5c0d791d87ce3b5802940`，测试提交 `73bd12cfa3fec4aa1022ba4cc8f878ff7e521c36`，开发日志提交 `14c567d22e1c2d2d6e07ea82008cd27c982586f4`。
- CI Job 仍在 Runner 启动前失败（无 steps）；新增用例未取得 Go 执行结果，不能标记为测试通过或覆盖率达标。

- 补充：Binary Token 145/146 的 `EncodedSystemName.Literal` 也映射为 AST 的 executable 属性，避免编码系统名称在 Parser 阶段丢失属性；回归测试 `TestParseEncodedSystemNamePreservesExecutableAttribute` 已加入。
- 后续提交：`2f40e998c00048ed7301c169c85ca13b5c577e9c`（实现）、`177215050292247480064a65bb7e41afe10bdcc9`（测试）、`e0de7ab24efd33fc571a67fb1ed245453839847a`（开发日志）。

- 后续完善：Binary Token 145/146 的 `EncodedSystemName.Literal` 也映射至 AST `Node.Executable`；`Node` 字段已按 gofmt 对齐。相关提交：`2f40e998c00048ed7301c169c85ca13b5c577e9c`、`177215050292247480064a65bb7e41afe10bdcc9`、`ec0c942950b7f5b48bfaba87bbb576e73bebb8f5`。
- 当前 main 已包含以上实现、测试与记录；CI Job 仍在 Runner 启动前失败，无测试步骤/日志。测试结果和 Go 覆盖率均未验证。


## 2026-12-17 — 最新 Parser 语义修复

- 已修复 BOS Type 3 未解析 EncodedSystemName 的 AST 执行属性来源：严格按 EncodedSystemName.Literal 还原，避免通用对象记录标志与 payload 语义不一致。
- 新回归测试追加在 parser/parser_test.go，继续保持 Parser 单一主测试文件组织。
- 最新代码提交：afffe18fedf22e3bfd242e77ee05d3b3fa5333bd。
- 验证状态：CI job 在 Runner 分配前失败，runner_id=0 且 steps=[]；没有实际 Go 测试或覆盖率报告。100% 解析覆盖率仍是目标，当前不能确认达成。


## 2026-12-17 — Parser Atom Token 覆盖补充

- parser/parser_test.go 新增 atom token 矩阵测试，覆盖 parseObject 全部合法原子 token 分类及执行属性，并增加未知 token kind 错误位置测试。
- 最新测试提交：422d05cd1c7a84d6076a6ac1e9917834d612612a。
- 测试文件仍按模块集中，不拆分文件。
- CI 当前受 GitHub Actions Runner 启动/日志不可用影响，未取得本轮 Go 测试和覆盖率结果；100% 解析语句覆盖率尚未验证。


## 2026-12-17 — 测试完整性复核

- 修复新旧未知 Token 测试函数重名，新增用例现命名为 TestParseRejectsUnknownTokenKindPreservesPosition。
- 静态扫描 parser/parser_test.go 的 93 个 Test/Fuzz 函数名，未发现重复名称。
- 最新代码修正提交：5eb2a423380c2484dfc6342148f40eccf360212e。
- CI 仍未实际启动测试步骤；不将静态检查当作测试通过，100% 解析覆盖率仍待真实覆盖率报告确认。


## 2026-12-17 — Parser 复合结构入口校验

- parseComposite / parseDictionary 增加 nil、空流和 opener 前置条件检查，避免内部入口被错误调用时直接 panic。
- 新增集中式回归测试 TestCompositeParserEntryGuards（7 个异常入口场景）。
- 相关提交：ad2cb8f、58ed009、fcf8d6a、1a71972。
- 尚未取得本轮 gofmt/go test 实际执行结果；CI job steps 不可读取，100% Parser/Lexer 语句覆盖率仍未验证。


## 2026-12-17 — 复合结构分隔符契约

- parseComposite 现同时校验 NodeKind、起始 Token 和结束 Token 契约：数组对应 []，过程对应 {}。
- TestCompositeParserEntryGuards 增加 ArrayNode/ProcedureNode 与错误 closing Token 的双向回归场景。
- 提交：2a1906b、db27503。
- Go 测试、race、vet 与语句覆盖率仍未取得实际执行报告；100% 解析覆盖率未验证。


## 2026-12-17 — Parser 对象入口 nil 防护

- parseObject 增加 nil receiver 检查，避免直接调用内部入口时发生 nil dereference panic。
- nil receiver 回归断言并入 TestParseObjectWithoutTokens，未增加测试文件。
- 提交：388864f、f0eb940。
- Go test / race / vet / coverage 尚未得到有效 Runner 执行结果，100% 解析覆盖率未验证。


## 2026-12-17 — Parser 内部遍历入口 nil 防护

- parse() 增加 nil receiver 检查，避免内部直接调用时因访问 current() 而 panic。
- 回归断言并入现有 Parser 测试，不增加测试文件或测试函数。
- 提交：10483dc、977d649。
- 测试、Race、Vet 与 Lexer/Parser 覆盖率仍需 CI Runner 恢复后验证；100% 解析覆盖率尚未验证。


## 2026-12-17 — Lexer nil receiver 防护

- Lexer.Next() 增加 nil receiver 检查，返回 LexError("nil lexer")；Lexer.All() 通过 Next() 自动获得同样保护。
- 在现有 lexer/lexer_test.go 增加一个回归测试覆盖两个入口，没有新增测试文件。
- 提交：e19475d、3b0285e。
- Go test / race / vet / coverage 尚未取得有效 Runner 执行结果，解析覆盖率 100% 目标尚未验证。


## 2026-12-17 — BOS Type 6 immediately evaluated name 修正

- 已修复 Type 6 被错误套用普通 encoded system name literal/executable 位的问题；规范依据为 PLRM 第三版 §3.14.3。
- 回归覆盖已合并进 `parser/parser_test.go` 现有测试，未新增测试文件。
- 代码：`418430b6c8a123168380a9755ad60565ccb189d4`；测试：`cdbe3124343b20305c61a42959e3d0c739d2490b`。
- 测试执行和语句覆盖率仍待可用 Runner；语言解析 100% 尚未达成/验证。


## 2026-12-17 — BOS Type 6 Lexer 属性回归

- Lexer 测试新增 Type 6 系统名称索引两种 attribute bit 的成对验证，并覆盖 unresolved 与 resolver 两种扫描模式。
- 测试集中在 `lexer/lexer_test.go`；提交：`c669e782517764c57930da9d4929c64bc92b9ca0`。
- 测试执行与覆盖率仍未验证。

## 2026-12-17 — BOS Type 6 Parser 集成验证项

- 补充 Parser 集成回归：系统名称解析器将 Type 6 索引解析为普通名称后，AST 仍保留 `ImmediatelyEvaluatedName`，且节点不得变为 executable；测试沿用 `parser/parser_test.go` 的既有用例 `TestParseResolvedBinaryObjectSequenceNames`。提交：`38e1a98e395ffb153ed83c4ba8897d268f54f509`。
- 该回归已提交，尚待 CI Runner 实际执行。

## 2026-12-17 — BOS 名称属性矩阵

- 扩展既有 `TestParseBinaryObjectSequencePreservesNameExecutionAttributes`：增加 Type 3 literal 普通名称，以及 executable 位为 1 的 Type 6 普通字符串名称；验证 Type 3 保留属性、Type 6 AST 始终为 `ImmediatelyEvaluatedName` 且不继承 executable 位。测试仍集中在 `parser/parser_test.go`。提交：`c20f1dfab4d07d42b2847371b1db300f1d62af8b`。
- 测试提交后仍需在 Runner 可用时执行完整测试与覆盖率。


## 2026-12-17 — BOS resolver 索引边界
- 扩展系统名称 resolver 边界测试：对 BOS Type 3 与 Type 6 分别传入最大 `uint32` 索引（`0xffffffff`），验证 resolver 收到的索引不发生截断/符号转换，且可正常解析。测试合并在既有 `lexer/lexer_test.go`。提交：`3c77b8ab9e7b2b43cf292a0ce557e39cd36cb23c`。
- CI 尚未提供可执行 Runner 的成功测试结果；覆盖率状态不变。


## 2026-12-17 — BOS 字符串/名称部分重叠覆盖
- 新增 `TestLexBinaryObjectSequenceOverlappingStringAndNameStorageAcrossEncodings`：在 BOS Type 5 字符串与 Type 3 名称之间构造合法的部分重叠数据区（字符串 `abcd`、名称引用后缀 `cd`），覆盖 128/129/130/131 四种 BOS token 编码，并验证解码值、token 类型和总长度。测试继续归并在 `lexer/lexer_test.go`。提交：`a175165287a74d9bcaa14b0e0738025382decb0d`。
- 尚待 CI Runner 执行，未取得实际测试与覆盖率结果。


## 2026-12-17 — BOS 最早数据偏移边界
- 新增 `TestLexBinaryObjectSequenceFindsEarliestSharedDataOffset`：验证对象记录按非单调顺序引用字符串数据区时，解码器仍以最早偏移确定记录区边界；覆盖四种 BOS 编码。测试数据采用第一条记录指向后段、第二条记录回指数据区起点的布局，验证记录计数与两个引用值。测试集中维护在 `lexer/lexer_test.go`。提交：`d6d6b575d7e2738e4e7d0adc7569421f6829cf09`。
- 本轮测试尚未获得 Runner 执行结果，不能据此确认测试通过或覆盖率数值。


## 2026-12-17 — BOS 字符串重叠子区间覆盖
- 新增 `TestLexBinaryObjectSequenceSharedStringStorageWithDifferentLengths`：验证两个 Type 5 字符串可引用同一数据区中的不同长度重叠子区间（`abcd` 与 `cd`），并覆盖四种 BOS token 编码。测试归并于 `lexer/lexer_test.go`。提交：`f00bc025d3f815700368d97ba46d7c34b4cc7169`。
- 尚未获得本轮测试实际执行结果；不报告未经验证的测试通过或覆盖率数据。


## 2026-12-17 — BOS 字符串末尾边界覆盖
- 新增 `TestLexBinaryObjectSequenceStringEndingAtSequenceBoundary`：验证 Type 5 字符串从对象记录区之后开始，并且最后一个字节恰好是 BOS 序列最后一个字节时可被完整解码；覆盖 128/129/130/131 四种编码。测试集中维护于 `lexer/lexer_test.go`。提交：`a9d3b06598fb6e8fd118d7d2818246b11dde3045`。
- 本轮没有可用 Runner 执行结果；测试状态仍为待执行。


## 2026-12-17 — 注释行结束符修正
- 修复注释终止规则：Form Feed（FF，`\\f`）仍是 PostScript 空白，但不终止 `%` 注释；注释仅在 CR、LF 或 CRLF 结束。新增 `TestLexFormFeedDoesNotTerminateComment`，同时验证 FF 在注释外仍可分隔 token。实现提交 `e0065e9f7dad6d518701534248561647c9f476a6`，回归测试提交 `713c4295e6021235dc1fbc2f63a6708765ad955b`。
- 尚未获得可运行的 Actions Runner；Go 测试和覆盖率仍待执行。


## 2026-12-17 — Parser 内部边界测试补充

- 在既有 `parser/parser_test.go` 增加 `TestParserInternalBoundaryHelpers`，覆盖 nil receiver 的内部 `parse`/`parseObject` 入口，以及 `current`/`endPosition` 的空流、当前 token、流结束三种状态。
- 测试按模块集中维护，没有新增测试文件。提交：`8b644123e4bb738c5266a76a131be147da265649`（测试排版整理；功能测试提交：`251082ef3194c2e8928dbba5c667b037e4192ff4`）。
- GitHub Actions Run 704（两次尝试）均在 Runner 分配前失败：job 没有 steps，runner ID 为 0，日志下载返回 BlobNotFound。未取得 gofmt/go test/race/vet/coverage 的实际执行结果。
- 语言解析 100% 语句覆盖率仍未验证；不得将静态源码审查或测试数量当作覆盖率证明。


## 2026-12-17 — BOS 名称属性矩阵断言修正

- 修复 `TestParseBinaryObjectSequencePreservesNameExecutionAttributes` 中 AST 子节点数期望值：BOS 顶层对象数和属性矩阵均为 6，原断言误写为 4。
- 静态复核 Parser 测试文件中的 Test/Fuzz 函数名，无重复名称；这不替代编译和运行测试。
- 修正提交：`302230d306faabb70600c6b7183a7b79ddeb569c`；记录提交：`11acda2b52a12336b74aefa5d4017520c7a4b94e`。
- 最新 CI Run 708 的 Job 仍为 `steps=null`、`logs_url=null`，没有可核实的 Go 测试执行结果。覆盖率仍未测量，100% 目标未验证。


## 2026-12-17 — Parser / Lexer 持续审查与 CI 重试

- 复核 `parser/parser.go`、`lexer/lexer.go`、`lexer/binary.go` 与对应集中测试文件；此前发现的 BOS 名称属性矩阵子节点数断言已修正为 6。
- 复核 Lexer 二进制对象序列解码的头部长度、记录区边界、数组引用范围、字符串/名称数据偏移、固定点表示及 CRLF 跨 token 边界处理；现有测试已包含相应边界用例，本轮没有发现足以支持修改生产逻辑的新缺陷，因此不做猜测性改动。
- 对 Run 709 对应 Job 执行单 Job 重试后生成 Run 710，仍在任何步骤执行前失败；Job steps 为空，日志 URL 为空，覆盖率 artifact 也不存在。当前无法获得真实 `go test` 或 `go tool cover` 结果。
- 当前覆盖率目标仍是 Lexer / Parser 各自 100% 语句覆盖；在恢复可执行 Runner 并取得 profile 前，不宣称达成。


## 2026-12-17 — BOS 非法对象字段与计数边界测试

- 在既有 `lexer/lexer_test.go` 的 BOS 畸形输入表中补充 Boolean、Null、Mark 对象的非零保留长度字段用例，验证这些类型的未使用字段必须拒绝非零值。
- 补充 `decodeBinaryObjectSequence` 的顶层对象数超过 payload 可容纳记录数的直接边界测试；没有新增测试文件，Lexer 测试仍集中维护。
- 测试提交：`fc4f2329d0d275c65eafb9b9ef81e2699524ca9e`。
- 对应 GitHub Actions Run 目前仍在初始化后立即失败：Job steps 为空，日志下载返回 BlobNotFound，未产生可用的 Go 测试日志或覆盖率 Artifact。新增用例尚未获得实际执行验证。
- Lexer / Parser 100% 语句覆盖率目标仍未验证；不能以测试用例静态存在代替运行结果。


## 2026-12-17 — Parser BOS 载荷类型契约测试

- 在现有 `parser/parser_test.go` 增加 `TestBinaryObjectNodeRejectsInvalidPayloadShapes`，覆盖 Null、Integer、Real、Name、ImmediatelyEvaluatedName、Boolean、String、ArrayReference、Mark 九类 BOS 对象与错误 Go 值类型的组合。
- 同时校验这些无效载荷返回 `*SyntaxError`，并保留 BOS 源位置；测试仍集中在 Parser 模块现有文件中。
- 测试提交：`d4616083c981642bb3b6b0f0175b010e68ca3b7c`。
- 本轮仅做静态检查和 GitHub 文件提交；尚未获得 Go 编译、测试或覆盖率 profile 的可用执行结果。当前 CI Runner 的 steps/logs 初始化故障仍需解决，100% 语句覆盖率目标未验证。


## 2026-12-17 — Lexer / Parser 第二轮静态分支审计

- 重新逐段检查 `parser/parser.go` 的 token 分派、复合对象闭合、EOF 校验、最大嵌套深度、BOS 对象物化和 HomogeneousNumberArray 元素校验。
- 对照现有集中式测试，确认已存在覆盖：未知/非法 Token、EOF 缺失及尾随 Token、复合对象错配与未闭合、深度边界、BOS 各对象类型与载荷类型、数组引用越界/递归/共享引用，以及均质数值数组的非法元素。
- 检查 `lexer/lexer.go` 与 `lexer/binary.go` 的字符串转义、十六进制/ASCII85、数值语法、二进制整数/定点/实数、系统名称、均质数组、BOS payload 边界和 CRLF 跨 opaque payload 处理。对照现有测试，主要分支已有针对性用例；本轮未发现足以支持修改生产代码的确定性缺陷，因此没有进行猜测性改动。
- 当前 GitHub Actions 的历史 Run 714 仍为 Job 初始化失败（steps/logs 均不可用）；本轮也未取得可运行的 Go 环境。不能据静态检查推断测试通过或覆盖率数值，100% 目标继续保持未验证状态。
- 本轮为审计记录提交，不代表新增测试已经执行。


## 2026-12-17 — Lexer / Parser 覆盖率攻坚状态复核（Run 716）

- 当前 main HEAD：`93d0a4737df7671939c88c402ed923b5acc4822e`；对应 Go CI Run 716（`50002624357`）。
- Run 716 的 `test` Job 结束为 failure，但 GitHub 返回 `runner_id=0`、`steps=null`、`logs_url=null`；未执行 checkout、gofmt、`go test ./...`、race、fuzz、vet 或 Lexer/Parser 覆盖率采集。该结果属于 Runner 启动/分配链路不可观测，不能据此判断代码测试失败或通过。
- 本轮再次核对集中测试组织：Lexer 测试保留在 `lexer/lexer_test.go`，Parser 测试保留在 `parser/parser_test.go`；不为单个边界场景拆分测试文件。
- Parser 现有用例已覆盖 token 分类、复合结构/EOF/深度、BOS 对象物化与载荷契约、数组引用范围/递归/共享引用、并发缓存和源位置等主要路径。静态审查不替代语句覆盖率 profile，本轮不做无证据的生产代码改动。
- 下一步仍以恢复可执行 Go Runner、取得 `lexer.cover` 与 `parser.cover` 为先；随后严格按未覆盖语句逐项补测，分别达到 100% 语句覆盖率后再进入后续解释器阶段。


## 2026-12-17 — Runner 独立诊断触发修正

- 复核发现 `.github/workflows/runner-diagnostic.yml` 实际仅配置 `workflow_dispatch`，与此前开发记录中“每次推送 main 自动触发”的描述不一致。
- 已补充 `push.branches: [main]`，保留手动触发入口；最小 Smoke Test 仍只运行 shell 标记、`uname -a` 与 UTC 时间，不安装依赖、不 checkout 项目、不运行 Go 测试。
- 提交：`9362f7164e51d0ad4f5f05409d0f16b03e289115`。
- 提交后立即查询尚未返回关联 workflow run；需稍后复查。该修改本身不代表 Runner 已恢复，也不构成测试通过证据。


## 2026-12-17 — Runner 自动诊断实测（Run 721 / Diagnostic Run 9）

- main 推送触发后，独立 Runner Diagnostic Run 9（`50003055289`）与 Go CI Run 721（`50003055334`）均已结束为 failure。
- 两个 Job 分别为 `154133774176`、`154133774117`，均返回 `steps=null`、`logs_url=null`；独立 Smoke Test 也未执行任何 shell step。
- 因最小诊断 workflow 与项目 CI 同时在 Runner step 初始化前失败，当前证据指向 GitHub Actions Runner 分配/启动层，而非 Go 源码测试断言；仍不能判断源码测试是否通过。
- 下一步：需在 GitHub 仓库 Actions 页面检查 Hosted Runner 使用限制、账单/额度、组织/仓库 Actions policy 与服务状态；本连接没有 workflow dispatch 或仓库设置读取/修改接口，不能代替仓库所有者更改这些设置。
- Lexer / Parser 100% 语句覆盖率目标不变；在获得可执行测试 profile 前不报告覆盖率数字。


## 2026-12-17 — Failed Runner Job 重试复核

- 对 Runner Diagnostic Run 10（`50003103428`）和 Go CI Run 722（`50003103476`）执行 GitHub Actions failed-job retry。
- 重试后 Diagnostic Job（`154134216042`）仍立即 failure；Go CI Job（`154134229758`）也随后 failure。两者仍为 `steps=null`、`logs_url=null`，没有可下载的执行日志。
- 因独立 smoke test 与完整 CI 在重试后仍未进入 step 阶段，不能将故障归咎于 Go 测试或解析器实现。此轮未改生产代码、未伪造测试/覆盖率结果。
- 已复核 CI 流程本身：Go 1.22.x、gofmt、`go test ./...`、Lexer/Parser 独立 coverprofile、race、三组 fuzz 和 vet 均配置在 Job steps 中；但 Runner 未启动，以上步骤均未执行。


## 2026-12-17 — CI Run 723 与本地执行环境复核

- 最新 main push 的 Go CI Run 723（`50003243835`）与 Runner Diagnostic Run 11（`50003243800`）均为 failure；Job `154134388222` 与 `154134387857` 均无 steps、无 logs_url，仍未启动执行步骤。
- 本轮检查本地辅助执行环境：存在 Go 1.23.2，但没有仓库工作副本；尝试从 GitHub 克隆 main 因当前执行容器 DNS 无法解析 github.com 而失败。因此没有在本地运行 Go 测试，也没有覆盖率数据。
- 再次静态核对 Parser 主要分支与集中式测试，现有测试已覆盖大部分显式防御分支；在没有 coverprofile 的情况下，无法可靠区分真正未覆盖语句与已覆盖语句，不追加猜测性重复测试。
- 当前继续阻塞于外部代码获取/Runner 启动环境。需要恢复 GitHub Hosted Runner 或提供可访问仓库的 Go 执行环境后，才能完成 go test ./... 与 Lexer/Parser 100% 语句覆盖率攻坚。

- 进一步请求 Run 723 / Run 11 的 Job 日志下载接口，GitHub 返回 404 BlobNotFound；步骤接口仍返回空数组。说明失败 Job 未产生可下载日志，无法从日志判定 runner 的底层拒绝原因。


## 2026-12-17 — Parser nil BOS 序列防御分支补测

- 在既有 `TestBinaryObjectNodeErrorsPreserveSourcePosition` 表驱动用例中加入 `nil-sequence` 场景，直接覆盖 `binaryObjectNode` 对 nil `*BinaryObjectSequence` 的错误处理，并验证错误仍保留调用方传入的源位置。
- 测试继续集中在 `parser/parser_test.go`，没有新增测试文件；实现逻辑未做无依据改动。
- 测试提交：`dd0772cea95685a4fbc7459e4354c5445aefa3f4`。
- 当前 Actions Runner 初始化故障仍在：最近可观察的 Go CI Run 749 的 Job 为 failure，`steps=null`、`logs_url=null`，未进入测试步骤。本次新增测试尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量，不宣称达成。


## 2026-12-17 — Lexer / Parser 全量分支复核与 CI Run 752 复查

- 再次逐项对照 `parser/parser.go` 与 `parser/parser_test.go`：token 分派、复合结构入口校验、错配闭合、EOF/缺失 EOF、深度限制、BOS 各对象类型/载荷/数组引用/递归路径、均质数组元素校验、缓存与并发入口均已有对应集中式用例。
- 对照 `lexer/lexer.go`、`lexer/binary.go` 与 `lexer/lexer_test.go`：词法字节类别、数字语法、名称转义、字符串/Hex/ASCII85、二进制原语、BOS 头部/对象记录/数据区偏移/名称解析/引用范围/行列位置等均有针对性测试。没有 coverprofile，无法据此断言 100% 或准确指出剩余未覆盖语句；本轮不为覆盖率数字猜测性增加重复测试。
- 最新 Go CI Run 752（`50006263337`）和 Runner Diagnostic Run 40（`50006263286`）均 failure；两者 Job 分别为 `154144406486`、`154144404820`，GitHub 仍返回 `steps=null`、`logs_url=null`。测试和 smoke test 均未进入 step 阶段，未产生可用日志或覆盖率 Artifact。
- 本轮未改生产解析逻辑，也未声称测试通过。下一步需要恢复 Hosted Runner 或提供可执行 Go 环境，取得 `go test ./...` 与 Lexer/Parser 独立 coverprofile 后，按真实未覆盖语句补测。


## 2026-12-17 — Go CI Run 754 与本地执行环境复核

- 复查最新文档提交 `9ef44d9ca8d490120c4f916a45e0b0c9b0cdbdb8` 触发的 Go CI Run 754（`50006494000`）及 Runner Diagnostic Run 42（`50006493992`）。两个 Job 均 failure，Job `steps=null`、`logs_url=null`，仍未进入任何测试步骤。
- 尝试在当前执行容器浅克隆 `main` 并执行 `go test ./...`，但容器无法解析 `github.com`（DNS failure），仓库未能克隆，因此本地测试也未执行。
- 继续静态对照 Lexer 的词法入口、数值语法、字符串/Hex/ASCII85、二进制扫描和 BOS 解码函数及集中测试。现有测试已覆盖大量边界，但没有可执行环境和 coverprofile，无法严谨定位剩余未覆盖语句；不虚报覆盖率，不做猜测性生产代码修改。
- 当前明确阻塞：GitHub Hosted Runner 未启动步骤，当前容器无法访问 GitHub。需要恢复其中任一执行通道，才能运行完整测试并采集独立 Lexer/Parser 覆盖率。


## 2026-12-17 — 重试 GitHub Actions 失败 Job（Run 756 / 44）

- 确认 `.github/workflows/ci.yml` 已配置完整验证链：gofmt、`go test ./...`、Lexer/Parser 独立 coverprofile、coverage 汇总与 Artifact、race、三组 fuzz、vet；本轮未发现 CI 步骤配置缺失。
- 对 Run 754 的 Go CI 与 Run 42 的 Runner Diagnostic 执行 GitHub Actions failed-job rerun，API 接受重试；重试后分别生成 Go CI Run 756（`50006726284`）和 Runner Diagnostic Run 44（`50006726139`）。
- 两个重试 Run 仍然 failure；Job `steps=null`、`logs_url=null`，没有任何 step 执行记录或日志。故重试仍未能运行 Go 测试和覆盖率采集。
- 当前没有新的源码改动依据；保持生产解析器不变，避免以无证据改动扰乱语言语义。下一步需从 GitHub Actions Runner/账户环境侧排查启动失败，或在可联网 Go 环境中运行仓库验证链。


## 2026-12-17 — Runner 初始化失败的进一步证据（Run 758 / 46）

- 检查 GitHub Actions 原始 Job API：Go CI Run 758 的 Job `test` 使用标签 `ubuntu-24.04`，`runner_id=0`、`runner_name` 为空、`steps=[]`；从 started 到 completed 约 2 秒。Runner Diagnostic Run 46 同样失败，且没有执行任何 step。
- Go CI Run 758 没有生成任何 Artifact；因此 `lexer.cover`、`parser.cover` 均未产生。Check Run 有 1 条 annotation，但当前可用 GitHub 读取接口未能取回 annotation 内容。
- 这组证据进一步排除“测试执行后失败”的判断，当前是 Job 未分配到 Runner/Runner 启动前失败。CI YAML 本身仍保留 `ubuntu-24.04` 标准托管 Runner 配置。
- 本轮继续不修改解析器生产代码；没有真实测试执行和 coverprofile 时，不能可靠定位缺失语句覆盖。


## 2026-12-17 — Runner 标签隔离实验（Run 761 / Diagnostic Run 49）

- 为排除 `ubuntu-24.04` 标签特异性问题，仅将独立 Runner Diagnostic 工作流的 `runs-on` 改为 `ubuntu-latest`；正式 Go CI 仍保持 `ubuntu-24.04`，未改变项目测试环境。实验提交：`ab05ab59d342f8684f82c35d5af9bd2c4433c8d8`。
- Diagnostic Run 49（`50007145477`）最终 failure；原始 Job API 显示 `runner_id=0`、`runner_name` 为空、`steps=[]`，约 19 秒后结束。Go CI Run 761（`50007145633`）同样 failure，Job `runner_id=0`、`steps=[]`，约 2 秒结束。
- 因两种 Runner 标签下的独立 smoke test 与 Go CI 均未分配 Runner，标签差异未能解决故障；失败仍发生在 Runner 分配/启动步骤之前。Job 日志下载接口返回 BlobNotFound，未产生可用执行日志或覆盖率 Artifact。
- 本轮未执行任何 Go 测试、race、fuzz、vet 或覆盖率采集；Lexer / Parser 100% 语句覆盖率仍未验证。下一步需要检查仓库/账户的 Actions Hosted Runner 可用性、额度与策略设置，或恢复可联网的本地 Go 执行环境，再继续覆盖率攻坚。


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


## 2026-12-17 — 当前 Parser 覆盖率工作项

- 最新测试补充位于 `parser/parser_test.go`：BOS 二进制对象记录类型分派、无效 payload、数组引用边界、循环引用和深度限制。
- 最新代码提交：`e5b3102`；开发记录随后更新。
- 验证状态：GitHub Actions Runner 未分配（相关 Job 的 steps 为空），新增测试尚未获得真实执行结果。
- 覆盖率状态：未生成有效 `lexer.cover` / `parser.cover`，不得宣称达到 100%。
- 下一验收步骤：恢复 Go 执行环境，执行 `gofmt -w lexer parser`、`go test ./...`、`go test ./lexer -coverprofile=lexer.cover`、`go test ./parser -coverprofile=parser.cover`，然后按 coverprofile 逐行补齐。


## 2026-12-17 — Parser 测试去重后的状态

- Parser 测试仍集中在 `parser/parser_test.go`，共 94 个测试函数。
- 本轮移除了与既有 BOS 类型分派、数组引用边界、循环引用测试重复的追加用例，避免测试数量膨胀。
- 最新代码提交：`10b6c44`（仅测试文件去重）。
- 最新 Go CI Run 783 / Runner Diagnostic Run 71 仍未提供可执行测试步骤；Go 测试与覆盖率均未验证。
- 当前首要阻塞是 GitHub Actions Runner 无法分配。恢复后先执行完整测试和独立 Lexer / Parser coverprofile，再依据未覆盖语句增补测试；目标仍为 Lexer 与 Parser 各自 100% 语句覆盖。


## 2026-12-17 — 最新执行环境复核（main）

- 当前 Parser 测试仍集中在 `parser/parser_test.go`（94 个测试函数）；Lexer 测试集中在 `lexer/lexer_test.go`（131 个测试函数）。本轮静态复核同时检查了 Parser 主入口及 BOS 解码模块的边界分支。
- 最新 Go CI Run `50010844243` 的 Job `154159815693`、Runner Diagnostic Run `50010844348` 的 Job `154159816586` 均返回空步骤数组；没有 checkout / setup-go / Go 命令执行证据。
- 本地容器已确认 Go `1.23.2` 可用，但 `git ls-remote https://github.com/jilieryuyi/go-PostScript.git HEAD` 因 DNS 无法解析 `github.com` 失败；当前无法从该环境取得仓库源码进行真实测试。
- 不能将静态审计视为测试通过，也不能推算 Lexer / Parser 覆盖率。100% 语句覆盖仍未验证。
- 下一步需要仓库拥有者检查 GitHub Actions Runner/账户策略，或提供可访问仓库的 Go 执行环境。执行通道恢复后先跑 `gofmt`、`go test ./...`、Lexer 与 Parser 独立 coverprofile，再按未覆盖语句补测。


### 最新 Go CI 重试状态（2026-12-17）

- 手动重试最新 Go CI Job 后，重试 Job `154161405039` 仍以空步骤数组失败，日志归档不存在。
- 目前确认不是 Go 测试报告失败，而是 Runner 尚未启动。没有新增覆盖率数据，Lexer / Parser 100% 目标仍未验收。


### 双平台 Runner 最新复核（2026-12-17）

- 基于提交 `0b0265c`，`ubuntu-24.04` Go CI Run `50011386721` 与 `windows-latest` Runner Diagnostic Run `50011386716` 均失败，两个 Job 的步骤数组均为空。
- 当前故障发生在 Runner 启动/分配阶段；尚无证据可归因到 Go 代码、gofmt 或测试命令，也不能据此确定具体 Actions 配额/策略原因。
- 未新增解析器或测试代码；Lexer / Parser 覆盖率仍未测得。


### Actions 历史运行批量统计（2026-12-17）

- 检查 Actions Runs API 全部 9 页、共 868 条运行记录（2026-12-17 03:23–08:35 UTC），成功 0 条、失败 868 条。
- 抽查较早、中间、最新的 Go CI Job，均没有可用步骤记录。结合 Ubuntu 与 Windows 诊断工作流均未进入步骤，故障持续存在，不是单次提交造成。
- 具体根因仍需管理员检查账户/组织 Actions 策略与托管 Runner 可用性；不能仅凭失败记录断言额度耗尽。
- Lexer 与 Parser 语句覆盖率仍无有效数据；代码与测试本轮未修改。


## 2026-12-17 — Parser 覆盖率审计续记（main HEAD 673d960）

- 当前 `main` HEAD 为 `673d9609d9e2b6dc7bf3aa04f80d1516634d431b`。本轮复核了 `parser/parser.go`、集中测试 `parser/parser_test.go`、Lexer 测试入口及 CI 工作流；Parser 测试仍集中在单一文件，没有拆分测试文件。
- Parser 测试文件当前包含 94 个测试函数，覆盖 token 分派、复合对象与字典、错误位置、深度预算、BOS 对象类型与 payload 校验、数组引用（共享/循环/互相引用）、缓存及并发调用等路径。Lexer 测试仍集中在 `lexer/lexer_test.go`。
- 最新 Go CI Run 803（`50014252561`）与 Runner Diagnostic Run 91（`50014252473`）均 failure。Go CI Job `154171285529` 的最新 API 状态为 `runner_id=0`、`runner_name` 为空、`steps=[]`，仍未分配 Runner；失败不是 Go 测试步骤返回失败的证据。
- 本轮没有有效 coverprofile，也没有可执行的本地仓库工作副本。静态审查不能替代 `go test`；不凭猜测增加重复测试或修改解析语义。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。
- 执行通道恢复后，先运行 `gofmt`、`go test ./...`、`go test -coverprofile=lexer.cover ./lexer`、`go test -coverprofile=parser.cover ./parser`，再按 coverprofile 中的未覆盖语句补齐；继续保持每个模块的测试集中存放。


## 2026-12-17 — 最新 Parser / Lexer 集中测试盘点与执行通道复核

- 当前 `main` HEAD（盘点起点）为 `17d63d798fe885ddaa51a9cadb0eecc9e781c76e`。重新读取实际测试文件并统计函数：`parser/parser_test.go` 共 96 个 `Test` / `Fuzz` 函数，`lexer/lexer_test.go` 共 135 个；两个模块的测试仍各自集中在单个文件，未新增分散测试文件。此前状态记录中的 Parser 94 个函数已过时。
- 静态复核 Lexer 主扫描、数字语法、字符串/名称、ASCII85、二进制 token 与 BOS 对象序列入口；测试集已覆盖多类表示边界、错误输入、数据偏移、跨段 CRLF、resolver 及 Appendix F 表索引。Parser 集中测试覆盖原子 token 属性、复合结构、深度限制、BOS AST 和错误位置等。
- 最新 Go CI Run 806（`50014524476`）Job `154172190582` 与 Runner Diagnostic Run 94（`50014524538`）Job `154172191319` 均失败；Jobs API 返回 `steps=null`，没有测试命令执行证据。执行容器再次尝试 `git ls-remote`，仍因 DNS 无法解析 `github.com` 失败。
- 因此本轮没有执行 `gofmt`、`go test ./...`、race、fuzz、vet，也没有生成有效 Lexer / Parser coverprofile。覆盖率百分比仍未知，100% 目标未验收。
- 本轮不修改生产代码或追加推测性测试：在没有源码执行和覆盖率报告时，盲目加用例不能证明提升覆盖率，且可能制造重复测试。下一步应先由仓库管理员恢复 Actions Runner/授权，或提供能访问该私有仓库的 Go 执行环境；恢复后按独立 coverprofile 定点补齐未覆盖语句。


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


## 2026-12-17 — Parser 覆盖率攻坚续审（main HEAD 1440f1d）

- 本轮以 `main` HEAD `1440f1d0c763a30a33136c5de82cfb6bc4888c9e` 为基线，重新读取 Parser/Lexer 生产文件、集中测试文件和 CI 配置。
- 测试组织符合当前约定：Parser 测试集中于 `parser/parser_test.go`，Lexer 测试集中于 `lexer/lexer_test.go`；本轮没有创建拆散模块测试的新文件。
- Parser 静态审查重点包括 token kind 分派、atom executable 属性、复合结构和字典闭合、EOF/缺失 EOF、深度预算、BOS 对象 payload 类型、数组引用范围/循环/共享引用、homogeneous number array 类型验证及 Parser 缓存并发入口。现有测试已包含对应的大量针对性用例；没有覆盖率报告时，不把静态用例盘点等同于语句覆盖率。
- CI 配置已具备 gofmt、`go test ./...`、Lexer/Parser 独立 coverprofile、race、三组 fuzz 和 vet。最新 Go CI Run `50015091868` 与 Runner Diagnostic Run `50015091945` 均 failure；Go CI Job `154175930411` 的 Jobs API 返回空 steps，未进入 checkout 或任何 Go 命令。
- 本轮没有有效 `lexer.cover` / `parser.cover`，也没有本地可执行的仓库工作副本。因此没有运行 gofmt、go test、race、fuzz、vet；不报告测试通过，不虚构覆盖率百分比，不宣称 100% 已达成。
- 本轮未修改生产解析逻辑，也未盲目增加重复测试。当前明确阻塞仍是 GitHub-hosted Runner 未分配/启动；现有证据不能进一步断言具体账户额度或策略根因。
- 执行通道恢复后的第一优先级：运行 `go test ./...`，分别生成 Lexer 与 Parser coverprofile，依据 `go tool cover -func` 的真实未覆盖语句定点补测；所有新增用例继续放在各自模块现有测试文件中，直至 Lexer 与 Parser 分别达到 100% 语句覆盖并通过完整测试。


### 2026-12-17 — 最新 Go CI Job 重试复核

- 基于当前 main HEAD `89943612265a33041f552df44ffeb68a201f4493`，对 Go CI Run `50016082296` 的失败 Job `154177429674` 发起单 Job 重试；GitHub 接受重试后生成 Job `154178288784`。
- 重试 Job 曾进入 `queued`，随后以 `failure` 结束；Jobs API 仍返回 `steps=null`，没有 checkout、setup-go 或测试命令的执行记录。
- 本次重试没有生成测试日志或 coverage artifact；Lexer / Parser 覆盖率仍无有效数据，100% 语句覆盖率未验收。该结果不能归因于 Go 测试失败。
- 本轮只复核并记录 CI 执行状态，没有改动解析器生产代码或测试代码；继续保持 Parser 与 Lexer 测试分别集中在各自模块测试文件。


## 2026-12-17 — Lexer / Parser 测试清单复核

- 直接读取 `main` 当前测试文件并重新统计：`lexer/lexer_test.go` 为 144 个 `Test` / `Fuzz` 函数，`parser/parser_test.go` 为 98 个。测试继续按模块集中维护，没有拆分出零散测试文件。
- 本轮仅修正 `docs/PARSER_COVERAGE.md` 中过时的测试函数数量与 CI 状态记录，文档提交为 `8970d2cbae17d65345a0e93c32a635205097c265`。
- 该提交触发的 Go CI Run `50019995382`（Job `154190723882`）和 Runner Diagnostic Run `50019995428`（Jobs `154190722988`、`154190723809`）均失败；Jobs API 均返回 `steps=null`，未确认任何 Go 命令执行。
- 本轮没有可用的 `lexer.cover` / `parser.cover`，没有执行成功的 `go test`、race、fuzz 或 vet 结果。100% 语句覆盖目标仍未验收；不得用测试函数数量替代覆盖率数据。
- 下一步仍以恢复可执行 Runner 为前置条件；取得真实 coverprofile 后按未覆盖语句定点补测，继续把同模块测试放在原有测试文件中。

## 2026-12-17 — main 分支最新执行状态

- 最新覆盖率审计记录提交：`5e7306ee4c2982b2c3a8b0956ce7baad739af6f1`。测试仍按模块集中：Lexer `lexer/lexer_test.go` 统计 148 个 Test/Fuzz 函数；Parser `parser/parser_test.go` 统计 99 个 Test/Fuzz 函数。数量不代表语句覆盖率。
- 最新 Go CI Run 870（`50022284370`）与 Runner Diagnostic Run 158（`50022284373`）均在任何 job step 创建前失败；Go CI Job `154198517027`、Ubuntu/Windows smoke-test jobs 的 Steps API 均为 null，logs_url 也不可用。
- 本地执行环境有 Go 1.23.2，但无法解析 github.com，无法 clone 当前 main；因此本轮没有执行 gofmt、go test、race、fuzz、vet，也没有可用 coverprofile。
- CI 配置已包含全量测试、独立 Lexer/Parser 覆盖率采集、race、fuzz 和 vet。当前不能靠调整测试命令解决 runner 未启动的问题；现有证据不能确定是账户策略、额度还是 GitHub 托管 Runner 服务原因。
- 不追加推测性重复测试、不修改解析语义。待可访问的执行环境恢复后，先跑完整测试和两个包独立 coverprofile，再按未覆盖语句定点补测。Lexer 与 Parser 的 100% 语句覆盖目标仍未验收。

## 2026-12-17 — BOS 字符数据与对象记录重叠校验

- 在 `lexer/binary.go` 的 `decodeBinaryObjectSequence` 中补充对象记录区完整性检查：推导出的记录数必须与已解析记录数一致，拒绝名称/字符串数据偏移回指到对象记录区内部的畸形 BOS。
- 在既有集中测试文件 `lexer/lexer_test.go` 增加 `TestDecodeBinaryObjectSequenceRejectsCharacterDataOverlappingObjectRecords`，分别覆盖 name 与 string 数据重叠自身记录的输入；没有新增测试文件。
- 提交：`c6a483e13dbd26c5ec816bb51ad0b4bf23da1b51`（`fix: reject BOS character data overlapping object records`）。当前 Lexer 测试函数计数为 149（函数数不是覆盖率）。
- 本提交触发的 Go CI Run `50022952689` 与 Runner Diagnostic Run `50022952961` 均失败；Jobs API 的 steps 与 logs_url 仍为 null，测试命令没有执行证据。因此新增回归测试尚未在 CI 实际运行，Lexer / Parser 覆盖率仍未测量，100% 目标未验收。

## 2026-12-17 — Form Feed 注释终止符修正

- 按 Adobe《PostScript Language Reference》第三版 §3.2，注释应在 CR、LF、CRLF 或 Form Feed 处结束。修正 `lexer/lexer.go` 的 `skipSpaceAndComments`，将 `\f` 纳入注释终止条件；换页符在注释外仍作为普通空白字符处理。
- 将原本错误断言“Form Feed 不终止注释”的 `TestLexFormFeedDoesNotTerminateComment` 改为 `TestLexFormFeedTerminatesComment`，覆盖 FF 后恢复扫描、FF 直接跟 token、以及注释外 FF 分隔 token。测试仍集中在 `lexer/lexer_test.go`，函数计数保持 149。
- 代码提交：`d8eb0f7c9bc114d487437d84e289dd61f9fd0761`（`fix: terminate PostScript comments at form feed`）。
- 本提交触发的 Go CI Run `50023506552` 在 job steps 创建前失败；Runner Diagnostic Run `50023506618` 亦有 job 在 steps 创建前失败，尚无测试命令实际执行记录。未取得 coverprofile；不得据此宣称测试通过或覆盖率达标。

## 2026-12-17 — 修正 Form Feed 注释规则的冲突回归用例

- 复核 `lexer/lexer_test.go` 时发现三组旧回归用例仍假定 Form Feed 不结束注释，与 PLRM 第三版 §3.2 及本轮 Lexer 修复相冲突；这些测试会错误拒绝规范要求的行为。
- 修正三组集中测试：注释中的分隔符/二进制 token 字节仍被忽略至 Form Feed；Form Feed 后恢复 token 扫描；Form Feed 不推进 CR/LF 行计数，而后续 CRLF 仍正确推进行号。测试文件仍只有 `lexer/lexer_test.go`，Test/Fuzz 函数数维持 149。
- 提交：`9a82a80c24344ca451c56ba9050da2e82860142d`（`test: align comment regressions with PostScript form-feed rules`）。
- 本轮未能在本地或 CI 执行 Go 测试。此前 CI Job 在 steps 创建前失败；本提交的 CI 结果需以新 Run 的 Jobs/Steps API 后续复核。不得把修正测试断言等同于测试通过。

### Form Feed 回归用例提交后的 CI 复核

- 测试修正提交 `9a82a80c24344ca451c56ba9050da2e82860142d` 对应 Go CI Run `50023830459`，Job `154203809714` 失败；Runner Diagnostic Run `50023830290` 的 Jobs `154203808820`、`154203808952` 也失败。
- 三个 Job 的 Jobs API 均为 `steps=null`、`logs_url=null`，没有任何测试步骤执行证据。因此仍无法确认刚修改的回归测试在 Go 环境编译或通过。
- 当前 `main` 已包含源码修复和三组冲突测试修正；Lexer 测试函数数为 149。未取得 coverprofile，Lexer / Parser 100% 语句覆盖目标继续标记为未验收。

## 2026-12-17 — ASCII token 与二进制 token 边界修正

- 对照 Adobe《PostScript Language Reference》第三版 §3.14.1，修正 `lexer/lexer.go`：`scanWord` 与 `scanName` 在扫描 ASCII token 时，遇到 `0x80–0x9F` 二进制 token 引导字节立即停止，不再把该字节吸收到名称/数字文本中；随后由 `Next` 识别并解码独立的二进制 token。
- 将原先与规范冲突的 `TestLexNamesPreserveC1Bytes` 替换为 `TestLexBinaryTokenIntroducersTerminateASCIIWordsAndNames`，覆盖可执行名称、字面名称、数字紧邻二进制整数 token 的边界，以及二进制 payload 按原样消费。测试仍集中在 `lexer/lexer_test.go`，Test/Fuzz 函数数维持 149。
- 代码与回归测试提交：`0482c9e028711583f7de3cdf0c87d54da8a781e5`（`fix: terminate ASCII tokens at binary token introducers`）。
- 此提交后的 Actions 结果以最新 Jobs API 复核为准。没有可用的本地 Go 执行环境或成功的 CI step 证据时，不将新增测试表述为已通过；Lexer / Parser 100% 语句覆盖率仍需真实 coverprofile 验收。
### Binary token 边界修正后的 CI 复核

- Go CI Run `50024151540`（Job `154204907627`）失败；Runner Diagnostic Run `50024151714` 的两个 runner smoke-test Jobs（`154204908660`、`154204909091`）均失败。
- 三个 Job 的 Jobs API 都返回 `steps=null` 与 `logs_url=null`，仍是步骤启动前失败，没有 `go test` 执行记录。当前只能确认源码与测试已提交，不能确认编译/测试通过。
- 本轮代码提交 `0482c9e028711583f7de3cdf0c87d54da8a781e5`；开发状态文档提交 `4b2fa79ef3babf71affeccc5f6c3b96d6e500743`。Lexer 测试函数仍为 149，覆盖率尚未测得。

## 2026-12-17 — BOS 系统名称索引按 uint32 解码

- 对照 PLRM 第三版 §3.14.2–§3.14.3，修正 `lexer/binary.go`：当 BOS 名称/立即求值名称对象的有符号长度字段为 -1 时，value 字段是完整 32 位无符号 system-name index。旧实现将 value 转成 `int32` 并拒绝高位为 1 的索引，错误限制了合法索引空间；现改为直接使用 `rawValue uint32`，仅在 resolver 不存在/索引未定义时按现有接口保留或报错。
- 将错误的“拒绝负系统名称索引”回归用例替换为 `TestLexBinaryObjectSequenceResolvesFullUint32SystemNameIndices`，覆盖名称类型 3 与立即求值名称类型 6 的 `0x80000000` 和 `0xffffffff` 索引，并验证 resolver 收到原始 uint32。移除对应的错误拒绝断言；测试仍集中于 `lexer/lexer_test.go`，Test/Fuzz 函数数保持 149。
- 代码提交：`d0bc96c0a20388874ff552adebdb7f1550a70461`（`fix: decode BOS system name indices as uint32`）。
- PLRM 明确指出 name 长度 -1 时 value 为 system-name index，且 BOS 索引不受 binary token 仅可引用前 256 个名称的限制；本修复按该字段定义保留完整 uint32 值。尚需由实际测试/覆盖率报告验收。
### BOS uint32 索引修正后的验证状态

- 代码提交 `d0bc96c0a20388874ff552adebdb7f1550a70461` 对应 Go CI Run `50024466969`，Job `154205988000` 失败；Runner Diagnostic Run `50024467304` 的 Jobs `154205988326`、`154205988847` 失败。Jobs API 均返回 `steps=null`、`logs_url=null`，测试步骤未启动。
- 本地尝试浅克隆 `main` 并运行 `go test ./...`，但执行环境无法解析 `github.com`（DNS 失败），因此克隆未完成，测试命令没有执行。
- 结论：代码和回归测试已提交，但尚无编译/测试通过证据，也没有 coverprofile；Lexer / Parser 覆盖率仍未测量。不得宣称达到 100%。

## 2026-12-17 — BOS 共享数组引用与互递归引用测试

- 对照 PLRM 第三版 §3.14.2，新增 `TestParseBinaryObjectSequenceSupportsSharedAndMutualArrayReferences`，仍放在集中测试文件 `parser/parser_test.go`，未新增测试文件。
- 子测试 `shared subsidiary array expands independently`：两个顶层数组对象指向同一段子数组记录，验证两条引用均能展开为独立 AST 子树且值序列保持一致，避免把合法共享引用误判为循环。
- 子测试 `mutually recursive arrays terminate`：两个数组互相引用，验证解析终止并以引用叶节点表示闭环，不发生无限递归。
- Parser Test/Fuzz 函数数量由 99 增至 100；函数数量不代表覆盖率。
- 测试提交：`93803a445d286891debf91d35a4cd1dc247c3557`（`test: cover shared and mutually recursive BOS arrays`）。
- 当前环境有 Go 1.23.2，但 GitHub DNS 无法解析，浅克隆失败，因此不能在完整仓库上运行 `go test ./...`。等待 Actions 的真实执行结果；尚无本轮测试通过或覆盖率证据。
### 共享/互递归 BOS 数组测试后的 CI 复核

- Go CI Run `50024729485` / Job `154206889339` 失败；Runner Diagnostic Run `50024729678` / Jobs `154206890750`、`154206891594` 失败。
- 三个 Job 均返回 `steps=null`、`logs_url=null`，没有任何测试步骤启动记录。不能据此判定新增用例通过或失败于源码；只能确认 runner 未进入执行步骤。
- 代码测试提交 `93803a445d286891debf91d35a4cd1dc247c3557`；当前 `main` HEAD `1da2a30a2ad6a43a7e05c90fbc71f23b82ea16dc`。完整测试和覆盖率仍待可用执行环境。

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


## 2026-12-17 — Form Feed 注释规范结论更正

- 统一采用 Adobe《PostScript Language Reference》第三版 §3.2：注释终止于下一个 newline 或 Form Feed；CRLF 作为一个换行序列处理。
- 早期状态记录中“Form Feed 不终止注释”的结论有误。当前 Lexer 实现和集中测试均保留 FF 终止注释行为，未修改生产代码或测试。
- `docs/SYNTAX_SUPPORT.md` 已更新为第三版规则。测试执行和覆盖率仍需真实 Go Runner 结果验证。


## 2026-12-17 — main 最新 Runner 状态与覆盖率目标

- 当前核对的 main HEAD：`a47354155439d592abbdde33f444d92a5c1e2c17`。
- 对应 Go CI Run `50027369494` 与 Runner Diagnostic Run `50027369487` 均失败；Go Job `154215967469`、Ubuntu Job `154215967354`、Windows Job `154215967799` 均无执行步骤（`steps=null`），Job 日志下载端点返回 BlobNotFound。当前不能确认任何 Go 命令已执行。
- Lexer / Parser 测试仍分别集中于 `lexer/lexer_test.go` 和 `parser/parser_test.go`，没有新增分散测试文件。
- **质量状态：**全量测试、race、fuzz、vet 和 Lexer/Parser 覆盖率均未获得本轮执行证据；100% 语句覆盖率目标仍未验收。不可将 runner 启动失败描述成测试通过或源码测试失败。
- **下一步：**先恢复可用 Go Runner / 本地仓库执行环境，再按独立 coverprofile 报告补齐解析语句；不依据测试函数数量推断覆盖率。


## 2026-12-17 — Actions 重试结果

- 已对 Go CI Run `50027369494` 和 Runner Diagnostic Run `50027369487` 执行 failed-job retry。
- Go CI attempt 2 的 Job `154217500930` 仍以 failure 结束，且 `steps=null`、`logs_url=null`；Runner Diagnostic attempt 2 也未进入可观察的执行步骤。
- 当前仍没有全量 Go 测试、race、fuzz、vet 或覆盖率报告。Lexer / Parser 100% 语句覆盖率目标未验收；下一步必须先解决 Actions runner provisioning。


## 2026-12-17 — Runner retry audit and parser coverage gate

- Main remains the only development branch. The existing module test files remain `lexer/lexer_test.go` (149 test/fuzz functions) and `parser/parser_test.go` (100 test/fuzz functions); same-module cases stay grouped.
- Latest Go CI retry: Run `50027894353`, attempt 2, Job `154218818870`, commit `71817a018da531fd978918308834bf81d18d5d29`. GitHub reports failure, `runner_id=0`, and `steps=[]`; no Go command was executed visibly and no coverage artifact is available.
- The CI workflow is enabled, but the runner provisioning failure remains external to source-level test evidence. Do not describe this as either a Go test failure or a successful test run.
- 100% Lexer/Parser statement coverage is still a target, not an achieved result. Resume source changes from the first valid independent lexer/parser coverage profiles; preserve the one-main-test-file-per-module organization.


## 2026-12-17 — Runner provisioning recheck (Ubuntu and Windows)

- Verified `main` HEAD: `7c04dc890c88b8a2bc21f73e9836af26512d0a19`. Test organization remains consolidated: Lexer cases in `lexer/lexer_test.go` (149 Test/Fuzz functions), Parser cases in `parser/parser_test.go` (100 Test/Fuzz functions). No test-file sprawl was introduced.
- Go CI Run `50028899394` / Job `154221207439` failed before any step, with `runner_id=0` and `steps=[]`. Runner Diagnostic Run `50028899401` independently failed before steps on both Ubuntu 24.04 (Job `154221208022`) and Windows latest (Job `154221207443`), also with `runner_id=0` and empty step lists.
- Retried Go CI Run `50028889274`; attempt 2 again failed before runner allocation (Job `154221765295`). A local shallow clone also failed because this environment could not resolve `github.com`; no local Go test command was executed.
- Static review did not establish a new parser defect worth changing blindly. No production or test source was modified in this round. Full tests, race, fuzz, vet, and package coverage profiles remain unverified. The 100% Lexer/Parser statement-coverage objective remains open.
- Resume implementation work once a real Go execution environment is available: run the complete suite, produce separate `lexer.cover` and `parser.cover`, inspect uncovered statements, and add behavior-focused cases to the two existing test files.


## 2026-12-17 — Lexer nil binary scanner guards

- Added one focused regression test to `lexer/lexer_test.go` for nil receiver handling in the internal binary-token and BOS scanner entry points. It checks typed lexical errors and preserves the supplied source position. Existing test-file grouping is unchanged; Lexer now has 150 Test/Fuzz functions.
- Code commit: `7dd716d3ede47201c2de0e8bad548bae8244447c`.
- The corresponding Go CI run `50029491677` and Ubuntu/Windows runner diagnostics `50029491586` failed before runner allocation (`runner_id=0`, `steps=[]`). No Go test or coverage command ran. The new test is committed but unverified by execution; coverage remains unmeasured and the 100% target remains open.

## 2026-12-17 — Latest main audit (commit a152b61)

- Re-read the current `main` source and package tests after the latest parser token-kind regression commit. The consolidated test inventory is Lexer 152 Test/Fuzz functions in `lexer/lexer_test.go` and Parser 101 in `parser/parser_test.go`; tests remain grouped by module and no test files were added.
- The latest Go CI run is `50030550806` (attempt 2), job `154228217750`. It concluded with failure before runner allocation: `runner_id=0`, `steps=[]`. This provides no evidence that checkout, Go tests, race, fuzz, vet, or coverage collection executed.
- A local shallow clone was also attempted, but this environment could not resolve `github.com`; no local Go command could run. Therefore lexer/parser statement coverage remains **unmeasured** and no pass/fail claim is made about the current source.
- Static review confirms the recent parser tests now cover unknown token kinds and retain the existing malformed-payload, binary-reference, recursion-path, and depth-boundary suites. Without an executable coverage profile, adding speculative tests would not identify the remaining uncovered statements. Next action is to restore an executing runner or Go workspace, collect independent package coverage profiles, and target only measured gaps.

## 2026-12-17 — Runner retry follow-up

- Retried Go CI run `50032985460` (attempt 2); it again completed as `failure` before any job steps were exposed (`steps=null`). No coverage artifacts were produced. The job log endpoint returned no stored log, so the precise infrastructure error is unavailable.
- The independent Runner Diagnostic run `50032985348` also failed for both `ubuntu-latest`-class Ubuntu and `windows-latest` jobs. This corroborates an Actions runner provisioning/availability blocker across operating systems, rather than a parser test failure.
- No source or test behavior is changed based on an unverified infrastructure symptom. The existing module-local test layout remains unchanged. Parser and lexer coverage percentages remain unmeasured until a runner executes the coverage steps.


## 2026-12-17 — 最新 CI 复核（ed166e8）

- 最新 main HEAD：`ed166e8ee12b0f5cedf4697edd40839868a0afb4`；Go CI workflow `457398910` 状态为 active。
- 该提交触发 Go CI Run `50034355192` 与 Runner Diagnostic Run `50034355345`，两者均以 failure 结束。Go CI Job `154239979717` 返回 `steps=null`、`logs_url=null`；日志下载端点返回 BlobNotFound，说明当前没有可供分析的 runner 执行日志。
- 前一提交的 CI 重试同样未产生步骤。当前失败证据仍指向 Actions runner/job 启动或日志基础设施，不能归因于 Go 源码或测试失败。
- 本轮复核未修改 Lexer/Parser 源码，也未伪造覆盖率数字。继续保持测试文件集中策略：`lexer/lexer_test.go`、`parser/parser_test.go`。
- 解除阻塞的验收条件：至少一个 Go CI Job 实际生成步骤与日志；随后必须取得 `go test ./...` 结果以及 Lexer/Parser 独立 `go test -coverprofile` 和 `go tool cover -func` 输出，再按未覆盖行定向开发。


## 2026-12-17 — BOS 循环引用深度限制修复

- 静态审查发现 `binaryObjectNode` 先检查递归路径中的循环引用，再检查最大嵌套深度；循环闭合节点因此可能提前返回，绕过 `maxDepth`。
- 已调整检查顺序：对数组引用先执行深度边界检查，再将循环闭合引用物化为有限叶节点。循环检测仍使用当前递归路径，不改变共享数组在不同根节点下独立展开的行为。
- 在现有 `parser/parser_test.go` 增加 `TestParseBinaryObjectSequenceCycleHonorsMaxDepth`：深度 3 的自循环在 maxDepth=2 时必须报错，在 maxDepth=3 时允许解析。
- 源码提交：`82192f605c96a65b48560eac68630aae16baabbe`；回归测试提交：`9f8da388734accf5019b266e43643caaed3e79bb`。
- 对应 Go CI Run `50034905730` 已触发，但 Job `154241875720` 再次在无 steps、无 logs_url 的状态下失败。该修复与测试尚未获得实际 Go 执行结果；不宣称测试通过或覆盖率提升。
