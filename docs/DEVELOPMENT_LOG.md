## 2026-12-18 — Increment 91 CI 复核

- Go CI Run 50286450124（#1605）Job 155105505945 failure；Runner Diagnostic Run 50286450116（#1219）Job 155105504853 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计 Go 命令输出或 coverage artifact。
- 本轮测试实现完成但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。CI 失败不阻塞后续开发，也不作为测试通过证据。

## 2026-12-18 — BOS 重叠嵌套引用独立展开增量 91

- 审查顶层对象数量、尾部对象引用及重叠引用覆盖后，增强 TestParseBinaryObjectSequenceOverlappingArrayRanges：两个顶层数组区间重叠于同一个 Type 9 嵌套数组记录，该记录再引用整数 11。
- 同一嵌套记录经由三个路径展开：第一个区间的后代、第一个区间的直接成员、第二个区间的直接成员。
- 断言三份嵌套 AST 结构和值完整，并修改第一份叶节点后验证另外两份仍为 11，以检测 materialization alias。
- 测试提交：60f7932aad0b8f13d5034f9edeb5d20d8664fbe9；计划：docs/plans/2026-12-18-parser-coverage-increment-91.md。
- 无生产代码修改、无新增测试函数或文件。gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 90 CI 复核

- Go CI Run 50286012588（#1604）Job 155104058175 failure；Runner Diagnostic Run 50286012664（#1218）Job 155104056788 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计 Go 命令输出或 coverage artifact。
- 本轮测试实现完成但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。CI 失败不阻塞后续开发，也不作为测试通过证据。

## 2026-12-18 — BOS 引用元数据回滚增量 90

- 审查 Type 9 payload / Length 元数据验证，扩展 TestParseBinaryObjectSequencePreservesCursorOnMaterializationFailure。
- 新增一个引用区间本身有效、但 BinaryObject.Length=2 与 BinaryArrayReference.Length=1 不一致的 Type 9 对象，隔离元数据一致性错误分支。
- 验证由既有矩阵检查 SyntaxError、错误位置及解析器 cursor 回滚。
- 测试提交：f0f93beba855716c9ae7bfbb483fd4ceb7c1a93b；计划：docs/plans/2026-12-18-parser-coverage-increment-90.md。
- 无生产代码修改、无新增测试函数或文件。gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 89 CI 复核

- Runner Diagnostic Run 50285698974（#1217）Job 155102959612 failure；Go CI Run 50285698609（#1603）Job 155102961588 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计 Go 命令输出或 coverage artifact。
- 本轮测试实现完成但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。CI 失败不阻塞后续开发推进，也不作为测试通过证据。

## 2026-12-18 — BOS 空引用偏移边界增量 89

- 审查已有 BOS 引用边界测试，补充原有 TestParseBinaryArrayReferenceAtEndWithZeroLength 的 table-driven cases，覆盖零长度引用从对象表 offset 0、内部 offset 1、精确末尾 offset 2 开始。
- 每个 case 验证 Parse 成功、AST 为无子节点 ArrayNode，且 BinaryArrayReference 的 Offset / Length 原样保留。
- 测试提交：45f5e54e321c44bbf2a22ec57d9badff9a4f9cbe；计划：docs/plans/2026-12-18-parser-coverage-increment-89.md。
- 无生产代码修改、无新增测试函数或文件。gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 88 CI 复核

- Runner Diagnostic Run 50285373447（#1216）Job 155101832182 failure；Go CI Run 50285373612（#1602）Job 155101833615 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计 Go 命令输出或 coverage artifact。
- 本轮测试实现完成但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。Runner 故障不阻塞后续开发，也不作为测试通过证据。

## 2026-12-18 — Shared nested BOS subtree increment 88

- 审查已有共享引用测试后，确认其主要共享目标是标量对象；本轮将 TestBinaryObjectNodeSharedAndCyclicReferences 的共享目标改为 Type 9 嵌套数组，两个独立根均引用同一嵌套数组记录。
- 新断言要求两个根分别完整物化为 nested array -> integer 42，避免只验证共享标量或全局 visited 状态污染。
- 同一测试保留自引用 cycle 有界终止场景。
- 测试提交：b440d2621fa3704ec02b91de6f7ac536feecf8a6；计划：docs/plans/2026-12-18-parser-coverage-increment-88.md。
- 无生产代码修改、无新增测试函数或测试文件。gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 87 CI 复核

- Go CI Run 50285042737（#1601）Job 155100704065 failure；Runner Diagnostic Run 50285042522（#1215）Job 155100702066 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计 Go 命令输出或 coverage artifact。
- 本轮测试实现完成但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。Runner 故障不阻塞后续开发，也不作为测试通过证据。

## 2026-12-18 — Nested BOS reference-path unwind increment 87

- 扩展 TestBinaryObjectNodeRestoresReferencePathAfterChildFailure：根 Type 9 数组包含两个嵌套数组分支；第一分支成功，第二分支在叶子整数载荷处失败。
- 断言失败后调用方 path map 完全清空；修复第二分支叶子后复用同一 map 重试，要求两分支均正确物化。
- 测试仍集中于 parser/parser_test.go，无生产代码修改、无新增测试函数或测试文件。
- 测试提交：e842650b1abbe7dd65b9ff5ed900e7f9df8918bc；计划：docs/plans/2026-12-18-parser-coverage-increment-87.md。
- gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 86 CI 复核

- Go CI Run 50284659037（#1600）Job 155099403301 failure；Runner Diagnostic Run 50284659511（#1214）Job 155099401371 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计 Go 命令输出或 coverage artifact。
- 本轮测试实现完成但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。Runner 故障不阻塞后续开发，也不作为测试通过证据。

## 2026-12-18 — Parser array token depth-limit rollback increment 86

- 审计现有错误回滚矩阵后，在 TestParseObjectPreservesCursorOnInvalidArrayPayloads 中增加两类有效载荷的最大深度拒绝场景：有效 BOS 整数对象序列、有效 HomogeneousNumberArray。
- 两类场景均将 parser.depth 设置为 parser.maxDepth，验证 parseObject 返回错误且 pos / depth 保持不变，覆盖早期深度 guard 而非载荷格式错误。
- 测试仍集中于 parser/parser_test.go，无生产代码修改、无新增测试函数或测试文件。
- 测试提交：d83fd657a7f911a6bf333eaa6d64b4def2652127；计划：docs/plans/2026-12-18-parser-coverage-increment-86.md。
- gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 85 CI 复核

- Go CI Run 50284294811（#1599）Job 155098165810 failure；Runner Diagnostic Run 50284295096（#1213）Job 155098166002 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计的 Go 命令输出或覆盖率 artifact。
- 本轮测试代码已提交但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。Runner 故障不阻塞开发推进，也不作为测试通过证据。

## 2026-12-18 — Parser nested BOS array execution attributes increment 85

- 扩展既有 TestParseBinaryObjectSequencePreservesExecutableAttributes，在 BOS Type 9 对象表中增加两层嵌套数组引用。
- 覆盖 executable 外层数组包含 literal 内层数组，以及 literal 外层数组包含 executable 内层数组；两个内层引用共享同一个整数对象。
- 断言每层 ArrayNode 的 Executable 属性独立保留，并验证内层数组的标量对象正确物化。
- 测试仍集中于 parser/parser_test.go，无生产代码修改、无新增测试函数或测试文件。
- 测试提交：ffddfee715a8626ce5356ac5e3de1551a6cd44a4；计划：docs/plans/2026-12-18-parser-coverage-increment-85.md。
- gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 84 CI 复核

- Go CI Run 50284087558（#1598）Job 155097459154 failure；Runner Diagnostic Run 50284087507（#1212）Job 155097457898 failure。
- 两个 Job 的 Jobs API 均返回 `steps=null`、`logs_url=null`，没有可审计的 Go 命令输出或覆盖率 artifact。
- 本轮测试代码已提交但未执行验证；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。Runner 故障不阻塞开发推进，也不作为测试通过证据。

## 2026-12-18 — Parser nested ASCII composite execution attributes increment 84

- 扩展既有 TestParseASCIICompositeExecutableAttributes：从顶层 [] / {} 扩展为多层嵌套的 bracket array、procedure、dictionary 结构。
- 断言嵌套 bracket array 和 dictionary 均为 literal，procedure 均为 executable，并检查 procedure 内部数组及 dictionary value 的属性。
- 测试仍集中于 parser/parser_test.go，无生产代码修改、无新增测试函数或测试文件。
- 测试提交：6ee2e1e264cfc90d6e4be6b1f0891b9667272800；计划：docs/plans/2026-12-18-parser-coverage-increment-84.md。
- gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Increment 83 CI 复核

- Go CI Run 50283700759（#1597）Job 155096133639 completed/failure，Jobs API 返回 `steps=null`、`logs_url=null`；尝试获取 Job 日志返回 HTTP 404 BlobNotFound。
- Runner Diagnostic Run 50283700880（#1211）Job 155096133408 同样 failure，`steps=null`、`logs_url=null`。
- 没有可核验 Go 命令输出或 coverage artifact。新增测试实现完成但未执行验证；Parser / Lexer 100.0% 语句覆盖率仍未测量、未验收。
- Runner 基础设施失败不作为源码失败或测试通过证据；继续按计划开发。

## 2026-12-18 — Parser BOS Type 6 encoded-name attribute increment 83

- 静态审计 Type 3 / Type 6 encoded system-name 执行属性矩阵，发现 Type 6 忽略 EncodedSystemName.Literal=true 的直接边界场景未单独覆盖。
- 在既有 TestBinaryObjectNodeExecutableAttributeMatrix 表格增加 Type 6 + Literal=true + outer Executable=false 用例，期望仍为 ImmediatelyEvaluatedName 且 Node.Executable=false。
- 测试仍集中于 parser/parser_test.go，无生产代码修改、无新增测试函数或测试文件。
- 测试提交：5aee1a160c78745e606790c7f5180c513cc335d1；计划：docs/plans/2026-12-18-parser-coverage-increment-83.md。
- gofmt、go test ./parser、go test ./...、race / fuzz / vet 和独立 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。
- CI Runner 启动失败不阻塞后续开发，但不能作为测试通过证据。

## 2026-12-18 — Increment 82 CI Runner 复核

- Go CI Run 50283295634（#1596）Job 155094739207 completed/failure，Jobs API 返回 `steps=null`、`logs_url=null`。
- Runner Diagnostic Run 50283295629（#1210）Job 155094738443 同样 completed/failure，`steps=null`、`logs_url=null`。
- 没有 Go 命令、测试输出或 coverage artifact。resolver-miss 测试实现完成但未执行验证；Parser/Lexer 100.0% 语句覆盖率仍未测量、未验收。
- 不将 Runner 基础设施失败归类为源码测试失败，也不将其当作测试通过。

## 2026-12-18 — Parser 未解析 BOS system-name resolver fallback 增量 82

- [x] 审查现有 ParseSourceWithSystemNameResolver / BOS system-name 端到端测试，确认成功解析和不提供 resolver 已覆盖，resolver 明确拒绝 index 的 public API 路径缺少直接断言。
- [x] 在既有 parser/parser_test.go 新增 TestParseSourceWithSystemNameResolverPreservesUnresolvedBOSNames：同一 BOS 中覆盖 Type 3 executable name 与 Type 6 immediately-evaluated name，resolver 对全部索引返回 `("", false)`。
- [x] 断言未解析 EncodedSystemName index 7/8 不丢失；Type 3 保留 EncodedName + executable 属性，Type 6 保留 ImmediatelyEvaluatedName + non-executable 语义。
- [x] 无生产代码修改、无新增测试文件；测试集中于 parser/parser_test.go。
- [x] 建立增量计划：docs/plans/2026-12-18-parser-coverage-increment-82.md。
- [ ] gofmt、go test ./parser、go test ./...：待真实 Go Runner 输出。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0% 语句覆盖率：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：fdd2cbecee4a48beda739936ac4bace0b84fa230；计划归档提交：5ec293147080ccb3bdcc0e702d0b74b1f4304b18。
- 本增量仅补充现有解析入口的 resolver-miss 回归测试；CI 启动失败不阻塞后续增量，但不得将未执行测试标记为通过。



### Increment 81 — CI 复核

- Go CI Run 50282911947（#1595）Job 155093450110 failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run 50282911772（#1209）Job 155093449410 同样 failure，`steps=null`、`logs_url=null`。
- 两个 Job 均无 Go 命令、测试输出或 coverage artifact；CI 启动失败不作为源码失败，也不作为测试通过。
- gofmt、Parser / 全量测试、Race / Fuzz / Vet、独立 coverprofile 仍待执行；Lexer / Parser 100.0% 目标未测量、未验收。
## 2026-12-18 — Parser BOS metadata consolidation increment 81

- 静态审查发现 BOS 长度元数据异常矩阵已存在于 `TestBinaryObjectNodeRejectsInvalidLengthMetadata`；移除了本轮临时增加的重复独立测试函数，避免测试文件继续膨胀。
- 在既有表格中补充 Type 6（ImmediatelyEvaluatedName）携带非 `0xffff` 长度的 EncodedSystemName 载荷场景，断言具体错误消息。
- 测试仍集中在 `parser/parser_test.go`；无生产代码修改、无新增测试文件。
- 测试整理提交：`262858b2cb23561f3c5fd7ba193e088943f50ca4`；增量计划：`docs/plans/2026-12-18-parser-coverage-increment-81.md`。
- 本轮未取得真实 Go 命令输出，未执行 gofmt、`go test ./parser`、`go test ./...`，未生成 Parser/Lexer coverprofile；100.0% 语句覆盖率仍未测量、未验收。
- CI/Runner 未提供可核验的执行步骤时，不将基础设施失败归类为源码失败，也不将其视为测试通过。

## 2026-12-18 — Parser coverage increment 80: nested binary payload rollback

- 审查 BOS 与 homogeneous number array 的 parseObject 失败如何向 dictionary 解析传播。
- 扩展既有 TestParseDictionaryFailuresRestoreCursorAndDepth：新增 BOS 整数对象 payload 错误、homogeneous array 非数值元素错误两种嵌套字典场景；验证 SyntaxError 与 cursor/depth 回滚。
- 测试集中在 parser/parser_test.go，无新增测试文件、无生产代码修改。测试提交：b1d5c9dbcfdd353ea92533e77f074c1fe928dba5。
- 增量计划：docs/plans/2026-12-18-parser-coverage-increment-80.md。
- Go CI Run `50282506915`（#1593）Job `155092055340` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50282506879`（#1207）Job `155092054233` 同样无 steps/logs，无 Go 命令或 coverage artifact。
- 测试待实际执行；未生成 coverprofile，不宣称 Parser/Lexer 覆盖率提升或 100% 达标。

## 2026-12-18 — Parser coverage increment 77: dictionary failure rollback

- 静态审查 `parseDictionary`：错误 defer 应恢复入口 cursor，depth defer 应恢复调用前嵌套深度；子 composite 解析失败需与父 dictionary rollback 正确组合。
- 新增 `TestParseDictionaryFailuresRestoreCursorAndDepth`，覆盖错误闭合符、嵌套数组未终止、字典内部 token stream 缺失 EOF；均验证 SyntaxError 和 cursor/depth 精确恢复。
- 测试集中于既有 `parser/parser_test.go`；未新增测试文件，未修改生产代码。测试提交：`eb757ad3c620249725ac1f6753aaace1bfe93395`。
- 增量计划：`docs/plans/2026-12-18-parser-coverage-increment-77.md`。
- Go CI Run `50282129628`（#1592）Job `155090803398` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50282129663`（#1206）Job `155090803354` 同样无 steps/logs。没有实际 Go 命令执行证据。
- 测试已编写、待执行；未生成 parser.cover / lexer.cover，不宣称覆盖率或测试通过。

## 2026-12-18 — Increment 20: execution budget lifecycle and nested error recovery

- 确认 ExecutionContext 的 steps/budget 是 context 级累计状态，Execute 不重置预算。
- 新增同一 Interpreter 连续 Execute 测试，第二次执行在预算耗尽时返回 `ErrExecutionLimit`，既有 operand 结果保持不变。
- 新增预算耗尽后的 previous ExecutionStack 恢复测试，验证 interpreter 内部执行栈清空、调用方 sentinel 保留。
- 新增 repeat 内嵌 loop 的运行时错误测试，验证异常传播、marker 清理、context 恢复及 interpreter 后续复用。
- 新增 ifelse 选中分支调度溢出测试，确认全部输入操作数和已有 execution stack 内容不变；repeat 溢出复用既有覆盖。
- 所有新增测试集中在 `vm/vm_test.go`；未新增测试文件，未修改生产代码。测试提交：`338a8c716e32365379e41b0c27624792f23c5ce8`。
- 增量计划：`docs/plans/2026-12-18-development-increment-20.md`。
- Go CI Run `50281795633`（#1591）Job `155089675210` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50281795474`（#1205）Job `155089674193` 同样无 steps/logs。
- 无真实 Go 命令执行证据；未声称 gofmt、`go test ./...`、Race、Fuzz 或 Vet 通过。Lexer/Parser coverprofile 未生成，100% 覆盖率仍未验收。

## 2026-12-18 — Increment 19: control scope scheduling capacity boundaries

- 静态审查 loop/repeat/stopped 的 marker 与过程体容量预检；stop 先检查结果压栈容量再移除 marker。
- 新增 loop 精确容量/少一格测试，确认容量不足时过程体操作数不被消费。
- 新增 repeat 与 stopped 精确容量测试，检查结果栈及 marker 正常收尾。
- 新增 stopped 正常结束但 OperandStack 已满的测试，确认返回 `ErrStackOverflow`、已完成过程体副作用保留、execution stack 清空。
- 复用既有 stop 溢出失败原子性测试，未重复添加相同覆盖。
- 所有新增测试集中在 `vm/vm_test.go`；未新增测试文件，未修改生产代码。测试提交：`cbae5b2680037122cdeaeee13ee9ef6b2168bb7e`。
- 增量计划：`docs/plans/2026-12-18-development-increment-19.md`。
- Go CI Run `50281495044`（#1590）Job `155088657663` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50281494990`（#1204）Job `155088657209` 同样无 steps/logs。
- 无真实 Go 命令执行证据；未声称 gofmt、`go test ./...`、Race、Fuzz 或 Vet 通过。Lexer/Parser coverprofile 未生成，100% 覆盖率仍未验收。

## 2026-12-18 — Increment 18: execution budget exhaustion and marker cleanup

- 静态审查 Tick 调用：普通执行对象和控制 marker 会消耗预算；预算耗尽由 Execute 返回 `ErrExecutionLimit`，defer 清空执行栈并恢复调用方 execution stack。
- 新增 loop 多轮预算耗尽测试，检查 steps 精确达到预算、已完成的过程体副作用保留、执行栈清空及 context 恢复。
- 新增 repeat 迭代 marker 预算耗尽测试，检查未完成迭代不会伪装为成功。
- 新增 stopped 过程体预算耗尽测试，确认不会错误产生正常完成的 false 结果。
- 所有测试集中在 `vm/vm_test.go`；未新增测试文件，未修改生产代码。测试提交：`2043a7e430d364b9ba42ec22d02a2940f5064b79`。
- 增量计划：`docs/plans/2026-12-18-development-increment-18.md`。
- Go CI Run `50281200205`（#1589）Job `155087709018` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50281200156`（#1203）Job `155087707595` 同样无 steps/logs。
- 无真实 Go 命令执行证据；未声称 gofmt、`go test ./...`、Race、Fuzz 或 Vet 通过。Lexer/Parser coverprofile 未生成，100% 覆盖率仍未验收。

## 2026-12-18 — Increment 17: nested loop/repeat/stopped marker boundaries

- 静态复核 ExecutionStack marker 处理：exit 寻找最近 loop/repeat；stop 清理到最近 stopped。
- 新增 repeat 内嵌套 loop 的 exit 测试：内层 loop 退出后，外层 repeat 继续三轮。
- 新增 stopped 内嵌套 loop 的 stop 测试：stop 清除 loop 与 stopped 内待执行内容，返回 true 后外层继续。
- 新增 loop 内 stopped 正常结束后 exit 的测试：stopped 返回 false，随后 loop 退出。
- 新增嵌套 loop 执行错误恢复测试：确认 execution stack 清空、旧 context stack 恢复、interpreter 可复用。
- 所有测试集中在 `vm/vm_test.go`；未新增测试文件，未修改生产代码。测试提交：`80cd804a5e69c258ba28470e3342c4ece30df994`。
- 增量计划：`docs/plans/2026-12-18-development-increment-17.md`。
- Go CI Run `50280947885`（#1588）Job `155086830786` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280947967`（#1202）Job `155086830330` 同样无 steps/logs。
- 没有真实 Go 命令执行输出；未声称 gofmt、`go test ./...` 通过。Lexer/Parser coverprofile 未生成，100% 覆盖率仍未验收。

## 2026-12-18 — Increment 16: conditional branches and repeat boundaries

- 审查 if / ifelse / repeat 调度顺序和容量预检逻辑。
- 在既有 `vm/vm_test.go` 新增条件分支集成测试：if true/false、ifelse true/false，确认只有被选中的过程体执行。
- 新增 repeat 0/1/4 次测试，使用累加结果验证精确执行次数，并确认 execution stack 最终清空。
- 新增 if / ifelse / repeat 调度溢出测试，验证 ErrStackOverflow 返回时操作数深度、顺序、类型、值及过程体长度保持不变，execution stack 被清理。
- 未修改生产代码、未新增测试文件。测试提交：`f5e6b06392b5d47545b1530785ce09dc80c6ae3a`、`a4b71f84ce78fbae033c22c68bd628e91f6122cd`、`a78290b378ac72fee9bbcd7376cda0cf8decfe23`。
- 增量计划：`docs/plans/2026-12-18-development-increment-16.md`。
- Go CI Run `50280651941`（#1587）Job `155085800865` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280651938`（#1201）Job `155085799814` 同样无 steps/logs。
- 没有真实 Go 命令执行输出；未声称 gofmt、`go test ./...` 通过。Lexer/Parser coverprofile 未生成，100% 覆盖率仍未验收。

## 2026-12-18 — Increment 15: exit/stop without matching scope

- 静态审查 `operatorExit` 与 `operatorStop`：没有对应 loop/repeat 或 stopped marker 时均返回错误，且不会移除执行栈内容。
- 在既有 `vm/vm_test.go` 新增 `TestExitAndStopWithoutMatchingScopePreserveState`，覆盖活动 execution stack 为空 marker 时的 exit 和 stop。
- 断言错误后 execution stack 仍为空，operand stack 中整数 17、布尔 true 的深度、顺序、Kind 和 Value 不变。
- 未修改生产代码，未新增测试文件。测试提交：`6c7c20ed50b759be3825447c19de8f94ece6136a`。
- 增量计划：`docs/plans/2026-12-18-development-increment-15.md`。
- 尚未取得真实 Go Runner 命令输出；未声称 gofmt、`go test ./...` 通过。Lexer/Parser coverprofile 未生成，100% 覆盖率仍未验收。

## 2026-12-18 — Increment 14: control operators require active execution stack

- 静态审查 `operatorIf`、`operatorIfElse`、`operatorRepeat`、`operatorLoop`、`operatorStopped`：均通过 `activeExecutionStack` 要求活动执行栈。
- 在既有 `vm/vm_test.go` 新增 `TestControlOperatorsRequireExecutionStackWithoutConsumingOperands`，用合法操作数逐一覆盖缺少执行栈的错误路径。
- 测试断言五个操作符均返回错误，operand stack 深度、顺序及 Kind/Value/Executable 保持不变。
- 未修改生产代码，未新增测试文件。测试提交：`8aec143130f55e0231539e518493f138c2503c6a`。
- 增量计划：`docs/plans/2026-12-18-development-increment-14.md`。
- Go CI Run `50280130289`（#1583）Job `155084031354` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280130295`（#1197）Job `155084030720` 同样无 steps/logs。无可核验的 Go 命令执行证据，故测试仍待执行，不判定源码失败或通过。
- 未声称 gofmt 或 go test 通过。Lexer/Parser coverprofile 未生成，100% 覆盖率仍未验收。

## 2026-12-18 — Increment 13: nearest repeat/loop exit scope

- 静态审查 `vm/operator.go` 的 `operatorExit`：按执行栈逆序查找最近的 `markerLoop` 或 `markerRepeat`，删除该 marker 及其上方待执行对象。
- 在既有 `vm/vm_test.go` 新增 `TestExitTargetsNearestRepeatBeforeEnclosingLoop`，覆盖 loop 内嵌套 repeat：repeat body 的第一次 exit 仅退出 repeat，外层 loop body 后续的第二次 exit 仍可退出 loop。
- 断言 repeat 哨兵 99 和 loop 哨兵 88 均被丢弃，最终 operand stack 仅有整数 1，execution stack 清空。
- 未修改生产代码，未新增测试文件。测试提交：`33cd013a160568cf4dfb6986b9a7e1b6c58fed40`。
- 增量计划已归档：`docs/plans/2026-12-18-development-increment-13.md`。
- 尚未取得可执行 Go Runner 输出，未运行 gofmt、`go test ./...`、Race、Fuzz、Vet，也未生成 Lexer/Parser coverprofile。测试待执行；Lexer/Parser 覆盖率仍未测量，100% 目标未验收。

## 2026-12-18 — Increment 12 CI runner review

- Go CI Run `50279591615`（#1581）和 Runner Diagnostic Run `50279591653`（#1195）均失败；Job API 返回 `steps=null`、`logs_url=null`。
- 没有可核验的 gofmt、go test 或 coverprofile 输出；本轮回归测试保持待执行状态，不据此判断源码失败或通过。

## 2026-12-18 — exit preserves enclosing stopped scope

- 在既有 `vm/vm_test.go` 新增 `TestExitInsideStoppedLoopPreservesEnclosingStoppedScope`，覆盖 stopped 包裹 loop 时，loop 内 exit 只移除 loop marker 与其待执行内容，外层 stopped marker 保留。
- 断言 loop 后整数 42 仍执行、stopped 返回 false、哨兵 99 未压栈、execution stack 清空。
- 未修改生产代码、未新增测试文件。代码提交：`5f0bb42d3231ff1881c9f6da91961d9e2aa4884e`。
- 测试待实际执行；Lexer/Parser 覆盖率未测量。计划：`docs/plans/2026-12-18-development-increment-12.md`。

## 2026-12-18 — stop preserves enclosing repeat scope

- 在 `vm/vm_test.go` 新增 `TestStopInsideStoppedPreservesEnclosingRepeatScope`，覆盖 repeat 中嵌套 stopped 的两轮执行，确保 stop 仅清除最近 stopped scope，保留外层 repeat marker。
- 断言两个 stopped 返回 true、累加结果为 2、执行栈最终清空。
- 未修改生产代码、未新增测试文件。提交：`7eabd87a5c46cff1d36536f121dd2a3bb75ac2dc`。
- 测试待实际执行；Lexer/Parser 覆盖率未测量。计划：`docs/plans/2026-12-18-development-increment-11.md`。

## 2026-12-18 — nested stopped marker boundary

- 在 `vm/vm_test.go` 新增 `TestNestedStoppedScopesCatchStopAtInnermostBoundary`。
- 覆盖嵌套 stopped 过程中 stop 只命中最近 marker，内层剩余执行项丢弃，内层返回 true、外层正常结束返回 false，并检查 execution stack 清空。
- 未修改生产代码、未新增测试文件。提交：`fb7c4a514494969bb794237732d730b2a6e1bcbc`。
- Go CI Run `50279123433`、Runner Diagnostic Run `50279123402` 初查 queued；上一轮两条工作流均失败且 steps=null，无测试执行证据。
- 测试待实际执行；Lexer/Parser 覆盖率未测量，100% 目标未验收。计划：`docs/plans/2026-12-18-development-increment-10.md`。

## 2026-12-18 — stopped error cleanup and interpreter reuse

- 在 `vm/vm_test.go` 新增 `TestStoppedExecutionErrorClearsScopeAndRestoresPreviousExecutionStack`。
- 覆盖 stopped 过程体遇到未定义名称后的错误返回；验证执行栈清空、调用前 execution stack 引用恢复、已发生 operand side effect 保留，并验证同一 Interpreter 可再次执行。
- 未修改生产代码、未新增测试文件。提交：`420d92ebd4339f4de7b684c3003bac2c6f48695e`。
- Go CI Run `50278908683` 与 Runner Diagnostic Run `50278908678` 初查 queued。
- 测试待实际执行；Lexer/Parser 覆盖率未测量，100% 目标未验收。计划：`docs/plans/2026-12-18-development-increment-09.md`。

## 2026-12-18 — stopped/stop overflow state preservation

- 在 `vm/vm_test.go` 新增 `TestStoppedSchedulingAndStopOverflowPreserveState`。
- 覆盖 stopped procedure 因执行栈容量不足而调度失败时保留 procedure，以及 stop 因 operand stack 已满而失败时保留 stopped marker 和既有 operand。
- 未修改生产代码、未新增测试文件。提交：`478acfc15f2c6a21a72e5d5cc61da341ae1acdca`。
- Go CI Run `50278701037`、Runner Diagnostic Run `50278701086` 初查 queued；此前 Run `50278518368` / `50278518376` 均失败且 steps=null，无测试执行证据。
- 测试待实际执行；Lexer/Parser 覆盖率未测量，100% 目标未验收。计划：`docs/plans/2026-12-18-development-increment-08.md`。

## 2026-12-18 — ifelse scheduling overflow atomicity

- 审查 `operatorIfElse` 的执行栈容量预检和弹栈顺序。
- 扩展 `vm/vm_test.go` 的 `TestConditionalSchedulingOverflowPreservesOperands`，验证 ifelse 在选中 procedure 无法调度时返回 `ErrStackOverflow`，三个操作数全部保留且栈序不变。
- 无生产代码改动、无新增测试文件。提交：`949ce65a74be128cf121b5bc44768bfdc3fdf605`。
- Go CI #1577 Run `50278518368` Job `155078529073` failure 且 steps=null；Runner Diagnostic #1191 Run `50278518376` Job `155078528811` 初查 queued。
- 测试尚无实际执行结果；Lexer/Parser 覆盖率未测量，100% 目标未验收。计划：`docs/plans/2026-12-18-development-increment-07.md`。

## 2026-12-18 — exec operator and reference-backed array atomicity

- 审查 `operatorExec`：`scheduleObject` 成功后才弹出操作数；访问失败时应保留原对象。
- 将引用型数组 ExecuteOnly/NoAccess 测试改为通过 `exec` 操作符执行。ExecuteOnly 数组计算 6+7=13；NoAccess 数组拒绝执行且原数组仍留在操作数栈顶，同时执行栈清空。
- 测试集中在 `vm/vm_test.go`，无生产代码改动、无新增测试文件。提交 `3a5d7bf46833c4a197c4290687483f190482ef0d`。
- Go CI #1575 Run `50278319289` Job `155077850213` failure 且 steps=null，无实际测试执行证据；Runner Diagnostic #1189 待复核。
- Lexer/Parser 覆盖率未测量，100% 目标未验收。计划：`docs/plans/2026-12-18-development-increment-06.md`。

## 2026-12-18 — Reference-backed executable array access tests

- 审查 `scheduleObject` 中 Array.Value 引用型数组路径及 `object.Array.ExecutableValues` 权限规则。
- 新增 `TestInterpreterExecutesReferenceBackedExecuteOnlyArray`：验证 ExecuteOnly 数组可执行并计算出 13；NoAccess 数组必须拒绝执行，且错误后执行栈清空。
- 测试集中放在 `vm/vm_test.go`，没有新增测试文件或生产代码改动。
- 提交：`de6a4b0256ee67b5a564f1582875cd676fde5e78`、`a01f6f9d43711e224254e31863c90c5913030d06`。
- Go CI #1573 / Run `50278090746` Job `155077080357` failure、steps=null；Runner Diagnostic #1187 / Run `50278090737` Job `155077080041` failure、steps=null。无实际测试步骤输出。
- Lexer/Parser 覆盖率仍未测量；100% 目标未验收。计划归档：`docs/plans/2026-12-18-development-increment-05.md`。



## 2026-12-18 — VM self-referential name alias budget regression

- 根据 `vm/execution.go` 名称动态解析与 `vm/operator.go` Tick 预算路径，新增自引用名称回归测试，确保 userdict 的 `again -> executable again` 不会无限执行，而会以 `ErrExecutionLimit` 终止。
- 同时断言 Steps=5、解释器执行栈在错误退出后清空、Context.ExecutionStack 恢复原值。
- 测试位于既有 `vm/vm_test.go`，提交 `61b841ef8cc03291a5132ede6c09bfd06c9b8bd3`；未改生产代码或新增文件。
- Go CI Run #1572（`50277887786`）Job `155076366634` 和 Runner Diagnostic #1186（`50277887671`）Job `155076365984` 均 failure 且无 steps，未见实际测试执行输出。
- 增量计划归档于 `docs/plans/2026-12-18-development-increment-04.md`。覆盖率仍未测量，不能宣称 Lexer/Parser 达到 100%。



## 2026-12-18 — VM executable-name alias regression

- 审查 `vm/execution.go` 的动态名称解析路径：名称在字典中找到后，非 OperatorKind 值交由 `scheduleObject` 入执行栈；可执行 NameKind 应再次触发字典解析。
- 在原有 `vm/vm_test.go` 新增 `TestInterpreterResolvesExecutableNameAliasesThroughDictionaries`，通过 `sum` 指向可执行名称 `add` 的别名验证递归名称解析与操作符执行，预期 19 + 23 = 42，栈清空。
- 代码提交 `0654ddc367e5edcf333e5b675a86a9f45d0aeee7`；未改生产代码，未新增测试文件。
- CI Run #1571（`50277681225`）Job `155075647341` 与 Runner Diagnostic #1185（`50277680926`）Job `155075645137` 均失败且无 steps。没有实际测试执行证据，测试不标记为通过。
- 计划已归档至 `docs/plans/2026-12-18-development-increment-03.md`。

## 2026-12-18 — Parser resolver public-entry integration test

- 审查 `ParseSourceWithSystemNameResolver` 的完整调用链：Parser API → `lexer.NewWithSystemNameResolver` → 二进制系统名称 token → AST atom。
- Lexer 已分别覆盖 145/146 两种系统名称 token 的解析；Parser 公开入口原先只有普通 source、空输入、词法错误和语法错误端到端测试，没有验证 resolver 属性穿透。
- 在原有 `parser/parser_test.go` 增加 `TestParseSourceWithSystemNameResolverPreservesNameAttributes`：resolver 将索引 0/1 映射为 add/currentfile，验证 145 得到 literal name 且不可执行，146 得到 executable name 且可执行。
- 代码提交：`34bcbb4d47cbd4793aae213c81fe36f7358e73f5`；没有新增测试文件或修改生产逻辑。测试尚未执行，不宣称通过或覆盖率提升。
- 基线 Go CI Run `50276578171`（#1569）Job `155071941338` 与 Runner Diagnostic Job `155071939407` 均无可用 steps。不能据此判断源码测试失败。
- 增量计划：`docs/plans/2026-12-18-development-increment-02.md`。Lexer/Parser 覆盖率继续标记为未测量，100% 未验收。


## 2026-12-18 — Go CI Run #1357

- 测试提交 `fc59ed7da7ab634f5dec36034e6057f4bcac81f6` 对应 Go CI Run #1357（`50244910903`），Job `154966110677` failure。
- Jobs API 未提供 steps 和 logs URL（`steps=null`、`logs_url=null`），因此无法证明测试启动；不将其计作源码测试失败或测试通过。

## 2026-12-18 — Binary Lexer signed boundary tests

- 静态审计 `lexer/binary.go`：二进制 primitive token 分派、BOS normal/extended header、对象记录类型及字段、名称/字符串 payload 偏移、数组引用边界、system-name resolver 与 opaque payload CRLF 位置推进。
- 现有测试已覆盖主要错误分支；本轮未把重复用例作为覆盖率提升。额外增加 `TestLexBinaryIntegerSignedBoundaries`，验证 int8/int16/int32 有符号边界及大/小端解码。
- 测试集中在 `lexer/lexer_test.go`。提交：`fc59ed7da7ab634f5dec36034e6057f4bcac81f6`。
- 测试尚未执行，未生成 coverprofile；不能声称该提交通过或覆盖率增加。

## 2026-12-18 — Go CI Run #1356

- 测试提交 `864ec500668fd966254973cebb57412b020de436` 对应 Go CI Run #1356（`50244677427`），Job `154965339500` 失败。
- Jobs API 未返回 steps 或 logs URL（`steps=null`、`logs_url=null`），无证据表明 Go 测试已启动；因此不将该状态记作测试失败或测试通过。

## 2026-12-18 — Lexer 扫描边界审计

- 复核 Lexer.Next/All、scanWord/scanName、字符串与转义、Hex/ASCII85、数字语法、advanceN/advance、源位置和二进制 token 入口。
- 现有 Lexer 测试已对主要字符语法和多类边界进行集中验证；本轮在 `TestLexerAdvanceNBoundaries` 增加 nil Lexer 调用 `advanceN(1)` 的 no-op 断言，针对源码中的 nil receiver 保护分支。
- 测试文件仍集中于 `lexer/lexer_test.go`，无新增测试文件。
- 提交：`864ec500668fd966254973cebb57412b020de436`。
- 未执行 gofmt/go test，也未生成 coverprofile；不得将静态审计表述为测试通过或覆盖率提升。
## 2026-12-18 — Parser cursor/depth/错误回滚静态审计

- 对照 Parser 实现与现有集中测试，复核 token cursor 越界、复合对象深度恢复、失败时 cursor 回滚、BOS 数组引用展开、非法 token 和 EOF 处理。
- 原有 `TestParseDefaultDepthForNonPositiveLimit` 只覆盖浅层成功；新增的 `TestNewWithMaxDepthNonPositiveUsesDefaultLimit` 扩展为 0/-1 两种输入限制下 256 层成功、257 层拒绝，补齐真正的默认上限边界断言。
- 未发现其他能由当前源码和规范明确证明的独立测试缺口，不新增重复测试文件/用例。
- 本轮仅为静态交叉审计，没有运行 Go 测试或生成 coverprofile；不能据此声称覆盖率提升。测试仍集中在 `parser/parser_test.go`。

## 2026-12-18 — Parser 默认深度回归测试 CI 跟进

- 测试提交 `b6e9bb2794b660142077ddfb08ed624ef313b253` 对应 Go CI Run `50244298353`（#1355），Job `154964116286` failure；Jobs API 返回 `steps=null`、`logs_url=null`。
- 没有 Go 测试输出、步骤或覆盖率 artifact 证据。新增测试仍未执行，不能归类为代码测试失败，也不能标记通过。
- main 当前文档归档 HEAD 为 `d1a623e55c342dc5cbdcdb9efb80ab7d06215f78`。详细状态已同步至增量计划与开发状态。

## 2026-12-18 — Parser 非正数最大深度默认值回归测试

- 静态路径审查定位到 `NewWithMaxDepth` 的 `maxDepth < 1` 默认值回退分支，补充既有 `parser/parser_test.go` 测试 `TestNewWithMaxDepthNonPositiveUsesDefaultLimit`。
- 测试覆盖显式传入 0 与 -1 时均采用默认 256 层限制：256 层嵌套应成功，257 层应返回最大复合嵌套深度错误。
- 提交：`b6e9bb2794b660142077ddfb08ed624ef313b253`。测试尚未运行；未生成 coverprofile，不能宣称语句覆盖率提升或测试通过。
- 测试仍集中于 `parser/parser_test.go`，未增加零散文件。

## 2026-12-18 14:57 +08:00 — Parser 覆盖率增量计划归档与 CI Job 核验

- 审计 `main` 最新 HEAD `f1f8a300fc8488e9e7f54cb88a2fbfeafbc738e1`；与父提交比较确认最近增量只修改 `parser/parser_test.go` 及开发日志/状态文档，新增 BOS 数组引用图端到端测试。
- 最新 push Go CI Run `50244063487`（#1354）已结束为 failure；Job `154963318004` 返回 `steps=null`、`logs_url=null`。没有可观察的 checkout、Go setup、测试或覆盖率步骤，不能归因于源码，也不能视为测试通过。
- 测试文件布局保持 Lexer `lexer/lexer_test.go`、Parser `parser/parser_test.go`，未增加零散测试文件。
- 已归档增量计划 `docs/plans/2026-12-18-parser-coverage-increment-01.md`，明确 P1-01 至 P1-03 完成、P1-04 至 P1-07 未完成及验收标准。
- 本轮没有可用 Go 执行环境，未运行 gofmt、`go test ./...`、Race、Fuzz、Vet，未生成独立 coverprofile。Lexer/Parser 覆盖率仍为**未测量**，100% 目标未验收；后续以真实 coverprofile 定向补测，不以静态测试数量代替覆盖率。

## 2026-12-18 — CI Job Steps / Artifacts 交叉核验

- 针对 Go CI Run `50125911742` 的最新重试 Job `154564626116`，额外调用 Job Steps 接口，返回 `steps=[]`；Run Artifacts 接口返回 `artifacts=[]`。日志下载端点返回 `BlobNotFound`。
- 这进一步确认当前失败没有可审计的 workflow step、Go 测试输出或 Lexer/Parser coverage artifact。CI YAML 中的 100% 门禁配置存在，但尚未在本次 Runner 执行中得到验证。
- 避免对同一个无步骤失败 Job 进行无效的连续重试；本轮不改动解析器逻辑，也不新增无法运行验证的测试。Lexer 与 Parser 覆盖率仍为**未测量**，不宣称达标。
- 测试文件布局保持：`lexer/lexer_test.go` 与 `parser/parser_test.go`。恢复有实际步骤的 Runner 后，第一时间取得完整测试和两个独立 coverprofile，再按真实未覆盖行修补。

## 2026-12-18 — Go CI 再次重试：Job 仍未启动任何步骤

- 再次对 Go CI Run `50125911742` 的 test Job 发起重试；GitHub 接受重试后，新 Job `154564626116` 仍 completed/failure，Jobs API 返回 `steps=null`、`logs_url=null`。没有证据表明 checkout、Go setup、gofmt、测试或覆盖率命令启动。
- Runner Diagnostic Run `50125911874` 的 Ubuntu、Ubuntu 22.04、Windows jobs 仍 completed/failure 且无 steps；macOS job `154560051486` 仍 queued。诊断工作流也未提供可用执行环境。
- 本地执行回退再次尝试 `git ls-remote https://github.com/jilieryuyi/go-PostScript.git refs/heads/main`，容器 DNS 无法解析 `github.com`，无法取得源码克隆。
- 静态复核测试组织未变化：Lexer 测试集中于 `lexer/lexer_test.go`，Parser 集中于 `parser/parser_test.go`。本轮不将静态函数/测试名称匹配当作覆盖率证据。
- 没有真实 Go 执行环境，未运行 `go test ./...`、Race、Fuzz、Vet，也未生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收；不提交未经执行验证的源码或测试改动。

## 2026-12-18 — main Go CI 单 Job 重试：Runner 仍未进入步骤

- 对 Go CI Run `50125911742` 的失败 test Job `154562204483` 发起单 Job 重试；GitHub 接受请求，但重试后 Job `154563578865` 再次 completed/failure，Jobs API 仍返回 `steps=null`、`logs_url=null`。日志端点返回 `BlobNotFound`，Run `50125911742` 没有 coverage artifacts。
- 同提交 Runner Diagnostic Run `50125911874`：Ubuntu、Ubuntu 22.04、Windows jobs `154560050329`、`154560050833`、`154560050972` 均 completed/failure 且无 steps；macOS job `154560051486` 在本轮检查时仍 queued。
- 静态复核 `.github/workflows/ci.yml`：工作流已包含 `gofmt`、`go test ./...`、Lexer/Parser 独立 coverprofile、100.0% 强制门禁、race、三组 fuzz 与 vet。当前失败发生在任何可观察步骤之前，不能认定这些命令已执行，也不能将其归因于 Go 源码。
- 本轮未取得本地可执行源码环境；没有运行 `go test`，没有生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 测试布局保持不变：Lexer `lexer/lexer_test.go`、Parser `parser/parser_test.go`。不添加无法验证的猜测性测试或生产代码修改；恢复 Runner 后按真实 coverprofile 定向补齐。

## 2026-12-18 — main HEAD e90c70d：最新 CI 与解析覆盖率阻塞复核

- 审计基线：`main` HEAD `e90c70d113503b9239e1162e1c37e47492e98d53`。当前 Go CI Run `50119940301`（#1308）Job `154550903996` 已 failure；Jobs API 返回 `runner_id=0`、空 runner 名称、`steps=[]`。日志端点返回 `BlobNotFound`，没有测试输出或覆盖率 artifact。
- 同提交 Runner Diagnostic Run `50119940366`：Ubuntu 22.04、Ubuntu、Windows jobs `154539123567`、`154539123929`、`154539124051` 均 failure 且无 steps；macOS job `154539124179` 在本次复核时仍 queued。多个平台均未提供实际执行步骤。
- 静态核查仍确认测试按模块集中：Parser `parser/parser_test.go` 有 156 个 Test/Fuzz 声明，Lexer `lexer/lexer_test.go` 有 173 个；声明数不等于执行结果或覆盖率。
- Parser 源码与集中测试文件已重新核对，但没有可运行的 Go Runner，也无法取得本地源码执行环境。本轮没有运行 `gofmt`、`go test ./...`、Race、Fuzz、Vet，未生成 `lexer.cover` / `parser.cover`。
- Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。本轮不添加无法验证的猜测性测试，也不修改未证实有缺陷的解析逻辑。
- 继续保持测试文件布局：Lexer `lexer/lexer_test.go`，Parser `parser/parser_test.go`。Runner 恢复后立即执行全量测试与两个包独立 coverprofile，按实际未覆盖语句补齐；只有真实报告达到 100.0% 才验收。

## 2026-12-18 — Follow-up on queued Go CI retry

- Followed retry Job `154474476555` for Run `50101480584`: it transitioned from queued to completed/failure in approximately three seconds, with `runner_id=0` and an empty `steps` array. The job-log endpoint returned HTTP 404 `BlobNotFound`; no artifacts were published.
- The failure therefore still occurred before any observable workflow step. This is not evidence of a Go source or test failure.
- No code or tests were changed: without a runner, compiler/test output, or coverprofile, changing parser behavior or adding guessed tests would be unsafe.
- Lexer and Parser coverage remain unmeasured. Preserve the single-file test layout and resume implementation work once a runner produces real test and coverage data.

## 2026-12-18 — Latest main retry and local execution fallback

- Audit HEAD: `55fc1ff35dec2409e5262323764608aad7fd747f`. Retried Go CI test Job `154473181660`; GitHub accepted the request, but the retry created Job `154473474442`, which again completed failure with `steps=null`. No runner/test log was available.
- Runner Diagnostic Run `50101253806` continued to show Ubuntu 24.04, Windows, and Ubuntu 22.04 failures without steps; macOS remained queued at the latest inspection.
- Attempted a fresh local shallow clone of `main` to run Go tests, but the execution environment could not resolve `github.com` (DNS lookup failure). Therefore no local `go test`, race, fuzz, vet, or coverage command could run.
- Static inventory confirms Parser has 156 Test/Fuzz declarations in its single `parser/parser_test.go`; Lexer has 173 in its single `lexer/lexer_test.go`. These counts are organizational inventory only, not coverage evidence.
- No speculative source/test changes were made. Lexer/Parser statement coverage remains **unmeasured**; 100% is not accepted. Continue only with real execution output and per-package coverprofiles.

## 2026-12-18 — Go CI #1276 retry did not reach runner steps

- The failed Go CI test job from Run `50101031367` was explicitly retried (GitHub accepted the retry). The retry job `154472738695` again completed failure with `steps=null`; downloading its log returned `BlobNotFound`.
- The original run's Runner Diagnostic #564 had Ubuntu 24.04, Windows, and Ubuntu 22.04 jobs fail with no steps; macOS remained queued during inspection. Check-runs reported one annotation per failed job, but the connector could not retrieve annotation bodies.
- This confirms the retry did not produce a Go test result. No source or test code was changed, and no coverage profile exists. Lexer/Parser coverage remains **unmeasured**; 100% is not accepted.

## 2026-12-18 — Go CI #1273 / Runner Diagnostic #561 evidence

- Audit HEAD: `d10be5b666083fe95d84cfee91a85e2038a8a01c`. Go CI Run `50100802565` (Job `154471585894`) completed failure; Jobs API returned `steps=null`. Fetching its job log returned `BlobNotFound`; no evidence shows checkout, Go setup, tests, or coverage commands started.
- Runner Diagnostic Run `50100802495`: Ubuntu 24.04, Windows, and Ubuntu 22.04 jobs completed failure with `steps=null`; macOS remained queued at inspection. This again points to a failure before observable job steps, without enough evidence to assign the cause to repository code or a specific account policy.
- No coverage artifacts/profile were produced. Lexer and Parser statement coverage remain **unmeasured**; the 100% target is not accepted. Test organization remains one file per module: `lexer/lexer_test.go` and `parser/parser_test.go`.
- No speculative parser/lexer changes were made. Resume code/test changes only after a Go execution environment provides real test output and separate coverprofiles.

## 2026-12-18 — Latest main CI runner allocation recheck (fd4b2e2)

- `main` HEAD at audit: `fd4b2e249dbd4e00c321d49209bbf1890ff715bd`. Go CI Run `50099603285` failed in Job `154468369673`; the Jobs API returned `steps=null`. No test or coverage command execution is evidenced.
- Runner Diagnostic Run `50099603639`: Ubuntu 22.04, Windows, and Ubuntu jobs completed failure with `steps=null`; macOS remained queued at the time of inspection.
- The current GitHub integration cannot provide job-step/log evidence for this run. No local checkout or Go execution was available in this session, so no `go test`, race, fuzz, vet, or coverage profile was produced.
- No speculative parser/lexer changes or scattered test files were added. Tests remain grouped in `lexer/lexer_test.go` and `parser/parser_test.go`. Lexer/Parser statement coverage remains **unmeasured**; the 100% target is not accepted.
- Next action is operational: restore Actions runner allocation or provide an executable Go environment. Then run `go test ./...`, generate separate package coverprofiles, and add only tests justified by actual uncovered statements.

## 2026-12-18 — Go CI attempt 2 与 Runner Diagnostic 复核

- 在 `main` 上对 Go CI Run `50099226514` 的失败 Job 发起重试；attempt 2 Job `154466539437` 仍失败。Jobs API 没有 runner/steps，日志返回 `BlobNotFound`，没有 coverage artifacts。
- Runner Diagnostic Run `50099226741` 的 Ubuntu 22.04、Windows、Ubuntu 三个 Job 已失败且无 steps；macOS Job 仍 queued。故障仍位于工作流步骤启动前，不能归因于项目 Go 测试，也不能视为测试通过。
- 本地浅克隆因 DNS 无法解析 `github.com` 失败；本轮未运行 Go 测试、Race、Fuzz、Vet，未生成 Lexer/Parser coverprofile。
- 未提交猜测性代码或重复测试。Lexer/Parser 语句覆盖率仍为**未测量**；待 Runner/本地源码执行环境恢复后，以实际 `go tool cover -func` 报告为依据，在两个既有集中测试文件内补齐。
## 2026-12-17 — main HEAD 85bb221：增加解析语句覆盖率强制门禁

- CI 工作流提交 `85bb221946c9555cb6c0be2c44aeb91cac2c856b`：在 Lexer、Parser 独立 coverprofile 生成与报告之后，增加强制检查，要求两个包的 `go tool cover -func` 总语句覆盖率均为 `100.0%`；缺少/空 profile 或低于目标都会使该门禁失败。
- 沿用 `lexer/lexer_test.go` 与 `parser/parser_test.go` 两个集中测试文件；本次没有添加重复测试，也没有修改解析器生产代码。
- 提交后触发 Go CI Run `50065624181`，Job `154347465562` 仍以 failure 结束且 `steps=null`；Runner Diagnostic Run `50065624087` 的平台 jobs 也未产生可用步骤记录。新门禁尚未实际执行。
- 当前 Lexer/Parser 覆盖率仍为**未测量**，不能据此声称达到 100%。待 Runner 可用后，先运行全量测试与独立 coverprofile，再依据真实未覆盖语句补测。

## 2026-12-17 — 按 PLRM 纠正字典 AST literal 属性

- 对照 PLRM 第三版 §3.3、§3.14.1 与 §3.14.2 复核 AST 的对象属性：`<< ... >>` 构造 literal dictionary；binary homogeneous number array（149）构造 literal array；binary object sequence 构造 executable array。
- 因此撤销上一轮误将 `DictionaryNode.Executable` 设为 true 的改动，恢复默认 false，并在原有字典嵌套测试中明确断言该节点为 literal。代码提交：`223223c20ac4972d74433c3f00d80ba20a00e79c`；测试提交：`21538055678c806a9517c100e29d29d8b3c81c7b`。
- 对应 Go CI Run `50062878645`（#1103）Job `154337979780` 失败且 `steps=null`；Runner Diagnostic Run `50062878655` 四个平台 jobs `154337980120`、`154337980544`、`154337980623`、`154337980785` 同样没有 steps。没有可证明的编译/测试执行记录。
- 这次规范复核纠正了上一轮引入的语义回归；目前修改已进入 main，但尚未经过 Go 测试运行验证。覆盖率仍未测量，不能宣称 100%。

## 2026-12-17 — 字典执行属性修复后的 CI 复核

- Parser 修复与回归断言已进入 `main`；对应 Go CI Run `50062658810`（#1098）Job `154337200916` 失败，Jobs API 的 `steps=null`。同提交 Runner Diagnostic Run `50062659150`（#386）四个平台 jobs `154337201519`、`154337201927`、`154337201949`、`154337202028` 全部失败且 `steps=null`。
- Go CI 未产生 coverage artifacts。当前没有证据证明本次修改已通过编译或测试；不能把 workflow failure 归因为 Go 代码错误，因为 job 没有执行步骤。
- Lexer/Parser 覆盖率仍为**未测量**。字典节点执行属性的修复及新增断言仍待真实 Go Runner 验证。

## 2026-12-17 — main HEAD 925859b：CI 重试与 Parser/Lexer 测试组织审计

- 在 `main` 上复核当前 Lexer/Parser 测试文件，并扫描顶层 Test/Fuzz 声明：Lexer 172 个、Parser 130 个，均无重名；仍分别集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 对 Go CI #1094（Run `50060843434`）和 Runner Diagnostic #382（Run `50060843410`）执行失败 jobs 重试。重试后 Go CI Job `154335998824` 与四个平台诊断 jobs 均失败，GitHub Jobs API 均未返回 steps。
- 本轮没有可核验的 Go 命令执行记录或 coverage artifact；没有实际运行 `gofmt`、`go test ./...`、cover、race、fuzz、vet。Lexer/Parser 语句覆盖率仍为**未测量**，不宣称测试通过或达到 100%。
- 没有修改 Parser/Lexer 生产代码，也没有新增零散测试文件。下一步仍以恢复可执行环境为门槛，先运行全量测试及两个包的独立 coverprofile，再按真实未覆盖语句在现有模块测试文件中定向补齐。

## 2026-12-17 — main HEAD 6ca57d5：Actions Job 分配阶段证据复核

- 当前 main HEAD：`6ca57d55a2e08eee0baaf50f1a3e6c7121184f05`。本轮只更新开发记录，不修改 Lexer/Parser 生产代码或测试断言。
- 对 Go CI Run `50060428863`（#1091，attempt 2）直接读取 Jobs REST 结果：Job `154330090612` 创建于 `13:10:34Z`、完成于 `13:10:36Z`，`runner_id=0`、`runner_name=""`、`steps=[]`。Run 在启动后数秒内失败，未分配实际 runner，也未执行 checkout、Go 或任何测试步骤。
- 对 Runner Diagnostic Run `50060429056`（#379，attempt 2）四个 Job 逐一核验：Windows `154330103359`、macOS `154330103821`、Ubuntu 24.04 `154330103944`、Ubuntu 22.04 `154330104165`，全部 `runner_id=0`、空 runner 名称、`steps=[]`；均未进入工作流脚本。
- 尝试下载上述五个 Job 日志，GitHub 日志端点均返回 `BlobNotFound`。这与无 runner 分配、无 steps 的 REST 记录一致。证据将故障范围进一步收窄至 GitHub Actions job/runner 分配之前或分配阶段；但当前权限与 API 回包不足以区分仓库 Actions 策略、账户/计费限制或 GitHub 服务端问题，不能擅自指定根因。
- 工作流 run 与 job 均已被 GitHub 接受并创建，故 workflow YAML 至少已被识别；但不能据此证明执行环境可用。需要仓库所有者在 GitHub 仓库 Settings → Actions → General 及账户 Billing/Actions 页面核对 Actions 是否启用、使用限制/额度与 runner 可用性；也可查看 GitHub Status 的 Actions 事件。
- 本轮没有可运行的 Go 环境，未执行 `go test ./...`、Race、Fuzz、Vet；没有生成 Lexer/Parser coverprofile。语句覆盖率继续标记为**未测量**，100% 目标未验收。
- 测试组织保持不变：Lexer 测试集中于 `lexer/lexer_test.go`，Parser 测试集中于 `parser/parser_test.go`。待 runner 恢复后，先执行全量测试和两个包的独立 coverprofile，再按未覆盖语句在原测试文件中补测。

## 2026-12-17 — main HEAD 1116941：Go CI #1088 / Runner Diagnostic #376 复核

- 当前审计基线：`main` HEAD `1116941120ca6b1db7ba62a0f5579f0b09283216`。Parser 测试文件 blob 为 `ded8de4795669a3f331d656aca5c2ac25c769f05`，Lexer 测试文件 blob 为 `40a31a6fdef7f885e776822bcf4f3039fe6b88d6`；测试仍分别集中在 `parser/parser_test.go` 与 `lexer/lexer_test.go`，没有新增分散测试文件。
- 最新 Go CI Run `50059119996`（#1088）Job `154325769506` failure，Jobs API 返回 `steps=null`、`logs_url=null`。同一提交的 Runner Diagnostic Run `50059120016`（#376）中 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个平台 jobs `154325780347`、`154325780924`、`154325781141`、`154325780784` 全部 failure，均无 steps / 可用日志。
- CI workflow 已包含全量 `go test ./...`、Lexer/Parser 独立 coverprofile、race、三组 fuzz 与 vet；Runner Diagnostic workflow 仅执行最小环境输出。两类 workflow 都未产生 step 记录，当前证据支持“Job 未进入步骤执行阶段”，但不足以判定平台侧具体根因。
- 本轮未运行 Go 测试、Race、Fuzz、Vet；没有生成 `lexer.cover` / `parser.cover`。Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。测试声明数与静态代码审查不能替代覆盖率数据。
- 因缺少真实 Go 执行环境，本轮不对 Parser 生产逻辑或测试断言作猜测性修改。下一步仍是先恢复可执行 Runner 或本地源码环境，再执行全量测试和独立 coverprofile，按逐函数报告在现有两个测试文件中定向补齐。

## 2026-12-17 — main 最新快照复核（Go CI #1085 / Runner Diagnostic #373）

- 本轮读取的 Parser 测试文件 blob：`ded8de4795669a3f331d656aca5c2ac25c769f05`；Lexer 测试文件 blob：`40a31a6fdef7f885e776822bcf4f3039fe6b88d6`。
- 静态扫描顶层测试声明：Parser `parser/parser_test.go` 共 130 个 Test/Fuzz 声明；Lexer `lexer/lexer_test.go` 共 172 个 Test/Fuzz 声明；两文件均未发现重复函数名。测试仍按模块集中在各自单一文件，没有增加测试文件。
- 最新 Go CI Run `50058886233`（#1085）Job `154324162653` 失败，GitHub Jobs API 未提供 steps（`steps=null`）。同提交 Runner Diagnostic Run `50058886284`（#373）四个平台 jobs（macOS `154324162696`、Windows `154324163054`、Ubuntu 22.04 `154324163092`、Ubuntu 24.04 `154324163378`）均失败；没有任何 step 执行记录。
- Diagnostic workflow 仅运行平台信息输出，不依赖 Go、checkout 或项目源码；四个平台均未产生 steps，进一步表明故障发生在 job/runner 执行前。但现有 API 证据仍不足以确定具体根因，不能断言是账户额度、GitHub 服务或仓库配置。
- 本轮未运行 Go 测试、Race、Fuzz、Vet；未生成 `lexer.cover` / `parser.cover`。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 本轮不提交猜测性的解析器代码或重复测试。有效下一步仍是获得可执行 Runner/本地源码环境，执行 `go test ./...` 和两个包的独立 coverprofile，再依据逐函数报告补测。测试文件继续保持模块内聚，不拆分。

## 2026-12-17 — Parser 静态复核与 Actions Runner 阻塞更新

- 当前 main HEAD：`2cd0a67ee7c1658ea4dd92d88fdd41b31f9340b0`。
- 再次检查 Parser/Lexer 源码及模块测试文件，确认测试仍集中于 `lexer/lexer_test.go`（171 个 Test/Fuzz 声明）和 `parser/parser_test.go`（115 个 Test/Fuzz 声明），没有拆分出零散测试文件。
- Parser 静态复核范围包括 token 流 EOF 约束、数组/过程/字典边界、非法和未知 token、原子 payload 类型、二进制对象类型与数组引用范围、递归路径/最大深度，以及 Parser 输入快照对循环图和 slice capacity 的隔离。该复核用于整理待测路径，不等价于覆盖率测量。
- 最新 Go CI Run `50044631009`（run #999）及 Runner Diagnostic Run `50044631003`（run #287）均失败。Go CI Job `154275358633`、Diagnostic Ubuntu/Windows Jobs `154275360118` / `154275359546` 均没有 steps；Go CI job 日志无法下载，两个 run 均没有 artifacts。工作流在步骤开始前终止。
- 当前证据不支持把失败归因于 Go 代码或测试断言；也没有任何证据证明测试通过。现有工具无法在本轮直接启动远程 runner 或在本地访问 GitHub 拉取仓库执行 Go 命令。
- 本轮未运行测试、race、fuzz、vet，也没有生成 coverprofile；不修改生产解析逻辑、不新增猜测性测试。100% 目标仍开放。后续必须先取得真实 Go 执行结果，再按覆盖报告定向补齐。

## 2026-12-17 — Go CI 复跑结果

- 对 Go CI Run `50045368251`（run #1000）发起失败任务重跑；重跑后该 Run 再次以 failure 结束。Job `154277894128` 仍未返回 steps 或可用日志。
- 对应 Runner Diagnostic Run `50045368182`（run #288）的 Ubuntu/Windows Jobs `154277894276` / `154277893645` 也均无 steps。当前仍是 Actions 执行环境未进入步骤，不能据此判定 Go 测试失败或通过。
- 本次复跑没有生成 Lexer/Parser coverprofile。继续保持不添加推测性测试；待可执行 runner 恢复后，先运行全量测试和独立覆盖率采集，再针对真实未覆盖语句修改现有模块测试文件。

## 2026-12-17 — 最新 main CI 与本地执行环境复核

- 文档更新提交触发了 Go CI Runs `50045809706`（#1001）、`50045819362`（#1002）、`50045827359`（#1003），三次均失败；对应 Runner Diagnostic Runs `50045809658`（#289）、`50045819463`（#290）、`50045827501`（#291）也均失败。
- 最新 Go CI Job `154279480240` 以及最新诊断 Ubuntu/Windows Jobs `154279481584` / `154279481841` 均没有 steps，日志 URL 为空，工作流仍未进入任何命令执行阶段。
- 尝试在当前本地环境克隆 `main` 后执行 `go test ./...`，但容器无法解析 `github.com`，克隆在网络 DNS 阶段失败；因此本地也没有取得测试结果。此失败不代表项目代码测试失败。
- 本轮没有 coverprofile，不更改解析器生产代码或猜测性测试。后续仍以可执行 CI/本地源码副本为前提，获取真实测试和覆盖率报告后定向补测。

## 2026-12-17 — 增加 Ubuntu 22.04 Runner 兼容性探测

- 为区分 Ubuntu 24.04 镜像问题与更广泛的 Actions runner 分配问题，在诊断工作流中增加 `ubuntu-22.04` smoke-test job，保留原有 Ubuntu 24.04 和 Windows 探测。
- 新诊断 Run `50046142410`（#295）中 Ubuntu 22.04 Job `154280564579`、Ubuntu 24.04 Job `154280564434`、Windows Job `154280564064` 全部在无 steps、无日志的状态下失败；Go CI Run `50046142848`（#1007）的 Job `154280566865` 同样无 steps。
- 更换 Ubuntu 镜像版本没有改变结果，证据进一步指向 Actions runner 分配/启动层，而不是项目脚本或 Go 版本。没有测试命令执行，也没有覆盖率产物。

## 2026-12-17 — Actions Job 日志端点复核

- 最新 Go CI Run `50046209162`（#1010）Job `154280792311` 仍无 steps、无日志 URL；Runner Diagnostic Run `50046209300`（#298）中 Ubuntu 24.04 Job `154280791862`、Ubuntu 22.04 Job `154280792390`、Windows Job `154280792451` 同样没有 steps。
- 进一步调用每个 Job 的 steps 与日志接口：steps 均为空数组，日志下载接口均返回 `BlobNotFound`；两个 workflow run 均无 artifacts。
- 这排除了“只是摘要接口未返回 steps”的可能：当前 GitHub Actions 任务没有可用执行日志或产物，无法取得测试结果。没有覆盖率数据，也不应修改解析器来响应基础设施故障。


## 2026-12-17 — Parser 覆盖率验证阻塞复核

- 基于 main 提交 `dd9c997d` 复核 Parser 解析主流程与 token payload 快照克隆逻辑；未发现可在缺少执行报告时负责任地标记为“未覆盖”的新分支，因此没有添加重复测试或未经验证的生产代码变更。
- 最新 Go CI / Runner Diagnostic jobs 均为 `runner_id=0`、无 steps；容器本地克隆也因无法解析 `github.com` 失败。Go 测试、race、fuzz、vet 与覆盖率采集均未执行。
- 详细证据与下一步门禁已追加到 `docs/PARSER_COVERAGE.md`。Lexer / Parser 语句覆盖率继续标记为**未测量**。
- 测试文件组织维持 Lexer / Parser 各自集中在现有测试文件，不新增零散测试文件。


## 2026-12-17 — 修复 Parser 测试重复函数声明

- 对现有 `parser/parser_test.go` 做完整函数声明名审计时，发现 `TestCloneTokenValuePreservesCyclicPayloadGraphs` 被声明了两次（原文件约第 2921 行和第 3560 行）。Go 不允许同一 package 出现同名顶层函数，这会导致 Parser 测试包编译失败；此前 Runner 在启动任何 step 前失败，因而 CI 没有暴露该源码级问题。
- 保留较早的综合测试名称，将后续带子测试的版本重命名为 `TestCloneTokenValuePreservesSelfReferentialPayloadGraphs`，保留两组测试的断言与覆盖场景，不删除测试内容。
- 修复提交：`4dd8fa1ff6f4d81ddf3bada007b48ca64141afa9`。测试仍集中在 `parser/parser_test.go`，没有新增测试文件。
- 本轮尚未取得 Go 编译/测试执行结果；必须等待新提交的 Go CI 真正进入 steps，确认重复声明修复后再采集 Parser/Lexer coverprofile。语句覆盖率仍未测量。


## 2026-12-17 — CI 重试与前端静态复核

- 复核 main 当前 HEAD `e69a381f6dc3e6a4060e0d6e93fe63179b21e54d`：Parser 与 Lexer 的实现文件及集中测试文件均已重新读取；Parser 130 个、Lexer 171 个 Test/Fuzz 顶层声明无重名。
- 检查 `.github/workflows/ci.yml`：现有流水线已包含全量 `go test ./...`、Lexer/Parser 独立 coverprofile、`go tool cover -func`、race、三组 fuzz 与 `go vet`。当前主要障碍不是缺少覆盖率采集步骤，而是 Actions job 无法启动。
- 对 Go CI Run #1063（50053439352）与 Runner Diagnostic Run #351（50053439645）执行失败 job 重试。重试后两者仍失败；Go CI job 未提供步骤明细，步骤列表为空，job 日志下载接口返回 BlobNotFound；四个平台诊断 job 同样失败。没有证据表明 checkout、gofmt、Go 测试或覆盖率命令已经运行。
- 本轮没有改动 Parser/Lexer 生产逻辑，也没有盲目堆叠测试。没有可执行 Go 环境，无法证明新增测试有效；覆盖率继续标记为未测量，不能宣称 100%。
- 下一步需要恢复 Actions Runner 的可用性，或在具备 Go 1.22+ 的本地/替代 CI 环境执行现有 workflow 命令；一旦有 coverprofile，再按函数逐项补足真实缺口。


## 2026-12-17 — Go CI #1072 / Runner Diagnostic #360 与静态清单复核

- 当前源码基线仍为 `main` HEAD `45f864e174c98cf87cf7ca9692875ab66284b309`；本轮读取并静态检查 Lexer、Parser、Binary Token/BOS 解码实现、集中测试文件、语法矩阵和 CI workflow。
- 最新 Go CI Run `50054258362`（#1072）Job `154308276579` failure，未返回 steps / logs_url。Runner Diagnostic Run `50054258384`（#360）的 Ubuntu 24.04、Ubuntu 22.04、Windows、macOS 四个 Job `154308276255` / `154308276823` / `154308276065` / `154308276639` 全部 failure，同样无 steps / logs_url。
- 静态函数声明计数应以当前文件内容为准：Lexer `lexer/lexer_test.go` 171 个，Parser `parser/parser_test.go` 130 个顶层 Test/Fuzz 声明；均无重复名称。早期本日志中 Parser 115 的计数属于较早文件快照，不应与当前计数混用。
- 当前 Parser/Lexer 的测试仍分别集中于两个模块测试文件；没有新增碎片测试文件。源码静态检查未提供可替代 Go 编译/测试的证据。
- 继续检查 `.github/workflows/ci.yml`，已有 gofmt、`go test ./...`、Lexer/Parser 独立 coverprofile、`go tool cover -func`、race、三组 fuzz 与 vet 步骤，无需再堆叠重复 CI 步骤。
- 本轮未修改生产解析代码，也未新增未经运行验证的测试。测试、race、fuzz、vet 均未实际执行；无 coverage artifact / coverprofile，100% 解析覆盖目标仍未验收。


## 2026-12-17 — CI #1075 / Runner Diagnostic #363 深入复核

- 当前审计基线：`main` HEAD `d64e6b81aa3d81f312fc85b4a372fc0020be0b87`。
- Go CI Run `50054498062`（#1075）与 Runner Diagnostic Run `50054497997`（#363）均在约 4 秒/9 秒内结束为 failure。Go CI Job `154309091421`、诊断 Job `154309091710` / `154309092039` / `154309092343` / `154309092361` 均无 steps 与 logs_url。
- 对五个 Job 分别调用日志下载接口，全部返回 `404 BlobNotFound`。因此目前只能确认 Actions 未提供可审计的步骤/日志，不能从现有信息判断根因属于 GitHub runner 分配、仓库策略、配额还是其他平台侧原因。
- 复核 `.github/workflows/ci.yml` 与 `.github/workflows/runner-diagnostic.yml`：主 CI 已包含 `go test ./...`、Lexer/Parser 独立 coverprofile、race、fuzz 和 vet；诊断 workflow 已配置 Ubuntu 22.04/24.04、Windows、macOS 的最小 smoke step。继续增加相同命令不能解决当前“步骤未产生”的证据缺口。
- 尝试在当前执行容器直接访问 GitHub 远端以建立本地测试副本，DNS 解析失败（`Could not resolve host: github.com`），无法在本环境执行 Go 测试。
- 本轮完成 Lexer、Parser、BOS 解码代码和集中测试文件的静态复核；未发现足以安全修改生产解析逻辑的已证实缺陷，因此没有为制造提交而修改代码。
- 未实际运行 `go test`、cover、race、fuzz 或 vet；没有 coverage profile。解析覆盖率目标仍未验收，静态测试声明数不等于语句/分支覆盖率。


## 2026-12-17 — 重跑 Go CI #1078 与 Runner Diagnostic #366

- 在不修改源码、以当前 `main` HEAD `79d8a148b9b1e0e01d604e044e7f30511775d489` 为基线的情况下，对 Go CI Run `50054849543` 和 Runner Diagnostic Run `50054849655` 的失败 jobs 发起一次 GitHub Actions rerun（attempt 2）。GitHub API 接受了两次重跑请求。
- Go CI attempt 2 再次失败，Job `154310679674` 的 `runner_id=0`、`runner_name` 为空、`steps=[]`。
- Runner Diagnostic attempt 2 四个平台 jobs `154310695997`、`154310696345`、`154310696606`、`154310697148` 均再次失败，全部 `runner_id=0`、runner 名称为空、`steps=[]`。该结果进一步确认失败发生在任何 workflow step 执行之前；仍不能仅凭这些元数据断言平台侧具体根因。
- 未取得 Go 测试步骤日志或 coverage artifact；本轮没有实际执行 `go test`、cover、race、fuzz 或 vet。没有源码修改，不报告测试通过或解析覆盖率达标。


## 2026-12-17 — main HEAD 61d8e6f：解析分支复核与 CI 重试

- 审计基线：`main` HEAD `61d8e6f1131d9df43a56eac783987289b8e1cffa`。测试仍集中在 `lexer/lexer_test.go`（172 个 Test/Fuzz 声明）与 `parser/parser_test.go`（130 个 Test/Fuzz 声明）；未新增测试文件。
- 复核 Parser 主流程与边界测试：EOF 缺失/尾随 token、未知 Kind、数组/过程/字典入口与闭合、深度限制、homogeneous number array 的 payload/元素类型、原子 payload、BOS 对象类型/引用边界和递归路径均能在现有集中测试文件中找到对应测试。该结论是静态映射，不等于语句覆盖率。
- 对 Go CI Run `50063762557`（#1109）与 Runner Diagnostic Run `50063763221`（#397）执行失败任务重跑（attempt 2）。Go CI job `154342897478` 仍为 failure 且 `steps=null`；四个平台诊断 jobs `154342916255`、`154342916708`、`154342916821`、`154342916830` 同样 failure 且 `steps=null`。
- 重跑没有提供 checkout、Go 测试、coverprofile、race、fuzz 或 vet 的执行证据；本地环境仍无法通过 DNS 获取 GitHub 源码。因此本轮不修改生产解析逻辑、不虚构测试结果，也不将 CI failure 归因于代码断言。
- Lexer/Parser 语句覆盖率继续标记为**未测量**，100% 目标未验收。下一步必须先获得真实 Go 执行环境和两个包的独立 coverprofile，再按逐函数缺口补测现有测试文件。


## 2026-12-17 — Lexer opaque advance 防御分支补测

- 在现有 lexer/lexer_test.go 中追加 TestAdvanceOpaqueRejectsInvalidAdvanceState，覆盖 advanceOpaque 的 nil receiver、非正推进量、负 offset、offset 位于输入末尾及越过末尾等提前返回路径，并断言 Lexer 位置状态保持不变。
- 测试仍按模块集中，没有新增测试文件；生产解析逻辑未改动。
- 测试提交：1164919；覆盖率审计文档提交：59947ae。
- 当前仍未获得真实 Go 测试执行和 coverprofile。最新 CI 的 job 元数据显示 runner_id=0 且 steps 为空；不能将 workflow failure 解释为测试断言失败，也不能宣称测试通过。Lexer/Parser 语句覆盖率仍未测量，100% 目标未验收。


## 2026-12-17 — Parser composite helper 前置条件补测

- 在既有 parser/parser_test.go 中增加 TestParseCompositePreconditionErrors，覆盖 parseComposite 的 nil receiver、空 token 流、非法 NodeKind、错误 closing token、错误 opening token、最大深度拒绝路径。
- 增加 TestParseDictionaryPreconditionErrors，覆盖 parseDictionary 的 nil receiver、空 token 流、错误 opening token、最大深度拒绝路径，并检查拒绝时 depth 不被意外改变。
- 测试仍集中在 Parser 模块原有测试文件；未增加测试文件，未改动生产解析代码。
- 提交：2264e06。测试尚未执行；当前 Actions Runner 分配阻塞仍未解决，故不能报告编译/通过或覆盖率数值。


## 2026-12-17 — Parser precondition 补测与 Actions 复核

- 最新 main HEAD：`264660d78cf10d0335abcaa12a117146c667f871`。Parser 测试文件增加两个集中测试：TestParseCompositePreconditionErrors（6 类入口/状态）与 TestParseDictionaryPreconditionErrors（4 类入口/状态），测试文件仍为 parser/parser_test.go。
- Lexer / Parser 顶层 Test/Fuzz 声明数静态统计为 173 / 132；当前测试文件路径仍仅有 lexer/lexer_test.go 与 parser/parser_test.go。声明数不是测试执行数或覆盖率。
- 最新 Go CI Run `50068392655` 与 Runner Diagnostic Run `50068392541` 均 completed/failure。Go CI Job `154357096733` 的 `runner_id=0`、`steps=[]`；Diagnostic 四平台 jobs 同样 `runner_id=0`、`steps=[]`。这表示未进入工作流步骤，不能据此认定测试代码失败或通过。
- 未取得可运行 Go runner，未执行 go test、gofmt、race、fuzz、vet；没有 coverprofile。Lexer/Parser 语句覆盖率仍为未测量，100% 目标未验收。
- 下一步优先解决 Actions Runner 启动阻塞；恢复后先运行 gofmt 与 go test ./...，再采集两个包独立 coverprofile，依据真实未覆盖语句继续补测。


## 2026-12-17 — Parser composite precondition tests finalized

- 当前 main HEAD：`db6f1c6539e864fcf074d78fa4a0ab526fc93353`。Parser 测试文件新增 `TestParseCompositePreconditionErrors` 与 `TestParseDictionaryPreconditionErrors`，并整理新增代码格式；Parser 测试仍集中在 `parser/parser_test.go`。
- 静态审计：Lexer 173 个、Parser 132 个顶层 Test/Fuzz 声明，均无重复函数名；测试文件总数仍为两个：`lexer/lexer_test.go`、`parser/parser_test.go`。
- 对最新 HEAD 触发的 Go CI Run `50068566846`，Job `154357706199` failure、`runner_id=0`、`steps=[]`；Runner Diagnostic Run `50068567143` 的 Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 Job（`154357705116`、`154357705630`、`154357705632`、`154357705777`）也全部 `runner_id=0`、`steps=[]`。Go 命令没有执行。
- 当前无可用 Go 执行结果和 coverprofile；本轮新增测试未验证编译/通过。Lexer/Parser 语句覆盖率仍为未测量，100% 目标未验收。


## 2026-12-17 — Binary array reference 边界补测

- 在既有 `parser/parser_test.go` 增加 `TestBinaryObjectNodeRejectsInvalidArrayReferenceRanges`，覆盖二进制数组引用的负 offset、负 length、offset 超出对象表、length 超出对象表四类非法范围，并校验错误位置。
- 新增测试随后整理格式，未新增测试文件、未修改生产解析代码。
- 代码提交：`609fd02`；格式整理提交：`4c596c4`。
- 本轮尚未取得 Go runner 执行结果，因此新增测试未宣称通过；语句覆盖率仍未测量。


## 2026-12-17 — Binary object executable attribute matrix

- 在 `parser/parser_test.go` 增加 `TestBinaryObjectNodeExecutableAttributeMatrix`，覆盖二进制对象类型 0/1/2/3/4/5/6/10 的 Executable 属性语义，以及 Type 3 编码系统名称 Literal 位优先规则、Type 6 忽略 Executable 位的规则。
- 每个用例同时校验 AST atom 类型、Token.Kind、源位置和原始 Value 保留情况。
- 代码提交：`86ecec4`；格式整理提交：`b6221d9`。测试文件仍按 Parser 模块集中，未新增文件、未改生产代码。
- 本轮尚未取得可执行 Go runner；新增测试未获得实际编译或执行结果，覆盖率仍未测量。


## 2026-12-17 — Latest CI verification after executable matrix

- 最新 main HEAD：`6a7e7ac28a185a1c246af045081347014eb65809`。静态统计 Lexer 173、Parser 134 个顶层 Test/Fuzz 声明，均无重名；仓库仍只有 `lexer/lexer_test.go` 与 `parser/parser_test.go` 两个测试文件。
- 最新 Go CI Run `50069108355` Job `154359596840` 已结束为 failure，但 `runner_id=0`、`steps=[]`；Runner Diagnostic Run `50069108331` 的已完成平台 jobs 同样没有 runner/steps（其中 Ubuntu 22.04 job 当时仍未分配 runner）。这仍是执行环境启动前失败，不是 Go 测试结果。
- 本轮没有 `go test` 执行记录、race/fuzz/vet 结果或有效 coverprofile；不能判定新增测试编译通过，解析语句覆盖率仍未测量。


## 2026-12-17 — String-backed atom payload validation

- 在现有 `parser/parser_test.go` 扩展 `validateAtomPayload` 专项验证：Name、LiteralName、ImmediatelyEvaluatedName、String 四类字符串载荷分别拒绝 nil、整数、字节切片和布尔值；同时确认四类均接受空字符串。
- 新增 `TestValidateAtomPayloadRejectsEveryStringBackedKind` 与 `TestValidateAtomPayloadAcceptsEmptyStringValues`，不改生产代码，不新增测试文件。
- 提交：`a1a6bc7`；格式整理：`3722139`。测试未能在本环境实际执行，不能据此宣称编译或测试通过；语句覆盖率仍未测量。


## 2026-12-17 — Composite parser depth restoration

- 在 `parser/parser_test.go` 新增 `TestCompositeDepthIsRestoredAfterEveryExit`，覆盖 Array 与 Dictionary 两种复合解析器在成功、子节点解析失败、输入未闭合三类退出路径后，均恢复调用前的 `Parser.depth`。
- 该测试直接验证 `parseComposite` / `parseDictionary` 的 defer 清理行为，不改生产代码；仍复用 Parser 单一测试文件。
- 提交：`f3ca840`（初始测试）、`04a472e`（修正子节点失败场景）、`e67bc46`（格式整理）。测试尚未实际执行，覆盖率未测量。


## 2026-12-17 — Verification snapshot

- 最新 main HEAD：`8abd3810fb8f2e3f80327e38441a02facdaaff90`。Lexer 173、Parser 137 个顶层 Test/Fuzz 声明，未发现重名；测试文件仍仅 `lexer/lexer_test.go`、`parser/parser_test.go`。
- Go CI Run `50069664656` 的 test job 以 failure 结束，但 `runner_id=0`、`steps=[]`；Runner smoke test Run `50069664896` 的已完成平台 jobs 也未分配 runner、没有步骤。失败发生在执行环境启动前。
- 本轮新增测试未实际编译或执行；未生成 coverprofile，100% 语句覆盖率目标仍未验收。


## 2026-12-17 — Negative parser cursor guard

- 审计 `Parser.current()` 时发现仅判断 `pos >= len(tokens)`，若内部游标意外为负数会发生切片越界 panic。现增加 `pos < 0` 防护，非法游标返回零值 Token 与 `false`；`endPosition()` 在该边界下回退到最后一个 Token 的 End 位置。
- 在既有 `parser/parser_test.go` 新增 `TestParserInternalBoundaryHelpersRejectNegativeCursor`，覆盖非法游标读取与错误位置回退。未新增测试文件。
- 生产代码提交：`20aab13`；测试提交：`3429ccb`；格式整理：`d1e04a9`。本轮测试未能在 Go runner 上实际执行，覆盖率仍未测量。


## 2026-12-17 — Latest CI runner check

- 最新 main HEAD：`36944d222cfb84ee015f62eddb6b9a3b6c450ba0`。静态统计 Lexer 173、Parser 138 个顶层 Test/Fuzz 声明，未发现重名；测试文件仍只有 lexer 与 parser 各一个。
- Go CI Run `50069946754` 的 test job 已完成失败，`runner_id=0`、`steps=[]`。Runner smoke Run `50069946852` 的四个平台 job 也全部以 `runner_id=0`、`steps=[]` 结束，未执行测试步骤。
- 未运行 go test、race、fuzz、vet，未生成有效 coverage profile；语句覆盖率未测量，100%目标未验收。


## 2026-12-17 — Array payload cursor atomicity

- 修复 `parseObject` 对 `BinaryObjectSequence` 与 `HomogeneousNumberArray` 的游标提交时机：先完成载荷类型、元素和子对象验证及 AST 构造，全部成功后才推进 `p.pos`。此前这两类路径在载荷非法或子对象解码失败时会提前消费 Token，与普通 Atom 的失败行为不一致。
- 在 `parser/parser_test.go` 新增失败时游标不变、成功时游标恰好前进一位的两组表驱动测试，覆盖二进制序列错误载荷类型、错误子对象、同质数组错误载荷类型和非法元素，以及两类合法载荷。
- 生产代码提交：`d9871b5`；测试提交：`5ddff5e`；格式整理：`d0e001a`。尚未在 Go runner 上执行测试，覆盖率未测量。


## 2026-12-17 — Post-change CI allocation check

- 最新 main HEAD（本次检查前）：`11a92ef42675a032c61d601fd1f79df93f6db4dd`。静态声明统计 Lexer 173、Parser 140，无重名；测试文件仍为 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 对应 Go CI Run `50070307989` 的 test job 已失败，`runner_id=0`、`steps=0`。Runner smoke Run `50070308059` 中三个已结束平台 job 同样 `runner_id=0`、`steps=0`，Ubuntu 22 runner job 尚未分配。不能视为 Go 测试执行结果。
- 本轮改动尚未实际执行 `go test ./...`、race、fuzz、vet；无 coverage profile，100%语句覆盖率仍未验收。


## 2026-12-17 — Composite parse failure rollback

- 审计发现 `parseComposite` 与 `parseDictionary` 在解析子节点失败、遇到不匹配结束符或输入未闭合时，会留下已消费的开头和部分子节点 Token。改为事务式游标语义：解析成功提交完整游标；任何错误均恢复到复合对象起始 Token，同时仍通过 defer 恢复嵌套深度。
- 在现有 `parser/parser_test.go` 增加 `TestCompositeParsersRollbackCursorOnFailure`，覆盖 Array/Dictionary 的非法子节点、不匹配结束符、EOF 未闭合；增加 `TestCompositeParsersCommitCursorOnSuccess` 验证成功路径完整消费。
- 生产代码提交：`8157a62`；测试提交：`e923b33`；格式整理：`0769a99`。尚未在 Go runner 上执行测试，覆盖率未测量。


## 2026-12-17 — CI allocation verification

- 最新 main HEAD：`13fad3f4420d19515ab3c823abaa4884584c1622`。静态 Test/Fuzz 声明统计：Lexer 173、Parser 142，无重名；测试文件仍仅 `lexer/lexer_test.go` 和 `parser/parser_test.go`。
- 对应 Go CI Run `50070657252` 的 test job 已结束失败，`runner_id=0`、`steps=0`。Runner smoke Run `50070657119` 的 macOS、Windows、Ubuntu jobs 已同样以 `runner_id=0`、`steps=0` 结束，Ubuntu 22 job 仍排队且未分配。以上均不是测试失败报告，而是 Runner 未启动。
- 本轮没有实际运行 `go test ./...`、race、fuzz、vet；没有 coverage profile，100%语句覆盖率尚未验收。


## 2026-12-17 — Nested composite rollback propagation

- 在已有 Array/Dictionary 游标回滚测试基础上，增加嵌套错误传播验证：Array 内嵌 Array、Array 内嵌 Dictionary、Dictionary 内嵌 Array、Dictionary 内嵌 Dictionary。子结构失败时，所有外层解析器均回滚到最外层起始 Token，且 `depth` 恢复为 0。
- 测试集中追加到 `parser/parser_test.go`，未创建新测试文件。测试提交：`068f1d5`；格式整理：`493fc58`。尚未在 Go runner 上执行测试，覆盖率未测量。


## 2026-12-17 — Retry of Go CI and runner allocation evidence

- 在 main HEAD `11ca90fc1e4fd67c943f12ee9987668b4bbe5bea` 上重试 Go CI Run `50072796300`。attempt 2 的 Job `154374236389` 很快结束失败，Jobs API 未返回 runner、steps 或日志 URL；尝试下载日志得到 `BlobNotFound`。因此没有证据显示 Go 命令实际启动。
- 同提交 Runner Diagnostic Run `50072796364` 的 macOS、Ubuntu 22.04、Ubuntu 24.04、Windows jobs 全部失败且 `runner_id=0`、`steps=[]`。该现象不是测试用例失败，无法据此判定代码是否可编译或测试是否通过。
- 本轮仍未运行 `go test ./...`、race、fuzz、vet，也未生成 Lexer/Parser coverage profile；100% 语句覆盖率保持未测量、未验收状态。测试仍按模块集中在 `lexer/lexer_test.go` 和 `parser/parser_test.go`，未新增测试文件。


## 2026-12-17 — Latest push-triggered CI allocation failure

- 上一轮文档提交触发 Go CI Run `50073504467`（run #1208），Job `154374942293` 已结束 failure；Jobs API 未提供 runner、steps 或 logs_url。该结果仍不能证明 Go 编译或测试命令运行过。
- 同提交 Runner Diagnostic Run `50073504377` 中 Ubuntu 与 Windows smoke jobs 已失败且无可用步骤信息，macOS 与 Ubuntu 22.04 jobs 当时仍排队。当前证据继续指向 Actions 执行环境未正常启动，但无法仅凭 API 响应确定根因。
- 不以 Runner 分配失败替代代码验证，也不盲目新增测试。Lexer/Parser 测试仍集中在各自单一测试文件；本轮没有生产代码变更、没有执行 `go test` / race / fuzz / vet，也没有有效 coverprofile。两模块语句覆盖率仍为未测量，100% 目标未验收。

## 2026-12-17 — Latest main coverage verification (ae9b542)

- 核验最新 `main` HEAD `ae9b542aef38c3ae886b8b772f1bca6b59cf3e76`：专用 Parser/Lexer Coverage Run `50074186091`（attempt 2）与 Go CI Run `50074186449`（attempt 2）均失败；Jobs API 均显示 `runner_id=0`、空 runner 名称、`steps=[]`。Runner Diagnostic Run `50074186196` 的四个平台 smoke jobs 也全部未分配 runner、没有 steps。
- 失败发生在工作流命令执行前，不能声称 Go 编译、测试、race、fuzz、vet 或覆盖率采集已执行。未生成有效 coverprofile。
- 本轮继续遵守“测试按模块集中”的约束，不新增测试文件。由于缺少真实覆盖率报告，不做猜测性测试扩充或生产代码变更；下一步必须先恢复可执行 Runner，再按 Lexer/Parser 逐函数覆盖报告定向补齐。
- Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。

## 2026-12-17 — Rechecked GitHub Actions runner startup

Retried failed jobs for Go CI (`50075073352`, attempt 2) and Runner Diagnostic (`50075072969`, attempt 2). Both completed as failures. The Go CI job (`154381297062`) and the four diagnostic jobs (`154381320513`, `154381321011`, `154381321032`, `154381321386`) returned empty step lists. No Go command was executed according to the available job metadata. Local clone/testing was also unavailable in this environment because DNS resolution for `github.com` failed. No test or coverage claims are made; no speculative source/test changes were committed. The next valid coverage step still requires a runner or local checkout capable of producing real `go test -coverprofile` output.


## 2026-12-17 — Actions check-run metadata audit

- Audited Go CI run 50075471988 and Runner Diagnostic run 50075471987 for main HEAD 9dd1b63fa03a3beaad47276da53ccb15ba0e5c7c. Go CI started at 14:26:08Z and completed at 14:26:11Z; the four diagnostic jobs completed within roughly 2–7 seconds.
- Commit check-runs metadata confirms all five jobs concluded failure, each with 1–2 annotations. The Jobs API still exposes no steps and no assigned runner (runner_id=0 or absent); fetching job logs returns BlobNotFound. Annotation bodies are not readable through the available connector. This supports a failure before test-step execution, but does not establish the underlying account, policy, or GitHub service cause.
- Repository metadata confirms the repository is private, main is the default branch, and the Go CI workflow is active. The Actions permissions endpoint is unavailable through the current connection, so billing/quota and repository/organization policy cannot be verified here.
- No Go tests or coverage commands were executed in this turn; no coverage profile exists. Lexer/Parser coverage remains unmeasured and the 100% goal remains unverified. No speculative parser or test changes were made; tests remain consolidated by module.


## 2026-12-17 — Rechecked latest CI and workflow configuration

- The documentation commits produced main HEAD `87a0415417363bc59672ce47f9ede7f2b3911e5d`. Go CI run `50075893716` and Runner Diagnostic run `50075893792` both completed as failures within seconds; the Go test job and all four hosted-runner smoke jobs expose no usable step records. Job-log retrieval for the preceding run also returned `BlobNotFound`.
- Re-read `.github/workflows/ci.yml`, `.github/workflows/runner-diagnostic.yml`, `.github/workflows/parser-lexer-coverage.yml`, and `go.mod`. All three workflows are active and define steps; runner labels are standard GitHub-hosted labels; CI Go version 1.22 matches the module declaration. No evidence-backed workflow syntax or runner-label defect was found, so no speculative CI or parser changes were made.
- No Go test, race, fuzz, vet, or coverage command ran in this turn. No coverage profile exists; Lexer/Parser statement coverage remains unmeasured and the 100% target remains unverified. Tests remain consolidated by module.


## 2026-12-17 — Retried failed Actions jobs

- Invoked GitHub's re-run-failed-jobs operation for Go CI run `50076141970` and Runner Diagnostic run `50076142082`; both requests were accepted.
- Go CI attempt 2 failed again within seconds, with job `154384738895` exposing no steps. In diagnostic attempt 2, Ubuntu 22.04, Ubuntu 24.04, and Windows smoke jobs failed again with no steps; macOS remained queued at the last poll. No runner assignment or test-step execution was observed.
- The retry did not restore execution. No Go tests or coverage profiles were produced; Lexer/Parser coverage remains unmeasured and the 100% target remains unverified. No speculative parser/test changes were made.


## 2026-12-17 — Latest CI jobs fail before steps; diagnostic evidence unavailable

- Latest documentation HEAD `7befdb40776a40ac7a8091568b2ef279763f7649` triggered Go CI run `50076402419` and Runner Diagnostic run `50076402458`.
- Go CI job `154385158630` failed with no steps. Diagnostic Ubuntu 22.04 (`154385159731`), Ubuntu 24.04 (`154385160635`), and Windows (`154385160710`) jobs also failed with no steps; macOS (`154385160500`) was still queued at the last poll.
- Further retrieval of prior retry jobs returned empty step arrays and Azure `BlobNotFound` for logs. The connected GitHub tools cannot read repository Actions administration settings or account/organization billing usage, so the root cause remains unconfirmed.
- Requested admin-side verification: repository Settings → Actions → General (Actions enablement and runner policy) and account/organization Billing → Usage (Actions minutes/limits/payment status). No Go tests or coverage profiles were produced; parser/lexer coverage remains unmeasured. No speculative source changes.


## 2026-12-17 — Encoded-name parser test contract correction

- Static cross-check of `parseObject` and `validateAtomPayload` found an inconsistent Parser test: `TestParseAtomKindsAndExecutionAttributes` treated a raw `uint32` as a valid `EncodedName` payload, while the production contract correctly requires `lexer.EncodedSystemName`.
- Corrected the existing consolidated `parser/parser_test.go` matrix by removing the invalid success case and adding the `uint32` value to `TestParseRejectsMalformedEncodedNamePayload`. No production behavior was weakened and no test file was added.
- Commit: `c5d9509901fe6804d1f88afa5b595570463a036a`.
- Validation limitation: GitHub Actions Go CI run `50081738793` (job `154404052650`) and Runner Diagnostic run `50081738770` (jobs including `154404052266`) both exposed empty step lists; job-log retrieval returned no usable logs. This correction is statically consistent with the parser payload validator but has **not** been compiled or executed in this environment.
- Lexer/Parser statement coverage remains **unmeasured**; the 100% parser target is not yet accepted. Continue with the same two consolidated module test files and use real `go test -coverprofile` output once execution is available.


## 2026-12-17 — Parser test correction verification status

- Follow-up formatting commit: `739f7754cbff84a0034d12346f3ddd55956c4099`; the atom-kind matrix now contains only valid `EncodedSystemName` payloads, while the malformed-payload table rejects `uint32`.
- The correction commit triggered Parser and Lexer Coverage run `50082700078` (#15), Go CI run `50082700175` (#1247), and Runner Diagnostic run `50082699966` (#535). The coverage job `154407470461`, Go CI job `154407470802`, and completed Ubuntu/Windows/Ubuntu-22 diagnostic jobs all returned empty step lists; no test command or coverage command is evidenced. macOS remained queued at the last inspection.
- This means the change has not been compiled or executed. No coverage artifact/profile was produced. Do not infer a source/test failure or success from these run conclusions alone.
- Current test files remain consolidated: `lexer/lexer_test.go` and `parser/parser_test.go`. Parser statement coverage remains **unmeasured** and the 100% acceptance target remains open.


## 2026-12-17 — Coverage runner recheck

- Audited main HEAD `131b7dc67544c9299078ba5fb985208b2c8787c5`: Go CI run `50082907334` (#1251) has no executable job steps; Runner Diagnostic run `50082908204` again fails before steps on Ubuntu 22.04, Ubuntu 24.04, and Windows, with macOS still queued.
- The latest Go CI job has an empty step list and no downloadable log; the workflow run has no artifacts. This does not establish a Go test failure or success because test execution is not evidenced.
- Local checkout was also unavailable because this environment could not resolve `github.com`. No Go tests or coverage commands were run in this session.
- No speculative test additions or parser/lexer source edits were made. Module tests remain grouped in `parser/parser_test.go` and `lexer/lexer_test.go`; Parser/Lexer statement coverage is still unmeasured pending an executable runner.


## 2026-12-17 — Parser nil-receiver regression test and CI evidence

- Added `TestParseNilReceiverReturnsSyntaxError` to the existing `parser/parser_test.go`; it exercises the public nil-receiver guard and checks the returned Program, error type, message, and position. Commit `f1c19b0`; formatting-only follow-up `3a9772b`.
- Audited the resulting Go CI run `50093235220`, coverage run `50093235087`, and runner diagnostic run `50093235199`. All completed jobs checked so far failed before exposing any steps; the Go and coverage jobs have no job logs or coverage artifacts. Runner smoke jobs show the same no-step failure pattern.
- No `go test`, race, fuzz, vet, or coverage command execution is evidenced. Do not classify the workflow failure as a Go test assertion failure or as a passing run. Lexer/Parser coverage remains unmeasured and the 100% target remains open.
- Tests remain grouped in the two existing module test files. Further speculative test additions are deferred until a runner or local Go environment can produce actual test and coverprofile output.


## 2026-12-17 — CI runner recheck after Parser nil-receiver test

- Rechecked `main` HEAD `cf36feb`. Go CI run `50093647970` and Runner Diagnostic run `50093647876` were triggered by the documentation update. The Go CI test job and completed Ubuntu/Windows smoke jobs failed without step records; macOS was still queued at inspection time.
- Job-log retrieval returned `BlobNotFound`; the Go CI run had no artifacts. No test, coverage, race, fuzz, or vet command execution can be confirmed.
- Kept the source and consolidated module tests unchanged rather than adding speculative cases. Parser/Lexer coverage remains unmeasured; 100% is still an acceptance target, not a reported result.


## 2026-12-18 — main HEAD 3e2348f：解析覆盖率与执行环境复核

- 本轮基线为 `main` HEAD `3e2348f02fbc13055b1042630761971433d2dc6a`。仓库树确认 Parser 测试仍集中于 `parser/parser_test.go`，Lexer 测试仍集中于 `lexer/lexer_test.go`；没有创建新的零散测试文件。
- 静态复核 Parser 生产入口及集中测试清单，覆盖普通原子、复合结构、字典、EOF/游离 token、深度限制、BOS 对象与数组引用图、原子 payload 校验、游标回滚、输入快照克隆及并发缓存等路径。该检查仅是静态映射，不代表所有分支已执行，也不能替代语句覆盖率。
- 最新 Go CI Run `50093848237`（run #1264，attempt 6）对应 Job `154459104962` 于约 3 秒内结束为 failure；Jobs API 明确返回 `runner_id=0`、空 runner 名称、`steps=[]`。因此没有 checkout、Go setup、`go test`、coverprofile、race、fuzz 或 vet 的执行记录。该结果不能归因为解析代码/测试失败，也不能视为测试通过。
- 本轮再次尝试在执行容器中克隆 `main`，但 DNS 无法解析 `github.com`，本地源码执行路径同样不可用。当前连接未提供可执行的 Go 环境或有效 Actions Runner。
- 没有生成 `lexer.cover` / `parser.cover`；Lexer 与 Parser 语句覆盖率继续标记为**未测量**，语言解析 100% 覆盖率目标仍未验收。本轮不在没有运行反馈时添加猜测性测试或修改解析生产代码。
- 后续门禁：先恢复 GitHub Actions Runner 或源码可达的 Go 环境，执行 `go test ./...`，分别生成 Lexer/Parser coverprofile，并以 `go tool cover -func` 的未覆盖语句为依据，在现有两个模块测试文件内集中补测。


## 2026-12-18 — Go CI 第 2 次尝试仍未启动 Runner

- 对 Go CI Run `50097658427`（main HEAD `6b850d9ae4de4646780d41f9e8d5dce34ddb145a`）执行失败任务重跑，GitHub 接受请求。Attempt 2 的 Job `154460892411` 随后仍以 failure 结束，Jobs API 返回 `steps=null`、`logs_url=null`，没有 Runner/测试步骤执行证据。
- 本次重跑未能提供 Go 测试或覆盖率数据。Parser/Lexer 语句覆盖率仍为**未测量**，100% 目标仍未验收。
- 未修改解析器生产代码或增加测试文件；模块测试继续集中在 `parser/parser_test.go` 与 `lexer/lexer_test.go`。在获得可执行环境前，避免以静态推测代替真实覆盖率驱动开发。


## 2026-12-18 — Main CI runner allocation recheck

- Audited main HEAD `07bb35b5c420c011ffa00229961f9471a61e2a81`. Go CI run `50097848650` (run #1268, attempt 2) failed; its job `154462603411` exposed no steps, its log download returned `BlobNotFound`, and the run had no artifacts.
- The same-commit Runner Diagnostic run `50097848635` was still queued at audit time. This is not evidence of a successful runner allocation.
- The dedicated parser/lexer coverage workflow still defines full-suite tests, package-specific coverprofiles, and a strict 100% statement-coverage gate. The current documentation-only HEAD did not trigger its source-path push filter.
- No source or test changes were made without executable feedback. Lexer and Parser coverage remain unmeasured; do not infer coverage from static test counts. Keep tests consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`.


## 2026-12-18 — Rechecked latest main CI startup (5d467c8)

- Current main HEAD: `5d467c8ffd0d180e7963ee5782c87cdaba323b2e`. Its push-triggered Go CI run `50101797943` (#1285) failed; test job `154476941122` returned `steps=null` and `logs_url=null`, and the run produced no artifacts.
- No checkout, Go setup, `go test`, or coverage command execution is evidenced. This is a pre-step job/runner failure, not a demonstrated parser test failure and not a passing test result.
- The same-commit Runner Diagnostic run `50101797685` (#573) was still queued at inspection time; runner recovery is therefore unresolved.
- Tests remain consolidated in `parser/parser_test.go` and `lexer/lexer_test.go`; no extra test files were added. Lexer/Parser statement coverage remains **unmeasured**, and the 100% target remains unverified.
- Next valid development step is to restore a working runner or local Go checkout, run the full suite, collect both package coverprofiles, and add focused cases only for statements reported uncovered by `go tool cover -func`.


## 2026-12-18 — CI 重跑与本地 Go 环境双路径排查

- 审计基线仍为 `main` HEAD `25955c60dbce06726c647b8720cecaa052333a6f`。对 Go CI Run `50101797943` 的失败 Job 发起重跑后，新 Go CI Run `50103931475`（run #1287）仍以 failure 结束；Job `154482604544` 没有步骤记录，日志下载返回 Azure `BlobNotFound`。
- 同提交 Runner Diagnostic Run `50103931491`（run #575）中，Ubuntu 22.04、Ubuntu 24.04、Windows smoke jobs 均在无步骤记录的情况下失败；macOS job 在本次检查时仍排队。当前证据指向 Actions runner/job 分配或启动层，不能据此归因为 Go 源码或测试失败。
- 额外检查执行容器：本地存在 Go `1.23.2`（linux/amd64），但尝试浅克隆仓库时 DNS 无法解析 `github.com`，因此无法取得完整工作树并运行本地测试。这说明 Go 工具链存在，但源码可达性仍阻塞本地验证。
- 已核对 CI 工作流：主 CI 在测试前还包含 gofmt 检查；测试后配置 Lexer/Parser 独立 coverprofile、100.0% 语句覆盖率门禁、race、三组 fuzz 和 vet。当前 job 未产生任何 step，以上命令均无执行证据。
- 测试布局保持集中：`lexer/lexer_test.go` 与 `parser/parser_test.go`。本轮未修改生产代码、未新增零散测试文件，也未推测性添加测试。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。下一步必须先恢复 Actions runner，或让本地 Go 环境获得仓库源码；随后真实执行完整测试和独立 coverprofile，再按未覆盖语句补测。


## 2026-12-18 — 最新 main CI #1289 与测试清单复核

- 当前审计基线：`main` HEAD `7c7bca6d4ae1423c4d062e90976689efbe9cbd11`。该提交触发的 Go CI Run `50104262679`（#1289）失败；Job `154483774658` 的 Steps API 返回空数组，日志下载返回 Azure `BlobNotFound`，Run artifacts 为空。没有 checkout、Go setup、gofmt、`go test` 或覆盖率命令的执行证据。
- 同提交 Runner Diagnostic Run `50104262772`（#577）中 Windows、Ubuntu 24.04、Ubuntu 22.04 jobs 均失败且没有 steps；macOS job 检查时仍排队。与此前多轮结果一致，故仍按 Runner/job 启动阻塞处理，不归因为 Go 测试失败。
- 静态复核集中测试文件：`parser/parser_test.go` 当前包含 156 个 Test/Fuzz 函数，`lexer/lexer_test.go` 当前包含 173 个 Test/Fuzz 函数。该数字只描述测试入口数量，不等同语句覆盖率，也不能证明全部用例通过。
- 测试文件仍按模块集中，没有新增测试文件。生产代码未修改；由于没有真实编译/测试/coverprofile 反馈，本轮不以静态函数清单推断缺失分支或盲目扩写测试。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 门禁未验收。必须先获得成功分配的 Runner 或可访问完整源码的本地 Go 工作树，执行全量测试与独立覆盖率，再按报告补测。


## 2026-12-18 — main HEAD f17eb47：最新 CI / Runner 分配复核

- 审计基线：`main` HEAD `f17eb474ebe428d57afb0502257fb664efdda2af`（`docs: refresh parser lexer coverage status`）。
- Go CI Run `50104463367`（#1291）已结束为 failure；Job `154490102479` 的 Jobs API 数据为 `runner_id=0`、`runner_name=""`、`steps=[]`。没有 checkout、Go setup、`go test` 或 coverage 命令的执行记录。
- 同提交 Runner Diagnostic Run `50104463347`（#579）复核时仍 queued；其 Ubuntu 22.04、Ubuntu 24.04、Windows jobs 已 failure 且均为 `runner_id=0`、零 steps，macOS job 仍 queued。诊断任务未能证明任何 Runner 实际启动。
- 因没有 Go 命令执行记录和 coverage artifacts，Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。不能将本次 CI failure 归因于源码或测试失败，也不能宣称测试通过。
- 测试组织保持集中：Lexer 为 `lexer/lexer_test.go`，Parser 为 `parser/parser_test.go`；未新增分散测试文件。未取得真实未覆盖语句前，不猜测性改动解析逻辑或堆积测试用例。
- 下一步：先解决 GitHub Actions job/runner 分配阻塞；一旦有真实执行环境，立即运行 `go test ./...`、Lexer/Parser 独立 coverprofile，再根据 `go tool cover -func` 的逐函数结果在现有模块测试文件中定向补齐，直至两个包均达到 100.0%。


## 2026-12-18 — main HEAD bbfc2b6：CI runner 阻塞复核

- Go CI Run `50106737276`（#1293）在约三秒内 failure；Job `154492619121` 的步骤字段为 `null`，没有 runner 分配、checkout、Go setup、测试命令或 coverage 输出。
- 同提交 Runner Diagnostic Run `50106737252`（#581）复核时 Ubuntu、Windows、Ubuntu 22.04 jobs 已 failure 且 steps 为 `null`，macOS job 仍 queued。不能将此类失败误判为源码/测试失败。
- 检查 `.github/workflows/ci.yml`：当前 workflow 已有全量 `go test ./...`、Lexer/Parser 独立 coverprofile、100.0% 覆盖率门禁、Race、Fuzz、Vet 和 coverage artifact 上传步骤。由于 Job 未启动，这些步骤均未执行，不能据配置存在推断测试通过。
- Lexer / Parser 语句覆盖率仍为**未测量**；100% 尚未验收。测试仍集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`，本轮不增加分散文件，也不做无执行证据的猜测性生产代码修改。
- 后续优先由仓库管理员检查 Actions 是否启用、账户/组织分钟数与并发配额、托管 Runner 可用性及策略限制。恢复后首先运行 `go test ./...`，生成独立 coverprofile，再针对真实未覆盖语句补测。


## 2026-12-18 — Go CI #1295 / Runner Diagnostic #583 与本地执行复查

- 审计基线：`main` HEAD `82375ccc060b57fda66cb70f793f114457446944`。
- Go CI Run `50106904247`（#1295）失败；Job `154493218689` 为 completed/failure，Jobs API 的 `steps=null`，日志下载返回 HTTP 404 `BlobNotFound`，该 Run 没有 artifacts。没有 checkout、Go setup、测试或覆盖率实际执行证据。
- Runner Diagnostic Run `50106904182`（#583）：Windows、Ubuntu 22.04、Ubuntu 24.04 jobs 均 failure 且无 steps；macOS job 在本次检查时仍 queued。不能据此断言具体的账户/组织策略根因。
- 再次尝试在当前执行容器浅克隆 `main` 并运行 `go test ./...`，但 DNS 无法解析 `github.com`，clone 在源码下载阶段失败；因此没有运行 Go 测试或生成 coverprofile。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 未验收；测试仍集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。本轮不做缺少运行反馈的生产代码或测试猜测性改动。
- 需要仓库管理员检查 Actions 服务/托管 Runner 可用性、组织及仓库 Actions 策略、并发和分钟数限制。Runner 或本地网络恢复后，立即执行 `go test ./...`、两个包的独立 coverprofile、Race、Fuzz、Vet，并根据未覆盖语句补测。


## 2026-12-18 — main HEAD f31c321：最新 CI / Check-run 注释复核

- Go CI Run `50107041114`（#1297）test Job `154493658947` 已 failure，`steps=null`；没有 Runner ID、测试步骤或覆盖率产物。对应 check-run 仅返回 1 条 annotation 计数，注释正文接口当前不可读取；不能据此推断为 Go 测试断言失败。
- Runner Diagnostic Run `50107041136`（#585）：Ubuntu 24.04、Ubuntu 22.04、Windows 三个 smoke-test jobs 已 failure，均无 steps；macOS job 仍 queued。其 check-runs 同样仅暴露 annotation 计数，正文不可读取。
- Go CI workflow 本身状态为 active，且配置中已包含全量测试、独立 Lexer/Parser coverprofile、100% 覆盖率门禁、Race、Fuzz、Vet 和报告 artifact 上传。当前失败发生在步骤执行前；workflow active 不代表 runner 可用。
- 继续核查没有取得可用源码执行通道：GitHub Actions 没有 runner/steps，本地浅克隆因 DNS 无法解析 `github.com` 而失败。因此本轮未执行 Go 编译、测试、Race/Fuzz/Vet 或 coverage。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 未验收。测试文件仍分别集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。没有真实未覆盖行数据，不新增猜测性测试或修改生产解析逻辑。
- 后续需要仓库/组织管理员从 GitHub Actions 服务状态、托管 Runner 分配、账户/组织配额与策略限制侧排查；恢复后先跑 `go test ./...` 和两个独立 coverprofile，再按实际未覆盖语句集中补测。


## 2026-12-18 — Go CI #1298 failed-job retry verification

- Repository metadata confirms the repository is private and the connected GitHub identity has admin/push permissions; this does not grant visibility into organization-level hosted-runner allocation or billing controls.
- For Go CI Run `50107162426` (attempt 1), explicitly re-ran failed test Job `154494131896`. GitHub accepted the retry and created attempt 2 Job `154494510036`; it completed failure with `steps=null` within seconds. No checkout, Go setup, test, or coverage command ran.
- Runner Diagnostic #586 remains queued for macOS while its other OS smoke-test jobs have repeatedly failed before steps. The repeated cross-OS pattern plus empty Go CI steps is consistent with an execution/runner allocation blocker, but does not identify the exact account, organization, service, or policy cause.
- Local environment check confirms Go `1.23.2` and Git are installed, but `github.com` cannot be resolved from the container; source checkout is therefore still unavailable locally. No Go package tests or coverprofiles were generated.
- Lexer/Parser statement coverage remains **unmeasured**, 100% unaccepted. Keep tests consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`; do not change parser behavior or invent tests without execution/coverage evidence.
- Required administrator-side follow-up: inspect Actions hosted-runner availability, account/organization billing and concurrency limits, and repository/organization Actions policies. Once execution is restored, run `go test ./...`, per-package coverage profiles, Race, Fuzz, and Vet.


## 2026-12-18 — Latest main CI execution gate recheck

- Current main before this documentation update: `2d8d71717106bae93bcff2d32151178983bf648e`.
- Go CI Run `50107386207` failed; its test Job `154494926104` completed with `steps=null`. The GitHub job-steps endpoint independently returned an empty array. This confirms no workflow step ran; it is not evidence of a Go source/test failure.
- Runner Diagnostic Run `50107386225`: Ubuntu, Ubuntu 22.04, and Windows jobs failed with empty steps; macOS remains queued. The preceding diagnostic run `50107375069` shows the same pre-step pattern. No runner has produced smoke-test output.
- Both workflows remain enabled/active. Repository is private; connected GitHub permissions include admin and push, but the available repository API does not expose the underlying hosted-runner allocation or organization billing/policy cause.
- Rechecked local execution: Go `1.23.2` and Git `2.47.3` are installed, but `git ls-remote https://github.com/jilieryuyi/go-PostScript.git HEAD` fails because this environment cannot resolve `github.com`. No local checkout or test run is possible in this environment at present.
- No production or test source changes are justified without source access and coverage evidence. Lexer/Parser coverage remains **unmeasured**; 100% is not accepted. Preserve consolidated tests in `lexer/lexer_test.go` and `parser/parser_test.go`.
- Blocker remains external to observed workflow steps. Repository/organization administrator should inspect GitHub Actions hosted-runner availability, account/organization billing and concurrency limits, and Actions policies. After runner/network recovery, run full tests and per-package coverage before targeted coverage work.


## 2026-12-18 — main HEAD 6fbc584：Runner Diagnostic 再核验

- 当前 main HEAD：`6fbc5846110112c6110a13bdd2e1ec80f1cc8de4`。最新 Runner Diagnostic Run `50107546745` 仍为 queued；其 Windows、Ubuntu 24.04、Ubuntu 22.04 三个 Job 已 failure，macOS Job 仍 queued。三个已结束 Job 的 `runner_id=0` 且 `steps=[]`。
- 同提交 Go CI Run `50107546724` 已 failure（attempt 5）。Job `154509157291` 没有可用的执行步骤；job-log 下载返回 `BlobNotFound`。Runner Diagnostic 没有 artifacts。
- 复核 `.github/workflows/parser-lexer-coverage.yml`：已配置全量测试、Lexer/Parser 独立 coverprofile、逐包 100% 门禁及 profile 上传；`go.mod` 声明 Go 1.22，与 Go CI 的版本设置一致。当前未发现可据此解释 runner 分配失败的工作流版本不一致。
- 本轮未运行 Go 测试、race、fuzz、vet，也未取得 `lexer.cover` / `parser.cover`。Lexer/Parser 覆盖率仍为**未测量**，100% 未验收。未对生产解析器或测试做无覆盖率依据的猜测性修改。


## 2026-12-18 — main HEAD 95dd44f：Runner retry 与解析覆盖率验收阻塞

- 审计基线：`main` HEAD `95dd44f15a0c25d02213833a7aa4fe0458689ed1`；本轮仅在 `main` 上操作。
- 最新 Go CI Run `50114295633`（#1306）首次 Job `154519253161` 在启动后约 3 秒 failure，Jobs API 没有 runner ID、runner 名称或执行 steps。已显式重试失败 Job，attempt 2 的 Job `154537771144` 同样约 3 秒 failure，仍无任何 steps；因此 checkout、Go setup、`go test`、coverage、Race、Fuzz、Vet 均未得到执行证据。日志下载端点返回 HTTP 404 `BlobNotFound`。
- 同提交 Runner Diagnostic Run `50114295686`（#594）：Ubuntu 22.04、Ubuntu 24.04、Windows smoke-test jobs 均在无 runner、无 steps 状态下失败；macOS job 仍 queued。跨平台结果支持“Actions 执行环境未启动”的判断，但无法从当前 API 证据确定账户额度、组织策略或 GitHub 服务端的具体根因。
- 复核 `.github/workflows/ci.yml`：全量测试、Lexer/Parser 独立 coverprofile、100.0% 语句覆盖率门禁、artifact 上传、Race、Fuzz、Vet 已配置；本次失败发生在步骤执行前，配置存在不代表命令已运行。
- Lexer 与 Parser 测试仍分别集中于 `lexer/lexer_test.go`、`parser/parser_test.go`，未新增分散测试文件。没有实际 coverprofile 和未覆盖语句清单，不猜测性改动生产解析器或堆叠测试用例。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。恢复可执行 Runner 后，先执行 `go test ./...` 和两个包的独立 coverprofile，再根据 `go tool cover -func` 的逐函数结果集中补测，直至两个包均达到 100.0%。


## 2026-12-18 — Go CI retry #1307 与本地网络复核

- 基线：`main` HEAD `5670036ab4c4fec55ea9cd17e7e52ddf41c7ce2c`。针对 Go CI Run `50119689071` 的失败 Job 发起 attempt 2 重试；重试 Job `154538696034` 仍以 failure 结束，`runner_id=0`、`steps=[]`。没有 checkout、Go setup、编译、测试或覆盖率命令执行证据。
- 同提交 Runner Diagnostic Run `50119689128` 的 Ubuntu 24.04 Job 同样无 runner、无 steps 后失败；Ubuntu 22.04、Windows、macOS jobs 在检查时仍 queued。不能仅据此确定组织策略、账户额度或 GitHub 服务端的具体根因。
- 再次尝试本地执行：Go `1.23.2` 已安装，但 `git ls-remote https://github.com/jilieryuyi/go-PostScript.git HEAD` 因当前容器 DNS 无法解析 `github.com` 而失败；源码未能 checkout，未运行任何 Go 测试。
- Lexer 与 Parser 测试文件仍分别集中于 `lexer/lexer_test.go`、`parser/parser_test.go`。本轮没有 coverprofile，两个包的语句覆盖率继续为**未测量**，100% 目标未验收。无真实未覆盖语句清单，不猜测性修改生产解析器或添加测试。
- 后续需先恢复 GitHub Actions Runner 或本地网络执行通道；随后运行 `go test ./...`、两个包独立 coverprofile、Race、Fuzz、Vet，并按真实未覆盖语句定向补齐。


## 2026-12-18 — main HEAD 93dff09：CI #1328 执行环境复核与测试组织审计

- 当前审计基线：`main` HEAD `93dff09e87c1e773455e7d0d21a9bdcdc8ce7b96`。该提交 Go CI Run `50182591749` 已失败，test Job `154759092184` 的 Jobs API 返回 `steps=null`；没有任何步骤执行记录。Runner Diagnostic Run `50182591705` 中 Ubuntu、Ubuntu 22.04、Windows jobs 均无 steps 失败，macOS job 检查时仍 queued。
- 测试组织复核：`lexer/lexer_test.go` 当前 173 个 Test/Fuzz 声明、`parser/parser_test.go` 当前 156 个 Test/Fuzz 声明；两个文件内均未发现重名测试函数。模块测试仍各自集中，没有拆出新的零散测试文件。
- 静态复核 CI：Go CI 已配置全量测试、两个包独立 coverprofile、100.0% 门禁、Race、Fuzz、Vet；专用覆盖率 workflow 也配置独立 profile 与 artifact 上传。工作流配置存在不等于命令实际运行。
- 本轮没有可执行 Runner，也无法取得源码工作树供本地运行；未执行 `go test`、`go tool cover`、Race、Fuzz 或 Vet，没有 coverage artifact。Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 不重复重跑已确认无 steps 的失败 Job；不凭静态猜测修改解析器或补充测试。后续必须取得实际执行环境与 coverprofile，按未覆盖语句定向补测。


## 2026-12-18 — main HEAD 923d666：最新 CI / Runner Diagnostic 复核

- 本轮审计基线为 `main` HEAD `923d6660034f3960ed5b5441b31f491a0a8f876a`（提交 `docs: log latest parser coverage audit`）。
- 同提交 Go CI Run `50182706176`（#1328）已 completed/failure；test Job `154766178080` 的 Jobs API 返回 `runner_id=0`、`runner_name=""`、`steps=[]`。没有 checkout、Go setup、`go test` 或 coverage 命令的执行记录。
- 同提交 Runner Diagnostic Run `50182706258`（#616）中 Ubuntu 22.04、Ubuntu、macOS、Windows 四个 smoke-test jobs 均 completed/failure，全部 `runner_id=0` 且 `steps=[]`。这证明失败发生在 workflow step 启动前；现有证据不能进一步断言是账户额度、组织策略或 GitHub 服务端哪一项导致。
- 当前源码树仍只有 `lexer/lexer_test.go` 和 `parser/parser_test.go` 两个模块测试文件；本轮静态复核分别识别到 173 与 156 个 Test/Fuzz 声明，没有拆分同模块测试文件。声明数量不代表覆盖率。
- 当前无法取得 Runner 执行结果或 coverage artifact；本轮没有运行 `go test ./...`、Lexer/Parser 独立 coverprofile、Race、Fuzz 或 Vet。两个包的语句覆盖率仍为**未测量**，100% 目标未验收。
- 未获得真实未覆盖语句清单，因此不猜测性修改解析器或堆叠测试。下一步必须先恢复 GitHub Actions Runner / 本地源码执行通道，再运行全量测试与两个包的独立 coverprofile，按实际未覆盖语句在现有模块测试文件中定向补齐。



## 2026-12-18 — main HEAD b2186d4：单 Runner 诊断与 CI 重试复核

- 本轮基线：`main` HEAD `b2186d40bb30f10d239072733cd9c8ec7a8b96c9`，仅在 main 分支操作。
- 为排除四平台并发诊断对 Runner 资源的影响，将 `.github/workflows/runner-diagnostic.yml` 收敛为单个 Ubuntu 24.04 smoke-test job；移除 Ubuntu 22.04、Windows、macOS 的并发诊断任务。
- 该提交触发 Runner Diagnostic Run `50186049920` 与 Go CI Run `50186049841`。两者首次执行均在无 steps 状态下 failure。随后对两个 Run 的失败任务发起 rerun，GitHub 接受重试；attempt 2 的 Runner Diagnostic Job `154771237771` 与 Go CI Job `154771218144` 仍迅速 failure，Jobs API 均返回 `steps=null`。未执行 checkout、Go setup、smoke-test shell、`go test` 或 coverage 命令。
- Go CI 重试没有可用 job steps；日志下载返回 `BlobNotFound`。当前证据仍只能确认 workflow step 未启动，不能据此断言是账户额度、组织策略或 GitHub 服务端的具体根因。
- Repository API 确认连接身份对私有仓库具有 admin/push 权限；该权限信息不包含组织级 hosted-runner 额度、Billing 或策略状态。
- CI 配置仍具备全量测试、Lexer/Parser 独立 coverprofile、100.0% 语句覆盖率门禁、Race、Fuzz、Vet；但本轮没有任何 Go 命令执行证据，也没有 coverage artifacts。
- Lexer 与 Parser 测试仍按模块分别集中在 `lexer/lexer_test.go` 和 `parser/parser_test.go`。覆盖率仍为**未测量**，100% 未验收；没有真实未覆盖语句清单，不猜测性修改解析器或堆叠测试。
- 下一步需由仓库/组织管理员检查 GitHub Actions hosted-runner availability、账户/组织 Billing 与 concurrency limits、Actions policies。恢复后立即执行全量测试和独立覆盖率，再按真实未覆盖语句定向补齐。



## 2026-12-18 — main HEAD 1549eeb：ubuntu-latest 覆盖率工作流前置诊断

- 基线提交：`1549eeb5c68fe34c4435f8e31a5042b045c03ea2`，只在 `main` 操作。
- 在 `.github/workflows/parser-lexer-coverage.yml` 的 coverage job 最前面增加 Runner preflight step，输出 `RUNNER_OS`、`RUNNER_ARCH`、`ImageOS`、`ImageVersion` 和 UTC 时间。该工作流使用 `ubuntu-latest`，可与原 Go CI / Runner Diagnostic 的 `ubuntu-24.04` 标签形成对照；只有该 step 实际出现，才说明 Runner 已分配并启动。
- 本次提交触发 Go CI Run `50186374582`、Runner Diagnostic Run `50186374639`、Parser and Lexer Coverage Run `50186374625`。三者均 completed/failure；Jobs API 对应 job `154772056269`、`154772056176`、`154772056515` 均返回 `steps=null`，没有 runner 或 shell 步骤证据。尤其使用 `ubuntu-latest` 的独立覆盖率 job 也未启动，因此当前证据不支持“仅 ubuntu-24.04 标签不兼容”这一解释。
- 本轮没有 checkout 源码、运行 Go 测试或生成 coverage artifact；Lexer/Parser 语句覆盖率仍为**未测量**，100% 未验收。没有依据修改解析器或增加猜测性测试。
- 由于多个 workflow 均在首个步骤之前失败，继续重复提交或重跑不会产生新的诊断信息。下一步应由仓库/组织管理员检查 Actions 托管 Runner 可用性、账户/组织 Billing 与 Actions policy；恢复后优先执行全量测试和两个包的独立 coverprofile。



## 2026-12-18 — main HEAD 658e74a：最新 Runner 与本地网络复核

- 审计基线：`main` HEAD `658e74a0b2edd8d694c880b1d25f8c29aa85b9da`。
- Go CI Run `50186427641` 的 test Job `154773348866` 已 completed/failure，Jobs API 的 `steps` 为 null，Steps API 为空数组；Runner Diagnostic Run `50186427458` 的单 Ubuntu job `154774908637` 同样 completed/failure 且没有任何步骤。Go CI job 日志端点返回 `BlobNotFound`。因此本次未执行 checkout、Go setup、测试、覆盖率或诊断 shell 命令。
- 本地再次执行 `git clone --depth 1 --branch main`，失败原因仍为 DNS 无法解析 `github.com`；没有源码工作树可供本地 Go 测试。
- 测试布局保持集中：`lexer/lexer_test.go` 有 173 个 Test/Fuzz 声明，`parser/parser_test.go` 有 156 个；同模块测试没有拆分到额外文件。声明数量不代表覆盖率。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收；没有实际 coverprofile 或未覆盖语句列表。本轮不猜测性修改解析器、不堆叠无依据用例。
- CI 工作流已有全量测试、逐包独立 coverprofile、100.0% 门禁、Race、Fuzz、Vet。由于最新 job 在步骤启动前失败，不能声称上述命令已运行。
- 不再重复重跑无 steps 的失败任务。后续需管理员检查 hosted-runner 可用性、Billing/使用额度、并发限制和 Actions policy，或先恢复本地 GitHub DNS/网络；通道恢复后按全量测试、独立覆盖率、按真实未覆盖语句补测、Race/Fuzz/Vet 的顺序推进。


## 2026-12-18 — CI 触发收敛与最新 Runner 复核

- 收敛 CI 自动触发：Go CI 成为唯一 push / pull_request 自动验证入口，负责全量测试、Lexer/Parser 独立覆盖率报告与 100.0% 门禁；专用 Parser/Lexer 覆盖率 workflow 保留为手动触发诊断入口。
- Runner Diagnostic 改为手动触发；Go CI 加入 Go 源码 / 模块 / workflow 路径过滤和同 ref 并发取消，减少文档提交及重复工作流产生的无效 Job。
- workflow commits：`98be569`、`8d1376d`、`0d90d93`。最新自动 Go CI Run `50187775092` 的 Job `154776902780` 仍在 steps 为空时失败，故这轮仍没有实际 Go 测试或覆盖率数据。
- 没有修改 Lexer/Parser 实现或测试用例；覆盖率保持未测量，不能宣称达到 100%。待 Runner 恢复后仍按真实 coverprofile 定向补齐。


## 2026-12-18 — main HEAD de1d212：本轮解析覆盖率执行通道复核

- 本轮基线为 `main` HEAD `de1d212996d8e635062d6711abb3062ecd207966`；仓库默认分支为 `main`，连接权限具备 push/admin。工作树结构中 Lexer 与 Parser 的测试仍分别集中在 `lexer/lexer_test.go`、`parser/parser_test.go`，未新增分散测试文件。
- 复核当前实现、测试布局及 CI：Go CI 配置了 `go test ./...`、Lexer/Parser 独立 coverprofile、100.0% 语句覆盖率门禁、Race、Fuzz、Vet。最近的 CI 失败记录仍发生在 runner 分配/步骤启动前；当前 HEAD 的最近提交为文档变更，按 CI paths 过滤规则不会触发代码验证工作流，因此不能把“没有新 run”解释为测试通过。
- 本轮再次尝试从 GitHub 克隆 main 到本地执行，失败于当前执行环境无法解析 `github.com`（DNS）；没有本地源码工作树。未执行 `go test`、`go tool cover`、Race、Fuzz 或 Vet，也没有取得新的 coverage artifact。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。测试声明数量和 CI YAML 中存在门禁均不能替代真实执行结果。
- 按“覆盖率证据优先”原则，本轮不对解析器实现做猜测性修改，也不堆叠无法验证的测试。恢复 Runner 或本地 GitHub 网络后，第一步执行全量测试及两个包独立 coverprofile；随后依据 `go tool cover -func` 的真实未覆盖语句，在现有两个模块测试文件中集中补齐。


## 2026-12-18 — Go CI #1341 attempt 7 Runner 阻塞复核

- `main` 当前 HEAD 为 `4cb8f0d150e0983c611cc871dee56266bff85ffe`。最新 Go CI Run `50187775092`（attempt 7，workflow head SHA `0d90d936791149c1600bfce8bfd3a9bd5ee48a6e`）失败；Job `154818338942` 的 REST 结果为 `runner_id=0`、`runner_name=""`、`steps=[]`。
- Job log 下载返回 `BlobNotFound`，Run artifacts 为 `[]`。未观察到 checkout、Go setup、gofmt、go test 或 coverage 步骤执行。
- 已复核 `.github/workflows/ci.yml` 的测试与覆盖率门禁配置；配置存在不代表执行成功。Lexer/Parser 语句覆盖率仍未测量，100% 未验收。
- 本轮不进行无效的重复重试，不更改解析语义或添加未经运行验证的测试。测试文件仍按模块集中在 `lexer/lexer_test.go`、`parser/parser_test.go`。
- 后续先解决 GitHub Actions Runner 分配/可用性问题，再运行全量测试及两个独立 coverprofile，依据真实未覆盖语句在现有测试文件中补测。


## 2026-12-18 — Binary Object Sequence length-width boundary

- 继续直接在 `main` 开发。修复 `lexer/binary.go` 扩展 BOS 头长度检查：原逻辑将宿主输入长度转换为 `uint32` 后比较，在 64 位环境中输入长度超过 4 GiB 时可能发生截断；现在以 `uint64` 比较磁盘长度与输入长度。
- 在既有 `lexer/lexer_test.go` 中新增边界测试，覆盖相等、输入更长、输入更短，以及输入长度超过 `uint32` 上限的情况；没有新增测试文件。
- 最新 Go CI Run `50242009664`（#1346）失败，Job `154956590427` 的 Jobs API 返回 `steps=null`，无 artifacts，仍未进入任何测试步骤。不能据此判断代码测试失败或通过。
- 本轮没有可用 Go 执行环境，未运行 `gofmt`、`go test` 或 coverprofile。Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。CI Runner 问题不作为后续源码开发的停止条件；继续按静态缺陷审查和可验证的语言规范边界推进，取得执行环境后补跑完整验证。


## 2026-12-18 — PLRM §3.14.2–§3.14.3 二进制对象语义交叉审计

- 依据 Adobe PLRM 第三版 §3.14.2、§3.14.3、§3.14.4 复核 binary object sequence 的四种 token type、normal/extended header、八字节对象记录、literal/executable 属性、type 3 name 与 type 6 immediately evaluated name、系统名称索引和数组引用语义。
- 核对 `lexer/binary.go` 与 `parser/parser.go`：BOS 根节点保留 executable-array 属性；type 6 忽略记录自身的 literal/executable 位；type 3 的属性由记录位决定；type 9 数组保留自身属性并通过对象表引用展开；共享/递归数组在语法树物化阶段保持有限展开。现有集中测试已覆盖上述关键语义，包括 `TestLexBinaryObjectSequenceImmediatelyEvaluatedSystemNameIgnoresAttribute`、`TestParseBinaryObjectSequencePreservesNameExecutionAttributes`、`TestParseBinaryObjectSequenceCycleHonorsMaxDepth`。
- 本次交叉审计未发现足以证明需要改变解析语义的缺陷，因此不做推测性生产代码修改，也不重复添加已有测试。该结论仅是规范与源码静态核对，不是运行时验证或覆盖率结果。
- 当前 Lexer / Parser 语句覆盖率仍为**未测量**；必须取得独立 coverprofile 才能确认 100%。CI Runner 未启动步骤不阻止继续审计与后续实现。


## 2026-12-18 — 修正 Homogeneous Number Array 表示码 177 的字节序

- 对照 Adobe PLRM 第三版 §3.14.1 表 3.26，确认表示码 49 是 32-bit native real；表示码 177 是其低位字节优先形式（即 49 + 128），必须按 little-endian 读取，而不是再次使用宿主机字节序。
- 修正 `lexer/binary.go`：只有表示码 49 使用 `binary.NativeEndian`；表示码 177 走既有 little-endian 解码分支。
- 修正 `lexer/lexer_test.go` 的 177 测试输入，显式使用 `binary.LittleEndian.PutUint32`，避免测试数据随运行主机字节序变化。沿用原有 Lexer 测试文件，不新增测试文件。
- 本修复由规范表格与源码分支直接对应得出；当前环境未能运行 Go 测试，故不能宣称回归测试通过或覆盖率提升。Lexer / Parser 语句覆盖率仍为**未测量**。


## 2026-12-18 — 更正：Homogeneous Number Array 表示码 177 的 Native Real 语义

- 对前一条关于表示码 177 的修复记录作规范更正。重新核对 PLRM 第三版 §3.14.1 表 3.26 与 §3.14.4 后确认：177 映射到 49（Native Real），而 §3.14.4 明确规定 Native real 使用解释器宿主机原生格式，字节序选择与该实数格式无关。因此，177 也必须按 `binary.NativeEndian` 解码，不能强制使用 little-endian。
- 已撤回上一提交引入的错误分支变化，并恢复测试夹具使用 `binary.NativeEndian.PutUint32`。此前“177 在大端机器上应按 little-endian 解码”的结论作废。
- 此次更正是规范复核后的纠错；本轮没有新增解析语义变更。Go 测试仍未执行，Lexer / Parser 覆盖率仍为**未测量**。


## 2026-12-18 — 明确 149/177 Native Real 回归用例意图

- 在既有 `TestLexHomogeneousNumberArray` 中将 177 测试夹具变量和子测试名称改为 `nativeLowOrder` / `native-real-low-order-header`，并补充注释：表示码 177 的低位优先规则用于 header/count 以及适用的多字节整数/定点数据；Native Real 负载仍采用宿主机原生实数格式。
- 该测试原本已使用 `binary.NativeEndian` 构造 177 负载；本次仅澄清测试意图，避免未来将 native real 错误改成 IEEE little-endian。测试仍集中于 `lexer/lexer_test.go`。
- 未执行 Go 测试；Lexer / Parser 覆盖率仍为**未测量**。


## 2026-12-18 — 清理 Native Real 字节序文档冲突

- `docs/SYNTAX_SUPPORT.md` 原先同时保留“177 必须 little-endian”和后续撤销说明，读者可能误读。现将两段合并为单一正确规范描述：49/177 的 Native Real 负载均使用宿主机原生格式；177 的低位优先不应用于 Native Real。
- 同步确认 Lexer 源码仍使用 `binary.NativeEndian` 处理 49/177，测试夹具仍以 NativeEndian 构造负载；不改变生产解析逻辑。
- 文档静态核对已完成；Go 测试未执行，覆盖率仍未测量。


## 2026-12-18 — Parser token-snapshot 与 Lexer 边界静态审查

- 静态复核 `parser/parser.go` 的 `prepareTokenSliceClones` / `cloneTokenValueWithSeen`：检查同一底层存储的重叠、包含、传递重叠、相邻与不相交 slice view，跨 token / BinaryObjectSequence capacity tail 的共享关系，以及自引用和互递归 interface slice。现有测试已针对这些边界建立集中回归，本轮未发现可证实的新缺陷。
- 复核 Parser 的 ASCII composite / dictionary 错误回滚、BOS 数组引用边界、cycle path 清理与 maxDepth 约束；未发现新的可复现语义问题。
- 复核 Lexer 的 PostScript 数字语法（radix 2..36、uint64 two's-complement、十进制溢出转 Real）、括号字符串转义/CRLF 续行、注释 Form Feed 终止、Hex/ASCII85 空白及尾组边界；已有集中测试覆盖上述已识别边界，本轮不重复堆叠测试。
- 本轮为源码静态审查，不代表 Go 测试执行。没有 coverprofile；Lexer / Parser 语句覆盖率仍未测量，100% 目标未验收。测试文件继续保持 `lexer/lexer_test.go` 与 `parser/parser_test.go` 两个模块集中入口。


## 2026-12-18 — Parser Type 9 数组引用元数据一致性

- 修复 `binaryObjectNode` 对外部构造 BinaryObject 的校验缺口：Type 9 的记录 `Length` 必须与 `BinaryArrayReference.Length` 一致。此前 AST 展开仅使用 Value 中的引用长度，忽略记录元数据，可能接受内部字段互相矛盾的对象。
- 在既有 `TestBinaryObjectNodeRejectsInvalidPayloadShapes` 表驱动测试中加入不一致用例；未新增测试文件。
- 已提交源码与回归测试；当前执行环境未运行 Go 测试，不能宣称测试通过，覆盖率仍未测量。


## 2026-12-18 — Parser BOS 对象 Length 元数据审计

- 扩展 `binaryObjectNode` 对外部构造 BOS 记录的结构校验：无长度字段的 Null/Integer/Boolean/Mark 必须为零；Real 固定点 scale 不得超过 31；普通 Name/ImmediatelyEvaluatedName 和 String 的 UTF-8 原始字节长度必须与记录 Length 一致；系统名引用必须使用 0xffff 哨兵；数组引用长度与引用载荷长度必须一致。
- 在既有 `parser/parser_test.go` 中增加表驱动异常元数据回归测试，没有新增测试文件。
- 本次提交尚未运行 Go 测试；覆盖率未测量。


## 2026-12-18 — 修复 BOS 已解析系统名称被误拒

- 发现 Lexer 配置 `SystemNameResolver` 时，BOS Type 3/6 系统名称会把 0xffff 系统名索引哨兵替换为解析后的字符串，同时保留 Length=0xffff。Parser 之前把该值当普通名称长度校验，导致合法的已解析系统名被拒绝。
- Parser 现将 0xffff 作为系统名哨兵处理；普通内联名称仍严格校验字节长度。新增测试覆盖可执行名、字面名和立即求值名，复用现有 `parser/parser_test.go`。
- Go 测试尚未执行，覆盖率未测量。


## 2026-12-18 — BOS 系统名端到端回归

- 在 Parser 现有测试文件中新增 `TestParseResolvedBOSSystemNamesEndToEnd`，从真实 BOS 字节流出发，注入 SystemNameResolver，验证 Type 3 可执行名称与 Type 6 立即求值名称在 Lexer→Parser 完整链路中的解析结果和执行属性。
- 该测试补足上一轮仅以手工构造 BinaryObject 验证 Parser 接受 0xffff 哨兵的缺口；不新增测试文件，不修改生产解析逻辑。
- Go 测试尚未执行，覆盖率未测量。


## 2026-12-18 — BOS 数组引用图端到端回归

- 新增 `TestParseBOSArrayReferenceGraphsEndToEnd`，从 BOS 原始字节流经 Lexer 和 Parser 验证共享数组引用与双节点循环引用。
- 共享引用用例确认两个兄弟引用都独立物化为含整数 42 的数组；循环引用用例确认对象图被有限展开，并以循环闭合叶节点终止。
- 测试归并在现有 `parser/parser_test.go`；未改动生产代码。Go 测试尚未执行，覆盖率未测量。
## 2026-12-18 — Numeric range diagnostic tests

- 补充端到端词法测试，覆盖 `scanWord` 中数字拼写有效但数值转换超出实现范围的 LexError 分支（radix uint64 overflow、decimal float64 overflow）。
- 同时验证 `1e+`、`1.2.3`、`16#GG` 等不满足 PostScript 数字语法的词串仍作为 Name 返回，避免将普通名称误报为数值范围错误。
- 测试归档于 `lexer/lexer_test.go`，提交 `cd9f77158ff4e6e7ddf269906feee7b6614b88d3`。尚未执行测试或覆盖率测量。

## 2026-12-18 — Go CI Run #1358

- 数字词法范围测试提交触发 Go CI Run #1358（`50245115475`），Job `154966782097` completed/failure。
- Jobs API 返回 `steps=null`、`logs_url=null`，未提供可核验测试步骤或日志。未将该 CI 结果归类为源码测试失败或通过。

## 2026-12-18 — String / Hex / ASCII85 / Name scanner audit

- 静态交叉检查 `scanString`、`scanHexString`、`scanASCII85`、`decodeName`、`hexDecode` 与集中测试。
- 核对括号嵌套和转义、八进制转义长度、行续接与 CRLF、Hex 奇数半字节和非法输入、ASCII85 空组/z/部分尾组/空白/非法数字/溢出/尾随数据、名称十六进制转义及错误位置。
- 现有测试已覆盖本次识别的边界；没有可确认的新独立语句缺口，故不添加重复用例。该审计不是运行时覆盖率测量。
- Go 测试与独立 coverprofile 仍未执行；Lexer/Parser 100% 目标仍未验收。


## 2026-12-18 — Parser dispatch / BOS materialization audit

- 审查 parseObject token dispatch、atom payload validation、homogeneous number array conversion、BOS record validation and AST materialization、array-reference bounds/cycles/depth and source-position diagnostics。
- Compared each path with the existing centralized parser/parser_test.go cases for illegal/unknown tokens, EOF, atom payloads, BOS object types and metadata, reference boundaries, shared/cyclic graphs, depth limits, cursor rollback and error positions.
- No independently missing branch could be confirmed from static inspection; no duplicate tests were added. This is not runtime coverage evidence. Go tests and coverprofiles remain unexecuted/unmeasured.
## 2026-12-18 — Parser token snapshot and shared backing-store audit

- Reviewed NewWithMaxDepth, cloneTokenValueWithSeen and prepareTokenSliceClones against tests for nil/zero-capacity slices, capacity preservation, shared identity, overlapping/contained/transitive views, adjacent/disjoint regions, reverse discovery order, cyclic graphs, shared sequences across tokens and BinaryObjectSequence capacity-tail payloads.
- Existing centralized parser tests cover the inspected cases; no independently missing statement branch could be confirmed statically. No duplicate tests were added.
- No Go tests, race checks, formatting or coverage profile were executed. 100% Lexer/Parser statement coverage remains unverified.
## 2026-12-18 — Lexer / Parser integration-boundary audit

- Audited lexer token source spans and raw text, parser composite opener-token preservation, ASCII/binary mixed streams, BOS and primitive opaque payload advancement, CR/LF/CRLF accounting and `pendingCR` handoff at payload boundaries.
- Existing tests cover exact token offsets, CRLF positions, binary payload line accounting, CRLF across binary-token boundaries, parser composite spans, lexical error propagation and `All` discarding partial tokens on error.
- No independently missing statement branch was confirmed statically; no duplicate tests were added. No Go tests, race checks, formatting or coverage profile were executed. 100% remains unverified.


## 2026-12-18 — Parser / Lexer coverage increment 02

- Archived the incremental plan at `docs/plans/2026-12-18-parser-coverage-increment-02.md` and synchronized the rolling development plan and status.
- Rechecked Parser construction, token payload graph cloning, shared slice-region discovery, BOS AST materialization, atomic payload validation, depth guards, and cursor rollback against the existing centralized parser tests.
- Test organization remains one file per module: `lexer/lexer_test.go` and `parser/parser_test.go`. No scattered test files were added.
- Static inspection did not establish a new independent missing statement branch; no duplicate tests or speculative production changes were made.
- No Go execution environment was available in this turn. `gofmt`, `go test ./...`, Race, Fuzz, Vet, and coverage profile generation were not run. Lexer and Parser statement coverage remain **unmeasured**, not 100%.
- Latest visible Go CI Run #1358 (`50245115475`) had no observable job steps/log URL, and its head SHA differs from the main HEAD read in this session. It is not evidence of a source test failure or a pass for the current main HEAD.


## 2026-12-18 — Parser / Lexer coverage increment 03

- Archived the increment at `docs/plans/2026-12-18-parser-coverage-increment-03.md` and synchronized the rolling plan and status.
- Inspected Go CI Run #1358 / Job #154966782097: `runner_id=0`, empty runner name and empty steps. The job never entered a workflow step; its log endpoint returned 404 BlobNotFound. This is a runner allocation/startup failure, not evidence of a source or test failure.
- A local shallow clone was attempted but the environment could not resolve github.com, so no Go commands could be executed.
- Static review confirmed existing centralized tests for exhaustive valid/unknown Kind.String values, PLRM system-name assigned ranges and gaps, and opaque binary payload CR/LF/CRLF accounting across pendingCR boundaries.
- No new independent missing statement branch was established. No duplicate tests or speculative production changes were added.
- Lexer and Parser coverprofiles remain unavailable; statement coverage is unmeasured and 100% is not accepted.


## 2026-12-18 — Parser structural audit increment 04

- Archived the plan at `docs/plans/2026-12-18-parser-coverage-increment-04.md` and synchronized the rolling plan and status.
- Reviewed top-level token stream / EOF handling, composite parser entry and cursor rollback, BOS AST object materialization and reference graphs, and atom payload type validation.
- Existing centralized `parser/parser_test.go` contains focused positive and negative cases for these branches, including depth, malformed metadata, shared/cyclic references, and payload types. No evidence-backed independent gap was identified, so no duplicate tests were added.
- No production code was changed.
- The execution environment still cannot resolve github.com; the CI job did not start any step. No Go formatting, tests, race, fuzz, vet, or coverage profile was run.
- Lexer and Parser statement coverage remains unmeasured; neither 100% target is accepted. Static test-to-code review is not a coverage measurement.


## 2026-12-18 — CI documentation-trigger increment 05

- Archived the plan at `docs/plans/2026-12-18-parser-coverage-increment-05.md`.
- Reviewed the existing Go CI: it already runs the full test suite, generates separate Lexer / Parser coverage profiles, enforces 100.0% statement coverage, runs race/fuzz/vet checks, and uploads coverage artifacts.
- Found that push / pull_request path filters omitted `docs/**`, so documentation-only plan/status/log commits did not trigger CI.
- Prepared a minimal workflow trigger change to include `docs/**`; no test command or quality gate is weakened.
- Whether the new trigger reaches a hosted runner and produces test logs / coverage artifacts remains pending validation.
- Coverage remains unmeasured until real Go execution results are available.


## 2026-12-18 — Dual-runner Go validation attempt

- Added `docs/**` to push and pull_request path filters in the primary Go CI so documentation-only increments trigger validation.
- Added a separate `ubuntu-slim` Go validation path with full tests, independent Lexer / Parser coverage profiles, 100.0% gates, and artifact upload.
- Primary CI Run #1359 was triggered by the docs-path change but produced no job steps, no logs (404 BlobNotFound), and no artifacts.
- Both primary CI Run #1360 (`ubuntu-24.04`) and the fallback Runner Diagnostic (`ubuntu-slim`) were triggered. Both jobs completed as failures with empty step arrays; neither reached checkout, setup-go, or any Go command.
- This confirms a hosted-runner startup/allocation issue across both configured runner labels, not a Go source/test failure. Local execution remains unavailable because the environment cannot resolve github.com.
- No coverage profile was produced. Lexer / Parser statement coverage remains unmeasured and the 100% target is not accepted.


## 2026-12-18 — Lexer numeric grammar and name fallback increment 06

- Archived `docs/plans/2026-12-18-parser-coverage-increment-06.md`.
- Reviewed `parseNumber`, `numericSyntax`, radix/decimal digit validators, signed decimal validation, and `realSyntax` against the focused tests for strict PostScript numeric grammar, range boundaries, radix conversion, invalid Go-only forms, and numeric lookalikes that must remain names.
- Reviewed `Next`, `scanWord`, and `scanName` dispatch boundaries, including delimiters, binary-token introducers, empty names, and malformed name escapes.
- Confirmed test organization remains concentrated in `lexer/lexer_test.go` and `parser/parser_test.go`; no scattered test files were added.
- No evidence-backed independent missing branch was identified, so no duplicate tests or speculative production edits were made.
- No Go tests or coverprofiles were produced. Both hosted runner paths continue to fail before executing steps; local environment cannot resolve github.com.
- Lexer / Parser statement coverage remains unmeasured; neither 100% target is accepted.


### Increment 06 validation result

- The latest archived changes triggered primary Go CI Run #`50247189262` and fallback Runner Diagnostic Run #`50247189264`.
- Both jobs failed with empty step arrays. Neither reached shell execution, checkout, setup-go, or Go tests.
- No test logs or coverage artifacts were produced. Lexer / Parser coverage remains unmeasured.
- Classified as hosted-runner startup/allocation failure, not a source test failure or pass.



### Increment 07 CI outcome

- Primary Go CI Run #`50247410444` and fallback Runner Diagnostic Run #`50247410357` both failed with no job steps.
- No Go commands ran and no coverage profiles were produced; coverage remains unmeasured.
## 2026-12-18 — Parser Token-to-AST boundary increment 07

- Archived `docs/plans/2026-12-18-parser-coverage-increment-07.md`.
- Reviewed top-level EOF and token-stream boundaries, atom token-to-AST mapping, payload validation, and executable/literal attributes.
- Cross-checked composite and dictionary cursor commit/rollback behavior, depth restoration, and the BOS / homogeneous-number-array special paths.
- Existing focused tests cover the reviewed matrices; tests remain consolidated in `parser/parser_test.go`. No scattered test files, duplicate cases, or speculative production changes were added.
- No evidence-backed independent gap was found by static inspection.
- GitHub-hosted runner jobs still fail before executing steps; no Go test output or coverage profile exists. Lexer / Parser 100% remains unverified.


## 2026-12-18 — Parser SyntaxError diagnostic propagation increment 08

- Archived `docs/plans/2026-12-18-parser-coverage-increment-08.md`.
- Enumerated every SyntaxError construction site in `parser.go`; reviewed top-level Parse, parse / parseObject, atom payload, composite / dictionary, and BOS materialization paths.
- Cross-checked error type, message, source position, EOF / mismatched delimiters, BOS reference/depth failures, nested error propagation, and cursor rollback against existing tests.
- No evidence-backed independent gap was found. No speculative production change or duplicate test was added.
- Go CI Run #`50247477872` and Runner Diagnostic Run #`50247477863` failed with no job steps; no Go tests or coverage profiles were produced. Lexer / Parser 100% remains unverified.


## 2026-12-18 — Lexer error recovery and input-boundary increment 09

- Archived `docs/plans/2026-12-18-parser-coverage-increment-09.md`.
- Reviewed Next / All error behavior, word/name and binary-introducer boundaries, string escapes and line endings, Hex / ASCII85 errors, binary token payload truncation, and BOS header / record / reference bounds.
- Existing focused tests cover the reviewed matrices; tests remain consolidated in `lexer/lexer_test.go`. No evidence-backed independent gap was found, and no speculative production change or duplicate test was added.
- Re-ran Go CI #`50247640987` (attempt 2) and Runner Diagnostic #`50247640932` (attempt 2). Both failed with no job steps; no Go command or coverage artifact was produced.
- Lexer / Parser 100% remains unmeasured and unverified.


## 2026-12-18 — Parser token contract and mixed nesting increment 10

- Archived `docs/plans/2026-12-18-parser-coverage-increment-10.md`.
- Reviewed Token Kind / payload contracts, mixed ordinary composites and BOS / homogeneous arrays, node order and executable attributes, cursor rollback / commit, depth restoration, EOF and trailing-token boundaries.
- Existing focused tests cover the reviewed matrices; tests remain consolidated in `parser/parser_test.go`. No evidence-backed independent statement gap was found; no speculative production change or duplicate test was added.
- Retried Go CI #`50247879581` and Runner Diagnostic #`50247879611`; both jobs failed with steps=null. No Go command ran and no coverage profile was produced.
- Lexer / Parser 100% remains unmeasured and unverified.


## 2026-12-18 — Source span and byte-advance boundary increment 11

- Archived `docs/plans/2026-12-18-parser-coverage-increment-11.md`.
- Cross-reviewed `advance` / `advanceN` / `advanceOpaque` transitions for CR, LF, CRLF and pendingCR; Token raw Text and Start / End byte spans; Lexer-to-Parser AST source-span propagation.
- Existing focused tests cover the reviewed matrix; tests remain consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`. No evidence-backed independent gap was found; no speculative production change or duplicate test was added.
- Go CI #`50248054593` rerun remained failure with steps=null; Runner Diagnostic #`50248054530` was queued at inspection. No Go command or coverage profile was produced.
- Lexer / Parser 100% remains unmeasured and unverified.


## 2026-12-18 — Parser Parse 生命周期、并发缓存与输入快照

- 对照 `parser/parser.go` 与 `parser/parser_test.go`，静态复核 `Parse` 的 nil receiver、`sync.Once` 一次性执行、成功结果缓存、失败错误缓存及并发调用。
- 核对 `NewWithMaxDepth` 的 Token slice 复制和可变 payload 图克隆；现有集中测试覆盖 caller 修改隔离、并发成功/失败、共享/重叠/循环 payload。
- 未发现可确认的独立测试缺口；不增加重复测试，不猜测性改动生产解析逻辑。测试文件仍集中在 Lexer / Parser 各自模块文件。
- CI Go Run #1395 与 Runner Diagnostic #664 均在无 steps 状态下失败；没有 Go 测试输出或 coverage artifact。
- 本轮未执行 gofmt、go test、Race、Fuzz、Vet；Lexer / Parser 覆盖率仍未测量，100% 未验收。
- 增量计划归档：`docs/plans/2026-12-18-parser-coverage-increment-12.md`。


## 2026-12-18 — CI 文档-only 触发过滤修正

- 复核发现 `.github/workflows/ci.yml` 的 push / pull_request 路径仍包含 `docs/**`，会导致每次计划/状态归档都重复创建无实际价值的 CI Job。
- 已移除 docs 路径过滤项；Go 源码、模块文件和 workflow 变更仍触发 Go CI。提交：`3570cd89786770e62bee9e82098ad7b88d6bdfec`。
- 修正不放宽任何测试或覆盖率门禁，也不把 Runner 启动失败当作源码测试失败。


## 2026-12-18 — Lexer binary scanner / BOS boundary audit

- Archived `docs/plans/2026-12-18-parser-coverage-increment-13.md`.
- Cross-reviewed standalone binary token representations, byte order, truncation paths, BOS normal/extended headers, record and string/name regions, array references, system-name resolution and opaque CRLF accounting.
- Existing coverage-focused cases are consolidated in `lexer/lexer_test.go`; no evidence-backed independent gap was found, so no duplicate test or speculative production change was made.
- Go 1.23.2 is installed in the container, but repository checkout failed because github.com DNS resolution is unavailable. No project tests or coverage profile were produced.
- Lexer / Parser 100% remains unmeasured and unverified.


## 2026-12-18 — Lexer text grammar / token boundary audit

- Archived `docs/plans/2026-12-18-parser-coverage-increment-14.md`.
- Reviewed delimiter/comment handling, name escapes and byte decoding, nested strings and octal/line-continuation escapes, hexadecimal strings, ASCII85 tuples/whitespace/trailing data, numeric/radix grammar and range boundaries.
- Cross-checked Parser atomic payload and executable-attribute validation against focused positive/negative tests.
- Existing tests cover the reviewed matrices; no evidence-backed independent gap was found. No speculative production change or duplicate test was added.
- Container Go 1.23.2 is available, but GitHub DNS prevents repository checkout. Runner Diagnostic #677 failed before steps/logs; no project tests or coverage profile were produced.
- Lexer / Parser 100% remains unmeasured and unverified.


## 2026-12-18 — Parser BOS encoded-name fixture correction

- Archived `docs/plans/2026-12-18-parser-coverage-increment-15.md`.
- Corrected three `EncodedSystemName` cases in the existing `parser/parser_test.go` executable-attribute matrix by setting the BOS system-name sentinel `Length: ^uint16(0)`.
- The production validator requires the sentinel for encoded Type 3 / Type 6 names; the previous fixtures contradicted that input contract.
- No production code or new test files were added.
- Commit: `560abbd34403ab7d82c97a41e0047205027ed288`.
- Go CI #1401 and Runner Diagnostic #682 failed before steps/logs; no project test or coverage result is available. Lexer / Parser 100% remains unmeasured and unverified.


## 2026-12-18 — Parser AST and token-stream boundary audit

- Archived `docs/plans/2026-12-18-parser-coverage-increment-16.md`.
- Reviewed AST node classes, token-kind dispatch, EOF and trailing-token handling, executable attributes, BOS/homogeneous-array payloads, composite cursor rollback, and depth restoration.
- Existing focused tests cover the reviewed branches; no independently verifiable new gap was found, so no speculative code/test changes were made.
- Retried Go CI #1401: job still failed before steps/logs. Runner Diagnostic #682 retry was queued at the time of archival; no Go test result is available.
- Lexer / Parser 100% coverage remains unmeasured and unverified.


## 2026-12-18 — Parser branch and error-recovery audit

- Archived `docs/plans/2026-12-18-parser-coverage-increment-17.md`.
- Mapped parser implementation functions to the existing focused tests: main parse loop, token-kind dispatch, composite/dictionary preconditions and rollback, BOS object materialization, and atom payload validation.
- Existing tests cover the reviewed boundary matrix; no independently verifiable uncovered branch was identified. No speculative production or test changes were made.
- Go tests, race, fuzz, vet, and coverage profiles remain unexecuted because checkout and CI runner execution are unavailable.
- Lexer / Parser 100% statement coverage remains unmeasured and unverified.


## 2026-12-18 — CI independent quality-check execution increment 18

- Archived `docs/plans/2026-12-18-parser-coverage-increment-18.md`.
- Found that a failing coverage gate could cause later Race / Fuzz / Vet steps to be skipped by default, hiding independent diagnostics.
- Updated `.github/workflows/ci.yml`: assigned IDs to checkout and setup-go; Race, all three fuzz targets, and Vet now use `always()` while requiring successful checkout and Go setup.
- Workflow change commit: `3825b4a78475c1dacc1d45e71022a54f5bb30a48`; file content was fetched and verified.
- No usable workflow job steps or coverage artifact are available yet. Go tests, Race, Fuzz, Vet, and coverage profiles were not executed in this environment.
- Lexer / Parser 100% statement coverage remains unmeasured and unverified.


## 2026-12-18 — Lexer main scanning path audit increment 19

- Archived `docs/plans/2026-12-18-parser-coverage-increment-19.md`.
- Mapped Lexer Next / All, word/name scanning, string escapes and line endings, hex and ASCII85 decoding, numeric grammar and range conversion to the existing centralized lexer tests.
- No independently verifiable uncovered branch was found; no speculative production or duplicate test changes were made.
- Retried Go CI #1402; latest job attempt is queued with no execution steps, logs, or coverage artifact yet.
- Go tests, Race, Fuzz, Vet, and coverage profiles remain unexecuted/unavailable. Lexer / Parser 100% statement coverage remains unmeasured.


## 2026-12-18 — Binary token scanner entry guard increment 20

- Archived `docs/plans/2026-12-18-parser-coverage-increment-20.md`.
- Added an explicit offset bounds guard to `scanBinary` before EOF / peek access.
- Extended the existing `TestScanBinaryEntryGuards` in place for negative and past-end offsets; assertions preserve the original invalid offset.
- Changes were read back from GitHub. No Go test, race, fuzz, vet, or coverage profile execution is claimed.


## 2026-12-18 — BOS object-record and reference-range audit increment 21

- Archived `docs/plans/2026-12-18-parser-coverage-increment-21.md`.
- Audited header lengths, record-region alignment/partial records, name/string offsets and overlap, array-reference bounds, object field validation, and full-width system-name indices against the existing centralized tests.
- No independently verifiable coverage gap or correctness defect was identified; no speculative code/test changes were made.
- Go CI #1405 completed without steps/logs and produced no artifacts. Test execution and coverage remain unverified.

## 2026-12-18 — Parser slice-clone fallback coverage increment 22

- Archived `docs/plans/2026-12-18-parser-coverage-increment-22.md`.
- Added `TestCloneTokenValueWithoutSliceRegionRegistry` to the existing `parser/parser_test.go`; it exercises nil slice-region registry fallback paths for `[]any`, nested `[]byte`, and direct `[]byte` cloning, including source-storage detachment checks.
- No production parser code or additional test files were added.
- GitHub file-write confirmation is not a test result. Go tests, race, fuzz, vet, and coverage profiles remain unverified; Lexer / Parser 100% remains unmeasured.

### Increment 22 — verification outcome

- Read back the parser test file from `main`; the new fallback test is present and its spacing is normalized.
- Go CI run #1407 (`50250954343`, job `154985911892`) and Runner Diagnostic #721 (`50250954290`, job `154985911377`) both failed with no steps and no logs URL. Neither job reached checkout or ran a Go command.
- The local environment has Go 1.23.2, but cannot resolve github.com, so the repository cannot be cloned here.
- No Go tests, race, fuzz, vet, or coverage profile were executed. P22-04 remains pending; Lexer / Parser 100% coverage remains unmeasured and unverified.

### Increment 22 — retry attempt 2

- Re-ran failed jobs for Go CI #1407 and Runner Diagnostic #721. Both attempts again ended without steps or logs.
- No Go command or coverage artifact was produced; P22-04 remains pending.

## 2026-12-18 — Parser slice-clone capacity-tail coverage increment 23

- Archived `docs/plans/2026-12-18-parser-coverage-increment-23.md`.
- Extended the existing `TestCloneTokenValueWithoutSliceRegionRegistry` in `parser/parser_test.go` with capacity-tail cases for `[]any` and `[]byte`; the interface-slice case also checks a nested byte slice beyond the visible length.
- Assertions cover len/cap preservation, hidden-tail contents, and backing-storage detachment.
- No production code or additional test files were added. Go execution and coverprofiles remain pending; 100% Lexer / Parser coverage is not verified.

### Increment 23 — runner outcome

- Go CI #1408 and Runner Diagnostic #729 both failed before exposing any job steps or logs. No Go command or coverage artifact was produced.
- No repeated retry was issued for these no-step jobs. P23-05 remains pending; the code and test change remains committed on `main`.

## 2026-12-18 — Parser nil / empty slice-clone fallback coverage increment 24

- Extended `TestCloneTokenValueWithoutSliceRegionRegistry` in the existing `parser/parser_test.go` with typed-nil sequence/slice and non-nil zero-capacity slice cases.
- Assertions check dynamic type, nilness, and empty-slice state preservation.
- No production code or additional test file was added. Go execution and coverprofiles remain pending.

### Increment 24 — runner outcome

- Go CI #1409 and Runner Diagnostic #739 failed without job steps or logs. No Go test or coverage command ran.
- P24-05 remains pending; no repeated retry was issued for the no-step runner failure.

## 2026-12-18 — Parser binary-sequence fallback graph-clone coverage increment 25

- Extended the existing `TestCloneTokenValueWithoutSliceRegionRegistry` in `parser/parser_test.go` with a binary-sequence graph-clone case.
- The case checks distinct/shared clone identity, full-capacity object copying, nested byte-slice detachment, and a recursive back-reference in the capacity tail.
- No production code or additional test file was added. Go execution and coverprofiles remain pending.

### Increment 25 — runner outcome

- Go CI #1410 and Runner Diagnostic #749 failed with no job steps or logs. No Go command or coverage artifact was produced.
- P25-06 remains pending; no repeated retry was issued for the no-step runner failures.

## 2026-12-18 — Lexer token-span fuzz coverage increment 26

- Added `FuzzLexerTokenSpansAreMonotonicAndLossless` to the existing `lexer/lexer_test.go`.
- Seeded mixed PostScript text, comments, composite/string syntax, hex/ASCII85, binary introducers, and arbitrary control/high bytes.
- The target checks monotonic in-bounds token spans, exact source-text preservation, stable EOF, and bounded scanner progress.
- No production code or additional test file was added. Go execution and coverprofiles remain pending.

### Increment 26 — runner outcome

- Go CI #1411 and Runner Diagnostic #759 failed with no job steps or logs. No Go test, fuzz, or coverage command was executed according to the available job metadata.
- L26-06 remains pending; no repeated retry was issued for the no-step jobs.

## 2026-12-18 — Binary object sequence decoder fuzz increment 27

- Added `FuzzDecodeBinaryObjectSequenceRejectsMalformedPayloadsSafely` to the existing `lexer/lexer_test.go`.
- The target invokes the decoder directly with fuzzed token type, top-level count, header-size metadata, payload bytes, and byte-order flag.
- Successful decodes are checked for metadata preservation, non-nil results, sufficient object count, and in-range array references.
- No production code or additional test file was added. Go execution and coverprofiles remain pending.

### Increment 27 — runner outcome

- Go CI #1412 and Runner Diagnostic #769 failed with no job steps or logs. No Go test, fuzz, or coverage command was executed according to the available job metadata.
- B27-06 remains pending; no repeated retry was issued for the no-step jobs.

## 2026-12-18 — Parser AST composite-depth fuzz invariant increment 28

- Strengthened the existing arbitrary-token-stream Parser fuzz oracle to validate successful AST composite nesting against the configured maxDepth.
- Composite nodes increase depth; atom children do not. Existing AST-kind and child-shape assertions are retained.
- Change stays in `parser/parser_test.go`; no new test file or production code added. Execution and coverage remain pending.

### Increment 28 — runner outcome

- Go CI #1413 and Runner Diagnostic #779 failed with no job steps or logs. Available metadata provides no evidence that Go tests, fuzzing, or coverage ran.
- P28-04 remains pending; no repeated retry was issued for these no-step jobs.

## 2026-12-18 — PostScript name escape decoder fuzz increment 29

- Added `FuzzDecodeNameEscapesMatchesReference` to the existing `lexer/lexer_test.go`.
- The fuzz oracle compares `decodeName` against an independent byte-level implementation of the PostScript `#xx` escape grammar, including malformed/truncated escape rejection.
- No production code or additional test file was added. Go execution and coverage remain pending.

### Increment 29 — runner outcome

- Go CI #1414 and Runner Diagnostic #789 failed with no job steps or logs. Available metadata provides no evidence that Go tests, fuzzing, or coverage ran.
- L29-05 remains pending; no repeated retry was issued for these no-step jobs.

## 2026-12-18 — PostScript numeric grammar classification fuzz increment 30

- Added `FuzzPostScriptNumericGrammarClassification` to the existing `lexer/lexer_test.go`.
- An independent reference grammar checks radix integers, signed decimal integers, and decimal reals. The fuzz oracle compares `numericSyntax` and verifies `parseNumber` acceptance and finite-real output.
- No production code or additional test file was added. Go execution and coverage remain pending.

### Increment 30 — runner outcome

- Go CI #1415 and Runner Diagnostic #799 failed with no job steps or logs. Available metadata provides no evidence that Go tests, fuzzing, or coverage ran.
- L30-06 remains pending; no repeated retry was issued for these no-step jobs.

## 2026-12-18 — ASCII85 arbitrary-payload round-trip fuzz increment 31

- Added `FuzzASCII85RoundTripWithPostScriptWhitespace` to the existing `lexer/lexer_test.go`.
- Arbitrary binary payloads are ASCII85-encoded, interspersed with PostScript whitespace, and decoded through the Lexer. The oracle checks exact bytes, token source text, and EOF offsets.
- No production code or additional test file was added. Go execution and coverage remain pending.

### Increment 31 — runner outcome

- Go CI #1416 and Runner Diagnostic #809 failed with no job steps or logs. Available metadata provides no evidence that Go tests, fuzzing, or coverage ran.
- L31-06 remains pending; no repeated retry was issued for these no-step jobs.


## 2026-12-18 — ASCII85 PostScript whitespace correction increment 32

- 修正上一轮 ASCII85 fuzz 测试把 Vertical Tab 当作 PostScript 空白字符的问题。PostScript whitespace 为 NUL、HT、LF、FF、CR、Space。
- Fuzz target 现在只插入标准规定的六种空白字节；同一 ASCII85 测试区域增加 VT 拒绝回归断言。
- 生产 `isWhite` 本身正确，未作不必要修改；测试继续集中在 `lexer/lexer_test.go`。
- Go tests / fuzz / coverage 尚未执行；不将 CI runner 启动失败记为源码测试结果。


### Increment 32 — runner outcome

- Go CI #1418 and Runner Diagnostic #825 failed before runner allocation; Jobs API reports `runner_id=0` and `steps=[]`.
- No Go test, fuzz, or coverage command ran. L32-05 remains pending; this is not evidence of a source test failure or pass.


## 2026-12-18 — Parser homogeneous-array depth matrix increment 33

- 复核 Homogeneous Number Array 的复合节点深度语义，发现现有 enclosing-depth 测试只覆盖 ASCII array 父节点。
- 将既有测试扩展为 array / procedure / dictionary 三种父节点矩阵，分别断言 maxDepth=1 失败、maxDepth=2 成功。
- 测试继续集中在 `parser/parser_test.go`，没有生产代码改动或新增文件。Go tests / coverprofile 尚待 Runner 实际执行。


### Increment 33 — formatting and runner update

- Normalized the dictionary delimiter byte literal in the existing Parser test file.
- Runner Diagnostic #837 failed before runner allocation (`runner_id=0`, `steps=[]`). Go CI #1420 was queued at the latest check; no test or coverage result is available.


## 2026-12-18 — Parser BOS metadata boundary matrix increment 34

- BOS 元数据审计补齐 Type 2 fixed-point scale 上界：现有拒绝测试验证 32，本轮增加 31 应被接受的直接回归测试。
- 不支持 BOS object type 的拒绝用例由 Type 7 扩展为 Type 7、Type 8。
- 所有测试仍集中在 parser/parser_test.go，没有生产代码变更或新增测试文件。Go 执行和 coverprofile 仍待可用 Runner。


### Increment 34 — runner outcome

- Go CI #1421 (run 50254562537) failed before runner allocation; Jobs API reports runner_id=0 and steps=[]. No checkout, Go test, or coverage command ran. P34-06 remains pending; this is an infrastructure failure, not a source test result.


## 2026-12-18 — Parser BOS empty-reference boundary increment 35

- 审计 BinaryArrayReference 半开区间边界，补齐 Offset 恰等于对象数量且 Length=0 的合法接受用例；既有负向测试继续覆盖 offset 超出末尾的拒绝行为。
- 为现有 Parser fuzz target 添加 selector 161（普通子数组引用）、172（自引用）、62（尾部空区间）种子，且对应 top-level count 有效。
- 测试仍集中在 parser/parser_test.go，无生产代码改动或新增测试文件。Go 执行与 coverprofile 待 Runner 恢复。


### Increment 35 — runner outcome

- Go CI #1422 (run 50254909268) failed before runner allocation; Jobs API reports runner_id=0 and steps=[]. No checkout, Go test, fuzz seed, or coverage command ran. P35-07 remains pending; this is an infrastructure failure, not a source test result.


## 2026-12-18 — Parser atom-payload non-atomic kind matrix increment 36

- 直接覆盖 validateAtomPayload 对非原子 Token 的默认分支，涵盖 EOF、Illegal、复合分隔符、BOS、Homogeneous Number Array 和未知 kind。
- 该 helper 的 fallback 仅表示“不属于原子 payload 校验范围”，并不放宽 parseObject 对非法/未知 Token 的拒绝。
- 测试集中在 parser/parser_test.go；无生产代码改动或新增测试文件。Go 执行与 coverprofile 待验证。


## 2026-12-18 — Parser malformed atomic payload cursor invariant increment 37

- 直接审计并锁定 parseObject 的原子 payload 失败路径：validateAtomPayload 在 p.pos++ 前运行。
- 表驱动覆盖十类原子 Token 的错误 payload，并检查 SyntaxError.Position 与 cursor unchanged invariant。
- 测试集中在 parser/parser_test.go；无生产代码改动或新增测试文件。Go 执行与 coverprofile 待验证。


### 增量 37 Runner 结果

- Go CI #1424（Run 50255425926）未分配 Runner，Jobs API 为 runner_id=0、steps=[]；P37-06 继续待执行，当前没有 Go 测试或 coverprofile 结果。


## 2026-12-18 — Parser BOS UTF-8 byte-length metadata increment 38

- 新增 TestBinaryObjectNodeUsesByteLengthForUTF8PayloadMetadata，覆盖 Type 3 / 6 / 5 多字节 UTF-8 payload。
- 验证正确字节长度接受、错误 rune-count 长度拒绝，并确认成功物化的 AST atom 保留原始字符串。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 待实际执行。


### 增量 38 Runner 结果

- Go CI #1425（Run 50255686736）未分配 Runner，Jobs API 为 runner_id=0、steps=[]；P38-06 继续待执行，当前没有 Go 测试或 coverprofile 结果。


## 2026-12-18 — Parser BOS reachable-record validation increment 39

- 新增 TestParseBinaryObjectSequenceValidatesOnlyMaterializedRecords，成对验证未引用 Type 7 尾记录不参与顶层物化、被数组引用的 Type 7 尾记录必须报错。
- 错误路径同时断言不返回部分 Program；仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 待实际执行。


### 增量 39 Runner 结果

- Go CI #1426（Run 50255934093）未分配 Runner，Jobs API 为 runner_id=0、steps=[]；P39-06 继续待执行，当前没有 Go 测试或 coverprofile 结果。


### 增量 40：BOS 空名称载荷边界

- 新增 TestBinaryObjectNodeAcceptsEmptyNamePayloadBoundaries，验证普通空名称、已解析系统名称（可执行/字面/立即求值）和未解析空编码系统名称的 AST Token 类型及 Executable 属性。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 待实际执行。


### 增量 40 Runner 结果与复核

- Go CI #1427（Run 50256220436）未分配 Runner，Jobs API 为 runner_id=0、steps=[]；P40-06 待执行，没有 Go 测试或 coverprofile 结果。
- 复核后将一个 Type 3 默认字面名称用例的名称修正为 empty ordinary literal name，测试行为未变。


### 增量 41：Lexer 超大 Radix Base 边界

- 扩展 TestNumericSyntaxHelpers、TestParseNumberRadixAndDecimalConversionBoundaries 与 TestLexNumericValuesOutsideImplementationRange，覆盖超大 radix base 前缀导致 strconv.Atoi 溢出：不分类为数值语法、parseNumber 拒绝、Lexer.Next 回退为普通 Name。
- 仅修改 lexer/lexer_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 待实际执行。


### 增量 41 Runner 结果

- Go CI #1430（Run 50256546758）未分配 Runner，Jobs API 为 runner_id=0、steps=[]；未执行测试或覆盖率命令。P41-06 待执行，不将其记为源码测试失败或通过。


## 2026-12-18 — Parser BOS recursive source-span invariant increment 42

- 在既有 parser/parser_test.go 增加 TestParseBinaryObjectSequencePreservesSourceSpanAcrossMaterializedGraph。
- 构造两层嵌套 BOS 数组及整数叶节点，验证每个递归物化节点保留根 BinaryObjectSequence Token 的 Start / End 源位置。
- 同时验证外层 executable array 与内层 literal array 的 Executable 属性独立保留。
- 未修改生产代码、未新增测试文件；计划归档至 docs/plans/2026-12-18-parser-coverage-increment-42.md。
- Go tests 与 Parser coverprofile 尚未实际执行；100% Lexer / Parser 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser BOS materialization cursor invariant increment 43

- 在既有 parser/parser_test.go 增加 TestParseBinaryObjectSequencePreservesCursorOnMaterializationFailure。
- 覆盖三种失败位置：后续顶层原子记录载荷非法、嵌套数组引用中的子记录载荷非法、后续顶层数组引用越界。
- 每组断言返回 *SyntaxError、错误位置指向 BOS token 起点，且 Parser.pos 保持 0；保护 parseObject 在整个 BOS 物化成功后才提交游标的事务边界。
- 未修改生产代码、未新增测试文件；计划归档至 docs/plans/2026-12-18-parser-coverage-increment-43.md。
- Go tests 与 Parser coverprofile 尚未实际执行；100% Lexer / Parser 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser nested composite cursor rollback increment 44

- 扩展 TestCompositeDepthIsRestoredAfterEveryExit：成功的数组/字典解析必须消费全部输入 token；所有失败路径必须将游标恢复至起始位置 0。
- 新增嵌套数组子节点错误、嵌套字典内数组子节点错误两种情况，验证内层解析失败后外层也回滚整个复合对象，而不是停留在内层 opening token 之后。
- 保留每个场景 depth 从 2 进入并恢复为 2 的断言，联合保护 Parser 游标与深度两类状态。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件；计划归档 docs/plans/2026-12-18-parser-coverage-increment-44.md。
- Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser EOF terminal-token invariant increment 45

- 审计 Parser.parse() 的 EOF 分支：遇到 EOF 后先消费 EOF，再检查 token slice 是否还有尾随内容；尾随 token 必须拒绝。
- 新增 TestParseRejectsTokensAfterEOFAtEOFPosition，覆盖有效 token + EOF + 尾随 token 的输入，断言 Parse 返回 nil Program、*SyntaxError、消息为 tokens found after EOF，且错误位置指向 EOF token。
- 与既有 TestParseMissingEOFReportsEndPosition 形成 EOF 存在性/终止性边界配对。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件；计划归档 docs/plans/2026-12-18-parser-coverage-increment-45.md。
- Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser EOF cursor and cached-failure increment 46

- 强化 TestParseRejectsTokensAfterEOFAtEOFPosition：EOF 和尾随整数分别设置不同位置，证明诊断精确指向 EOF。
- 新增游标断言：遇到 EOF 后发现尾随 Token，p.pos 应为 2（紧接 EOF），不得消费尾随 Token。
- 重复调用 Parse，断言返回同一个缓存错误对象，且游标仍保持 2，覆盖该失败路径的缓存稳定性。
- 继续复用 parser/parser_test.go，无新增测试文件；归档 docs/plans/2026-12-18-parser-coverage-increment-46.md。
- Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser cached-success cursor increment 47

- 审查成功 Parse 的缓存测试：已有并发调用共享 Program 指针的断言，但未明确检查解析游标是否已到达 EOF 后、缓存成功是否保持游标稳定。
- 强化 TestParseConcurrentCallsShareCachedResult：并发调用结束后断言 p.pos == len(tokens)；再执行一次顺序 Parse，断言无错误、Program 指针与首次结果相同，且游标不变。
- 复用 parser/parser_test.go，无新增测试文件；归档 docs/plans/2026-12-18-parser-coverage-increment-47.md。
- Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser token-slice snapshot isolation increment 48

- 审查 New / NewWithMaxDepth 的快照逻辑：既有用例覆盖可变 payload 与共享底层存储，但未显式验证调用方修改原始 Token slice 和 Token struct 元数据不会影响 Parser。
- 新增 TestNewDetachesTokenSliceAndTokenMetadata：New 后修改原始 Token 的 Kind、Text、Value、Start、End，并替换 EOF 条目；断言 Parse 仍成功，AST 保留原整数 Token 的值、文本和源位置。
- 测试集中在 parser/parser_test.go，无新增测试文件；计划归档 docs/plans/2026-12-18-parser-coverage-increment-48.md。
- Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser precondition state invariants increment 49

- 审查 parseComposite / parseDictionary 的防御性前置条件测试。原测试已覆盖错误类别，但仅深度限制场景检查状态未变化。
- 扩展 TestParseCompositePreconditionErrors 与 TestParseDictionaryPreconditionErrors：对每个非 nil Parser 的拒绝路径断言游标保持 0，depth 保持调用前值。
- 覆盖空流、无效 composite NodeKind、错误 closing token、错误 opener、字典错误 opener、深度限制等场景。
- 测试集中在 parser/parser_test.go，无新增文件。Go tests / coverprofile 尚未实际执行。


## 2026-12-18 — Parser cursor and end-position boundaries increment 50

- 审查 current() / endPosition() 的边界分支，补充此前没有集中覆盖的负游标、越界游标、nil receiver 和空 Token 流组合。
- 新增 TestParserCurrentAndEndPositionBoundaries：检查有效游标返回当前 Token；负数及越界游标返回 false；endPosition() 分别使用当前 Token.Start、最后 Token.End 或空位置；确认辅助函数不推进游标。
- 测试集中在 parser/parser_test.go，无新增文件。Go tests / coverprofile 尚未实际执行。


## 2026-12-18 — Lexer trivia-only EOF positions increment 51

- 审查既有空白和注释测试，发现混合内容路径已覆盖，但缺少聚焦验证 All() 对纯 trivia 输入只产生 EOF 及其最终位置的表格测试。
- 新增 TestLexAllTriviaReturnsSingleEOFAtFinalPosition：覆盖空输入、空白、注释到 EOF、CRLF 与 Form Feed 终止注释；检查 token 数量、EOF 类型及 Start/End 位置。
- 测试集中在 lexer/lexer_test.go，无新增文件。Go tests / coverprofile 尚未实际执行。


## 2026-12-18 — Lexer opaque-CR continuation increment 52

- 审计 lexer/binary.go 的 advanceOpaque 与 lexer/lexer.go 的 advance：opaque payload 末尾 CR 会设置 pendingCR；后续字节为 LF 时与 CR 合并，非 LF 时应清除 pendingCR 并按普通字节计数。
- 在现有 lexer/lexer_test.go 新增 TestAdvanceAfterOpaqueCRDistinguishesFollowingBytes，覆盖普通 advance / opaque advance 两条非 LF 延续路径及其后的 LF 行号变化。
- 仅增加测试和计划记录，无生产逻辑改动、无新增测试文件。Go 测试与 coverage 尚未运行，未宣称覆盖率提升或 100% 达标。


## 2026-12-18 — Parser payload graph discovery increment 53

- 审计 parser/parser.go 的 prepareTokenSliceClones：补齐 nil / cap=0 的 any 与 byte 切片、nil BOS 指针、BOS Objects=nil、seenSequences 自引用短路、空 values 输入的显式回归用例。
- 在既有 parser/parser_test.go 新增 TestPrepareTokenSliceClonesSkipsEmptyPayloadsAndTerminatesSequenceCycles；不创建新测试文件。
- 仅增加测试与归档文档，无生产代码改动。Go 测试和 coverage 尚未运行，未宣称覆盖率提升或 100% 达标。


## 2026-12-18 — Parser empty BOS object-table increment 54

- 审计 `cloneTokenValueWithSeen` 对 `BinaryObjectSequence.Objects` 的 nil / non-nil 分支。
- 新增 TestCloneTokenValuePreservesNonNilEmptyBinaryObjectTable，锁定“已分配但为空”的对象表克隆后仍保留非 nil 语义，并验证序列本身已脱离原对象。
- 测试集中在 parser/parser_test.go；没有生产代码改动或新增测试文件。测试执行和覆盖率采集待可用 Go runner。


## 2026-12-18 — Parser zero-length BOS capacity-tail increment 55

- 审计 cloneTokenValueWithSeen 对 BinaryObjectSequence.Objects 的容量尾部遍历：即使 len=0，只要 cap>0，Objects[:cap] 中的对象和值也需要被克隆，避免后续扩容可见的数据仍与原对象共享可变存储。
- 新增 TestCloneTokenValueDetachesZeroLengthBinaryObjectCapacityTail，覆盖记录存储分离、嵌套 byte slice 分离及修改隔离。
- 测试集中在 parser/parser_test.go；没有生产代码改动或新增测试文件。Go 测试和 coverage 待可用 runner 执行。


## 2026-12-18 — Parser empty byte payload increment 56

- 对已有 byte-slice capacity 与 BOS capacity-tail 测试进行差异审计，补充此前未单独锁定的组合边界：Objects 的可见长度为 0、容量为 1，隐藏记录中保存非 nil、len=0、cap>0 的 []byte。
- 新增 TestCloneTokenValueDetachesEmptyBytePayloadInZeroLengthObjectTail，检查 payload 容量保留、底层存储隔离，以及源/克隆两侧通过 reslice 写入互不影响。
- 测试集中在 parser/parser_test.go；没有生产代码改动或新增测试文件。Go 测试和 coverage 待可用 runner 执行。


## 2026-12-18 — Parser interior empty slice views increment 57

- 审计既有空切片容量与偏移重叠视图测试，发现此前空视图覆盖的是 backing 起点，未明确覆盖 interior offset 的零长度视图先于 wider view 被发现这一组合。
- 新增 TestCloneTokenValuePreservesInteriorEmptyViews，覆盖 []any 和 []byte，验证 len=0/cap=3、reslice 后共享正确偏移、克隆内写入可见以及源数据隔离。
- 测试集中在 parser/parser_test.go；没有生产代码改动或新增测试文件。Go 测试和 coverage 待可用 runner 执行。


## 2026-12-18 — Parser transitive overlapping slice views increment 58

- 复核发现原有 `TestCloneTokenValueMergesTransitiveOverlappingSliceRegions` 的第三段视图 cap=0，且对第二段 cap=2 的视图访问索引 2，无法正确覆盖目标路径。将其强化为合法的三段传递重叠视图，覆盖 []any / []byte：第二段扩展首个 region，第三段再次扩展合并后的 region；删除本轮重复新增的测试函数。
- 验证容量保留、跨视图偏移别名、克隆内部写入可见性，以及原始 backing storage 与克隆隔离。
- 未修改生产代码，未新增测试文件。Go tests / coverprofile 尚未实际执行；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。
- P58-04 / P58-05 保持 Pending；CI Runner 基础设施故障不阻塞后续开发。

- 增量 58 复核修正：第三段视图使用 `backing[5:6:8]`，合法构造 len=1/cap=3 的目标视图；已合并到原有测试函数，避免重复测试。


## 2026-12-18 — Parser []any cross-BOS identity increment 59

- 对照已有 TestCloneTokenValuePreservesByteSliceIdentityAcrossBinarySequence，发现顶层 payload 与 BOS Objects 嵌套 payload 之间的共享 backing 仅对 []byte 有直接回归覆盖，缺少 []any 对应场景。
- 新增 TestCloneTokenValuePreservesAnySliceIdentityAcrossBinarySequence，验证跨容器共享身份、len/cap、容量尾部别名、克隆内部双向写入可见，以及源 backing 隔离。
- 测试集中在 parser/parser_test.go；无生产代码改动、无新增测试文件。Go tests / coverprofile 尚未实际执行。
- P59-04 / P59-05 保持 Pending；不将无 Runner 执行证据的 CI 状态视为源码测试结果。


## 2026-12-18 — Parser cross-token []any/BOS identity increment 60

- 审计 NewWithMaxDepth：构造 Parser 时先对所有 Token payload 执行一次图预扫描，再通过共享 slices / byteSlices / sequences 注册表克隆，确保跨 Token 别名可保留。
- 新增 TestNewPreservesSharedAnySliceIdentityAcrossBinarySequenceTokens，验证同一 []any backing 同时出现在第一个 Token 顶层 payload 和第二个 Token 的 BOS Objects payload 时，克隆后仍共享同一底层数组；检查 len/cap、跨容器修改可见、容量尾部别名及调用方源数据隔离。
- 测试集中在 parser/parser_test.go；无生产代码改动、无新增测试文件。Go tests / coverprofile 尚未实际执行。
- P60-04 / P60-05 保持 Pending；Lexer / Parser 100% 语句覆盖率未验收。

## 2026-12-18 — Parser default max depth increment 61

- 审计 NewWithMaxDepth 的 maxDepth < 1 分支，补充零值与负值输入的构造器回归测试，并验证 New 使用默认深度 256。
- 新增 TestNewWithMaxDepthUsesDefaultForNonPositiveValues 与 TestNewUsesDefaultMaxDepth，均位于 parser/parser_test.go。
- 无生产代码改动、无新增测试文件。Go tests / coverprofile 尚未实际执行；P61-04 / P61-05 Pending。

## 2026-12-18 — Parser default-depth test consolidation increment 62

- 复核发现 Increment 61 的两个构造器测试与既有 TestNewWithMaxDepthNonPositiveUsesDefaultLimit 重复。将 -256 纳入既有行为测试矩阵，删除重复测试函数，避免冗余测试。
- 保留实际解析行为验证：非正深度限制使用默认 256，允许 256 层并拒绝 257 层。
- 变更仅涉及 parser/parser_test.go 和归档文档；无生产代码改动、无新增测试文件。Go tests / coverprofile 未执行。
- Increment 62 补充：将 -256 同时加入 TestParseDefaultDepthForNonPositiveLimit，确保一般解析入口也覆盖该非正深度回退值。具体修正提交 `b4836d297c97851c6c12366b1449e3504d3805eb`。

## 2026-12-18 — Parser BOS length metadata increment 63

- 对照 binaryObjectNode 的对象类型元数据校验分支与已有测试，补充非法长度值测试，避免只覆盖 payload 类型错误而遗漏 length / scale metadata 守卫。
- 新增 TestParseBinaryObjectSequenceRejectsInvalidObjectLengthMetadata，覆盖 null、mark、integer、real fixed-point scale、name、encoded system-name sentinel、boolean、string 和 immediately evaluated name 的元数据错误。
- 测试集中在 parser/parser_test.go；无生产代码改动、无新增测试文件。Go tests / coverprofile 未实际执行。

## 2026-12-18 — Parser test consolidation increment 64

- 复核 Increment 63 后发现其测试矩阵与既有 TestBinaryObjectNodeRejectsInvalidLengthMetadata 完全重复，已删除重复函数，避免无意义扩大测试文件。
- 将九种非法元数据的具体 SyntaxError 消息断言合并进原测试。无生产代码改动、无新增测试文件；Go tests / coverprofile 未实际执行。

## 2026-12-18 — Parser branch audit increment 65

- 重新审计 parser/parser.go 与 parser/parser_test.go。主要分支组已有对应测试主题，包括 token dispatch、composite rollback/depth、BOS object/reference graph、payload cloning、Parse cache/concurrency。
- 为避免重复堆积测试，本轮不添加测试或生产代码；将静态审计结果及覆盖率证据边界归档。静态对应不能证明语句已执行，仍需真实 coverprofile。

## 2026-12-18 — CI trigger cleanup increment 66

- 审计发现 Runner Diagnostic 对 `docs/**` 的路径过滤会令纯文档归档也消耗 runner，而 Go CI 本身已排除文档路径。
- 已移除 Runner Diagnostic push / pull_request 的 `docs/**` 触发；保留 Go 源码、模块文件、workflow 变更和手动触发。未改 Go 源码或测试。
- 此项只减少 CI 触发噪声，不代表 hosted runner allocation 故障已修复。


## 2026-12-18 — Parser/Lexer evidence-first coverage audit increment 67

- 对照 `parser/parser.go`、`lexer/lexer.go`、`lexer/binary.go` 与现有测试函数清单复核主要分支主题，避免在缺少运行覆盖率报告时继续堆积重复用例。
- 确认同模块测试仍分别集中在 `parser/parser_test.go` 与 `lexer/lexer_test.go`，没有增加测试文件。
- 仅归档审计与下一步验收任务；没有 Go 源码或测试逻辑变更。真实 go test / race / vet / fuzz / coverprofile 仍待 Runner，100% 未验收。


## 2026-12-18 — Runner failure isolation increment 68

- 检查最近的 Go CI run `50265443279` 与 Runner Diagnostic run `50265443372`；两个 job 均失败，GitHub 未返回任何 steps（`steps: null`），因此失败发生在 runner 执行 job 步骤之前。
- 该结果不能证明源码或测试失败，也没有可用 coverprofile。保持模块测试文件集中，不猜测未覆盖语句。
- 本轮只归档 CI 诊断与后续任务，不改 Go 源码、不新增测试文件；100% 目标仍待真实运行验收。


## 2026-12-18 — CI retry increment 69

- 对 Go CI run `50265443279` 与 Runner Diagnostic run `50265443372` 执行失败任务重试（attempt 2）。Go CI job `155037056070` 与诊断 job `155037113867` 均再次失败，且 steps 为 null。
- 因无任何 job step 执行，无法获得测试、覆盖率、race、vet 或 fuzz 结果；不能将该失败归因于代码。
- 不新增测试文件、不虚构覆盖率；后续继续开发，待 Runner 可用后以真实 coverprofile 补齐未覆盖语句。


## 2026-12-18 — ParseSource API increment 70

- 在 parser/parser.go 新增 `ParseSource([]byte)`，提供源码字节到 Program 的单一入口；词法错误不包装，语法错误保持 SyntaxError。
- 在 parser/parser_test.go 增加 TestParseSourceEndToEnd，覆盖有效嵌套结构、nil 输入、LexError 和 SyntaxError；README 补充中英文 API 示例及仅解析不执行的说明。
- 源码提交触发 Go CI `50266600998` 和 Runner Diagnostic `50266601011`，均在步骤执行前失败、无 steps。尝试本地 clone 因 github.com DNS 不可解析失败；没有测试执行或覆盖率报告。
- 新增增量归档；不宣称测试通过或 100% 覆盖率达标。


## 2026-12-18 — Resolver-aware ParseSource increment 71

- parser 增加 `ParseSourceWithSystemNameResolver`，串联带 SystemNameResolver 的 Lexer 与 Parser；`ParseSource` 保持原行为并委托新入口。
- 复用并调整 parser/parser_test.go 中的 BOS system-name end-to-end 测试，验证解析器 API 能处理 resolved Type 3 / Type 6 名称；README 增补说明。
- Go CI `50266905188` 和 Runner Diagnostic `50266904926` 均失败且没有 job steps。未运行测试、静态检查或覆盖率采集；不宣称测试通过。
- 新增 Increment 71 计划归档。Lexer / Parser 100% 语句覆盖率仍待真实 profile 验收。


## 2026-12-18 — PostScript object model increment 72

- 创建 object/object.go：定义 PostScript 对象种类、结构、程序容器及 Parser Program 转换入口；转换不执行代码。
- 创建 object/object_test.go，集中验证 scalar / composite / name attribute / source span / encoded system name / empty program / malformed payload / null / mark / recursion guard。
- 对外文档 README 中英文已更新。Go CI `50267259545` 与 Runner Diagnostic `50267259472` 无 steps，测试与覆盖率没有真实执行结果，不宣称通过。
- 增量计划已归档；Lexer / Parser 100% 语句覆盖率仍待真实 profile。


## 2026-12-18 — Runtime dictionary increment 73

- 新增 object/dictionary.go，提供有序、固定容量的 Dictionary 与 Entry，支持 Get / Put / Delete / Len / Capacity / Entries。
- 对 scalar key 做类型和 payload 校验，明确拒绝尚无引用身份语义的复合键；测试统一追加至 object/object_test.go。
- README 与增量计划已更新。Go CI `50267673292` 和 Runner Diagnostic `50267673343` 的 job steps 均为 null，未执行测试或覆盖率采集。


## 2026-12-18 — Runtime arrays and strings increment 74

- 新增 object/composite.go：运行时 Array / String 容器和单向收紧的访问属性；数组/字符串 interval 共享底层存储，继承权限，快照独立复制。
- 测试统一追加 object/object_test.go；README 和增量计划已更新。
- Go CI `50268305120`、Runner Diagnostic `50268305187` 的 steps 均为 null，未获得实际 Go 测试或覆盖率结果。


## 2026-12-18 — VM stacks and execution context increment 75

- 新增 vm/vm.go：有界 OperandStack、支持顶层优先查找和遮蔽的 DictionaryStack，以及管理独立栈状态与执行预算的 ExecutionContext。
- 新增 vm/vm_test.go，集中验证栈顺序、边界、nil、字典遮蔽、键错误、零容量和预算耗尽；README 中英文同步更新。
- Go CI `50268679458`、Runner Diagnostic `50268679350` 已触发，归档时仍排队。未执行本地 Go 测试或覆盖率采集，不宣称通过。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-75.md`。


## 2026-12-18 — Core operator registry increment 76

- 新增 vm/operator.go：OperatorRegistry 和标准 dup / exch / pop / clear / add / sub / mul / div。
- 整数加减乘使用精确 big.Int 中间结果，避免 int64 溢出；除法结果为 Real。运算符参数校验失败或除零时不改变操作数栈。
- 测试追加到 vm/vm_test.go；README、开发计划、状态与本增量归档同步更新。
- Go CI `50269113932` 与 Runner Diagnostic `50269113824` 的 steps 均为 null；本地 clone 因 DNS 失败，未取得真实 Go 测试或格式化结果。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-76.md`。


## 2026-12-18 — VM execution loop increment 77

- 新增 vm/execution.go：ExecutionStack、Interpreter 与对象程序执行循环；过程按源码顺序展开，可执行名称分派运算符或通过字典栈解析。
- 在既有 vm/vm_test.go 增加过程顺序、字典名称解析、字面名称、未定义名称、预算耗尽和执行栈边界测试。
- 新增增量计划归档。未执行 Go 测试、gofmt、race、vet、fuzz 或 coverprofile；CI 故障继续按要求不阻塞源码推进。


## 2026-12-18 — VM dictionary operators increment 78

- 扩展 vm/operator.go，新增 dict / def / begin / end / currentdict / load；实现字典创建、当前字典定义、字典栈作用域、当前字典读取和字典查找。
- 在既有 vm/vm_test.go 增加正常路径、容量、类型错误、栈下溢和失败时操作数保持测试；没有增加测试文件。
- 新增 Increment 78 计划归档。当前未执行 Go 测试、格式化、race、vet、fuzz 或覆盖率采集，不宣称通过。


## 2026-12-18 — VM dictionary lookup increment 79

- 调整解释器名称分派顺序：字典查找优先，内置 OperatorRegistry 仅作为未命中回退，使用户定义可覆盖内置操作符。
- 新增 DictionaryStack.Find、store、where，覆盖最近定义更新、当前字典回退和 where 布尔结果。
- 所有 VM 测试继续集中于 vm/vm_test.go；计划已归档。
- 未执行 Go 测试、gofmt、race、vet、fuzz 或 coverprofile，不宣称通过。


## 2026-12-18 — VM standard dictionary bootstrap increment 80

- 新增 OperatorKind 和标准字典初始化：systemdict 收录 OperatorRegistry 内的可执行运算符对象，userdict 位于字典栈顶；解释器自动初始化空且容量足够的字典栈。
- 新增 systemdict / userdict 操作符；系统字典内的 OperatorKind 直接分派到注册表，避免名称解析重复计费。
- 在 vm/vm_test.go 增加初始化、内置运算符、访问操作符和自定义字典栈保留测试；未新增测试文件。
- 增量计划已归档。未执行 Go 测试、gofmt、race、vet、fuzz 或 coverprofile，不宣称通过。


## 2026-12-18 — VM exec and bind semantics increment 81

- 更正过程对象执行模型：ProcedureKind 字面量保留在 operand stack，`exec` 或 executable name 调用才展开过程体；执行栈批量调度预检容量，避免容量不足时部分压入。
- 新增可执行数组调度、`exec` 和递归 `bind`；bind 只将解析为 OperatorKind 的可执行名称固化为运算符对象。
- 新增测试覆盖过程字面量、显式 exec、字典过程调用、可执行数组、嵌套绑定、绑定后遮蔽稳定性和失败路径；仍集中在 vm/vm_test.go。
- 计划已归档。尚未执行 gofmt、Go 测试、race、vet、fuzz 或 coverprofile，不宣称通过。

- Increment 81 验证诊断：Go CI `50271127223` 与 Runner Diagnostic `50271127206` 均 `runner_id=0`、`steps=0`；工作容器存在 Go 1.23.2，但无法连接 GitHub 克隆源码，因此尚未执行 gofmt / go test / race / vet / fuzz / coverprofile。
- 最新 Increment 81 代码提交 `e9e4441` 的 Go CI `50271310574` / Runner Diagnostic `50271310632` 仍在 Runner 启动前失败（`runner_id=0`、`steps=0`）。


## 2026-12-18 — VM control flow increment 82

- 实现条件分支 `if` / `ifelse`、计数循环 `repeat`、无限循环 `loop`、`exit`、`stop` / `stopped`。
- 控制流不递归调用 Interpreter.Execute；内部 marker 与过程体在 bounded ExecutionStack 上调度。marker 也计入执行预算，覆盖空循环的预算终止。
- `exit` 仅移除最近 repeat / loop 作用域；`stop` 展开最近 stopped 作用域并返回 true；stopped 正常完成返回 false。
- 新增测试集中在 vm/vm_test.go：条件分支、repeat 0/1/4 次、循环与嵌套退出、stopped 两种路径、类型错误不消费操作数、预算与容量边界。
- 计划已归档；尚未执行 gofmt、Go 测试、race、vet、fuzz 或 coverprofile，不宣称通过。
- Increment 82 CI 诊断：最新 Go CI `50271819426` / Runner Diagnostic `50271819453` 均 `runner_id=0`、`steps=0`；Go 1.23.2 可用但 GitHub 网络不可达，未执行 gofmt / go test / race / vet / fuzz / coverprofile。


## 2026-12-18 — VM arrays and operand-stack increment 83

- 在标准 OperatorRegistry 注册数组和栈操作符：array、length、get、put、aload、astore、copy、index、roll、mark、cleartomark、counttomark。
- 数组操作同时兼容 `object.Array` 引用式存储与解析对象的 Children 存储；字符串 get/put 支持 byte index。
- 修复 `object.NewArray` 的零值初始化问题，明确将每个元素设置为 `NullKind`；length 对 ExecuteOnly 数组可用。
- 测试新增并集中于 vm/vm_test.go，涵盖正常路径、栈效果、边界、访问限制、类型错误和失败时操作数保留。
- 未运行本地 Go 测试，测试状态不标记为通过。
- Increment 83 CI 诊断：最新 Go CI `50272637624` / Runner Diagnostic `50272637485` 均 `runner_id=0`、`steps=0`；Go 1.23.2 可用但 GitHub 网络不可达，未执行 gofmt / go test / race / vet / fuzz / coverprofile。
- Increment 83 最新 CI：Go CI `50272774113` / Runner Diagnostic `50272774106` 均未启动 Runner（`runner_id=0`、`steps=0`），未产生任何测试步骤结果。


## 2026-12-18 — VM strings, intervals, search, and equality increment 84

- 注册并实现 string、getinterval、putinterval、search、anchorsearch、eq、ne。
- 字符串和数组区间共享底层存储；字符串按 byte 访问。search 返回顺序遵循 PostScript 栈约定，并预检成功结果的额外栈空间。
- 运行时将源字符串字面量规范化为 `object.String`，同时规范化从字典/数组加载的字符串，保证可变字符串操作可用。
- equality 支持 integer-real 比较、字符串内容比较、数组/字典引用身份比较和标量比较。
- 测试集中于 vm/vm_test.go，新增共享存储、搜索、anchorsearch、eq/ne、错误栈保留和搜索容量测试。
- 未执行本地 gofmt / go test / race / vet / fuzz / coverprofile；CI 诊断后续补录。
- Increment 84 CI 诊断：Go CI `50273493390` / Runner Diagnostic `50273493583` 均 `runner_id=0`、`steps=0`；容器无法解析 github.com，未执行 gofmt / go test / race / vet / fuzz / coverprofile。
- Increment 84 最新 CI：Go CI `50273708523` / Runner Diagnostic `50273708536` 均未启动 Runner（`runner_id=0`、`steps=0`）；新增 string putinterval 和空搜索边界测试；本地 gofmt / go test / race / vet / fuzz / coverprofile 未执行。


## 2026-12-18 — VM object types, access control, and conversions increment 85

- 注册 type / readonly / executeonly / noaccess / cvx / cvlit / cvi / cvr / cvn。
- Dictionary 增加单向访问权限，Get / Put / Delete 遵循权限；Array 增加可执行内容快照接口，executeonly 数组保持可执行。
- 运行时字面量数组物化为引用式数组，dup 别名共享访问权限；字符串规范化逻辑保留。
- 新增对象类型映射、名称/复合对象执行属性转换、整数/实数/数值字符串转换及 string-to-name。
- 测试追加至 vm/vm_test.go；未执行 gofmt / go test / race / vet / fuzz / coverprofile。
- cvs / cvrs 暂缓，等待明确字符串缓冲区写入和结果子串的 PostScript 语义。
- Increment 85 CI 诊断：Go CI `50274324296` / Runner Diagnostic `50274324400` 均 `runner_id=0`、`steps=0`；容器 Go 1.23.2 存在，但 GitHub DNS 解析失败，未执行 gofmt / go test / race / vet / fuzz / coverprofile。
- Increment 85 补充 `cvlit` procedure-to-literal-array 转换及测试；最新 Go CI `50274615341` / Runner Diagnostic `50274615382` 均 `runner_id=0`、`steps=0`。


## 2026-12-18 — VM string formatting and executable strings increment 86

- 增加 execute-only-safe String.ExecutableBytes；扩展 exec，使可执行字符串通过项目 lexer/parser/object.Convert 路径解析并按源顺序执行。
- 新增 cvs / cvrs，执行缓冲区写入容量与权限检查，返回共享有效前缀；cvrs 支持 2..36 进制整数。
- 测试集中追加至 vm/vm_test.go，覆盖格式化、负数、int64 最小值、缓冲区不足、只读缓冲区、非法进制、执行字符串和解析失败时保留操作数。
- 未执行 gofmt / go test / race / vet / fuzz / coverprofile。
- Increment 86 CI 诊断：Go CI `50275065948` / Runner Diagnostic `50275066077` 均 `runner_id=0`、`steps=0`；本地 Go 1.23.2 可用但 GitHub DNS 解析失败，未执行 gofmt / go test / race / vet / fuzz / coverprofile。


## 2026-12-18 — VM relational and boolean operators increment 87

- 在标准 OperatorRegistry 注册并实现 `lt` / `le` / `gt` / `ge`，支持 Integer / Real 组合。混合数值比较通过 `big.Rat` 精确比较，避免大整数经 float64 转换后丢失低位精度。
- 新增 `and` / `or` / `xor` / `not`：Boolean 使用逻辑语义，Integer 使用按位语义；拒绝混合类型和错误 payload。
- 测试集中追加至 `vm/vm_test.go`，覆盖正常路径、int64 精度边界、NaN、类型错误、栈效果和失败时操作数保留；没有新增测试文件。
- 本轮源码与测试已写入，但当前未执行 gofmt / go test / race / vet / fuzz / coverprofile；不能标记测试通过。CI Runner 启动前失败不阻塞后续开发。


## 2026-12-18 — VM bitshift operator increment 88

- 注册并实现 `bitshift`，支持正向左移、负向算术右移、64 位边界和 MinInt64 位移量；非法类型与 malformed payload 不消费操作数。
- 新增测试追加到既有 `vm/vm_test.go`，保持 VM 测试集中管理。
- 增量计划已归档。当前未执行 gofmt / go test / race / vet / fuzz / coverprofile，不宣称测试通过；Lexer / Parser 100% 语句覆盖率仍待真实 profile 验收。


## 2026-12-18 — VM unary numeric operators increment 89

- 在标准 OperatorRegistry 注册 `neg`、`abs`、`ceiling`、`floor`、`round`、`truncate`、`sqrt`、`ln`、`log`、`sin`、`cos`。
- 整数 `neg` / `abs` 保留整数类型并检查 MinInt64 溢出；实数舍入函数和数学函数检查非有限输入/输出及定义域；sin/cos 使用角度制。
- 回归测试集中追加至 `vm/vm_test.go`，覆盖舍入半值、整数边界、数学定义域、NaN、错误 payload 与失败时操作数保留。
- 增量计划、开发计划、状态和日志已归档；没有新增测试文件。
- 尚未执行 gofmt / go test / race / vet / fuzz / coverprofile，不宣称通过。Lexer / Parser 100% 语句覆盖率仍未验收。


- Increment 89 CI diagnostic: Go CI `50276387967` and Runner Diagnostic `50276388090` both concluded failure with `steps=null`; no validation steps executed. Recorded as runner/infrastructure failure; development continues and no test pass is claimed.


## 2026-12-18 — VM integer division and remainder increment 90

- 注册并实现 `idiv` 与 `mod`；两者均只接受整数，`idiv` 商向零截断，`mod` 余数符号与被除数一致。
- 对除零、非整数、错误 payload 和 `MinInt64 / -1` 的不可表示商进行防护；失败路径不消费操作数。
- 回归测试追加至既有 `vm/vm_test.go`，没有创建额外测试文件。
- 计划与状态已归档；尚未执行 gofmt / go test / race / vet / fuzz / coverprofile，不宣称通过。


- Increment 90 CI diagnostic: Go CI `50276578171` and Runner Diagnostic `50276577993` both failed with `steps=null`; runner did not execute validation steps. Recorded as infrastructure failure, not a source-test failure or pass.


## 2026-12-18 — Go CI Run #1570 follow-up

- Parser resolver 集成测试提交 `34bcbb4d47cbd4793aae213c81fe36f7358e73f5` 触发 Go CI Run `50276995768`（#1570）；Job `155073338177` failure，Jobs API 无 steps。
- Runner Diagnostic Run `50276995719` 的 Job `155073337142` 也 failure 且无 steps。当前无法确认 gofmt、go test 或 coverage 步骤启动。
- 不把无 steps 的失败记为源码失败或通过。测试仍待执行，覆盖率仍未测量。


## 2026-12-18 — Parser shared BOS token AST independence increment 92

- 扩展既有 `TestNewPreservesSharedBinarySequenceIdentityAcrossTokens`：两个 Token 引用同一个克隆后的 BinaryObjectSequence，随后分别进入 Parser 物化。
- 断言两个顶层数组节点都包含 integer 7；修改第一棵 AST 的叶节点后，第二棵 AST 仍保持 7，明确区分 Token 快照共享身份与 AST 物化独立性。
- 测试集中在既有 `parser/parser_test.go` 函数，无生产代码改动、无新增测试函数或测试文件。
- 增量计划：`docs/plans/2026-12-18-parser-coverage-increment-92.md`。
- Go 测试和 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Increment 92 CI 复核

- Go CI Run `50286892316`（#1606），Job `155106984111`：failure，Jobs API 返回 `steps=null`、`logs_url=null`；单独查询 steps 为空数组。
- Runner Diagnostic Run `50286892343`（#1220），Job `155106983440`：failure，Jobs API 返回 `steps=null`、`logs_url=null`；单独查询 steps 为空数组。
- 两个 Job 均未暴露 Go 命令步骤或测试输出，不能据此认定测试失败或通过；本轮测试执行状态继续标记为未验证，CI Runner 故障不阻塞后续开发。


## 2026-12-18 — Parser BOS sibling-cycle expansion increment 93

- 扩展既有 `TestBinaryObjectNodeSharedAndCyclicReferences`，加入父数组在两个兄弟位置引用同一个自循环数组记录的组合 fixture。
- 断言两个兄弟位置都独立展开为数组，并各自包含一个有限的 cycle-closing 空数组节点；防止第一个分支的路径标记污染第二个分支。
- 测试仍位于 `parser/parser_test.go` 既有函数，无新增测试函数或测试文件，无生产代码改动。
- 增量计划：`docs/plans/2026-12-18-parser-coverage-increment-93.md`。
- Go 测试、gofmt 和 coverprofile 尚未取得真实执行结果；Lexer / Parser 100.0% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Increment 93 CI 复核

- Go CI Run `50287185913`（#1607），Job `155107962973`：failure，Jobs API 返回 `steps=null`、`logs_url=null`；单独查询 steps 为空数组。
- Runner Diagnostic Run `50287185862`（#1221），Job `155107961978`：failure，Jobs API 返回 `steps=null`、`logs_url=null`；单独查询 steps 为空数组。
- 两个 Job 均未暴露 Go 命令步骤或测试输出，不能据此认定测试失败或通过；本轮测试执行状态标记为未验证，CI Runner 故障不阻塞后续开发。
