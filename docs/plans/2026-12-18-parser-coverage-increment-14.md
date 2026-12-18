# Lexer 文本语法、转义与 Token 边界增量计划 2026-12-18-14

> 目标分支：`main`
> 审查范围：`lexer/lexer.go`、`lexer/lexer_test.go`、Parser 原子 Token 契约
> 原则：先核对真实源码分支和集中测试，再决定是否补测；不为增加测试数量制造重复用例。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P14-01 | 核对 main HEAD、Lexer / Parser 文件版本 | 已完成 | 已读取当前文件 SHA |
| P14-02 | 审查 Next 分隔符、注释和非法闭合符 | 已完成（静态） | 各 delimiter / whitespace / comment 路径对照测试 |
| P14-03 | 审查 Name / LiteralName / ImmediatelyEvaluatedName 与 #xx 解码 | 已完成（静态） | 空名称、全部字节、分隔符编码、错误位置有测试 |
| P14-04 | 审查 String 嵌套、全部转义、八进制及 CR/LF 延续 | 已完成（静态） | 转义矩阵、最多三位八进制和源位置有测试 |
| P14-05 | 审查 Hex String 奇数 nibble、空白、非法字节与 EOF | 已完成（静态） | 全部 PostScript whitespace、CRLF 错误位置有测试 |
| P14-06 | 审查 ASCII85 tuple、z、空白、溢出、终止符与相邻 Token | 已完成（静态） | 合法/非法 tuple、trailing data、相邻 Token 有测试 |
| P14-07 | 审查 numeric grammar、radix、range 和 Go-only lookalikes | 已完成（静态） | PLRM 语法矩阵、边界和 helper 测试存在 |
| P14-08 | 审查 Parser 原子 Token payload 与执行属性契约 | 已完成（静态） | 每类 payload 的有效/无效类型和属性矩阵有测试 |
| P14-09 | 本地执行项目测试与 coverage profile | 未完成（环境受限） | GitHub DNS 失败，仓库未能 checkout |
| P14-10 | 生成 Lexer / Parser 独立 profile 并按语句补测 | 未完成 | 必须基于真实 profile；不得用静态审查替代 |
| P14-11 | 更新滚动计划、状态、日志并归档 | 已完成 | 四份文档回读验证 |

## 静态审查证据

### Lexer 文本扫描

- 分隔符、注释与空白：`TestLexBasicTokens`、`TestLexAllWhitespaceAndCommentLineEndings`、`TestLexCommentSeparatesAdjacentTokens`、Form Feed 注释边界、全部 byte grammar 测试。
- Name：`TestLexNameEscapesDecodeEveryByteValue`、`TestLexNameEscapesCanEncodeDelimiterBytes`、`TestLexNameEscapeErrorsReportTokenStart`、`TestLexEmptyAndImmediatelyEvaluatedNames`、高字节与 binary introducer 边界测试。
- String：`TestLexEveryStringEscape`、`TestLexStringOctalEscapesExhaustive`、`TestLexStringOctalEscapeConsumesAtMostThreeDigits`、嵌套括号、转义换行和 CRLF source span 测试。
- Hex：奇数 nibble、全部 PostScript whitespace、非法字节位置及 CRLF 后位置测试。
- ASCII85：零 tuple、partial tuple、非法 tuple 边界、越界 digit / overflow、全部 PostScript whitespace、trailing data 和相邻 Token 测试。
- Numeric：PLRM number grammar、numeric lookalikes、radix digit、real grammar、int64/float64 range 与 IEEE-754 边界测试。

### Parser 原子 Token

- `validateAtomPayload` 的 Integer、Real、字符串类、Boolean、EncodedName、Null、Mark 类型分支已对照 `TestValidateAtomPayload`、`TestValidateAtomPayloadRejectsEveryStringBackedKind`、`TestValidateAtomPayloadAcceptsEmptyStringValues` 和完整 Parse atom payload 测试。
- 本轮没有发现可由源码与现有测试明确证明的独立缺口；没有生产代码改动，也没有重复增加测试。

## 执行环境

- 容器 Go：`go1.23.2 linux/amd64`。
- `git clone --depth 1 --branch main https://github.com/jilieryuyi/go-PostScript.git` 失败：`Could not resolve host: github.com`。
- 因无仓库 checkout，本轮未执行 `go test ./...`、Race、Fuzz、Vet，也未生成 coverprofile。
- Runner Diagnostic Run #677（`50248898843`）Job #`154979171281` failure，`steps=null`、`logs_url=null`；没有 Go 命令执行证据。
- Lexer / Parser 语句覆盖率仍为未测量；100% 不得标记验收。

## 下一步

1. 恢复可 checkout 的 Go 环境后先运行全量测试和 Race。
2. 分别生成 Lexer 与 Parser coverprofile，定位真实未覆盖语句。
3. 将同模块补测集中到现有测试文件；仅为真实缺口添加用例。
4. 对不可达防御分支判断是否应简化实现，而非无意义地追求覆盖率数字。
5. Lexer 和 Parser 分别达到 100.0% 且全量测试成功后才验收。
