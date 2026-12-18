# Parser 覆盖率增量计划 2026-12-18-01



## 增量计划 2026-12-18-01：Parser 覆盖率推进与执行通道隔离

> 基线：main `f1f8a300fc8488e9e7f54cb88a2fbfeafbc738e1`
> 本增量状态：计划归档完成；代码覆盖率任务未完成。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P1-01 | 核对 main、最新 Parser BOS 对象图测试增量及模块测试文件布局 | 已完成 | 确认最新提交、变更文件和测试仍集中于 `parser/parser_test.go` |
| P1-02 | 核验最新 Go CI Run 的 Job/steps 状态，区分 Runner 启动故障与代码失败 | 已完成 | 取得 Run、Job 记录；不把无 steps 的失败归因于 Go 测试 |
| P1-03 | 归档本轮计划、状态和日志，明确覆盖率未知状态 | 已完成 | 本文件及状态/日志有本轮记录 |
| P1-04 | 在可执行环境运行 `gofmt`、`go test ./...`，再生成 Lexer/Parser 独立 coverprofile | 未完成（环境阻塞） | 两包均有真实命令输出及非空 profile |
| P1-05 | 根据 `go tool cover -func` 的未覆盖语句，在现有模块测试文件内补齐测试 | 未开始 | 每个补测对应真实未覆盖语句；不拆散测试文件 |
| P1-06 | Lexer、Parser 分别达到 100.0% 语句覆盖率并复核语法清单 | 未完成 | 实际覆盖率报告均为 100.0%，适用语法项有正例/反例/边界断言 |
| P1-07 | 执行全量 Race、Fuzz、Vet 并归档结果 | 未开始 | 命令结果和环境限制可追溯 |

### 本轮审计事实

- 最新 HEAD：`f1f8a300fc8488e9e7f54cb88a2fbfeafbc738e1`，最新提交新增 Parser BOS 数组引用图端到端回归，变更文件为 `parser/parser_test.go`、`docs/DEVELOPMENT_LOG.md`、`docs/DEVELOPMENT_STATUS.md`。
- 最新 Go CI Run：`50244063487`（#1354）；Job `154963318004` 为 failure，Jobs API 返回 `steps=null`、`logs_url=null`。没有证据表明 Go 测试或覆盖率命令启动。
- Lexer 测试保持 `lexer/lexer_test.go`；Parser 测试保持 `parser/parser_test.go`。不按单个测试场景新增文件。
- 当前会话没有可用的 Go 源码执行环境；本轮没有运行 gofmt、go test、Race、Fuzz、Vet，也没有生成 coverprofile。Lexer/Parser 语句覆盖率继续标记为**未测量**，100% 目标未验收。

### 下一增量执行顺序

1. 先检查 GitHub Actions 运行通道是否恢复；若仍在 steps 前失败，登记 CI 环境问题，不反复重试同一个无 steps Job。
2. 不等待 CI，继续做 Parser 代码路径与现有测试的静态对照；只提交能由源码/规范明确证明必要的测试，不凭测试声明数推断覆盖率。
3. 一旦获得 Go 执行环境，优先跑全量测试和两个独立 coverprofile，按报告补测。
4. 每次增量继续更新本计划、状态和开发日志；测试仍集中在现有模块测试文件。


## 执行增量（2026-12-18）

- 静态审查发现 `NewWithMaxDepth` 对 `maxDepth < 1` 的默认值回退分支缺少明确的构造入口边界断言。
- 已在现有 `parser/parser_test.go` 增加 `TestNewWithMaxDepthNonPositiveUsesDefaultLimit`：分别覆盖 0 和 -1，验证 256 层嵌套可解析、257 层触发默认深度限制。
- 测试代码已提交至 main：`b6e9bb2794b660142077ddfb08ed624ef313b253`。**尚未执行**，不能标记为测试通过，也不能据此宣称覆盖率增加。
- P1-05 状态调整为：已补充一项有明确代码分支依据的回归测试，等待实际执行验证；P1-04、P1-06、P1-07 仍未完成。


## CI 跟进（2026-12-18 15:00 +08:00）

- 测试提交 `b6e9bb2794b660142077ddfb08ed624ef313b253` 触发 Go CI Run `50244298353`（#1355）；Job `154964116286` failure，Jobs API 仍返回 `steps=null`、`logs_url=null`。
- CI 仍未启动可观察步骤。新增测试的执行状态保持“未运行”，Lexer/Parser 覆盖率仍“未测量”。
- 本轮文档归档后的 main HEAD：`d1a623e55c342dc5cbdcdb9efb80ab7d06215f78`。


## 继续执行审查（2026-12-18）

- 复核现有 Parser 测试后确认，仓库原有 `TestParseDefaultDepthForNonPositiveLimit` 仅验证浅层输入能够解析；本增量新增测试并非重复断言，而是补上默认限制的真实边界：256 层成功、257 层失败，并分别验证 0 与 -1。
- 静态复核 Parser 入口、token cursor 边界、复合对象深度恢复、失败回滚、BOS 引用展开及非法 token 分支；对应测试已有集中覆盖。本轮未发现可由源码证实、值得再加测试的独立缺口，因此不堆叠重复用例。
- 该静态审查不等同于覆盖率测量；没有 Go 执行结果或 coverprofile，P1-04、P1-06、P1-07 仍未完成。
- 新增审查子项 P1-08（Parser cursor/depth/错误回滚测试静态交叉审计）：已完成。下一轮转向 Lexer 扫描入口、错误恢复和二进制子解析器边界的静态交叉审计，并持续等待可执行验证环境。


## Lexer 静态审计增量（2026-12-18）

- 审查 `Lexer.Next/All`、ASCII 字符扫描、名称/字符串/Hex/ASCII85、数字语法、源位置推进和二进制 token 入口。
- 现有测试已覆盖主要词法边界，包括所有 ASCII 字节语法、PLRM 数字形式、名称转义、字符串八进制转义、ASCII85 元组边界、CRLF 分段位置及二进制记录边界。
- 新增 `TestLexerAdvanceNBoundaries` 中 nil receiver 的 no-op 断言，覆盖 `advanceN` 对 nil Lexer 的安全边界；测试仍集中在 `lexer/lexer_test.go`。
- P1-09（Lexer 源码与现有测试静态交叉审计，并补充 nil bounded-advance 边界）：已完成编写；尚未执行。
- P1-04（Go 全量测试与独立 coverprofile）、P1-06（Lexer/Parser 100.0% 实测验收）、P1-07（Race/Fuzz/Vet）仍未完成。静态审计不构成覆盖率证明。

- CI 复核：Lexer 测试提交触发 Go CI Run #1356（`50244677427`），Job `154965339500` 失败；Jobs API 返回 `steps=null`、`logs_url=null`，无测试执行输出。该结果继续归类为 Runner/Job 启动或执行环境故障，不能认定为代码测试失败，也不能认定测试通过。

## 二进制词法解析专项增量（2026-12-18）

- P1-10（`lexer/binary.go` 与现有测试交叉审计）：已完成静态审查。覆盖二进制 primitive token、BOS normal/extended header、对象类型与字段校验、system-name resolver、字符串/名称存储边界、数组引用范围及 opaque payload 的 CRLF 位置维护。现有测试已覆盖主要防御分支；本轮没有发现可明确确认的新增语句缺口。
- P1-11（binary integer signed boundary）：已完成编写。在原有 `lexer/lexer_test.go` 增加 `TestLexBinaryIntegerSignedBoundaries`，覆盖 int8/int16/int32 的有符号最小值和最大值，以及 int16/int32 大小端编码。尚未执行。
- P1-04（Go 全量测试及 Lexer/Parser 独立 coverprofile）、P1-06（两模块 100.0% 实测验收）、P1-07（Race/Fuzz/Vet）仍未完成。

- CI 复核：binary integer boundary 测试提交触发 Go CI Run #1357（`50244910903`），Job `154966110677` failure；Jobs API 返回 `steps=null`、`logs_url=null`，无 Go 测试执行日志。归类为 Runner/Job 执行环境不可核验，不作为源码测试失败或通过证据。

## 数字词法范围诊断增量（2026-12-18）

- P1-12 已编写：新增 `TestLexNumericValuesOutsideImplementationRange`，通过公开扫描入口覆盖 radix uint64 与 decimal float64 溢出时的 `numeric value exceeds implementation range` 错误分支，并确认语法无效的数字近似字符串仍解析为普通 Name。
- 测试继续归档在 `lexer/lexer_test.go`；代码提交 `cd9f77158ff4e6e7ddf269906feee7b6614b88d3`。
- 未执行 Go 测试，未生成 coverprofile；不能据此宣称覆盖率提升或测试通过。P1-04/P1-06/P1-07 继续待执行。

- CI：Go CI Run #1358（`50245115475`）的 Job `154966782097` completed/failure，但 `steps=null`、`logs_url=null`。无 Go 测试执行日志；本轮用例状态仍是“已编写、未执行”。

## 字符串、Hex、ASCII85 与名称解码静态复核（2026-12-18）

- P1-13 已完成静态交叉审计：
  - `scanString`：嵌套括号、标准/未知转义、八进制最多三位、转义换行及 CR/LF/CRLF 位置。
  - `scanHexString` / `hexDecode`：空串、空白、奇数半字节补零、非法字节、未终止、CRLF 后错误位置、长度不匹配。
  - `scanASCII85`：空数据、z 零组、1–4 位尾组、PostScript 全部空白、非法字母、溢出组、z 位置约束、尾随编码数据与错误锚点。
  - `decodeName`：#xx 解码、所有字节值及不完整/非十六进制转义。
- 对照现有 `lexer/lexer_test.go` 后未发现明确遗漏的独立分支；本轮不堆叠重复测试。没有 coverprofile，不能将静态审计视为 100% 覆盖率证据。
- P1-04/P1-06/P1-07 仍待实际 Go 执行环境恢复。

## Parser token dispatch 与 BOS AST materialization audit（2026-12-18）

- P1-14 已完成静态交叉审计：
  - parseObject：复核所有已知 token kinds、非法/未知 kind、EOF、unexpected closers、原子值类型校验与执行属性。
  - Homogeneous Number Array：复核 payload 类型、int64/float64 元素分派、非法元素和嵌套深度。
  - BOS：复核支持的对象类型、Length 元数据、系统名哨兵、数组引用负值/越界/精确末尾/空引用、共享引用、循环引用、路径清理和深度边界。
  - 诊断：复核错误位置、missing EOF、嵌套 EOF 与 token cursor 回滚。
- 与既有集中测试逐项对照，未发现可确认的缺失独立分支；不添加重复用例。无 Go 执行证据或 coverprofile，不能推断 100% 覆盖。

## Parser token snapshot / backing-store audit（2026-12-18）

- P1-15 已完成静态交叉审计：
  - []any / []byte：nil 与零容量、容量保留、共享身份、偏移重叠、包含/传递重叠、相邻与分离区间、反向遍历顺序。
  - 图结构：自引用与互递归 interface slice、共享 BinaryObjectSequence、跨 Token 的共享字节视图。
  - BOS 对象表：对象表长度/容量保持，以及容量尾部对象值的可达性和共享存储隔离。
- 对照集中测试未发现可确认的独立语句覆盖缺口，因此不增加重复用例。没有 coverprofile 和 Go 执行证据，100% 目标仍未验收。

## Lexer / Parser 集成边界复核（2026-12-18）

- P1-16 已复核 Token 源位置与原文跨度：`Text` 对应 `[Start.Offset:End.Offset]`，行列位置按字节推进；Parser 复合节点保留 opener Token，不重建或丢弃源位置。
- 复核普通扫描、二进制 primitive/BOS header 与 payload、CR/LF/CRLF、opaque payload 末尾 CR 与后续 LF 的 `pendingCR` 交接；错误统一指向对应词法 Token 起始位置，Parser 的结构错误使用相关 Token 位置。
- 现有集中测试覆盖上述关键边界及 `All` 遇到词法错误时丢弃部分 Token。没有发现可确认的新增独立语句缺口。
- 未执行 go test、race 或覆盖率测量；不得宣称 100%。
