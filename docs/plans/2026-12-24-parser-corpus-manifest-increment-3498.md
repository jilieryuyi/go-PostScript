# Increment 3498 — Reproducible parser corpus manifest and evidence alignment

日期：2026-12-24  
分支：main  
优先级：P0（语言解析 100%）

## 目标

将现有 PostScript/EPS 样本和独立 BOS 参考向量纳入机器可读 manifest，固定精确字节身份、来源、许可、样本类别和对应 Parser 回归断言；让后续 100% 语言解析验收能区分真实文档、hexdump 重建样本和独立参考向量。

## 已完成

- 新增 `testdata/postscript/manifest.json`。
- 为 doretree.ps、lcd_binary.ps、test-simple.eps 记录 Git blob SHA-1、字节长度、来源、权利依据、测试名称和期望解析断言。
- 单独登记 PSCat 独立 BOS reference vector；不将其计入外部文档数量。
- 统计当前：真实外部文档 2、由公开 hexdump 重建的外部样本 1、独立参考向量 1、真实外部 BOS 文档 0。
- manifest 已对照 main 分支当前文件字节长度及 fetch 返回的 blob SHA 核验。

## 后续执行

- [x] 检查 manifest 路径和字段；将 reference vector 的 path 明确设为 null，并与现有测试函数核对。
- [x] 在现有 `parser/parser_test.go` 加入 `TestPostScriptCorpusManifestMatchesFixtureBytesAndGitBlobIDs`：验证 manifest JSON、fixture 存在性、字节长度、Git blob SHA-1、内联向量长度及分类计数；未新增测试文件。
- [x] 使用 Go 标准库 `crypto/sha1`、`encoding/hex`、`encoding/json` 实现校验，无新增依赖。
- [x] 开始同步规范清单、corpus README、路线图、开发状态和日志；余下文档更新在本轮完成。
- [ ] 对照 PLRM 的语言语法项重新核对是否有未进入 53 条索引的独立规范约束；发现即增量拆分，不以行数充当覆盖率。
- [ ] 等待用户对本次 manifest 一致性测试的本地全量 Go 测试反馈；不重复执行，忽略 CI。

## 验收

- 每个 corpus entry 有固定路径、精确 blob identity、字节长度、来源、许可、类别和测试断言。
- real document / reconstructed sample / reference vector 的计数严格分离。
- manifest 与源码测试名可追溯，无虚构样本或虚构许可。
- 测试集中放在既有 parser 测试文件。
- 本增量不宣称语言解析达到 100%；P8 仍需逐项 PLRM 规范差异封口。

## 状态

IN PROGRESS / 70% — manifest 与 Git blob identity 一致性测试已加入现有 parser/parser_test.go；等待用户本地全量测试反馈。


## 修复记录 — BOS reference vector 断言纠正（2026-12-24）

- [x] 根据失败输出 `BinaryObject{Type:0x1, Executable:false, Length:0x0, Value:42}` 对照 `lexer/binary.go` 的 PLRM 记录解码规则。
- [x] 确认参考向量记录首字节为 `0x01`，最高位未置位，因此 `Executable=false`；长度字段为 `0x0000`，整数值为 `42`。解析器输出符合编码，不需要修改生产代码。
- [x] 修正既有 `parser/parser_test.go` 断言、机器可读 manifest 和 corpus README；同步需求清单。
- [ ] 等待用户重新反馈本次修复后的本地全量 Go 测试结果。

**当前状态：IN PROGRESS / 80% — 失败根因已定位并修复测试预期；待用户验证。**


## 第二次失败诊断（2026-12-24）

- 用户再次报告同一断言触发，打印出的对象仍为 Type=1, Executable=false, Length=0, Value=42。
- main 上已确认前次断言条件与可见字段相符；仅凭 %#v 无法确定 Value 的动态 Go 类型。
- [x] 将断言拆为显式 int64 类型断言，并在失败信息中打印动态类型、类型断言结果及每个字段，提交 57a2ad514717bbcfd703f2f2575696c55490b7d0。
- [ ] 等待用户提供该诊断版本的本地测试结果，根据新增 value type 信息定位真实差异。

状态：IN PROGRESS / 85% — 诊断性断言已提交，根因尚未最终确认。

## 最终验收（2026-12-24）

- [x] 用户反馈最新 main 全量 `go test ./... -count=1 -v -timeout 300s` 全部通过；manifest integrity test 与修正后的独立 BOS reference-vector 断言均通过。
- [x] 显式 int64 动态类型诊断断言通过；第二次失败原因已随全量通过确认，无需进一步修改生产解析器。
- [x] manifest、fixture 字节长度、Git blob SHA-1、样本分类及内联 reference vector 校验均纳入本地全量测试。
- [x] 未新增测试文件、未增加依赖；真实外部 BOS 文档数仍为 0。

**最终状态：COMPLETED / 100%（仅限本增量 corpus manifest 与 BOS reference-vector 验收，不代表整体语言解析符合率）。**