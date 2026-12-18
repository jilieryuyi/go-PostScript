### Increment 91 — CI 原始记录

- Go CI Run `50286450124`（#1605），Job `155105505945`：failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run `50286450116`（#1219），Job `155105504853`：failure，`steps=null`、`logs_url=null`。
- 无 Go 命令输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 91 — CI 验证状态

- [x] 复核 Go CI #1605 / Runner Diagnostic #1219。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：60f7932aad0b8f13d5034f9edeb5d20d8664fbe9；计划：docs/plans/2026-12-18-parser-coverage-increment-91.md。

## 2026-12-18 Parser BOS 重叠嵌套引用增量 91

- [x] 审查顶层对象数量、尾部对象引用与重叠区间覆盖。
- [x] 扩展重叠区间 fixture，使两个顶层引用共享 Type 9 嵌套数组记录。
- [x] 验证共享嵌套记录经由三个路径分别完整展开。
- [x] 通过修改一份 AST 叶节点验证另外两份展开结果不发生 alias。
- [x] 测试集中在 parser/parser_test.go 既有函数，无新增测试函数或文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：60f7932aad0b8f13d5034f9edeb5d20d8664fbe9；计划：docs/plans/2026-12-18-parser-coverage-increment-91.md。

### Increment 90 — CI 原始记录

- Go CI Run `50286012588`（#1604），Job `155104058175`：failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run `50286012664`（#1218），Job `155104056788`：failure，`steps=null`、`logs_url=null`。
- 无 Go 命令输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 90 — CI 验证状态

- [x] 复核 Go CI #1604 / Runner Diagnostic #1218。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：f0f93beba855716c9ae7bfbb483fd4ceb7c1a93b；计划：docs/plans/2026-12-18-parser-coverage-increment-90.md。

## 2026-12-18 Parser BOS 引用元数据回滚增量 90

- [x] 审查 Type 9 引用 payload 与 Length 元数据验证路径。
- [x] 在现有 BOS 物化失败回滚矩阵加入 Length 元数据不一致案例。
- [x] 引用区间保持有效，单独覆盖元数据 mismatch 错误分支。
- [x] 断言 SyntaxError、源位置及 parser cursor 回滚。
- [x] 测试集中在 parser/parser_test.go 既有函数，无新增测试函数或文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：f0f93beba855716c9ae7bfbb483fd4ceb7c1a93b；计划：docs/plans/2026-12-18-parser-coverage-increment-90.md。

### Increment 89 — CI 原始记录

- Runner Diagnostic Run `50285698974`（#1217），Job `155102959612`：failure，`steps=null`、`logs_url=null`。
- Go CI Run `50285698609`（#1603），Job `155102961588`：failure，`steps=null`、`logs_url=null`。
- 无 Go 命令输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 89 — CI 验证状态

- [x] 复核 Runner Diagnostic #1217 / Go CI #1603。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：45f5e54e321c44bbf2a22ec57d9badff9a4f9cbe；计划：docs/plans/2026-12-18-parser-coverage-increment-89.md。

## 2026-12-18 Parser BOS 空引用偏移增量 89

- [x] 审查 BOS 引用区间现有边界测试。
- [x] 补充 offset 0 的零长度引用。
- [x] 补充对象表内部 offset 1 的零长度引用。
- [x] 保留对象表末尾 offset 2 的零长度引用。
- [x] 断言 AST 空数组形态及引用元数据不变。
- [x] 测试归入现有 parser/parser_test.go 函数，无新增测试函数或文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：45f5e54e321c44bbf2a22ec57d9badff9a4f9cbe；计划：docs/plans/2026-12-18-parser-coverage-increment-89.md。

### Increment 88 — CI 原始记录

- Runner Diagnostic Run `50285373447`（#1216），Job `155101832182`：failure，`steps=null`、`logs_url=null`。
- Go CI Run `50285373612`（#1602），Job `155101833615`：failure，`steps=null`、`logs_url=null`。
- 无 Go 命令输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 88 — CI 验证状态

- [x] 复核 Runner Diagnostic #1216 / Go CI #1602。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：b440d2621fa3704ec02b91de6f7ac536feecf8a6；计划：docs/plans/2026-12-18-parser-coverage-increment-88.md。

## 2026-12-18 Parser 共享嵌套 BOS 子树增量 88

- [x] 审计已有共享引用与 cycle 测试，确认已有共享标量目标覆盖。
- [x] 将共享目标升级为 Type 9 嵌套数组，两个独立根指向同一数组记录。
- [x] 断言两个根均完整展开 nested array -> integer 42。
- [x] 保留同一测试中的自引用 cycle 有界终止检查。
- [x] 测试集中在 parser/parser_test.go，无新增测试函数、测试文件或生产代码修改。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：b440d2621fa3704ec02b91de6f7ac536feecf8a6；计划：docs/plans/2026-12-18-parser-coverage-increment-88.md。

### Increment 87 — CI 原始记录

- Go CI Run `50285042737`（#1601），Job `155100704065`：failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run `50285042522`（#1215），Job `155100702066`：failure，`steps=null`、`logs_url=null`。
- 无 Go 命令输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 87 — CI 验证状态

- [x] 复核 Go CI #1601 / Runner Diagnostic #1215。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：e842650b1abbe7dd65b9ff5ed900e7f9df8918bc；计划：docs/plans/2026-12-18-parser-coverage-increment-87.md。

## 2026-12-18 Parser 嵌套 BOS 引用路径回滚增量 87

- [x] 审计 BOS 递归引用、cycle/depth 与路径清理测试。
- [x] 扩展既有路径恢复测试：首个嵌套兄弟分支成功，第二个分支失败。
- [x] 断言递归失败后调用方引用路径 map 完全清空。
- [x] 修复失败叶子后复用同一 map 重试，断言两个分支均正确物化。
- [x] 测试集中在 parser/parser_test.go，无新增测试函数、测试文件或生产代码修改。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：e842650b1abbe7dd65b9ff5ed900e7f9df8918bc；计划：docs/plans/2026-12-18-parser-coverage-increment-87.md。

### Increment 86 — CI 原始记录

- Go CI Run `50284659037`（#1600），Job `155099403301`：failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run `50284659511`（#1214），Job `155099401371`：failure，`steps=null`、`logs_url=null`。
- 无 Go 命令输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 86 — CI 验证状态

- [x] 复核 Go CI #1600 / Runner Diagnostic #1214。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：d83fd657a7f911a6bf333eaa6d64b4def2652127；计划：docs/plans/2026-12-18-parser-coverage-increment-86.md。

## 2026-12-18 Parser array token 深度回滚增量 86

- [x] 审计 Parser 复合对象、字典、BOS 物化及嵌套错误回滚测试。
- [x] 增加有效 BOS 序列在 maxDepth 边界被拒绝的用例。
- [x] 增加有效 HomogeneousNumberArray 在 maxDepth 边界被拒绝的用例。
- [x] 两个场景均断言 cursor 和 depth 不变。
- [x] 测试集中在 parser/parser_test.go，无新增测试函数、测试文件或生产代码修改。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：d83fd657a7f911a6bf333eaa6d64b4def2652127；计划：docs/plans/2026-12-18-parser-coverage-increment-86.md。

### Increment 85 — CI 原始记录

- Go CI Run `50284294811`（#1599），Job `155098165810`：failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run `50284295096`（#1213），Job `155098166002`：failure，`steps=null`、`logs_url=null`。
- 没有 Go 命令输出或 coverage artifact；测试执行与 100.0% 覆盖率验收仍待办。

### Increment 85 — CI 验证状态

- [x] 复核 Go CI #1599 / Runner Diagnostic #1213。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：ffddfee715a8626ce5356ac5e3de1551a6cd44a4；计划：docs/plans/2026-12-18-parser-coverage-increment-85.md。

## 2026-12-18 Parser nested BOS array 属性增量 85

- [x] 审计现有 BOS Type 9 属性测试，确认嵌套数组层级未覆盖。
- [x] 增加 executable 外层数组 -> literal 内层数组场景。
- [x] 增加 literal 外层数组 -> executable 内层数组场景。
- [x] 断言嵌套 ArrayNode 属性及共享整数对象物化结果。
- [x] 测试集中在 parser/parser_test.go，无新增测试函数、测试文件或生产代码修改。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：ffddfee715a8626ce5356ac5e3de1551a6cd44a4；计划：docs/plans/2026-12-18-parser-coverage-increment-85.md。

### Increment 84 — CI 验证状态

- [x] 复核 Go CI #1598 / Runner Diagnostic #1212。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：6ee2e1e264cfc90d6e4be6b1f0891b9667272800；计划：docs/plans/2026-12-18-parser-coverage-increment-84.md。

## 2026-12-18 Parser nested ASCII composite 属性增量 84

- [x] 审计原 ASCII composite 属性测试，确认原断言仅检查顶层 [] 和 {}。
- [x] 扩展既有 TestParseASCIICompositeExecutableAttributes，覆盖嵌套数组、过程、字典。
- [x] 断言嵌套数组和字典为 literal，过程为 executable，并检查字典中的过程/数组值。
- [x] 测试集中在 parser/parser_test.go，无新增测试函数、测试文件或生产代码修改。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：6ee2e1e264cfc90d6e4be6b1f0891b9667272800；计划：docs/plans/2026-12-18-parser-coverage-increment-84.md。

### Increment 83 — CI 原始证据

- Go CI Run `50283700759`（#1597），Job `155096133639`：failure，`steps=null`、`logs_url=null`；日志接口返回 404 BlobNotFound。
- Runner Diagnostic Run `50283700880`（#1211），Job `155096133408`：failure，`steps=null`、`logs_url=null`。
- 未运行可审计 Go 命令；测试执行和覆盖率验收仍待办。

### Increment 83 — CI 验证状态

- [x] 复核 Go CI #1597 与 Runner Diagnostic #1211。
- [x] 确认 Go CI Job 日志不可取（404 BlobNotFound），两个 Job 均无 steps/logs。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- Type 6 encoded Literal 属性边界测试已写入，执行验收待恢复 Runner。

## 2026-12-18 Parser BOS Type 6 encoded-name 属性边界增量 83

- [x] 审计 Type 3 / Type 6 编码系统名称的执行属性矩阵。
- [x] 补充 Type 6 携带 EncodedSystemName.Literal=true、外层 Executable=false 的边界用例。
- [x] 断言 Type 6 仍解析为 ImmediatelyEvaluatedName 且 Node.Executable=false。
- [x] 合并到既有 TestBinaryObjectNodeExecutableAttributeMatrix；无新增测试函数、无新增测试文件、无生产代码修改。
- [x] 增量计划、开发日志、状态和覆盖率记录已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：5aee1a160c78745e606790c7f5180c513cc335d1；计划：docs/plans/2026-12-18-parser-coverage-increment-83.md。

### Increment 82 — CI 验证状态

- [x] 复核 Go CI #1596 与 Runner Diagnostic #1210。
- [x] 确认两个 Job 均未暴露 steps/logs；无可审计 Go 执行结果。
- [ ] gofmt / go test ./parser / go test ./...：未执行验证。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- resolver-miss 回归测试已写入，执行验收待恢复 Runner。

## 2026-12-18 Parser 未解析 BOS resolver fallback 增量 82

- [x] 静态审计 resolver 成功解析、nil resolver 与 BOS 端到端测试。
- [x] 补充 resolver 返回 false 时保留 Type 3 / Type 6 EncodedSystemName 的端到端测试。
- [x] 校验索引、Token.Kind、Type 3 executable 与 Type 6 immediate-name 语义。
- [x] 测试仍集中在 parser/parser_test.go，无新测试文件、无生产代码改动。
- [x] 增量计划及开发日志、覆盖率记录已归档。
- [ ] gofmt、go test ./parser、go test ./...：待实际执行。
- [ ] Parser / Lexer 独立 coverprofile 与 100.0%：未生成、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：fdd2cbecee4a48beda739936ac4bace0b84fa230；计划：docs/plans/2026-12-18-parser-coverage-increment-82.md。
- 状态说明：测试实现完成，测试执行与覆盖率验收待可用 Go Runner；CI 失败不阻塞开发推进。



### Increment 81 — CI 复核

- Go CI Run 50282911947（#1595）Job 155093450110 failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run 50282911772（#1209）Job 155093449410 同样 failure，`steps=null`、`logs_url=null`。
- 两个 Job 均无 Go 命令、测试输出或 coverage artifact；CI 启动失败不作为源码失败，也不作为测试通过。
- gofmt、Parser / 全量测试、Race / Fuzz / Vet、独立 coverprofile 仍待执行；Lexer / Parser 100.0% 目标未测量、未验收。
## 2026-12-18 Parser BOS 元数据测试收敛增量 81

- [x] 静态审查并确认既有 TestBinaryObjectNodeRejectsInvalidLengthMetadata 已覆盖大部分 BOS 长度/scale/sentinel 分支。
- [x] 在既有表格补充 Type 6 EncodedSystemName 缺失 0xffff sentinel 的非法元数据用例。
- [x] 删除本轮临时重复测试函数；继续集中在 parser/parser_test.go，无新增测试文件。
- [x] 更新增量计划、开发日志、开发状态和覆盖率证据文档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Parser / Lexer 独立 coverprofile 与 100.0%：未生成、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试整理提交：262858b2cb23561f3c5fd7ba193e088943f50ca4；计划：docs/plans/2026-12-18-parser-coverage-increment-81.md。
- 本轮不修改生产代码；测试实现完成，测试执行与覆盖率验收仍待可用 Go Runner。

## 2026-12-18 Parser 覆盖率增量 80：字典内嵌二进制载荷错误回滚

- [x] 静态审查 BOS / homogeneous number array 解析错误向 parseDictionary 传播的路径。
- [x] 扩展既有 TestParseDictionaryFailuresRestoreCursorAndDepth，新增 BOS 子对象类型/载荷不匹配、homogeneous array 含非法元素两种嵌套失败场景。
- [x] 两种场景均验证 SyntaxError、cursor 恢复及 depth 恢复；测试仍集中在 parser/parser_test.go。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Parser / Lexer 独立 coverprofile 与 100.0%：未生成、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：b1d5c9dbcfdd353ea92533e77f074c1fe928dba5；计划：docs/plans/2026-12-18-parser-coverage-increment-80.md。
- Go CI Run `50282506915`（#1593）Job `155092055340` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50282506879`（#1207）Job `155092054233` 同样无 steps/logs。
- Runner 未提供 Go 命令、测试输出或 coverage artifact；本轮测试已编写、待执行，不将 CI 资源失败当作源码测试失败。

## 2026-12-18 Parser 覆盖率增量 77：Dictionary 失败回滚

- [x] 静态审查 `parseDictionary` 对 cursor/depth 的 defer 回滚，以及嵌套 `parseObject` 错误传播。
- [x] 新增 `TestParseDictionaryFailuresRestoreCursorAndDepth`，覆盖 mismatched closer、嵌套数组未终止、缺失 EOF 三种失败路径。
- [x] 测试集中在既有 `parser/parser_test.go`；未新增测试文件，未修改生产代码。
- [ ] gofmt、`go test ./parser`、`go test ./...`：待真实执行。
- [ ] Parser 独立 coverprofile 与 100.0%：未生成、未验收；Lexer 100.0% 同样未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`eb757ad3c620249725ac1f6753aaace1bfe93395`；计划：`docs/plans/2026-12-18-parser-coverage-increment-77.md`。
- Go CI Run `50282129628`（#1592）Job `155090803398` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50282129663`（#1206）Job `155090803354` 同样无 steps/logs。
- Runner 未提供实际 Go 命令执行证据；测试状态为已编写、待执行，不标记通过。

## 2026-12-18 增量 20：执行预算生命周期与嵌套错误恢复

- [x] 静态审查 ExecutionContext budget/steps 生命周期：预算随 context 累计，不随 Execute 重置。
- [x] 新增 `TestExecutionBudgetAccumulatesAcrossInterpreterExecuteCalls`：验证连续执行共享累计预算。
- [x] 新增 `TestExecutionBudgetExhaustionOnReuseRestoresPreviousExecutionStack`：验证预算耗尽后的栈清理与调用方栈恢复。
- [x] 新增 `TestNestedRepeatLoopErrorRestoresContextAndAllowsInterpreterReuse`：验证嵌套控制结构异常传播、清理和复用。
- [x] 新增 `TestIfElseSchedulingOverflowPreservesAllOperandsAndExecutionStack`：验证 ifelse 调度溢出失败原子性。
- [x] repeat 调度溢出沿用既有测试覆盖，避免重复用例。
- [ ] gofmt、`go test ./...`：待实际执行，未取得 Go Runner 命令输出。
- [ ] Lexer / Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`338a8c716e32365379e41b0c27624792f23c5ce8`；计划：`docs/plans/2026-12-18-development-increment-20.md`。
- Go CI Run `50281795633`（#1591）Job `155089675210` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50281795474`（#1205）Job `155089674193` 同样无 steps/logs。
- 未修改生产代码，未新增测试文件；Runner 未提供实际命令证据，测试为已编写、待执行，不标记通过。

## 2026-12-18 增量 19：控制作用域调度容量边界

- [x] 静态审查 repeat/loop/stopped 容量预检和 stopped marker 完成路径。
- [x] 新增 `TestLoopScopeSchedulingAtExactCapacityAndOneBelow`：验证 loop 容量恰好满足及少一个槽位时的失败原子性。
- [x] 新增 `TestRepeatAndStoppedScopesScheduleAtExactCapacity`：验证 repeat/stopped 在精确容量下的调度和结果。
- [x] 新增 `TestStoppedNormalCompletionOperandOverflowClearsMarker`：验证 stopped 完成时 OperandStack 满导致的错误与清理。
- [x] 复用既有 `TestStoppedSchedulingAndStopOverflowPreserveState` 覆盖 stop 在 OperandStack 满时不移除 marker。
- [ ] gofmt、`go test ./...`：待实际执行，未取得 Go Runner 命令输出。
- [ ] Lexer / Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`cbae5b2680037122cdeaeee13ee9ef6b2168bb7e`；计划：`docs/plans/2026-12-18-development-increment-19.md`。
- Go CI Run `50281495044`（#1590）Job `155088657663` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50281494990`（#1204）Job `155088657209` 同样无 steps/logs。
- 未修改生产代码，未新增测试文件；Runner 未提供实际命令证据，测试为已编写、待执行，不标记通过。

## 2026-12-18 增量 18：执行预算耗尽与控制 marker 清理

- [x] 静态审查 Tick 在普通对象、marker 与控制操作符执行路径上的调用位置。
- [x] 新增 `TestLoopExecutionBudgetExhaustionClearsMarkersAndRestoresContext`：验证 loop 预算耗尽、执行栈清理、调用方 execution stack 恢复及已完成副作用保留。
- [x] 新增 `TestRepeatExecutionBudgetExhaustionClearsIterationMarker`：验证 repeat 迭代 marker 处预算耗尽。
- [x] 新增 `TestStoppedExecutionBudgetExhaustionDoesNotReportNormalCompletion`：验证 stopped 被预算中断时返回错误而非 false。
- [ ] gofmt、`go test ./...`：待实际执行，未取得 Go Runner 命令输出。
- [ ] Lexer / Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`2043a7e430d364b9ba42ec22d02a2940f5064b79`；计划：`docs/plans/2026-12-18-development-increment-18.md`。
- Go CI Run `50281200205`（#1589）Job `155087709018` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50281200156`（#1203）Job `155087707595` 同样无 steps/logs。
- 未修改生产代码，未新增测试文件；Runner 未提供实际命令证据，测试为已编写、待执行，不标记通过。

## 2026-12-18 增量 17：嵌套 loop/repeat/stopped marker 边界

- [x] 静态审查 execution marker 的压栈、重入和移除语义。
- [x] 新增 `TestExitInsideLoopNestedInRepeatPreservesOuterRepeat`：验证 exit 仅退出最近 loop，外层 repeat 继续完成三轮。
- [x] 新增 `TestStopInsideLoopNestedInStoppedDiscardsOnlyStoppedScope`：验证 stop 清理到最近 stopped marker 并使外层继续。
- [x] 新增 `TestStoppedNormalCompletionInsideLoopCanExitLoop`：验证 stopped 正常结束返回 false 后，loop 可被 exit 终止。
- [x] 新增 `TestNestedLoopExecutionErrorRestoresContextAndAllowsReuse`：验证异常清理 execution stack、恢复原 context stack，并可复用 interpreter。
- [ ] gofmt、`go test ./...`：待实际执行，未取得 Go Runner 命令输出。
- [ ] Lexer / Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`80cd804a5e69c258ba28470e3342c4ece30df994`；计划：`docs/plans/2026-12-18-development-increment-17.md`。
- Go CI Run `50280947885`（#1588）Job `155086830786` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280947967`（#1202）Job `155086830330` 同样无 steps/logs。
- 未修改生产代码，未新增测试文件；Runner 未提供实际命令证据，测试为已编写、待执行，不标记通过。

## 2026-12-18 增量 16：条件分支与 repeat 次数边界

- [x] 静态审查 if / ifelse / repeat 的操作数顺序、过程体调度与 marker 规则。
- [x] 在既有 `vm/vm_test.go` 新增 `TestConditionalOperatorsExecuteOnlySelectedProcedures`，覆盖 if true/false 与 ifelse true/false。
- [x] 新增 `TestRepeatExecutesProcedureExactNumberOfTimes`，覆盖 repeat 0、1、4 次，检查计算结果和执行栈清理。
- [x] 新增 `TestControlOperatorSchedulingOverflowPreservesOperands`，覆盖 if / ifelse / repeat 调度容量不足及操作数失败原子性。
- [ ] gofmt、`go test ./...`：待实际执行，未取得 Go Runner 命令输出。
- [ ] Lexer / Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`f5e6b06392b5d47545b1530785ce09dc80c6ae3a`、`a4b71f84ce78fbae033c22c68bd628e91f6122cd`、`a78290b378ac72fee9bbcd7376cda0cf8decfe23`；计划：`docs/plans/2026-12-18-development-increment-16.md`。
- Go CI Run `50280651941`（#1587）Job `155085800865` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280651938`（#1201）Job `155085799814` 同样无 steps/logs。
- 未修改生产代码，未新增测试文件；Runner 未提供实际命令证据，测试为已编写、待执行，不标记通过。

## 2026-12-18 增量 15：exit / stop 无匹配作用域时的失败原子性

- [x] 静态审查 `operatorExit`：未找到 loop/repeat marker 时返回错误，不修改执行栈。
- [x] 静态审查 `operatorStop`：未找到 stopped marker 时返回错误，不修改执行栈；容量检查先于 marker 移除。
- [x] 在既有 `vm/vm_test.go` 新增 `TestExitAndStopWithoutMatchingScopePreserveState`。
- [x] 覆盖活动执行栈存在但无匹配 marker 的 exit 与 stop。
- [x] 断言两个操作符错误返回后 execution stack 仍为空，operand stack 中整数 17、布尔 true 的深度、顺序和值不变。
- [ ] gofmt、`go test ./...`：待实际执行，未取得 Go Runner 命令输出。
- [ ] Lexer / Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`6c7c20ed50b759be3825447c19de8f94ece6136a`；计划：`docs/plans/2026-12-18-development-increment-15.md`。
- Go CI Run `50280354308`（#1584）Job `155084788058` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280354288`（#1198）Job `155084787636` 同样无 steps/logs。
- 未修改生产代码，未新增测试文件；Runner 未提供实际命令证据，测试为已编写、待执行，不标记通过。

## 2026-12-18 增量 14：控制流操作符缺少执行栈时的失败原子性

- [x] 静态审查 if / ifelse / repeat / loop / stopped 均要求活动 ExecutionStack。
- [x] 在既有 `vm/vm_test.go` 新增 `TestControlOperatorsRequireExecutionStackWithoutConsumingOperands`。
- [x] 覆盖五个操作符在操作数合法但缺少执行栈时返回错误。
- [x] 断言失败后操作数深度、顺序及 Kind/Value/Executable 不变。
- [ ] gofmt、`go test ./...`：待实际执行，未取得 Go Runner 命令输出。
- [ ] Lexer / Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：`8aec143130f55e0231539e518493f138c2503c6a`；计划：`docs/plans/2026-12-18-development-increment-14.md`。
- Go CI Run `50280130289`（#1583）Job `155084031354` failure，`steps=null`、`logs_url=null`；Runner Diagnostic Run `50280130295`（#1197）Job `155084030720` 同样无 steps/logs。
- 未修改生产代码，未新增测试文件；Runner 未提供实际命令证据，测试为已编写、待执行，不标记通过。

## 2026-12-18 增量 13：exit 选择最近 repeat/loop marker

- [x] 静态审查 `operatorExit`：从执行栈顶部逆序查找最近的 loop/repeat marker。
- [x] 设计 loop 包裹 repeat 的混合嵌套场景：第一次 exit 结束 repeat，第二次 exit 仍可结束外层 loop。
- [x] 在既有 `vm/vm_test.go` 新增 `TestExitTargetsNearestRepeatBeforeEnclosingLoop`。
- [x] 写入断言：repeat 哨兵 99、loop 哨兵 88 均不执行，计数结果为整数 1。
- [x] 写入断言：Execute 成功后 execution stack 清空。
- [ ] gofmt、`go test ./...`：待实际执行；未取得可执行 Runner 输出。
- [ ] Lexer/Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 测试提交：`33cd013a160568cf4dfb6986b9a7e1b6c58fed40`；计划：`docs/plans/2026-12-18-development-increment-13.md`。
- CI 启动失败不阻塞后续增量，但本测试当前状态为“已编写、待执行”，不是通过。

## 增量 12 CI 复核

- Go CI Run `50279591615`（#1581）与 Runner Diagnostic Run `50279591653`（#1195）均失败；对应 Job `155082188787` / `155082187591` 返回 `steps=null`、`logs_url=null`。
- 没有实际 Go 测试执行证据；不将 Runner 启动失败归因于代码，也不将测试标记为通过。
- 按要求继续推进后续开发，不因 CI Runner 问题停滞。

## 2026-12-18 增量 12：exit 保留外层 stopped scope

- [x] 静态审查 `operatorExit`：只删除最近 loop/repeat marker 及其上方执行项。
- [x] 在既有 `vm/vm_test.go` 新增 `TestExitInsideStoppedLoopPreservesEnclosingStoppedScope`。
- [x] 编写断言：loop 内 exit 丢弃后续哨兵 99，loop 后继续执行整数 42。
- [x] 编写断言：外层 stopped 正常结束并返回 false。
- [x] 编写断言：execution stack 最终清空。
- [ ] gofmt、`go test ./...`：待实际执行。
- [ ] Lexer/Parser 独立 coverprofile 与各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`5f0bb42`；计划：`docs/plans/2026-12-18-development-increment-12.md`。

## 2026-12-18 增量 11：stop 保留外层 repeat scope

- [x] 审查 `operatorStop` 与 `operatorRepeat` 的 marker 清理边界。
- [x] 新增 `TestStopInsideStoppedPreservesEnclosingRepeatScope`。
- [x] 验证两轮 repeat 均执行内层 stopped，产生两个 true。
- [x] 验证 repeat marker 保留并完成累计结果 2。
- [x] 验证 execution stack 最终清空。
- [ ] gofmt、go test ./...：待实际执行。
- [ ] Lexer/Parser coverprofile 与各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`7eabd87`；计划：`docs/plans/2026-12-18-development-increment-11.md`。

## 2026-12-18 增量 10：嵌套 stopped marker 边界

- [x] 审查 `removeThroughMarker` 的逆序查找及移除范围。
- [x] 新增 `TestNestedStoppedScopesCatchStopAtInnermostBoundary`。
- [x] 验证内层 stop 只被内层 stopped 捕获、内层剩余过程体被丢弃。
- [x] 验证外层 stopped 正常结束返回 false，内层返回 true，operand 结果为 1/true/false。
- [x] 验证正常结束后 execution stack 无残留 marker。
- [ ] gofmt、go test ./...：待执行；CI 初查 queued。
- [ ] Lexer/Parser coverprofile 及各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`fb7c4a5`；计划：`docs/plans/2026-12-18-development-increment-10.md`。
- Go CI Run `50279123433` / Runner Diagnostic Run `50279123402` 初查 queued。

## 2026-12-18 增量 09：stopped 错误退出清理与解释器复用

- [x] 审查 `Interpreter.Execute` 的 defer 清理与执行栈引用恢复。
- [x] 新增 `TestStoppedExecutionErrorClearsScopeAndRestoresPreviousExecutionStack`。
- [x] 覆盖未定义名称错误、执行栈清理、context 引用恢复、operand side effect 保留及同一 Interpreter 二次执行。
- [ ] gofmt、go test ./...：待执行；CI 初查 queued。
- [ ] Lexer/Parser coverprofile 及各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`420d92e`；计划：`docs/plans/2026-12-18-development-increment-09.md`。
- Go CI Run `50278908683` / Runner Diagnostic Run `50278908678` 初查 queued。

## 2026-12-18 增量 08：stopped/stop 状态原子性

- [x] 审查 `operatorStopped` 的 procedure scope 容量预检。
- [x] 审查 `operatorStop` 在清理 marker 前对 operand stack 容量的预检。
- [x] 新增 `TestStoppedSchedulingAndStopOverflowPreserveState`，覆盖 stopped 调度溢出及 stop 结果压栈溢出。
- [ ] gofmt、go test ./...：待执行；CI 初查 queued。
- [ ] Lexer/Parser coverprofile 及各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`478acfc`；计划：`docs/plans/2026-12-18-development-increment-08.md`。
- Go CI Run `50278701037` / Runner Diagnostic Run `50278701086` 初查 queued。

## 2026-12-18 增量 07：ifelse 调度溢出操作数原子性

- [x] 审查 `operatorIf` / `operatorIfElse` 容量预检及弹栈顺序。
- [x] 在既有条件调度溢出测试中覆盖 `ifelse`。
- [x] 断言溢出时 condition、true procedure、false procedure 全部保留且顺序不变。
- [ ] gofmt、go test ./...：待执行；Go CI job steps=null。
- [ ] Lexer/Parser coverprofile 及各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`949ce65`；计划：`docs/plans/2026-12-18-development-increment-07.md`。
- Go CI #1577 Run `50278518368` Job `155078529073` failure，steps=null；Runner Diagnostic #1191 Run `50278518376` Job `155078528811` 待复核。

## 2026-12-18 增量 06：exec 操作符的引用型数组权限与原子性

- [x] 审查 `operatorExec`：数组调度成功后才弹出操作数。
- [x] ExecuteOnly 引用型数组经 `exec` 执行，预期 6+7=13。
- [x] NoAccess 引用型数组经 `exec` 返回错误且保留原操作数。
- [x] 断言错误后执行栈清理。
- [ ] gofmt、go test ./...：待实际执行；CI job steps=null。
- [ ] Lexer/Parser coverprofile 与各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`3a5d7bf`；计划：`docs/plans/2026-12-18-development-increment-06.md`。
- Go CI #1575 Run `50278319289` Job `155077850213` failure，steps=null；Runner Diagnostic #1189 待复核。

## 2026-12-18 增量 05：引用型可执行数组权限边界

- [x] 审查 `scheduleObject` 对引用型 Array 的调度路径及 `ExecutableValues` 权限语义。
- [x] 在 `vm/vm_test.go` 增加 ExecuteOnly 引用型数组执行结果测试（期望 13）。
- [x] 增加 NoAccess 引用型数组拒绝执行及执行栈清理测试。
- [ ] 执行 gofmt 与 go test ./...：待执行，CI jobs 没有 steps。
- [ ] 生成 Lexer/Parser coverprofile 并达到各自 100%：未测量、未验收。
- [ ] Race/Fuzz/Vet：未执行。
- 代码提交：`de6a4b0`、`a01f6f9`；计划：`docs/plans/2026-12-18-development-increment-05.md`。
- Go CI #1573 Job `155077080357` failure、steps=null；Runner Diagnostic #1187 Job `155077080041` failure、steps=null。无实际测试执行证据。



## 2026-12-18 — VM self-referential executable-name alias budget test

- 在既有 `vm/vm_test.go` 新增 `TestInterpreterBoundsSelfReferentialExecutableNameAliases`，将 userdict 中 `again` 定义为指向自身的 executable NameKind，验证执行以 `ErrExecutionLimit` 终止、Steps 精确等于 5，并验证错误退出后执行栈清空及 Context.ExecutionStack 恢复。
- 代码提交：`61b841ef8cc03291a5132ede6c09bfd06c9b8bd3`。未改生产代码、未新增测试文件。
- Go CI Run `50277887786`（#1572）Job `155076366634` failure 且 `steps=null`；Runner Diagnostic Run `50277887671`（#1186）Job `155076365984` 同样无 steps。测试仍为已编写、待执行。
- Lexer/Parser coverprofile 仍未取得，100% 目标未验收。
- 增量计划：`docs/plans/2026-12-18-development-increment-04.md`。



## 2026-12-18 — VM executable-name alias test

- 在 `vm/vm_test.go` 增加 `TestInterpreterResolvesExecutableNameAliasesThroughDictionaries`，覆盖字典值为可执行 NameKind 时，VM 通过执行栈重新执行该名称并继续查找 systemdict 操作符的完整路径。断言 `sum -> add` 后 19 + 23 得到 42，且操作数栈无残留。
- 代码提交：`0654ddc367e5edcf333e5b675a86a9f45d0aeee7`。没有新增测试文件，未修改生产代码。
- Go CI Run `50277681225`（#1571）Job `155075647341` failure 且 `steps=null`；Runner Diagnostic Run `50277680926`（#1185）Job `155075645137` 同样无 steps。测试仍为已编写、未执行。
- Lexer/Parser 覆盖率没有 coverprofile 证据，100% 目标未验收。
- 增量计划：`docs/plans/2026-12-18-development-increment-03.md`。

## 2026-12-18 — Parser resolver public-entry integration increment

- 本轮基线：`e6418c3793ce0fed348153e0b5dc157c7db55002`；增量代码提交：`34bcbb4d47cbd4793aae213c81fe36f7358e73f5`。
- 在既有 `parser/parser_test.go` 增加 `TestParseSourceWithSystemNameResolverPreservesNameAttributes`，覆盖公开入口将自定义 resolver 传递至 Lexer，并验证二进制 literal/executable system-name 最终映射到正确 Token.Kind、Value 与 Node.Executable。
- 未新增测试文件，未修改生产解析逻辑。该测试已写入 main，但尚未实际执行。
- 基线 CI Run `50276578171`（#1569）Job `155071941338` failure 且 `steps=null`；Runner Diagnostic Run `50276577993` 同样无 steps。该结果不作为源码测试失败或通过证据。
- 本轮尚未执行 gofmt、`go test ./...`、Race、Fuzz、Vet，未生成 coverprofile。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 增量计划已归档：`docs/plans/2026-12-18-development-increment-02.md`。P2-01 已完成；P2-02 已编写待执行；P2-03 至 P2-06 未完成。
- 测试布局继续保持：Lexer `lexer/lexer_test.go`；Parser `parser/parser_test.go`。

## 2026-12-18 — Binary Lexer CI 环境复核

- Go CI Run #1357（`50244910903`）的 Job `154966110677` 失败；Jobs API 返回 `steps=null`、`logs_url=null`，无可核验的 Go 测试执行输出。
- 不将其判定为源码测试失败或测试通过；实际 go test 与 coverprofile 仍待可执行环境。

## 2026-12-18 — 二进制词法解析专项

- 完成 `lexer/binary.go` 与集中测试静态交叉审计：primitive token、BOS 头部和对象记录、system-name resolver、名称/字符串偏移、数组引用范围、不透明 payload 行号推进。
- 在 `lexer/lexer_test.go` 新增 `TestLexBinaryIntegerSignedBoundaries`，覆盖 int8/int16/int32 有符号边界及大小端编码；未新增测试文件。
- 代码提交：`fc59ed7da7ab634f5dec36034e6057f4bcac81f6`。
- 本轮未执行 Go 测试或生成 coverprofile。Lexer/Parser 100% 目标仍未验收；P1-04、P1-06、P1-07 待执行。

## 2026-12-18 — CI 环境复核

- Lexer 测试提交触发 Go CI Run #1356（`50244677427`），Job `154965339500` 失败；Jobs API 返回 `steps=null`、`logs_url=null`，没有可核验的 Go 测试输出。
- 该结果不能归因为源码测试失败，也不能算测试通过；本地/可执行环境验证仍待安排，开发不因 CI 启动问题停滞。

## 2026-12-18 — Lexer 静态交叉审计

- 审查 Lexer.Next/All、名称/字符串/Hex/ASCII85、数字语法、源位置推进、二进制 token 入口及相关测试。
- 现有 `lexer/lexer_test.go` 已集中覆盖主要词法边界。本轮补充 `advanceN` nil receiver no-op 断言，没有新增测试文件。
- 代码测试提交：`864ec500668fd966254973cebb57412b020de436`。
- 本轮尚未运行 Go 测试，未生成覆盖率报告。Lexer/Parser 100% 目标仍未验收；P1-04、P1-06、P1-07 保持待执行。

## 2026-12-18 — Parser cursor/depth 静态交叉审计

- 复核现有 `TestParseDefaultDepthForNonPositiveLimit` 后确认其只验证浅层成功；新增 `TestNewWithMaxDepthNonPositiveUsesDefaultLimit` 补齐 256/257 层边界，避免把原有浅层用例误判为完整边界覆盖。
- 静态交叉审计 Parser token cursor、复合对象深度恢复、错误回滚、BOS 引用展开和非法 token 分支，相关测试均已集中在 `parser/parser_test.go`；未发现明确的新缺口，不增加重复测试。
- 静态审查不能替代 go test 或 coverprofile。Lexer/Parser 覆盖率仍未测量，100% 目标未验收。增量计划 P1-08 已完成；P1-04、P1-06、P1-07 仍待执行。

## 2026-12-18 — Parser 覆盖率增量 CI 跟进

- Parser 默认深度回退测试提交 `b6e9bb2794b660142077ddfb08ed624ef313b253` 触发 Go CI Run `50244298353`（#1355）；Job `154964116286` failure 且 `steps=null`、`logs_url=null`。
- 该结果仍是 Runner/Job 启动前失败，不能认定新增测试失败或通过。覆盖率仍未测量；100% 未验收。
- 本轮最终 main HEAD：`d1a623e55c342dc5cbdcdb9efb80ab7d06215f78`。增量计划和详细工作项见 `docs/plans/2026-12-18-parser-coverage-increment-01.md`。

## 2026-12-18 — Parser 默认嵌套深度回退分支回归测试

- 静态审查确认 `NewWithMaxDepth` 的非正数限制回退到默认 256 层分支缺少明确的边界断言。
- 已在既有 `parser/parser_test.go` 增加 `TestNewWithMaxDepthNonPositiveUsesDefaultLimit`，覆盖 0/-1 限制、256 层可解析和 257 层拒绝；没有新增测试文件。
- 提交：`b6e9bb2794b660142077ddfb08ed624ef313b253`。当前没有 Go Runner 执行步骤，测试尚未运行；不能标记为通过，覆盖率仍未测量。
- 增量计划 P1-05 更新为“测试已编写、待执行验证”；100% 语句覆盖率目标未验收。

## 2026-12-18 14:57 +08:00 — 增量计划 P1-01 归档与 CI 执行状态

- 当前 main HEAD：`f1f8a300fc8488e9e7f54cb88a2fbfeafbc738e1`；最新提交为 Parser BOS 数组引用图端到端回归，改动测试仍位于 `parser/parser_test.go`。
- 最新 Go CI Run `50244063487`（#1354）Job `154963318004` failure，Jobs API 返回 `steps=null`、`logs_url=null`。这不是 Go 测试失败的证据，CI 当前仍未提供可执行验证。
- 本轮完成基线、文件布局、CI Job 状态核查及增量计划归档；未运行 gofmt、go test、Race、Fuzz、Vet，未生成覆盖率报告。
- Lexer/Parser 语句覆盖率仍为**未测量**；100% 目标未验收。测试文件继续集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 本轮增量计划：`docs/plans/2026-12-18-parser-coverage-increment-01.md`。P1-01 至 P1-03 已完成；P1-04 至 P1-07 未完成/待执行，详见计划验收条件。

## 2026-12-18 — CI 触发收敛与最新 Runner 复核

- 为避免同一代码变更重复消耗 Runner，统一由 `.github/workflows/ci.yml` 承担 push / pull_request 的全量测试与 Lexer、Parser 各自 100.0% 语句覆盖率门禁；覆盖率专用工作流改为手动触发，保留按需诊断能力。
- Runner Diagnostic 改为手动触发，避免每次 push 都额外创建一个无代码验证价值的 Runner Job。
- Go CI 增加路径过滤，仅 Go 源码、模块文件和 workflow 变更自动触发；文档修改不再触发 Go 构建。增加同 ref 并发组及取消旧运行设置，减少过期提交的重复执行。
- 本次三项 workflow 调整提交位于 main：`98be569`、`8d1376d`、`0d90d93`。最新 Go CI Run `50187775092` 仍 failure，Job `154776902780` 的 steps 为 null；未启动 checkout、Go setup 或测试命令。
- 这是 CI 触发治理，不代表 Runner 故障已解决。没有生成 Lexer / Parser coverprofile；两包语句覆盖率仍为**未测量**，100% 目标未验收。测试文件继续集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。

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

## 2026-12-18 — Go CI 重试复核（最新）

- 已对 Go CI Run `50125911742` 的失败 test Job 执行单 Job 重试；新 Job `154563578865` 仍在无可观察 steps 的情况下失败，日志不可取（`BlobNotFound`），没有 coverage artifacts。
- Runner Diagnostic Run `50125911874` 的 Ubuntu、Ubuntu 22.04、Windows jobs 均失败且无 steps；macOS job 检查时仍 queued。
- 已核对 `.github/workflows/ci.yml`：测试、独立覆盖率采集、100.0% 门禁、race、fuzz、vet 均已配置，但本轮没有证据证明任何步骤真正启动。
- Lexer/Parser 语句覆盖率仍为**未测量**，100% 尚未验收。测试文件仍分别集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 本轮仅更新审计记录，没有修改解析器语义或增加未经执行验证的测试。Runner 恢复后按实际 coverprofile 定向补齐。

## 2026-12-18 — main HEAD e90c70d：最新 CI 与解析覆盖率阻塞复核

- 审计基线：`main` HEAD `e90c70d113503b9239e1162e1c37e47492e98d53`。当前 Go CI Run `50119940301`（#1308）Job `154550903996` 已 failure；Jobs API 返回 `runner_id=0`、空 runner 名称、`steps=[]`。日志端点返回 `BlobNotFound`，没有测试输出或覆盖率 artifact。
- 同提交 Runner Diagnostic Run `50119940366`：Ubuntu 22.04、Ubuntu、Windows jobs `154539123567`、`154539123929`、`154539124051` 均 failure 且无 steps；macOS job `154539124179` 在本次复核时仍 queued。多个平台均未提供实际执行步骤。
- 静态核查仍确认测试按模块集中：Parser `parser/parser_test.go` 有 156 个 Test/Fuzz 声明，Lexer `lexer/lexer_test.go` 有 173 个；声明数不等于执行结果或覆盖率。
- Parser 源码与集中测试文件已重新核对，但没有可运行的 Go Runner，也无法取得本地源码执行环境。本轮没有运行 `gofmt`、`go test ./...`、Race、Fuzz、Vet，未生成 `lexer.cover` / `parser.cover`。
- Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。本轮不添加无法验证的猜测性测试，也不修改未证实有缺陷的解析逻辑。
- 继续保持测试文件布局：Lexer `lexer/lexer_test.go`，Parser `parser/parser_test.go`。Runner 恢复后立即执行全量测试与两个包独立 coverprofile，按实际未覆盖语句补齐；只有真实报告达到 100.0% 才验收。

## 2026-12-18 — Go CI retry 跟进

- 持续跟进 Run `50101480584` 的重试 Job `154474476555`：它从 queued 在约三秒内变为 completed/failure，`runner_id=0`，`steps` 为空。Job 日志接口返回 HTTP 404 `BlobNotFound`，没有生成 artifacts。
- 失败仍发生在任何可观察 workflow step 之前，不能据此认定 Go 源码或测试失败。
- 本轮未修改代码或测试：缺少 Runner、编译/测试输出和 coverprofile，不能安全地猜测解析器缺陷或盲目补测试。
- Lexer/Parser 覆盖率仍未测量。继续保持各模块单一测试文件，待 Runner 能提供真实测试与覆盖率数据后再推进针对性补测。

## 2026-12-18 — 最新重试及本地执行环境复核

- 审计基线：`main` HEAD `55fc1ff35dec2409e5262323764608aad7fd747f`。对 Go CI test Job `154473181660` 发起重试，GitHub 接受请求，但新 Job `154473474442` 再次 failure，仍为 `steps=null`，没有可用 runner/测试日志。
- Runner Diagnostic Run `50101253806` 的 Ubuntu 24.04、Windows、Ubuntu 22.04 jobs 仍无 steps 且失败；最近检查时 macOS 仍 queued。
- 再次尝试本地浅克隆 main 以运行 Go 测试，但执行环境 DNS 无法解析 `github.com`。因此本轮没有运行本地 go test、race、fuzz、vet 或覆盖率命令。
- 静态测试入口清点：Parser 集中测试文件有 156 个 Test/Fuzz 声明，Lexer 有 173 个；仅用于核对测试组织，不代表覆盖率或执行成功。
- 没有添加推测性源码/测试改动。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收；后续以真实执行结果和独立 coverprofile 为准。

## 2026-12-18 — Go CI #1276 重试结果

- 对 Go CI Run `50101031367` 的失败 test Job 发起单 Job 重试，GitHub 接受请求；重试 Job `154472738695` 再次 failure，仍为 `steps=null`。下载日志返回 `BlobNotFound`。
- 同提交 Runner Diagnostic #564 的 Ubuntu 24.04、Windows、Ubuntu 22.04 jobs 均无 steps 并失败，macOS 检查时仍 queued。Check-runs 显示失败项各有一条 annotation，但当前连接无法读取 annotation 正文。
- 本次重试仍未产生 Go 测试结果。没有修改源码或测试，也没有 coverage profile；Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。

## 2026-12-18 — Go CI #1273 / Runner Diagnostic #561

- 审计基线：`main` HEAD `d10be5b666083fe95d84cfee91a85e2038a8a01c`。Go CI Run `50100802565` 的 Job `154471585894` failure，Jobs API 无 steps；日志读取返回 `BlobNotFound`，没有测试/覆盖率执行证据。
- Runner Diagnostic Run `50100802495`：Ubuntu 24.04、Windows、Ubuntu 22.04 jobs 均 failure 且无 steps；macOS job 检查时仍 queued。现有证据只能说明未进入可观察步骤，不能断言是 Go 代码问题，也不能确认具体账户策略根因。
- 本次未取得 coverage artifact 或 coverprofile。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。测试文件仍分别集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 没有为制造代码提交而猜测性修改解析器。恢复可执行 Go 环境后，先执行全量测试及两个独立 coverprofile，再按真实未覆盖语句补测。

## 2026-12-18 — Latest main CI runner allocation recheck

- 审计基线：`main` HEAD `fd4b2e249dbd4e00c321d49209bbf1890ff715bd`。最新 Go CI Run `50099603285` 的 Job `154468369673` 以 failure 结束，但 Jobs API 返回 `steps=null`，没有证据表明 checkout、Go setup、`go test` 或覆盖率命令已执行。
- Runner Diagnostic Run `50099603639` 中 Ubuntu 22.04、Windows、Ubuntu 三个 Job 均以 failure 结束且无 steps；macOS Job 在本次检查时仍 queued。
- 当前会话没有可用的本地仓库克隆/Go 执行环境，未运行全量测试、Race、Fuzz、Vet，未生成 `lexer.cover` / `parser.cover`。不能将 Runner 启动失败归类为代码测试失败或通过。
- 测试仍集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`，未新增零散测试文件，也未提交缺少执行反馈的猜测性解析器改动。Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 下一步需要先恢复 GitHub Actions Runner 分配或提供可访问源码的 Go 执行环境，再按真实 coverprofile 的未覆盖语句定向补测。

## 2026-12-18 — Go CI attempt 2 与多平台 Runner Diagnostic 复核

- 审计基线：`main` HEAD `042fb4095723f8e46b75c9d70a62009feb308a10`。
- 对 Go CI Run `50099226514`（attempt 1）执行失败 Job 重试；attempt 2 的 Job `154466539437` 最终仍为 failure，Jobs API 未返回 runner/steps，日志下载返回 `BlobNotFound`，且没有 coverage artifacts。没有证据表明 checkout、Go 编译或测试命令实际启动。
- 同提交 Runner Diagnostic Run `50099226741`：Ubuntu 22.04、Windows、Ubuntu 平台三个 Job 已 failure 且无 steps；macOS Job `154466081652` 在复核时仍 queued。诊断工作流也未能提供可执行环境证据。
- 本地再次尝试浅克隆 `main`，执行环境因无法解析 `github.com`（DNS lookup failure）而失败；因此没有运行 `go test ./...`、race、fuzz、vet，也没有生成 Lexer/Parser coverprofile。
- Lexer 与 Parser 覆盖率继续标记为**未测量**，100% 目标未验收。没有修改生产解析逻辑或增加猜测性测试；测试仍集中在 `lexer/lexer_test.go` 和 `parser/parser_test.go`。
- 当前阻塞需要仓库管理员核对 GitHub Actions 启用策略、账户/组织 Actions 配额与 runner 可用性；恢复后先执行全量测试及独立 coverprofile，再按真实未覆盖语句补测。


## 2026-12-17 — Parser composite helper 前置条件补测

- 在既有 parser/parser_test.go 中增加 TestParseCompositePreconditionErrors，覆盖 parseComposite 的 nil receiver、空 token 流、非法 NodeKind、错误 closing token、错误 opening token、最大深度拒绝路径。
- 增加 TestParseDictionaryPreconditionErrors，覆盖 parseDictionary 的 nil receiver、空 token 流、错误 opening token、最大深度拒绝路径，并检查拒绝时 depth 不被意外改变。
- 测试仍集中在 Parser 模块原有测试文件；未增加测试文件，未改动生产解析代码。
- 提交：2264e06。测试尚未执行；当前 Actions Runner 分配阻塞仍未解决，故不能报告编译/通过或覆盖率数值。
## 2026-12-17 — main HEAD 1164919 后的 Lexer 边界补测

- 最新代码变更：在 lexer/lexer_test.go 增加 TestAdvanceOpaqueRejectsInvalidAdvanceState，覆盖 advanceOpaque 的 nil receiver、负数/零推进量、负 offset、offset 位于输入末尾及超出末尾的防御性分支。
- 测试布局不变：Lexer 仍为 lexer/lexer_test.go，Parser 仍为 parser/parser_test.go；没有新增零散测试文件，未改动 Parser 生产代码。
- 已同步记录至 docs/PARSER_COVERAGE.md 与 docs/DEVELOPMENT_LOG.md。
- 验证状态：GitHub Actions 最新 Go CI/Runner Diagnostic jobs 仍在 runner 分配阶段失败（runner_id=0、steps=[]）。本轮没有可执行的 Go 测试环境，未运行 go test、race、fuzz、vet，也未生成 coverprofile。Lexer/Parser 语句覆盖率仍为未测量，100% 目标未验收。

## 2026-12-17 — main HEAD 85bb221：覆盖率目标纳入 CI 验收

- 已在 `.github/workflows/ci.yml` 增加 Lexer、Parser 两个包的 100% 语句覆盖率强制门禁；报告缺失、空报告或总覆盖率不是 `100.0%` 均会失败。
- 测试文件组织不变：Lexer 仍集中在 `lexer/lexer_test.go`，Parser 仍集中在 `parser/parser_test.go`；本次无生产代码/测试断言变更。
- 新提交触发的 Go CI Job 仍是 `steps=null`，没有执行 Go 命令。覆盖率尚未测量，门禁尚未验证；100% 目标尚未验收。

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

## 2026-12-17 — main 最新 Parser/CI 复核（HEAD 2cd0a67）

- 当前开发分支为 `main`，HEAD 为 `2cd0a67ee7c1658ea4dd92d88fdd41b31f9340b0`。测试文件继续按模块集中：Lexer 为 `lexer/lexer_test.go`（171 个 Test/Fuzz 声明），Parser 为 `parser/parser_test.go`（115 个 Test/Fuzz 声明）；声明数量不代表执行数量或语句覆盖率。
- 本轮重新核查 Parser/Lexer 源码、模块测试文件及 CI workflow。Parser 静态审查范围包括 EOF/尾随 token、复合结构与字典闭合、原子 payload 校验、BOS 类型/引用范围/循环路径/深度边界，以及输入快照克隆。静态审查不能替代覆盖率报告。
- 最新 Go CI Run `50044631009`（run #999，HEAD 同上）失败；Runner Diagnostic Run `50044631003`（run #287）也失败。Go CI Job `154275358633`、Diagnostic Ubuntu Job `154275360118` 与 Windows Job `154275359546` 均返回空 steps；Go CI 没有可用 job 日志，两个 workflow 均没有产出 artifact。此前同类 Job 记录为 `runner_id=0`，未能进入任何工作流步骤。
- 这两次最新失败都发生在工作流步骤执行前，不能归因为 Go 测试断言失败，也不能据此判定代码测试通过。当前无法取得真实 Go 执行结果。
- CI workflow 已配置 gofmt、`go test ./...`、Lexer/Parser 独立 coverprofile、race、三组 fuzz 和 `go vet`。当前没有可用 coverprofile 或 `go tool cover -func` 输出；全量测试、race、fuzz、vet 均未获得实际执行证据。100% Lexer/Parser 语句覆盖率仍未测量、未验收。
- 下一步门禁：先取得真实 Go runner 执行结果；运行全量测试并分别采集 `lexer.cover` / `parser.cover`，按 `go tool cover -func` 列出的未覆盖语句定向扩充现有测试文件，再复测全套质量检查。不得虚报测试结果或覆盖率。


## 2026-12-17 — Go CI 失败任务复跑

- 已对 Go CI Run `50045368251`（run #1000）执行失败任务重跑；重跑后仍为 failure，Job `154277894128` 的 steps 为空且没有可用日志。
- Runner Diagnostic Run `50045368182`（run #288）的 Ubuntu/Windows Jobs `154277894276` / `154277893645` 同样没有 steps。该证据表明工作流仍未进入测试步骤，不能归因于 Go 代码或测试断言。
- 测试布局不变：Lexer 171 个、Parser 115 个 Test/Fuzz 声明，分别集中在各自模块测试文件中。声明数量不是覆盖率。
- 没有 coverprofile，因此 Lexer/Parser 语句覆盖率仍为**未测量**；100% 目标未验收。恢复执行后必须运行 `go test ./...`、独立 coverprofile、race、fuzz 和 vet，再依据 `go tool cover -func` 补测。


## 2026-12-17 — 最新 CI 及本地执行环境状态

- 最近三次文档提交触发的 Go CI Runs `50045809706`（#1001）、`50045819362`（#1002）、`50045827359`（#1003）全部失败；最新 Job `154279480240` 无 steps、无可用日志。
- Runner Diagnostic Runs `50045809658`（#289）、`50045819463`（#290）、`50045827501`（#291）连续失败；最新 Ubuntu/Windows Jobs `154279481584` / `154279481841` 均无 steps。故障发生在工作流执行阶段之前，不能归因为 Go 测试断言。
- 当前容器安装 Go 1.23.2，但尝试克隆 GitHub 仓库时因无法解析 `github.com` 而失败，未能建立本地源码副本，未运行 `go test`。
- Lexer/Parser 覆盖率仍**未测量**，没有 `lexer.cover` / `parser.cover`。100% 目标未验收；不得把 runner 分配失败或网络失败描述成代码通过/失败。
- 测试文件组织要求不变：Lexer 与 Parser 测试继续分别集中于各自模块的测试文件；恢复执行后按实际 coverprofile 补测，不为增加文件数量而拆分。


## 2026-12-17 — Runner 兼容性探测

- 诊断工作流新增 `ubuntu-22.04` smoke-test，原有 `ubuntu-24.04`、`windows-latest` 保留。
- Run `50046142410`（#295）：Ubuntu 22.04 Job `154280564579`、Ubuntu 24.04 Job `154280564434`、Windows Job `154280564064` 均无 steps/日志并失败。
- 同一提交的 Go CI Run `50046142848`（#1007）Job `154280566865` 也无 steps/日志并失败。
- Ubuntu 22.04 与 24.04 结果一致，不能通过更换镜像规避当前 Runner 故障。项目测试仍未执行；Lexer/Parser 覆盖率仍未测量。


## 2026-12-17 — Actions 日志端点复核

- Go CI Run `50046209162`（#1010）Job `154280792311` 无 steps；Diagnostic Run `50046209300`（#298）的 Ubuntu 24.04 / Ubuntu 22.04 / Windows jobs `154280791862`、`154280792390`、`154280792451` 均无 steps。
- 对以上四个 jobs 单独查询 steps，均返回空数组；下载 job logs 均返回 `BlobNotFound`；两个 run 均无 artifacts。
- 因此当前没有可检查的 Go test 日志或 coverprofile，不能确认测试通过/失败，也不能验收 100% Parser 覆盖率。解析器代码尚未获得新的执行验证。


## 2026-12-17 — main 源码快照 `0864901095c99997a273108128857fa4313bc197` 审计结果

- 审计时的源码基线位于 `main`：`0864901095c99997a273108128857fa4313bc197`；随后仅追加了本次状态/覆盖率审计文档提交，未改动 Lexer/Parser 源码。
- 测试文件布局：`lexer/lexer_test.go` 与 `parser/parser_test.go` 继续按模块集中。重新扫描顶层 `Test*` / `Fuzz*` 声明：Lexer 171 个、Parser 130 个，均无重复名称。此统计是静态声明审计，不代表测试执行次数、编译成功或覆盖率。
- 最新 Go CI Run #1064（`50053639808`）于 2026-12-17T12:32:36Z 启动，约 3 秒后 failure；Job `154306169068` 返回 `steps: null`、`logs_url: null`。
- 同提交 Runner Diagnostic Run #352（`50053639747`）约 4 秒后 failure；Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 Job 均返回 `steps: null`、`logs_url: null`。该诊断工作流只执行最小 runner smoke-test，不依赖 Go、checkout 或仓库代码；四平台同时无步骤失败，说明当前阻塞位于 Actions job/runner 启动阶段，但 API 证据不足以进一步确定账户额度、服务故障或其他根因。
- 已重试 Go CI #1063 和 Runner Diagnostic #351；新建的 #1064/#352 仍失败。没有测试命令执行证据，也没有 coverprofile 或 coverage artifact。
- `.github/workflows/ci.yml` 已包含 gofmt、全量测试、Lexer/Parser 独立覆盖率、race、fuzz 与 vet；本轮未重复添加无效工作流步骤。
- Parser/Lexer Go 语句覆盖率：**未测量**。语言语法清单也尚未完成规范逐项核验；不能将测试函数数量或静态清单勾选等同于 100% 语言解析覆盖率。
- 下一步：先恢复 Actions runner 或获得可访问仓库源码的本地 Go 执行环境；运行 `gofmt -l`、`go test ./...`、两个独立 coverprofile、`go test -race ./...`、Fuzz 与 `go vet ./...`，然后按实际未覆盖语句补测，保持模块测试集中。


## 2026-12-17 — Go CI #1068 / Runner Diagnostic #356 重试结果

- 审计源码基线：`main` 的 `ec9a38cd9921aac817b0a732503380727a89c4fb`。本轮未改动 Lexer/Parser 生产代码。
- 对 Go CI Run `50053900667`（#1068）和 Runner Diagnostic Run `50053900426`（#356）再次执行失败任务重跑。重跑后 Go CI 仍为 failure；诊断工作流四个平台（Ubuntu 22.04、Ubuntu 24.04、Windows、macOS）也均为 failure。
- Go CI Job `154307406545` 与四个诊断 Job `154307425784`、`154307426266`、`154307426293`、`154307426403` 的步骤信息均未返回（`steps: null`）。没有 checkout、gofmt、Go 编译、测试、覆盖率、race、fuzz 或 vet 的可验证执行记录。
- 现有证据只支持“Actions jobs 未提供可执行步骤记录且运行失败”，不足以断言是 GitHub 平台故障、账户配额、Runner 配置或仓库工作流语法中的哪一种根因。继续修改 Parser/Lexer 或增加测试无法解决尚未定位的启动阻塞，因此本轮不作无依据的代码变更。
- Lexer 与 Parser 测试仍分别集中于 `lexer/lexer_test.go`、`parser/parser_test.go`；上次静态审计分别为 171 / 130 个顶层 Test/Fuzz 声明且无重名。此为源码静态统计，不是测试通过证据。
- 语句覆盖率仍**未测量**，没有 `lexer.cover`、`parser.cover` 或覆盖率 artifact。100% 语言解析目标尚未验收。
- 下一步需取得可运行的 GitHub-hosted/self-hosted runner 或本地可访问源码的 Go 环境；执行全量测试与 Lexer/Parser 独立 coverprofile，再按真实未覆盖语句和 PostScript 语言规范逐项补测。


## 2026-12-17 — Actions Job 元数据与日志端点复核

- 复核 Go CI Run `50053900667` 的第 2 次 attempt：Job `154307406545` 在 `12:34:36Z` 开始、`12:34:38Z` 结束，结论 failure；`runner_id=0`、`runner_name` 为空、`steps=[]`，Job API 的 `logs_url` 为 null。
- 直接请求该 Job 日志下载接口返回 `404 BlobNotFound`；该 Run 没有生成任何 artifact。工作流元数据显示 Go CI workflow 处于 `active`，因此不是工作流被禁用的证据。
- 这进一步确认失败发生在实际步骤执行记录出现之前，但仍无法从当前 API 数据判断平台调度、账户/组织策略、runner 服务或其他基础设施层面的具体原因。
- 不修改 Go CI 的测试命令、不降低质量门槛，也不制造额外的测试文件来掩盖环境问题。源码基线未变化；Lexer/Parser 测试执行与覆盖率仍待可用 runner 验证。


## 2026-12-17 — 最新 CI #1072 / #360 与源码审计

- 最新 Go CI Run `50054258362`（#1072）Job `154308276579` 失败且没有 steps/logs_url；Runner Diagnostic Run `50054258384`（#360）四个平台的 smoke-test jobs 全部失败且没有 steps/logs_url。
- 当前测试文件静态声明计数：Lexer 171、Parser 130，均无重名。历史日志中的 Parser 115 为旧快照计数；本次开发日志已明确区分。
- CI workflow 已包含全量测试、分包覆盖率、race、fuzz、vet；阻塞点仍是 Runner 在执行步骤前失败，而不是缺少测试命令配置。
- 本轮仅进行源码/测试组织/CI 元数据审计并更新日志，没有实际执行 Go 测试、覆盖率、race、fuzz 或 vet；无源码改动，无 100% 覆盖率结论。


## 2026-12-17 — CI #1075 / Runner Diagnostic #363

- Go CI 与四平台 Runner Diagnostic jobs 均在 runner steps 产生前失败；五个 job 的 steps/logs_url 均为空，逐个下载日志均返回 `404 BlobNotFound`。
- 主 CI 和诊断 workflow 已有测试、覆盖率、race、fuzz、vet 与多平台 smoke step 配置；当前证据不足以确定 runner 无法启动的根因，不将其归因于某一特定平台设置或账号限制。
- 当前容器访问 GitHub 远端时 DNS 解析失败，无法取得源码副本执行本地 Go 命令。
- 本轮只做静态源码复核与验证阻塞记录，无生产代码改动；没有 `go test` / coverage / race / fuzz / vet 的实际执行结果，100% 解析覆盖率尚未验收。


## 2026-12-17 — CI 重试结果（attempt 2）

- 对 Go CI #1078 与 Runner Diagnostic #366 的失败 jobs 发起一次重跑。Go CI job `154310679674` 再次在 runner 分配/步骤启动前失败；四个平台诊断 jobs `154310695997`、`154310696345`、`154310696606`、`154310697148` 同样均无 runner ID、runner 名称和 steps。
- 重跑没有产生 Go 测试日志或覆盖率 artifact。根因尚不能由现有 Actions 元数据确定；没有测试通过或 100% 解析覆盖率的证据。


## 2026-12-17 — main HEAD 61d8e6f 状态

- 当前开发分支：`main`；审计基线：`61d8e6f1131d9df43a56eac783987289b8e1cffa`。
- 测试组织：Lexer 172 个、Parser 130 个 Test/Fuzz 声明，分别集中于 `lexer/lexer_test.go` 和 `parser/parser_test.go`；不增加碎片测试文件。
- Parser 静态复核覆盖 EOF、未知 token、复合结构、字典、深度限制、原子 payload、homogeneous array、BOS 对象与引用图边界。静态映射不能替代动态覆盖率。
- Go CI #1109 与 Runner Diagnostic #397 的 attempt 2 均失败，所有 job steps 为空；没有实际 Go 测试或覆盖率产物。
- Lexer/Parser 语句覆盖率：**未测量**。100% 目标仍开放；不得以测试声明数量或 CI 状态代替 coverprofile。


## 2026-12-17 — Parser precondition 补测与 Actions 复核

- 最新 main HEAD：`264660d78cf10d0335abcaa12a117146c667f871`。Parser 测试文件增加两个集中测试：TestParseCompositePreconditionErrors（6 类入口/状态）与 TestParseDictionaryPreconditionErrors（4 类入口/状态），测试文件仍为 parser/parser_test.go。
- Lexer / Parser 顶层 Test/Fuzz 声明数静态统计为 173 / 132；当前测试文件路径仍仅有 lexer/lexer_test.go 与 parser/parser_test.go。声明数不是测试执行数或覆盖率。
- 最新 Go CI Run `50068392655` 与 Runner Diagnostic Run `50068392541` 均 completed/failure。Go CI Job `154357...`（以 Jobs API 为准）`runner_id=0`、`steps=[]`；Diagnostic 四平台 jobs 同样 `runner_id=0`、`steps=[]`。这表示未进入工作流步骤，不能据此认定测试代码失败或通过。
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

## 2026-12-17 — Parser/Lexer coverage audit and runner retry

- 静态审计确认测试仍集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`，当前分别包含 Lexer 173、Parser 142 个 Test/Fuzz 声明；没有为同一模块继续拆分测试文件。
- Parser 测试已覆盖文本复合结构、Token 流边界、原子 Token payload 校验、BOS 对象物化与引用图、最大嵌套深度、游标事务回滚、并发缓存和 Token payload 图快照等关键路径。Lexer 测试覆盖 PostScript 词法形式、数字语法、字符串/Hex/ASCII85、二进制 token/BOS、名称解析、位置追踪及边界防御路径。
- 对 Go CI Run `50071015516` 和 Runner Diagnostic Run `50071015237` 执行失败任务重跑。重跑后 Go CI job `154367080972` 与诊断 jobs `154367093945`、`154367094518`、`154367094534`、`154367094705` 仍返回 `steps=null`、`logs_url=null`；没有证据表明 runner 已启动。
- 因 runner 未执行任何步骤，本轮仍无法取得 `go test ./...`、race、fuzz、vet 或 coverage profile 的真实结果。静态测试声明数量不是覆盖率；Lexer 与 Parser 的 100% 语句覆盖率均未验收。
- 下一步优先恢复可用的 Go Actions runner；一旦实际执行成功，先运行 `go test ./...`，再分别生成 Lexer、Parser 的 coverage profile，按未覆盖语句逐项补测。继续保持每个模块仅使用现有集中测试文件。

## 2026-12-17 — Dedicated Lexer/Parser coverage workflow

- 新增 `.github/workflows/parser-lexer-coverage.yml`，仅在 main 上 Lexer/Parser、Go module 或该 workflow 变更时触发，也支持手动触发。
- Workflow 首先执行完整的 `go test ./...`；随后分别为 `./lexer` 与 `./parser` 生成 atomic coverage profile，并输出 `go tool cover -func` 的逐函数覆盖率明细；最后上传两个 profile 作为 14 天保留的 Actions artifact。
- 此 workflow 为覆盖率目标提供可重复、可审计的测量入口，不设置未经基线测量的虚假阈值，也不把测试声明数量当作覆盖率。
- 本次提交后仍需以 Actions 实际运行结果为准。此前 runner jobs 多次在 runner 分配前失败，因此本地/CI 测试与 100% 覆盖率均未验收；待 runner 可用后，根据 profile 的未覆盖语句继续补入现有 `lexer/lexer_test.go`、`parser/parser_test.go`。


## 2026-12-17 — Actions Job runner 分配字段核验

- 当前 main HEAD：`e8ba395d383af48ec598ceeb32ee6c7893c1b320`。本轮没有改动 Parser/Lexer 生产逻辑或测试。
- 重新核验覆盖率 workflow：`Parser and Lexer Coverage`（workflow ID `458007252`）状态为 `active`，因此不是该 workflow 被禁用。最近 Run `50071771492` 的 attempt 3 中，Job `154370257649` 在约 2 秒内失败；Jobs REST 明确返回 `runner_id=0`、空 `runner_name`、`steps=[]`、`labels=[ubuntu-latest]`。
- Runner Diagnostic Run `50071771434` 的 attempt 2：Ubuntu 22.04、Ubuntu 24.04、Windows、macOS 四个 job 全部没有 runner 分配或 steps；Ubuntu 22.04 的重跑也未产生步骤。Go CI Run `50071771387` 同样在约 3 秒内失败，未分配 runner。
- 以上证据将阻塞点收窄为 GitHub Actions job 未获得 runner，而非工作流步骤中的 Go 编译或测试失败。现有连接不允许读取 Actions permissions / runner 管理端点，因而无法进一步区分账户额度/计费限制、仓库 Actions 策略或 GitHub 服务端分配问题；不臆测具体根因。
- 本地容器确认 Go `1.23.2` 已安装，但访问 GitHub 远程仓库时 DNS 解析失败，无法克隆源码。当前也没有完整本地源码副本，因此不能运行本地测试。
- 本轮未执行 `go test`、race、fuzz、vet；未生成 `lexer.cover` / `parser.cover`。两个包语句覆盖率仍为**未测量**，100% 目标未验收。测试继续集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 恢复路径：仓库所有者需在 GitHub 仓库 Settings → Actions → General 检查 Actions 是否允许运行，并在账户 Billing / Actions usage 检查额度或限制；同时检查 GitHub Status 的 Actions 服务状态。runner 可分配后再运行完整测试与覆盖率，不再对同一无 runner job 做无效重复重试。


## 2026-12-17 — 最新 main 提交后的 Actions 回归检查

- 诊断记录提交 `92b5058e133d72b3381d73cecfe28eed66a9061e` 后，GitHub 自动触发 Runner Diagnostic Run `50072567902`（#493）与 Go CI Run `50072568166`（#1205）。
- Runner Diagnostic 四个平台 Job：`154371661182`（Ubuntu 24.04）、`154371661542`（macOS）、`154371661607`（Ubuntu 22.04）、`154371661618`（Windows），均 completed/failure，且 `logs_url=null`、`steps=null`。Go CI Job `154371661065` 同样 completed/failure、无日志和步骤。
- 因此最新 main 提交再次复现“Job 未进入步骤执行”的故障。没有任何证据显示 Go 编译、单元测试、覆盖率、race、fuzz 或 vet 已启动；不能将这些 Run 标记为代码测试失败或通过。
- 当前不再通过无意义的重复 rerun 消耗诊断次数。需先由仓库/账户所有者检查 Actions 策略、额度与 GitHub Actions 服务状态。Lexer/Parser 语句覆盖率继续为**未测量**，100% 目标未验收；测试文件仍按模块分别集中。


## 2026-12-17 — Actions allocation blocker confirmed across all hosted runner families

- 本轮核验 main 最新 Go CI Run `50073622176`（#1210）：Job `154375354936` completed/failure，`runner_id=0`、`steps=null`、`logs_url=null`。同提交 Runner Diagnostic Run `50073622566` 的 Ubuntu 24.04、Ubuntu 22.04、Windows、macOS 四个 jobs（`154375356996`、`154375356918`、`154375356952`、`154375356232`）全部 completed/failure，均无 runner、steps 或日志 URL。
- 通过 Workflow API 确认 Go CI（ID `457398910`）、Runner Diagnostic（ID `457456224`）和 Parser and Lexer Coverage（ID `458007252`）均为 `active`。因此不是这些 workflow 被禁用；但现有 GitHub 连接不开放 Actions 账户计费/额度与仓库策略管理端点，不能据此判断 runner 分配失败的具体账户或平台原因。
- 不再重复重跑同类无 runner jobs。仓库所有者需检查 Settings → Actions → General、账户 Billing / Actions usage，并核对 GitHub Status 的 Actions 服务状态。确认 runner 能启动后，先跑全量测试与专用覆盖率 workflow。
- 本轮仅做仓库与 CI 状态审计，未改 Parser/Lexer 生产代码和测试。未执行 `go test ./...`、race、fuzz、vet，未生成 coverprofile；Lexer/Parser 语句覆盖率仍为**未测量**，100% 目标未验收。测试仍集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。

## 2026-12-17 — Latest main verification (ae9b542)

- 当前 `main` HEAD：`ae9b542aef38c3ae886b8b772f1bca6b59cf3e76`。最新 Parser and Lexer Coverage Run `50074186091`（attempt 2）、Go CI Run `50074186449`（attempt 2）均 completed/failure；Jobs API 分别返回 `runner_id=0`、`runner_name=""`、`steps=[]`。同提交 Runner Diagnostic Run `50074186196` 的 Ubuntu、Ubuntu 22.04、Windows、macOS 四个平台 jobs 也全部 `runner_id=0`、`steps=[]`。
- 本次失败发生在 Runner 分配/启动之前，没有 checkout、Go setup、测试步骤或 coverage artifact；不能解释为 Go 测试失败，也不能解释为通过。现有权限不足以确认 Actions 账户额度、仓库策略或 GitHub 平台侧的具体根因。
- 静态检查确认 Parser/Lexer 生产代码与测试入口仍分模块集中；测试文件保持 `parser/parser_test.go`、`lexer/lexer_test.go` 两个文件。本轮没有可靠的 coverprofile 来指认具体未覆盖语句，因此不添加猜测性测试或无依据的解析器改动。
- 本轮未实际执行 `go test ./...`、race、fuzz、vet；Lexer/Parser 语句覆盖率继续为**未测量**，100% 目标未验收。Runner 恢复后先执行全量测试和两个包独立 coverprofile，再按逐函数报告补测。

## 2026-12-17 Runner retry verification

- Retried failed jobs for Go CI run `50075073352` (attempt 2) and Runner Diagnostic run `50075072969` (attempt 2).
- Both retries completed with `failure`; Go CI job `154381297062` and diagnostic jobs `154381320513`, `154381321011`, `154381321032`, `154381321386` expose empty step lists through the Actions jobs API.
- No checkout, Go setup, test, or coverage step is evidenced. This is an execution-environment/runner-start failure, not evidence that Go tests themselves failed.
- Lexer and Parser coverage remain unmeasured; 100% is not yet verified. No coverage-driven tests or parser/lexer production changes are made without an actual profile.
- Tests remain consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`; all work remains on `main`.


## 2026-12-17 — Check-run metadata narrows the Actions failure window

- 最新 main HEAD 9dd1b63fa03a3beaad47276da53ccb15ba0e5c7c 的 Go CI Run 50075471988 与 Runner Diagnostic Run 50075471987 均已结束失败。Run 元数据显示 Go CI 从 14:26:08Z 启动并于 14:26:11Z 结束；四平台诊断 jobs 约在 2–7 秒内结束。
- 通过 commit check-runs API 交叉确认：Go CI job 154381867151 与四个诊断 jobs 均为 completed/failure；每个 check run 有 1–2 条 annotation，但 Jobs API 的 steps 为空、runner_id 为 0 或缺失、日志下载返回 BlobNotFound。故失败发生在 runner 启动/分配或执行步骤前的可能性很高；annotation 正文当前连接无法读取，不能进一步定性。
- 仓库 API 确认仓库为 private、default branch 为 main，相关 Go CI workflow 状态为 active。Actions permissions endpoint 不在当前连接允许范围内，因此无法验证账户额度、仓库策略或组织策略；不把其中任何一项写成已确认根因。
- 本轮未改解析器和测试代码，未执行 Go 测试，也没有覆盖率 profile。Lexer/Parser 语句覆盖率仍未测量，100% 目标未验收；测试继续集中在各模块既有测试文件。


## 2026-12-17 — Latest post-documentation CI recheck

- 最新 main HEAD `87a0415417363bc59672ce47f9ede7f2b3911e5d` 自动触发 Go CI Run `50075893716` 与 Runner Diagnostic Run `50075893792`。两者均在数秒内 completed/failure；Go CI test job `154383353784` 和四个平台 smoke jobs 均未返回可用 steps。
- 对前一轮两个 workflow runs 的 job 日志下载均返回 `BlobNotFound`。结合持续出现的空 steps / 无 runner 证据，当前没有任何测试命令已执行的证据。
- 静态复核 `.github/workflows/ci.yml`、`runner-diagnostic.yml`、`parser-lexer-coverage.yml`：三套 workflow 均启用；使用标准 GitHub-hosted runner 标签（ubuntu-24.04、ubuntu-latest、ubuntu-22.04、windows-latest、macos-latest），均有实际 steps。CI 的 Go 版本与 go.mod 声明的 1.22 相符。没有发现能解释跨平台、跨 workflow 立即失败的 YAML 或 runner-label 错误，不作无依据修改。
- 本轮未运行 go test、race、fuzz、vet，未生成 coverprofile；Lexer/Parser 覆盖率仍未测量，100% 目标未验收。测试文件布局保持模块内集中。


## 2026-12-17 — Failed-job retry confirms CI failure is pre-step

- 对 Go CI Run `50076141970` 和 Runner Diagnostic Run `50076142082` 执行 GitHub `re-run failed jobs`，两次 API 均接受重试。Go CI attempt 2 再次在约数秒内 failure，Job `154384738895` 没有 steps；诊断 attempt 2 中 Ubuntu 22.04、Ubuntu 24.04、Windows jobs 再次失败且无 steps，macOS job 在最后检查时仍 queued。
- 重试没有恢复可见 Runner/步骤记录。没有 `go test` 实际执行证据，也没有覆盖率 profile。根因仍未能从当前 GitHub 连接确认；不将其归因于 Go 源码或测试断言。
- 本轮仅重试失败 jobs 和记录证据，未修改解析器或测试代码；Lexer/Parser 覆盖率仍未测量，100% 目标未验收。


## 2026-12-17 — Latest push still cannot start Actions jobs

- 本次文档提交 `7befdb4` 触发 Go CI Run `50076402419` 与 Runner Diagnostic Run `50076402458`。Go CI job `154385158630` 已 failure，仍无 steps；诊断 job `154385159731`（Ubuntu 22.04）、`154385160635`（Ubuntu 24.04）、`154385160710`（Windows）已 failure 且无 steps，macOS job `154385160500` 在检查时仍 queued。
- 对上一轮重试的 job 调用 steps/logs API：steps 返回空数组；日志下载返回 Azure `BlobNotFound`。这意味着当前连接拿不到 runner 失败的原始日志/annotation 正文，无法确认具体根因。
- 需要仓库管理员在 GitHub 仓库 Settings → Actions → General 检查 Actions 是否启用、允许的 Actions / runner policy；并在账户或组织 Billing → Usage 查看 Actions minutes/额度与付款状态。当前连接无权读取 Actions 管理设置和 Billing 信息。请提供页面中的错误提示或截图，才能继续定位。
- 本轮未运行 Go 测试，未生成 coverage profile；Lexer/Parser 覆盖率仍未测量，100% 目标未验收。未做猜测性代码改动。


## 2026-12-17 — Parser/Lexer coverage inventory and runner recheck

- Re-audited the centralized test files on `main`: `lexer/lexer_test.go` contains 173 Test/Fuzz functions and `parser/parser_test.go` contains 154. Tests remain grouped by module; no extra test files were introduced.
- Re-read `.github/workflows/parser-lexer-coverage.yml` and `.github/workflows/ci.yml`: both invoke `go test ./...`, generate separate Lexer and Parser coverprofiles, print per-function coverage, and enforce exactly `100.0%` statement coverage. The dedicated workflow also uploads both profiles.
- Latest inspected push-triggered Go CI run `50027369494` and Runner Diagnostic run `50027369487` both completed with failure. Their jobs API responses expose `steps=null` for Go CI and empty steps for both diagnostic jobs; no test or coverage command is evidenced. This is a pre-step execution/runner failure, not a Go test assertion result.
- No coverprofile was produced or available. Lexer/Parser statement coverage therefore remains **unmeasured**; 100% is not claimed or accepted. No speculative parser/lexer source edits or ungrounded tests were added in the absence of a coverage report.
- Next evidence-driven step: once a GitHub-hosted runner starts, require a successful `go test ./...`, then use the two package coverprofiles and per-function report to add missing cases inside the existing module test files until both totals reach 100.0%.


## 2026-12-17 — Continued main-branch CI and coverage investigation

- Confirmed repository default branch remains `main`; all inspection and documentation work in this round targets `main`.
- The latest documentation commit `9a684fbea18efdc128402a78947742ed46e055ac` triggered Go CI Run `50080618868` (run #1243), which completed with failure. Its test job `154400048061` exposes no steps; the steps endpoint returns an empty array. Job-log retrieval returns Azure `BlobNotFound`, and the run has no coverage artifacts. This provides no evidence that checkout, Go setup, tests, or coverage commands ran.
- Runner Diagnostic Run `50080618860` (run #531) is still partially queued: Ubuntu 22.04, Ubuntu 24.04, and Windows smoke jobs completed with failure, while macOS remains queued at the time of inspection. The three completed jobs do not expose steps. Thus runner startup remains unresolved across multiple hosted-runner labels; no source-level test failure has been established.
- A retry request for Go CI was rejected because the workflow was already running (HTTP 403); no duplicate retry was started. The existing run was rechecked instead.
- No coverage artifacts or profiles are available. Lexer and Parser statement coverage remain **unmeasured**, and the 100% target remains open. No parser/lexer code or tests were changed without executable test/coverage evidence. Existing test consolidation remains intact: `lexer/lexer_test.go` and `parser/parser_test.go`.
- Next action remains operational: resolve GitHub Actions runner allocation/startup with repository/account administration, then run the complete suite and use actual per-function coverage output to drive focused additions to the two existing module test files.


## 2026-12-17 — Coverage workflow evidence across parser test commits

- Expanded the CI audit beyond the documentation-only commit: the Parser and Lexer Coverage workflow was triggered by five consecutive parser-test commits on `main` (runs #10–#14; run IDs `50079720278`, `50079879523`, `50080004424`, `50080191625`, `50080352206`). All five runs concluded `failure`.
- For each of those five runs, the coverage job concluded `failure`, exposed `steps: null`, and the workflow run had no artifacts. The latest coverage job (run #14, job `154399100406`) also returned an empty step list when queried directly. Therefore none of these results establishes that `go test ./...`, either package coverage command, or the 100% gate actually executed.
- Corresponding Go CI runs for the same commits also failed with their test job exposing no steps. Runner Diagnostic runs repeatedly showed Ubuntu 22.04, Ubuntu 24.04, and Windows smoke jobs failing with no steps, while macOS remained queued at inspection time.
- This confirms the blocker affects the parser-test commits themselves, not merely the later documentation commits. No coverage profile is available, so package coverage remains **unmeasured** and the 100% requirement remains unverified. The large consolidated test files are retained; further speculative test additions are deferred until a runner can execute them and produce a function-level report.


## 2026-12-17 — Re-run verification and repository Actions access

- Confirmed the connected GitHub identity has `admin` permission on this repository, and both Go CI and Parser and Lexer Coverage workflows are `active`. This rules out a missing repository-admin role and a disabled workflow as the immediate explanation; it does not expose account billing, spending limits, or organization policy.
- Explicitly re-ran the failed Go CI test job (new job `154403713541`) and the failed Parser/Lexer coverage job (new job `154403739426`). GitHub accepted both re-run requests, but both jobs again completed with `failure` and exposed no steps; the coverage run still produced no artifacts. Thus the re-run did not reach a test command and yielded no coverage data.
- Runner Diagnostic run #533 continues to show Ubuntu 22.04, Ubuntu 24.04, and Windows smoke jobs failing without steps; macOS remained queued at the latest check. This is consistent with runner allocation/startup failure, but the available API output does not identify a billing or policy root cause.
- No parser/lexer production code or tests were changed in this round. Lexer and Parser coverage remain **unmeasured**; the 100% acceptance target remains open. Next useful action is to inspect the account-level Actions usage/spending limit and any Actions policy restriction, then rerun the same jobs and require actual step logs and coverprofile artifacts before adding coverage-driven tests.


## 2026-12-17 — Parser encoded-name test contract

- Fixed a contradictory Parser test fixture: raw `uint32` is now classified as malformed `EncodedName` payload; valid `lexer.EncodedSystemName` values remain in the successful atom matrix.
- Commit: `c5d9509901fe6804d1f88afa5b595570463a036a`.
- This is a static consistency correction only. No successful Go test or coverage run is available; Lexer/Parser coverage remains unmeasured and the 100% goal remains unverified.
- Test layout remains `lexer/lexer_test.go` and `parser/parser_test.go`.


## 2026-12-17 — Latest Parser coverage workflow (#15)

- Parser test contract correction is on `main`: `c5d9509`; formatting follow-up: `739f775`.
- Parser and Lexer Coverage #15 and Go CI #1247 both failed before exposing any steps; Runner Diagnostic #535 completed Ubuntu/Windows smoke jobs with empty step lists. No test or coverage command execution can be confirmed.
- No coverage artifact/profile exists. Lexer/Parser coverage remains unmeasured; 100% Parser coverage is not accepted. Tests remain grouped in the existing two module files.


## 2026-12-17 — Continued parser coverage verification (main)

- Rechecked the current main HEAD: `131b7dc67544c9299078ba5fb985208b2c8787c5`. Its Go CI run `50082907334` (#1251) completed with failure; job `154408176595` reports no runner steps. Runner Diagnostic run `50082908204` again has Ubuntu 22.04, Ubuntu 24.04, and Windows jobs failing without steps; macOS remains queued at inspection time.
- Queried the latest Go CI job steps and run artifacts directly: the step list is empty and no artifacts were produced. Job-log retrieval returns Azure `BlobNotFound`. Thus there is still no evidence that checkout, Go setup, `go test ./...`, or coverage commands ran.
- Attempted an independent local checkout to run tests, but this execution environment cannot resolve `github.com`; no local test execution or coverage profile is available from this session.
- No speculative parser/lexer test cases or production changes were committed without executable feedback. Tests remain consolidated in `parser/parser_test.go` and `lexer/lexer_test.go`; statement coverage remains **unmeasured**, and the 100% target remains unverified.
- Next step: restore GitHub-hosted runner allocation and/or provide an environment with repository checkout and Go toolchain access. Then run the full suite, generate per-package coverprofiles, and fill only the function-level gaps shown by `go tool cover -func`.


## 2026-12-17 — Go CI and hosted-runner recheck (#1254 / #542)

- Audited the latest main-triggered Go CI run `50083081474` (#1254): test job `154408789118` concluded failure but exposes `steps: null`; a direct step query returns an empty list. No workflow artifacts are available, so no formatting, `go test`, coverage, race, fuzz, or vet command is evidenced.
- Runner Diagnostic run `50083081553` (#542) repeats the cross-platform startup pattern: Ubuntu 22.04, Ubuntu 24.04, and Windows jobs completed failure without steps; macOS remains queued. This points to a hosted-runner startup/allocation problem rather than a demonstrated Go source/test failure, but the API does not reveal the account-level cause.
- Reviewed `.github/workflows/ci.yml` and `.github/workflows/parser-lexer-coverage.yml`: both already define checkout, Go setup, package coverage collection, and the explicit 100.0% coverage gate. No workflow syntax or missing coverage command was identified in this review.
- Independently attempted `git ls-remote https://github.com/jilieryuyi/go-PostScript.git refs/heads/main` from the available execution container; DNS resolution for `github.com` failed. Consequently there was no local Go test run either.
- No parser/lexer source or test changes were made without executable test feedback. Tests remain consolidated in `parser/parser_test.go` and `lexer/lexer_test.go`. Lexer and Parser statement coverage remain **unmeasured**; 100% remains an unmet, unverified acceptance target.
- Required unblock: restore GitHub Actions hosted-runner availability/account policy and provide an execution environment with GitHub access. Once a job exposes real steps, use its function-level cover reports to drive focused additions in the existing module test files.

## 2026-12-17 — Go CI 重试第 6 次仍未进入 Runner

- 当前审计基线仍为 `main` HEAD `629382576b5605624be2a48ed8272bb5c8d1a08b`。针对 Go CI Run `50083267602` 的 Job `154416399507` 发起第 6 次重试，GitHub 接受请求；重试后 Job ID 更新为 `154435228653`，最终仍以 failure 结束。
- 最新 Jobs API 返回 `steps=null`、`logs_url=null`；尝试下载 Job 日志得到 `BlobNotFound`。没有 checkout、Go setup、测试或覆盖率命令的执行证据。故本次失败仍属于 Runner/Job 启动阶段阻塞，不能归类为 Go 测试失败，也不能当作测试通过。
- 对 Parser 源码和集中测试文件做了静态入口映射：`parser/parser.go` 当前 708 行，`parser/parser_test.go` 当前 4,676 行；公开/内部解析路径均有大量对应测试入口。该映射只用于审查测试组织和调用关系，不能推导逐语句覆盖率。
- 测试文件组织未变：Parser 仍集中在 `parser/parser_test.go`，Lexer 仍集中在 `lexer/lexer_test.go`。本轮没有添加零散测试文件，也没有在缺乏可执行反馈时改动生产解析逻辑。
- Lexer / Parser coverprofile 仍未生成，两个包的语句覆盖率仍为**未测量**；100% 目标尚未验收。下一步必须先恢复 Runner 或本地可访问源码的 Go 执行环境，再以 `go test ./...` 和独立 `go tool cover -func` 报告驱动补测。

## 2026-12-17 — Parser 内部 nil 接收者保护分支补测

- 在现有 parser/parser_test.go 中新增 TestParseInternalNilParserReturnsSyntaxError，直接调用内部 parse() 的 nil 接收者路径，并断言返回值、错误类型、错误消息及零值位置。
- 未新增测试文件；Parser 测试仍集中在 parser/parser_test.go。当前 Parser 测试入口由 154 个增加为 155 个（Test/Fuzz/Example 入口计数）。
- 提交：e8b5efaa718897ba41b8f8c9b56c7856f647f2fc。
- 对应 Go CI Run 50092066445 / Job 154440614661 已失败，但 Jobs API 返回 steps=null；Runner Diagnostic Run 50092066473 的已完成 smoke jobs 同样没有步骤。当前仍无证据表明 Go 测试命令实际执行。
- 本次补测是基于源码分支审查的针对性用例，不代表已获得覆盖率增量。Parser/Lexer coverprofile 仍未生成，100% 语句覆盖率目标仍未验收。


## 2026-12-17 — Public Parser nil-receiver branch and latest runner audit

- `main` HEAD is `3a9772b23ef85a3da28bbd27147473014cda478e` (`style(parser): normalize nil receiver test spacing`). The preceding test commit `f1c19b06960e8d3faef943ad5d59887f580d8db4` adds `TestParseNilReceiverReturnsSyntaxError` to the existing `parser/parser_test.go`; the follow-up only normalizes blank-line spacing.
- The new test checks the public `(*Parser).Parse()` nil-receiver path: nil Program, `*SyntaxError`, exact message, and zero position. No additional test file was created.
- Push-triggered Go CI run `50093235220` and Parser/Lexer Coverage run `50093235087` both failed. Their jobs (`154444790736` and `154444789728`) expose `steps=null`, `logs_url=null`; direct step queries return empty arrays. Runner Diagnostic run `50093235199` also shows Ubuntu 22.04, Ubuntu 24.04, and Windows smoke jobs failing without steps; macOS was still queued at the latest poll.
- These records do not show that checkout, Go setup, `go test`, coverage collection, race, fuzz, or vet executed. The current connection cannot retrieve job logs (`BlobNotFound`) or coverage artifacts. The failure remains an execution/runner-startup blocker, not evidence of a source-level test failure.
- No coverage percentage is inferred from test counts or static inspection. Lexer and Parser statement coverage remain **unmeasured**; 100% is not accepted. Keep tests consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`; resume coverage-driven test additions only after a real runner produces `lexer.cover` and `parser.cover`.


## 2026-12-17 — Post-documentation CI runner recheck

- Latest `main` HEAD at audit time: `cf36feb446766e9b9210944ec89142bb5f9bcdd0`.
- Go CI run `50093647970` failed; its only test job `154446248664` exposes `steps=null` and `logs_url=null`. Parser/Lexer coverage run `50093235087` from the preceding code commit likewise had no steps and no artifacts.
- Runner Diagnostic run `50093647876` again shows Windows and both Ubuntu smoke jobs failing without steps; macOS remained queued at the last poll. Direct log retrieval for the Go CI and Ubuntu smoke jobs returns Azure `BlobNotFound`.
- This is repeated evidence of workflow jobs not reaching a runner/step execution record. It is not a Go test failure report and not a passing test result. No checkout, `go test`, coverprofile, race, fuzz, or vet execution is established.
- No source/test changes are justified without executable feedback. Tests remain grouped in `lexer/lexer_test.go` and `parser/parser_test.go`; Lexer/Parser statement coverage remains **unmeasured**, and the 100% target remains unverified. Next step is administrator-side Actions runner/policy/billing diagnosis or a working Go-enabled environment with repository access.


## 2026-12-18 — 最新 main 执行状态

- 审计基线：`3e2348f02fbc13055b1042630761971433d2dc6a`。
- 测试组织：Parser 继续集中于 `parser/parser_test.go`；Lexer 继续集中于 `lexer/lexer_test.go`，本轮未增加测试文件。
- 最新 Go CI Run `50093848237` / Job `154459104962` 在 Runner 分配阶段失败，`runner_id=0` 且 `steps=[]`；没有任何 Go 测试或覆盖率命令执行证据。容器内克隆仓库也因无法解析 `github.com` 失败。
- Lexer / Parser 语句覆盖率均为**未测量**，100% 目标未验收。不得将 Runner 启动失败表述为代码测试失败或通过。
- 下一步：恢复可执行 Runner/本地源码环境后，先运行 `go test ./...` 和两个包独立 coverprofile，再按真实未覆盖语句在既有模块测试文件中补齐。


## 2026-12-18 — Go CI 重跑结果

- Go CI Run `50097658427` Attempt 2 的 Job `154460892411` 仍以 failure 结束，且没有步骤/日志记录；未能执行 Go 测试和覆盖率采集。
- Lexer / Parser 覆盖率仍为**未测量**，100% 验收目标未完成。测试仍分别集中在 `lexer/lexer_test.go`、`parser/parser_test.go`。需要先恢复 GitHub Runner 或本地 Go 执行环境。


## 2026-12-18 — Latest main CI allocation audit (07bb35b)

- 当前 main HEAD：`07bb35b5c420c011ffa00229961f9471a61e2a81`。
- Go CI Run `50097848650`（run #1268，attempt 2）失败；Job `154462603411` 的 Steps API 返回空数组，日志下载返回 `BlobNotFound`，Run artifacts 为空。没有 checkout、Go setup、`go test` 或覆盖率采集的执行证据。
- 同提交 Runner Diagnostic Run `50097848635`（run #556）在本次审计时仍为 queued，尚不能据此判断 runner 是否恢复。
- 专用 Parser/Lexer Coverage workflow 配置仍包含完整测试、独立 coverprofile 和 100% 门禁；但最新 main 提交仅修改文档，不会触发其 path-filter push 事件。当前没有新的 coverprofile。
- 因此本轮不虚构覆盖率，也不盲目添加测试或修改解析器逻辑。Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收；测试文件继续分别集中于 `lexer/lexer_test.go` 和 `parser/parser_test.go`。
- 下一步应先确认 GitHub Actions Runner/Job 启动恢复，再对实际代码提交执行完整测试和两个包的独立覆盖率采集；按报告中的未覆盖语句补测。


## 2026-12-18 — main HEAD 5d467c8：最新 CI 启动状态复核

- 当前审计基线：`main` HEAD `5d467c8ffd0d180e7963ee5782c87cdaba323b2e`（提交说明：`docs: record pre-step CI retry failure`）。
- 该提交触发的 Go CI Run `50101797943`（run #1285）已结束为 failure；Job `154476941122` 的 Jobs API 返回 `steps=null`、`logs_url=null`，Run artifacts 为空。没有 checkout、Go setup、`go test` 或覆盖率命令的执行证据。
- 同提交 Runner Diagnostic Run `50101797685`（run #573）在本次检查时仍为 queued，尚无 Runner 恢复结论。
- Parser/Lexer 专用覆盖率工作流仍配置独立 coverprofile 与严格 100.0% 门禁；但当前文档提交没有触发其源码路径过滤规则，因而不能据此获得新的覆盖率数据。
- 测试布局保持不变：Parser 集中于 `parser/parser_test.go`，Lexer 集中于 `lexer/lexer_test.go`。未新增分散测试文件。
- Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。当前阻塞仍是 Actions Job 未进入 Runner，而非已证实的代码测试失败；不以静态推测伪造覆盖率或盲目修改解析器。
- 下一步：先恢复可执行 Runner/本地 Go 环境；随后执行 `go test ./...`、分别生成 `lexer.cover` 与 `parser.cover`，按 `go tool cover -func` 的实际未覆盖语句在现有模块测试文件中补齐。


## 2026-12-18 — 执行环境状态复核（main）

- 最新 Go CI 重跑仍在 Runner/Job 启动前失败：Run `50103931475` / Job `154482604544` 无步骤记录，日志不可取（`BlobNotFound`）。同提交 Runner Diagnostic 中 Ubuntu 22.04、Ubuntu 24.04、Windows 均未进入步骤；macOS 当时仍排队。
- 本地容器有 Go `1.23.2`，但无法解析 `github.com`，仓库克隆失败，无法形成可执行源码工作树。
- 当前没有 `go test ./...`、Lexer/Parser coverprofile、race、fuzz 或 vet 的执行结果。不得将 CI 的预步骤失败误判为代码失败或通过。
- 测试文件继续按模块集中于 `lexer/lexer_test.go`、`parser/parser_test.go`；未新增分散文件。
- Lexer / Parser 语句覆盖率：**未测量**。100% 仍为待验收目标。解除阻塞后，先运行全量测试及两个包独立覆盖率，再按报告补齐。


## 2026-12-18 — 最新 CI #1289 状态

- 当前基线 HEAD：`7c7bca6d4ae1423c4d062e90976689efbe9cbd11`。Go CI Run `50104262679` / Job `154483774658` 失败，但 Steps API 为空、日志为 `BlobNotFound`、artifacts 为空；没有任何 Go 测试或覆盖率步骤的执行证据。
- 同提交 Runner Diagnostic Run `50104262772`：Windows、Ubuntu 24.04、Ubuntu 22.04 jobs 无 steps 失败；macOS 检查时仍排队。
- 当前集中测试文件静态清单：Parser 156 个 Test/Fuzz 函数，Lexer 173 个 Test/Fuzz 函数。函数数量不代表覆盖率或测试通过。
- Parser/Lexer 测试仍分别集中于 `parser/parser_test.go` 和 `lexer/lexer_test.go`；未新增分散测试文件，未修改生产代码。
- Lexer / Parser 语句覆盖率：**未测量**；100% 目标仍未验收。解除 Runner/源码访问阻塞后，必须真实运行全量测试及独立 coverprofile。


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


## 2026-12-18 — 最新 Runner Diagnostic / Go CI 状态

- 审计基线：`6fbc5846110112c6110a13bdd2e1ec80f1cc8de4`。Runner Diagnostic Run `50107546745` 仍 queued；Windows、Ubuntu 24.04、Ubuntu 22.04 三个 Job 已失败且 `runner_id=0`、`steps=[]`，macOS Job 仍 queued。
- Go CI Run `50107546724`（attempt 5）失败，Job `154509157291` 未提供可执行步骤；日志下载返回 `BlobNotFound`。本轮没有测试执行证据或 coverage artifacts。
- Parser/Lexer coverage workflow 的全量测试、独立 coverprofile、100% 门禁和 artifact 上传配置均已存在；`go.mod` 与 Go CI 均使用 Go 1.22。
- 未运行 Go 测试、race、fuzz、vet；Lexer/Parser 语句覆盖率继续标记为**未测量**，100% 目标未验收。测试文件仍按模块集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。
- 当前阻塞仍需在 GitHub Actions Runner/账户可用性层面排查。获得真实执行环境后，先运行全量测试及两个包的独立 coverprofile，再依据未覆盖语句定向补测。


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


## 2026-12-18 — main HEAD d0aff22：Go CI 重跑仍被 Runner 阻塞

- 对 Go CI Run `50124230312` 的失败 test Job `154556839343` 发起重跑，GitHub 接受请求；重跑后 attempt 4 的 Job `154558511900` 仍在数秒内失败，Steps API 为 `steps=null`，日志端点返回 `BlobNotFound`。没有证据表明 checkout、Go setup、测试或覆盖率步骤执行。
- Runner Diagnostic Run `50124230398` 的 Ubuntu 22.04、Ubuntu、Windows jobs 同样无 steps 失败，macOS job 检查时仍 queued。当前 API 证据不足以定位账户额度、组织策略或 GitHub Runner 服务端的具体根因。
- 测试结构复核：Lexer 173 个 Test/Fuzz 声明、Parser 156 个；测试分别保留在 `lexer/lexer_test.go`、`parser/parser_test.go`，无声明重名，不拆分同模块测试文件。
- 没有实际 coverprofile，因此两个包语句覆盖率仍为**未测量**，100% 目标未验收。本轮只记录可复核的执行阻塞，不以声明数量代替覆盖率，不做未经测试的生产代码修改。
- 恢复 Runner 后的执行顺序：`go test ./...` → Lexer/Parser 独立 coverprofile → 按未覆盖语句补测 → Race/Fuzz/Vet。


## 2026-12-18 — main HEAD 89c6895：CI #1311 仍未启动 Runner

- Go CI Run `50125567177`（#1311）test Job `154558848208` failure，Steps API 返回 `steps=null`，无 artifacts；Runner Diagnostic Run `50125567282` 的 Ubuntu 22.04、Ubuntu 24.04、Windows jobs 同样无 steps 失败，macOS 检查时仍 queued。
- 本轮本地 `git clone` 仍因 DNS 无法解析 `github.com` 失败，未运行 Go 命令。专用覆盖率 workflow 已具备源码路径触发与手动触发配置；主 CI 已具备完整测试、独立 coverprofile、100.0% 门禁、Race/Fuzz/Vet。
- 不修改解析器代码、不添加无覆盖率依据的测试。Lexer/Parser 测试仍分别集中于单个模块测试文件；覆盖率继续标记为**未测量**。
- 后续以真实执行证据为准：先恢复 Runner 或本地网络，再跑全量测试和独立覆盖率，按遗漏语句定向补测。


## 2026-12-18 — main HEAD 25e908b：Runner Diagnostic #612 复核

- 当前审计基线：`main` HEAD `25e908b92fb9c47841c2a86f0ea3a1229c3423d8`。最新 Runner Diagnostic Run `50128387428`（#612）已结束；macOS、Ubuntu、Ubuntu 22.04、Windows 四个 smoke-test jobs 均为 failure，四者 `runner_id=0` 且 `steps=[]`，没有任何平台执行到 workflow step。
- 最近一次可见 Go CI Run `50127294712`（#1320）的 test Job `154564902269` 同样为 failure，`runner_id=0`、`steps=[]`。这些证据指向 Actions 执行环境未启动，不能归因为 Go 源码或测试失败；当前证据仍不足以确定具体账户、组织策略或 GitHub 服务端根因。
- 最新源码树复核：Lexer 测试声明 173 个，集中于 `lexer/lexer_test.go`；Parser 测试声明 156 个，集中于 `parser/parser_test.go`。没有新增同模块分散测试文件。声明数量不代表语句覆盖率。
- `.github/workflows/parser-lexer-coverage.yml` 与 `.github/workflows/ci.yml` 均 active；专用工作流含 `workflow_dispatch`、全量测试、Lexer/Parser 独立 coverprofile、逐包 100.0% 门禁和 artifact 上传。当前连接能力没有 workflow-dispatch 动作，且本地执行环境此前无法解析 `github.com`，因此本轮未运行 `go test`、Race、Fuzz、Vet，也未生成 coverage profile。
- Lexer / Parser 语句覆盖率继续为**未测量**，100% 目标未验收。本轮不修改生产解析器、不堆叠猜测性测试；保持测试分别集中在两个模块测试文件中。恢复 Runner 或本地源码执行通道后，先跑全量测试与独立 coverprofile，再按真实未覆盖语句补齐。


## 2026-12-18 — main HEAD 2503bb4：Go CI #1327 再核验

- 当前基线：`main` HEAD `2503bb43f5654f2ed04385668bf6a8b28761ad87`。该提交触发的 Go CI Run `50182487911` 已 completed/failure；test Job `154758745864` 的 `runner_id=0`、`steps=[]`。Job logs 下载返回 `BlobNotFound`，Run artifacts 为空。没有 checkout、Go setup、测试或 coverage 命令执行证据。
- 同提交 Runner Diagnostic Run `50182487690`：Ubuntu、Ubuntu 22.04、Windows smoke-test jobs 均 completed/failure，且 `runner_id=0`、`steps=[]`；macOS job 检查时仍 queued。故当前仍是 Runner/执行环境启动前阻塞，不能归因于源码或测试。
- 本轮没有获得可执行源码环境，也没有 profile；未运行 `go test ./...`、Lexer/Parser 独立覆盖率、Race、Fuzz 或 Vet。两个包的语句覆盖率仍为**未测量**，100% 目标未验收。
- 测试组织保持：`lexer/lexer_test.go`（173 个 Test/Fuzz 声明）与 `parser/parser_test.go`（156 个 Test/Fuzz 声明），同模块测试不拆散。声明数量不等于覆盖率。
- 不对无步骤失败的 Job 做重复重试，也不根据猜测改动解析器或堆叠测试。下一步仍需先恢复 GitHub Actions Runner 或本地 GitHub 网络执行通道，再以实际 coverprofile 的未覆盖语句驱动补测。


## 2026-12-18 — main HEAD 93dff09：CI #1328 执行环境复核与测试组织审计

- 当前审计基线：`main` HEAD `93dff09e87c1e773455e7d0d21a9bdcdc8ce7b96`。该提交 Go CI Run `50182591749` 已失败，test Job `154759092184` 的 Jobs API 返回 `steps=null`；没有任何步骤执行记录。Runner Diagnostic Run `50182591705` 中 Ubuntu、Ubuntu 22.04、Windows jobs 均无 steps 失败，macOS job 检查时仍 queued。
- 测试组织复核：`lexer/lexer_test.go` 当前 173 个 Test/Fuzz 声明、`parser/parser_test.go` 当前 156 个 Test/Fuzz 声明；两个文件内均未发现重名测试函数。模块测试仍各自集中，没有拆出新的零散测试文件。
- 静态复核 CI：Go CI 已配置全量测试、两个包独立 coverprofile、100.0% 门禁、Race、Fuzz、Vet；专用覆盖率 workflow 也配置独立 profile 与 artifact 上传。工作流配置存在不等于命令实际运行。
- 本轮没有可执行 Runner，也无法取得源码工作树供本地运行；未执行 `go test`、`go tool cover`、Race、Fuzz 或 Vet，没有 coverage artifact。Lexer / Parser 语句覆盖率仍为**未测量**，100% 目标未验收。
- 不重复重跑已确认无 steps 的失败 Job；不凭静态猜测修改解析器或补充测试。后续必须取得实际执行环境与 coverprofile，按未覆盖语句定向补测。


## 2026-12-18 最新复核（main HEAD 923d666）

- **解析器 100% 覆盖率：未验收（未测量）**。Go CI #1328 的 test Job 无 Runner、无 steps；Runner Diagnostic #616 的四个平台 smoke-test jobs 同样均无 Runner、无 steps，未执行测试命令。
- **测试文件组织：符合当前约束**。Lexer 测试集中于 `lexer/lexer_test.go`（173 个 Test/Fuzz 声明）；Parser 测试集中于 `parser/parser_test.go`（156 个 Test/Fuzz 声明）。声明数不能替代语句覆盖率数据。
- **本轮源码变更：无**。没有 coverage profile 和未覆盖行数据，不对生产解析逻辑或测试做猜测性修改。
- **解除阻塞后的验收顺序**：`go test ./...` → `go test ./lexer -coverprofile=lexer.cover` 与 `go test ./parser -coverprofile=parser.cover` → `go tool cover -func` → 在两个现有测试文件中定向补齐 → Race/Fuzz/Vet。



## 2026-12-18 — main HEAD b2186d4：单 Runner 诊断复核

- 最新 main 代码提交：`b2186d40bb30f10d239072733cd9c8ec7a8b96c9`；随后仅更新开发日志。
- Runner Diagnostic 已从四平台并发收敛为单个 Ubuntu 24.04 job，但 Run `50186049920` 的首次执行和 attempt 2 重试仍均在 workflow steps 启动前失败。Go CI Run `50186049841` 的首次执行及 attempt 2 重试同样没有 steps；重试 Job `154771218144` 未运行 checkout、Go setup 或测试。
- **Lexer / Parser 语句覆盖率：未测量，100% 未验收。** 没有 coverage artifact 或可用执行日志，不能把 CI workflow 配置当作测试结果。
- 测试仍分别集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`；本轮没有新增分散测试文件，也没有生产解析器或测试代码修改。
- 阻塞需要检查仓库/组织 GitHub Actions hosted-runner availability、Billing、并发额度与 Actions 策略。恢复后先执行 `go test ./...`，再采集 Lexer/Parser 独立 coverprofile，按实际未覆盖语句补测，最后执行 Race/Fuzz/Vet。



## 2026-12-18 — ubuntu-latest Runner preflight result

- `main` commit `1549eeb5c68fe34c4435f8e31a5042b045c03ea2` added a preflight step to the dedicated parser/lexer coverage workflow, which uses `ubuntu-latest`, to record runner OS, architecture, image, and UTC timestamp before checkout.
- This commit triggered Go CI Run `50186374582`, Runner Diagnostic Run `50186374639`, and Parser and Lexer Coverage Run `50186374625`. All three failed; jobs `154772056269`, `154772056176`, and `154772056515` returned `steps=null`. The `ubuntu-latest` coverage job also failed before its first step, so there is no evidence that changing only the `ubuntu-24.04` label would resolve the issue.
- No Go command ran and no coverage artifact was produced. Lexer/Parser statement coverage remains **unmeasured**; 100% is not verified. Keep tests consolidated in `lexer/lexer_test.go` and `parser/parser_test.go`.
- Further blind retries or workflow-only commits are not useful until a repository/organization administrator checks hosted-runner availability, Actions billing/usage, and Actions policies. Once execution is restored, run `go test ./...` and collect both package coverage profiles before changing parser code.



## 2026-12-18 最新复核（main HEAD 658e74a）

- 当前基线：`main` HEAD `658e74a0b2edd8d694c880b1d25f8c29aa85b9da`；本轮未切换分支。
- 最新 Go CI Run `50186427641` 的 test Job `154773348866` completed/failure；Jobs API 返回 `steps=null`，Steps API 返回空数组。最新 Runner Diagnostic Run `50186427458` 的单 Ubuntu job `154774908637` 同样 failure 且无 steps。两个 job 均没有进入 checkout、Go setup 或 shell 命令；Go CI job 日志下载返回 `BlobNotFound`。
- 本轮再次尝试本地浅克隆 `main`，仍因执行容器 DNS 无法解析 `github.com` 失败；没有本地源码工作树，不能运行 Go 命令。
- 源码树复核：Lexer 实现文件仍为 `lexer/lexer.go`、`lexer/binary.go`、`lexer/system_names.go`，测试集中于 `lexer/lexer_test.go`（173 个 Test/Fuzz 声明）；Parser 实现集中于 `parser/parser.go`，测试集中于 `parser/parser_test.go`（156 个 Test/Fuzz 声明）。没有新增分散测试文件。
- **Lexer / Parser 语句覆盖率仍为未测量，100% 目标未验收。** 本轮没有 coverprofile、未覆盖语句清单或真实测试执行结果；不根据静态猜测修改生产解析器，也不为增加测试数量而堆叠用例。
- 当前 CI 已配置全量测试、两个包独立 coverprofile、100.0% 门禁、Race、Fuzz、Vet；但 Runner 未启动，配置不等于执行结果。停止无诊断增量的重复重跑。
- 下一步阻塞项：需要仓库/组织管理员检查 GitHub Actions hosted-runner 可用性、Billing/使用额度、并发限制与 Actions 策略；或恢复本地 GitHub DNS/网络。执行通道恢复后，按 `go test ./...` → Lexer/Parser 独立 coverprofile → 按真实未覆盖语句补测（仍分别写入现有两个测试文件）→ Race/Fuzz/Vet 的顺序验收。


## 2026-12-18 — 最新解析覆盖率验收状态

- `main` HEAD 已更新至 `ec508a5c78822ea2a6d9bee0ca20b427bdcbaaa0`（仅新增覆盖率审计记录）。最近代码触发的 Go CI #1341（Run `50187775092`，attempt 5）Job `154810181497` 仍 `runner_id=0`、`steps=[]`，没有执行任何测试步骤。
- Lexer / Parser 语句覆盖率：**未测量**；100% 目标：**未验收**。没有 coverprofile，不得报告虚构百分比。
- 测试布局保持每模块单文件：`lexer/lexer_test.go`、`parser/parser_test.go`。本轮没有新增分散测试文件，也没有未经运行验证的解析器代码改动。
- 阻塞解除条件：恢复 GitHub Actions Runner 或本地 Go 源码执行通道。随后执行全量测试、两个包独立 coverprofile，并按真实未覆盖语句补测，直至两包均达到 100.0%。


## 2026-12-18 — Go CI #1341 最新执行证据

- 审计基线：`main` HEAD `4cb8f0d150e0983c611cc871dee56266bff85ffe`。最新 Go CI Run `50187775092`（attempt 7，head SHA `0d90d936791149c1600bfce8bfd3a9bd5ee48a6e`）失败；Job `154818338942` 返回 `runner_id=0`、空 runner 名称、`steps=[]`。
- Job 日志接口返回 `BlobNotFound`，Run Artifacts 返回空列表。失败发生在任何可观察 workflow step 之前，不能据此判断 Go 代码/测试失败，也没有测试通过证据。
- `.github/workflows/ci.yml` 已配置全量测试、Lexer/Parser 独立 100.0% 语句覆盖率门禁、race、fuzz、vet；本次无 runner 执行记录，所有这些质量项仍未验证。
- 测试布局保持：`lexer/lexer_test.go`、`parser/parser_test.go`。覆盖率仍为**未测量**，100% 目标未验收；本轮不提交未经编译和执行验证的解析器改动。
- 需要先解决 Actions job/runner 分配问题，并检查仓库 Settings → Actions、账户使用限制及 GitHub Actions 服务状态；恢复后再运行测试并依据真实 coverprofile 补齐。


## 2026-12-18 — Binary sequence length-width fix

- `main` 新增 BOS 长度比较修复：避免把 64 位宿主输入长度截断为 `uint32` 后再比较。
- 回归测试追加到现有 `lexer/lexer_test.go`，模块测试文件布局保持不变。
- Go CI Run `50242009664` 的 Job 无 steps、无 artifacts，未执行测试。当前无本地 Go 源码执行通道；本次变更尚未得到编译/测试验证。
- Lexer / Parser 覆盖率仍为**未测量**，100% 未验收。Runner 故障不阻塞后续开发；后续继续修复和补测，执行通道恢复后立即跑全量测试与独立覆盖率。


## 2026-12-18 — PLRM 二进制对象语义静态审计

- 对照 PLRM §3.14.2–§3.14.4 复核 BOS 头部、对象记录属性、立即求值名称、系统名称与数组引用语义；当前实现与集中回归测试在上述关键点保持一致，未发现可证实的解析语义缺陷。
- 本轮不为制造提交而修改解析逻辑或重复堆叠测试。此项是静态审计结论，不代表测试通过。
- Lexer / Parser 覆盖率仍为**未测量**，100% 目标尚未验收。Runner 启动失败不阻塞下一轮继续做规范边界审查和实现。


## 2026-12-18 — Homogeneous Number Array 177 字节序修复

- 已修正表示码 177 的 32-bit real 解码：PLRM 表 3.26 定义其为表示码 49 的低位字节优先形式，使用 little-endian；仅表示码 49 使用宿主机字节序。
- 已将对应回归测试数据改为显式 little-endian，消除测试对主机字节序的依赖。测试仍集中在 `lexer/lexer_test.go`。
- 修复已提交但尚未在 Go Runner 执行验证；覆盖率仍未测量，100% 目标尚未验收。


## 2026-12-18 — 更正 177 Native Real 字节序结论

- 更正上一条记录：PLRM §3.14.4 明确规定 Native real 采用宿主机原生格式，字节序选择不适用于 native real。因此表示码 177（49 + 128）仍按 `binary.NativeEndian` 解码。
- 已撤回错误的 little-endian 解码改动并恢复测试夹具；当前实现与规范一致。测试未运行，覆盖率仍未测量。


## 2026-12-18 — 149/177 Native Real 测试语义澄清

- 已在 Lexer 原有集中测试中明确表示码 177 的边界：header/count 按低位优先，而 Native Real 负载仍使用宿主机原生实数格式。没有新增测试文件或改变解析行为。
- 本次是回归测试可读性与防回归增强，尚未运行 Go 测试；覆盖率仍未测量。


## 2026-12-18 — Native Real 文档一致性修复

- 清理语法支持文档中 177 字节序的历史错误描述与更正说明并存造成的矛盾，保留单一准确结论：Native Real 负载使用宿主机原生格式。
- 生产代码未变；Go 测试未执行，Lexer / Parser 覆盖率未测量。


## 2026-12-18 — Parser/Lexer 静态审查进度

- 已静态审查 Parser token 快照深拷贝、重叠 slice backing storage、BOS 对象图递归/深度限制，以及 Lexer 数值、字符串、注释、Hex/ASCII85 边界；本轮未发现可证实的新缺陷，因此不作推测性生产代码修改。
- Go 测试未执行，覆盖率未测量；Lexer / Parser 100% 语句覆盖率目标仍未验收。测试继续集中在各模块原有测试文件。


## 2026-12-18 — Type 9 引用长度校验

- Parser 现在拒绝 Type 9 BinaryObject 中记录 Length 与 BinaryArrayReference.Length 不一致的外部输入。
- 回归用例并入既有 parser 测试文件。Go 测试未执行，覆盖率未测量。


## 2026-12-18 — BOS Length 元数据约束

- Parser 对外部构造 BOS 记录增加 Length 元数据一致性校验，覆盖标量、实数、名称、字符串和数组引用。
- 回归测试并入现有 Parser 测试文件。Go 测试和覆盖率尚未执行/测量。


## 2026-12-18 — BOS 系统名解析兼容性

- 修复 Lexer 使用 SystemNameResolver 将系统名引用解析为字符串后，Parser 因 0xffff 哨兵被当作普通字符串长度而拒绝合法对象的问题。
- 新增 Parser 回归用例；Go 测试和覆盖率尚未执行/测量。


## 2026-12-18 — BOS 系统名端到端验证用例

- 新增 Lexer→Parser 端到端测试，覆盖 resolver 已解析的 Type 3/Type 6 BOS 系统名称及其执行属性。
- 测试仍集中于 `parser/parser_test.go`；本地/CI 执行通道未恢复，测试结果与覆盖率仍未测量。


## 2026-12-18 — BOS 对象图端到端回归

- 增加原始 BOS 字节流的共享数组引用与双节点循环引用端到端测试，覆盖 Lexer 解码、Parser 引用展开和有限循环闭合。
- 测试仍集中于 `parser/parser_test.go`。Go 测试未执行，Lexer/Parser 覆盖率仍未测量。
## 2026-12-18 — 数字词法范围诊断

- 在 `lexer/lexer_test.go` 增加 `TestLexNumericValuesOutsideImplementationRange`：覆盖 radix uint64 溢出、decimal float64 溢出产生的词法范围错误，以及无效数字近似文本保持 Name 的行为。
- 代码提交：`cd9f77158ff4e6e7ddf269906feee7b6614b88d3`。
- 用例尚未执行；未运行 gofmt/go test，未生成 coverprofile。Lexer / Parser 100% 覆盖率仍未验收。

## 2026-12-18 — Go CI #1358 Runner 复核

- Go CI Run #1358（`50245115475`）Job `154966782097` 失败；Jobs API 未返回 steps 或 logs URL（均为 null），无可核验的 Go 测试执行证据。
- 不将其解释为源码测试失败或通过；Go test 与 coverage 仍待真实执行环境。

## 2026-12-18 — 字符串与编码词法静态复核

- 完成 Lexer 字符串、Hex String、ASCII85、名称解码及 Hex helper 的源码/测试交叉审计。现有 `lexer/lexer_test.go` 已覆盖主要有效输入、错误输入、边界组和源位置分支。
- 未发现可确认的新增独立语句覆盖缺口，因此没有添加重复用例或拆分测试文件。
- 本轮仅完成静态审计；未运行 Go 测试、gofmt 或 coverage。Lexer/Parser 100% 仍未验收。


## 2026-12-18 — Parser token 分派与 BOS AST 静态复核

- 静态复核 Parser token-kind 分派、atom payload 校验、Homogeneous Number Array 元素分派、BOS 对象元数据与数组引用物化、循环路径清理、深度限制和错误位置。
- 与现有 parser/parser_test.go 的非法/未知 token、EOF、原子类型、BOS 类型矩阵、元数据错误、引用边界、共享/循环图和深度边界测试交叉核对；未发现可确认的独立语句覆盖缺口。
- 本轮不增加重复测试，不拆分模块测试文件。未运行 Go 测试或 coverprofile；100% 仍未验收。


### 增量 07 CI 结果

- 主 Go CI Run #`50247410444` 与备用 Runner Diagnostic Run #`50247410357` 均失败，Job 没有执行步骤。
- 未执行 Go 测试、未生成 coverage profile；Lexer / Parser 覆盖率仍未测量。
## 2026-12-18 — Parser Token 快照与共享存储静态复核

- 完成 NewWithMaxDepth、cloneTokenValueWithSeen、prepareTokenSliceClones 的源码/测试交叉审计，覆盖切片容量、重叠视图、共享身份、循环对象图、跨 Token 共享及 BinaryObjectSequence 对象表容量尾部。
- 现有 parser/parser_test.go 已包含对应边界测试；未发现可确认的新增独立分支缺口，故未堆叠重复测试。
- 未运行 go test、race、gofmt 或 coverprofile。Lexer/Parser 100% 仍未验收。

## 2026-12-18 — Lexer / Parser 集成边界静态审计

- 检查 `lexer/lexer.go`、`lexer/binary.go`、`parser/parser.go` 与集中测试：Token 原文/偏移、CRLF 行列、opaque 二进制负载、BOS 元数据、Parser 复合节点源跨度、LexError/SyntaxError 位置。
- `advanceOpaque` 对负载边界的 CRLF 通过 `pendingCR` 延续记账；现有测试包含二进制负载精确偏移、跨 Token CRLF、CR 边界后 LF、Parser 复合跨度和词法错误不返回部分结果。
- 静态复核未确认新的独立语句覆盖缺口；未增加重复用例。
- 本轮未运行 Go 测试、Race、Gofmt 或 coverprofile。Lexer/Parser 100% 仍未验收。



## 2026-12-18 — Lexer / Parser 覆盖率增量 02

- 基线 main HEAD：`24e04bce1d44340bd6d82c222ead9b6e2795a2a9`；本轮归档计划：`docs/plans/2026-12-18-parser-coverage-increment-02.md`。
- 静态复核 Parser 构造、Token payload 图克隆、共享切片区域发现、BOS 对象物化和原子 payload 校验；现有 parser/parser_test.go 已包含对应的 nil/容量/共享/重叠/循环/引用边界/错误回滚/深度用例。
- Lexer 与 Parser 测试继续分别集中于 `lexer/lexer_test.go`、`parser/parser_test.go`，未新增分散测试文件。
- 本轮未发现可由静态证据确认的独立缺失语句分支；未增加重复测试，未修改生产解析逻辑。
- 当前没有可用 Go 命令执行结果或 coverprofile；未运行 gofmt、go test、Race、Fuzz、Vet。Lexer / Parser 语句覆盖率仍为**未测量**，100% 未验收。
- 最近可见 Go CI Run #1358（`50245115475`）Job 无 steps/logs_url；且其 head SHA 与本轮 main HEAD 不一致。该运行不能作为当前 main 的测试结果，也不能归因于源码。
- 增量计划 P2-01 至 P2-05 已完成；P2-06/P2-07/P2-09/P2-10 未完成，P2-08 等待真实 coverprofile。


## 2026-12-18 — Parser / Lexer 覆盖率增量 03

- 新增计划归档：`docs/plans/2026-12-18-parser-coverage-increment-03.md`。
- 复核 Go CI Run #1358（`50245115475`）Job #`154966782097`：`runner_id=0`、`runner_name=""`、`steps=[]`，任务未进入任何执行步骤；日志下载端点返回 404 BlobNotFound。该失败属于 Runner 未成功分配/启动，不能归因于 Go 源码或测试。
- 本地 clone 仓库失败：执行环境无法解析 github.com（DNS / 网络不可达），未能运行 gofmt、go test、Race、Fuzz、Vet。
- 静态复核 Lexer Kind.String 有效/未知值、PLRM system-name table 分配区间及 opaque binary payload 的 CR/LF/CRLF 位置推进；现有集中测试已覆盖对应穷举与边界场景。
- 未确认新的独立缺失语句分支，因此没有重复添加测试或猜测性修改生产代码。
- Lexer / Parser coverprofile 仍未取得，覆盖率仍为**未测量**，100% 未验收。定向补测等待真实报告。


## 2026-12-18 — Parser 结构解析静态审计增量 04

- 归档计划：`docs/plans/2026-12-18-parser-coverage-increment-04.md`。
- 静态复核顶层 token stream / EOF 处理、数组/过程/字典入口与 cursor 回滚、BOS AST 对象物化与数组引用图、原子 token payload 类型校验。
- 现有 `parser/parser_test.go` 已包含针对上述边界的正反例、深度、回滚、循环/共享引用及 payload 类型专项测试；本轮未发现有足够证据支持增加独立用例，未添加重复测试。
- 本轮未修改 Parser / Lexer 生产代码。
- 执行环境仍无法解析 github.com；CI Job 未启动任何 step。未执行 gofmt、go test、Race、Fuzz、Vet，未取得 Lexer / Parser coverprofile。
- 语句覆盖率仍为未测量，Lexer 与 Parser 的 100% 目标均未验收。静态测试对应关系不作为覆盖率证明。


## 2026-12-18 — CI 文档变更触发链路增量 05

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-05.md`。
- 检查 `.github/workflows/ci.yml`：已有 `go test ./...`、Lexer / Parser 独立 coverprofile、100.0% 覆盖率门禁、Race、Fuzz、Vet 和覆盖率 artifact 上传。
- 发现 push / pull_request 的 paths 未包含 `docs/**`，纯文档归档不会触发 CI。
- 本轮拟将 `docs/**` 加入两类事件的 paths；不改变任何测试命令或质量门禁。
- 本轮触发是否成功、Runner 是否启动、是否产生覆盖率 artifact 尚待提交 workflow 修改后验证。
- 在真实 Go 执行结果产生前，Lexer / Parser 覆盖率仍未测量，100% 未验收。


## 2026-12-18 — 双 Runner Go 验证通道结果

- `.github/workflows/ci.yml` 的 push / pull_request paths 已加入 `docs/**`，纯文档增量现在也会触发主 Go CI。
- 新增独立 `ubuntu-slim` Go 验证通道：执行 `go test ./...`、Lexer / Parser 独立覆盖率生成和 100.0% 门禁；上传覆盖率 profiles。
- 主 CI Run #1359（`50246778219`）验证文档触发有效，但 Job 无执行 steps，日志 404，无 artifact。
- 主 CI Run #1360（`50246862343`）和备用 Runner Diagnostic（`50246862288`）均已触发；两个 Job 的 steps 都为空，均未进入 checkout、setup-go 或 Go 测试步骤。
- 主 Runner `ubuntu-24.04` 与备用 `ubuntu-slim` 均未成功启动，属于 GitHub-hosted Runner 启动/分配故障，不是 Go 源码测试失败。
- 本地环境仍无法解析 github.com，故没有本地 Go 测试结果。未生成 coverprofile，Lexer / Parser 覆盖率仍未测量，100% 未验收。
- 下一步继续静态审计尚未复核的 Lexer/Parser 区域；Runner 恢复后优先读取本工作流 artifact 并按真实未覆盖语句补测。


## 2026-12-18 — Lexer 数字语法与名称回退增量 06

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-06.md`。
- 静态复核 `parseNumber`、`numericSyntax`、`radixDigits`、`decimalDigits`、`signedDecimalDigits`、`realSyntax`，对照十进制/基数/实数语法、整数与浮点范围、非法 Go 专有写法及数字 lookalike 名称测试。
- 复核 `Next` / `scanWord` / `scanName` 的 delimiter、binary introducer、空名称和错误分派边界。
- Lexer 测试仍集中于 `lexer/lexer_test.go`；Parser 测试仍集中于 `parser/parser_test.go`。未新增测试文件，未堆叠重复用例。
- 未发现可由静态证据确认的独立新语句缺口；本轮未修改生产代码。
- Go 测试和 coverprofile 仍未取得；主 Runner 与备用 `ubuntu-slim` 均无执行 steps。本地环境无法解析 github.com。
- Lexer / Parser 覆盖率仍未测量，100% 仍未验收。后续定向补测等待真实 coverprofile。


### 增量 06 验证结果补充

- 本轮归档提交触发主 Go CI Run #`50247189262` 和备用 Runner Diagnostic Run #`50247189264`。
- 两个 Job 均失败且步骤列表为空；未执行 shell、checkout、setup-go 或 Go 测试命令。
- 无测试日志和覆盖率 artifact；Lexer / Parser 覆盖率仍未测量。
- 该结果归类为 Runner 启动/分配故障，不作为源码测试失败或通过的证据。


## 2026-12-18 — Parser Token → AST 边界增量 07

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-07.md`。
- 静态复核 `parse()` 顶层 EOF / Token 流边界、`parseObject()` 原子 Token → AST 映射、payload 类型校验及 Executable 属性。
- 复核复合结构 / 字典的 cursor 成功提交、失败回滚、depth 恢复，以及 BOS / Homogeneous Number Array 特殊入口。
- 现有专项用例已覆盖这些边界矩阵；Parser 测试继续集中于 `parser/parser_test.go`，本轮未新增零散测试文件或重复用例。
- 未发现可确认的独立新缺口，未做猜测性生产代码修改。
- 最新主 CI / 备用 Runner 仍在执行步骤前失败；未执行 Go 测试、未生成 coverprofile。Lexer / Parser 100% 仍未验收。


## 2026-12-18 — Parser SyntaxError 诊断传播增量 08

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-08.md`。
- 枚举并静态审查 `parser.go` 中全部 SyntaxError 构造点，涵盖顶层 Parse、parse / parseObject、Atom payload、composite / dictionary 和 BOS 递归物化。
- 对照现有测试核查错误类型、消息、源位置、EOF / mismatched closer、BOS 引用与深度错误、嵌套错误传播和 cursor rollback。
- 既有测试已覆盖本轮审查矩阵，未发现可确认的独立缺口；未修改生产代码，未新增重复测试。
- 最新 Go CI Run #`50247477872` 和 Runner Diagnostic Run #`50247477863` 均失败，Job steps=null；未执行 Go 测试或生成 coverprofile。
- Lexer / Parser 100% 仍未实测、未验收。


## 2026-12-18 — Lexer 错误恢复与输入边界增量 09

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-09.md`。
- 静态审查 Next / All 错误返回、Word / Name / binary introducer 边界、字符串转义与换行、Hex / ASCII85 非法输入和终止符。
- 复核二进制 Token 各类型读取 / 截断、BOS normal / extended header、对象记录区、字符串 offset、数组引用及长度边界。
- 现有测试已覆盖本轮审查矩阵，测试继续集中于 `lexer/lexer_test.go`；未发现可确认的独立缺口，未修改生产代码或增加重复测试。
- 重试 Go CI Run #`50247640987`（attempt 2）和 Runner Diagnostic Run #`50247640932`（attempt 2）均 failure、steps=null；未执行 Go 命令、未产生 coverage artifact。
- Lexer / Parser 100% 仍未实测、未验收。


## 2026-12-18 — Parser Token 契约与混合嵌套边界增量 10

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-10.md`。
- 静态审查 Parser Token Kind / payload 类型契约、普通复合对象与 BOS / Homogeneous Array 混合嵌套、节点顺序和执行属性。
- 复核复合结构 cursor rollback / commit、depth 恢复、EOF / trailing Token / missing EOF 和错误位置。
- 现有测试已覆盖本轮审查矩阵，测试继续集中于 `parser/parser_test.go`；未发现可确认的独立缺口，未修改生产代码或增加重复测试。
- 重试 Go CI Run #`50247879581` 与 Runner Diagnostic Run #`50247879611` 后，Job 均 failure 且 steps=null；未执行 Go 命令，无 coverage artifact。
- Lexer / Parser 100% 仍未实测、未验收。


## 2026-12-18 — 源码位置与字节推进交叉边界增量 11

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-11.md`。
- 静态交叉审查 `advance` / `advanceN` / `advanceOpaque` 的 CR、LF、CRLF 与 pendingCR 状态转换。
- 复核 Token 原始 Text、Start / End 字节区间，以及 Lexer Token span 到 Parser AST 的传递。
- 现有测试覆盖本轮审查矩阵，测试继续集中于 `lexer/lexer_test.go` 与 `parser/parser_test.go`；未发现可确认的独立缺口，未修改生产代码或增加重复测试。
- Go CI Run #`50248054593` 重试后仍 failure、steps=null；Runner Diagnostic Run #`50248054530` 查询时 queued。无 Go 测试输出或 coverage profile。
- Lexer / Parser 100% 仍未实测、未验收。


## 2026-12-18 — Parser Parse 生命周期与输入快照增量 12

- 基线：`main` HEAD `0d1d28656b73321250660ea70d775e22dd57627d`。
- 已静态复核 Parser `Parse` / `parse` / `sync.Once` 生命周期：成功结果和失败错误均缓存；并发调用共享同一结果/错误。
- 已核对既有 `parser/parser_test.go`：包含 Token slice 快照隔离、重复调用缓存、16 goroutine 并发成功/失败，以及可变 payload 图克隆相关测试；不重复堆叠相同用例。
- 本轮未发现可由源码与现有测试明确证明的独立缺口，因此未改生产代码、未新增测试文件。
- Go CI Run #1395（`50248265743`）Job `154977091617` 与 Runner Diagnostic #664（`50248265684`）Job `154977090726` 均 failure 且 `steps=null`；无 Go 命令执行证据。
- gofmt、`go test ./...`、Race、Fuzz、Vet 均未获得实际执行结果；Lexer / Parser coverprofile 未生成，语句覆盖率仍为**未测量**，100% 未验收。
- 本轮增量计划：`docs/plans/2026-12-18-parser-coverage-increment-12.md`。P12-01 至 P12-05、P12-09 已完成；P12-06 至 P12-08 未完成。


## 2026-12-18 — 增量 12 后 CI 触发治理修正

- 文档归档提交触发 Go CI Run #1399（`50248500386`）与 Runner Diagnostic #668（`50248500360`）；两个 Job 分别为 `154977881914`、`154977881264`，均 failure 且 `steps=null`，没有 Go 命令执行证据。
- 核对发现 `.github/workflows/ci.yml` 的 push / pull_request paths 仍包含 `docs/**`，与“文档-only 不触发 Go 构建”的既有治理目标不一致。
- 已移除两个事件过滤器中的 `docs/**`；Go 源码、go.mod/go.sum 和 workflow 变更仍会触发 CI。提交：`3570cd89786770e62bee9e82098ad7b88d6bdfec`。
- 该修改只收敛文档归档噪声，不更改测试命令或覆盖率门禁。Lexer / Parser 真实覆盖率仍未测量，100% 未验收。


## 2026-12-18 — Lexer 二进制扫描与对象序列解码增量 13

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-13.md`。
- 静态复核 `lexer/binary.go`：standalone binary token 的整数、fixed-point、real、boolean、string、system name、homogeneous array；BOS normal/extended header、长度、记录、字符串/名称区和数组引用边界。
- 静态复核系统名称 resolver、完整 uint32 索引、opaque payload 的 CR/LF/CRLF 跨 segment 行列状态。
- 对照现有 `lexer/lexer_test.go` 专项测试，未发现可确认的独立缺口；不增加重复测试，不创建新测试文件。
- 容器 Go 1.23.2 可用，但 GitHub checkout 因 DNS 无法解析 github.com 失败；未执行项目测试、Race 或 coverage。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。P13-01 至 P13-06、P13-09 已完成；P13-07、P13-08 未完成。


## 2026-12-18 — Lexer 文本语法与 Token 边界增量 14

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-14.md`。
- 静态审查 Next delimiter/comment、Name 与 #xx 解码、String 嵌套/转义/八进制/CRLF、Hex odd nibble 与 whitespace、ASCII85 tuple/overflow/trailing data、PLRM numeric/radix/range。
- 交叉核对 Parser atom payload 类型与执行属性矩阵；现有集中测试已有对应正反例，本轮未发现可确认的独立缺口。
- Runner Diagnostic Run #677（`50248898843`）Job `154979171281` failure，steps/logs 均为空；本地 Go 1.23.2 环境 checkout 因 github.com DNS 失败。
- 未运行项目测试、Race、Fuzz、Vet，未生成 Lexer / Parser coverprofile；语句覆盖率仍未测量，100% 未验收。


## 2026-12-18 — Parser BOS 编码名称属性夹具修复增量 15

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-15.md`。
- 静态复核 Parser BOS 对象类型、payload/Length metadata、执行属性、引用图、循环深度及失败路径清理。
- 发现 `TestBinaryObjectNodeExecutableAttributeMatrix` 三条 EncodedSystemName 夹具缺少 BOS 要求的 `Length: ^uint16(0)`；已在现有 `parser/parser_test.go` 修正，未增加测试文件、未修改生产逻辑。
- 修复提交：`560abbd34403ab7d82c97a41e0047205027ed288`。
- Go CI #1401 / Runner Diagnostic #682 Job 均在步骤启动前失败（steps/logs 为空）；修复尚无实际测试执行证据。
- Lexer / Parser coverage 未测量，100% 未验收。


## 2026-12-18 — Parser AST / Token Stream 边界复核增量 16

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-16.md`。
- 静态复核 AST 四类节点、Lexer Kind dispatch、EOF 边界、执行属性、BOS/homogeneous array payload、游标回滚和深度恢复；当前测试已有对应覆盖，未发现可证明的新缺口。
- 重试 Go CI #1401 后仍在步骤启动前失败（steps/logs 为空）；Runner Diagnostic #682 重试曾 queued，尚无实际测试结果。
- 未修改生产代码或测试文件；Lexer / Parser 100% coverage 仍未测量、未验收。


## 2026-12-18 — Parser 分支实现与错误恢复复核增量 17

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-17.md`。
- 逐函数核对 Parser 主循环、Token Kind dispatch、Composite/Dictionary 前置条件与回滚、BOS 对象物化和 atom payload 校验；已有集中测试覆盖所审查边界，未发现可证明的新缺口。
- 本轮未修改生产代码或测试文件，避免添加重复或猜测性测试。
- 实际 Go 测试、Race、Fuzz、Vet 和 coverprofile 均未执行；Runner 无 steps/logs，容器无法通过 GitHub DNS checkout。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — CI 独立质量检查与覆盖率诊断增量 18

- 新增计划：`docs/plans/2026-12-18-parser-coverage-increment-18.md`。
- 发现原 CI 的 coverage gate 位于 Race / Fuzz / Vet 之前，且 gate 失败后会使后续步骤默认跳过，掩盖独立质量检查结果。
- 更新 `.github/workflows/ci.yml`：checkout / setup-go 增加 ID；Race、三个 Fuzz target、Vet 使用 `always()`，并以 checkout 与 setup-go 成功作为执行前提。
- Workflow 提交：`3825b4a78475c1dacc1d45e71022a54f5bb30a48`；已读取回验文件内容。
- 新 workflow run 尚无可用 job / steps / artifact；本轮未执行 Go tests、Race、Fuzz、Vet，未生成 coverage profile。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Lexer 主扫描路径复核增量 19

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-19.md`。
- 逐函数映射 Lexer 的 Next / All、Word / Name、String / Hex / ASCII85、数字语法与范围转换；现有集中测试已有对应主要边界矩阵，未确认新的独立缺口。
- Go CI #1402 的 Job 重试后处于 queued；当前没有可读取的 steps、logs 或 coverage artifact。
- 本轮未执行 Go tests、Race、Fuzz、Vet；未生成 coverprofile；100% 解析覆盖率未验收。


## 2026-12-18 — 二进制 Token 扫描器入口状态防护增量 20

- 新增 `docs/plans/2026-12-18-parser-coverage-increment-20.md`。
- `scanBinary` 增加 offset 范围检查，避免非法负偏移进入 `peek()`；现有 `TestScanBinaryEntryGuards` 新增负偏移和超长偏移场景，并验证失败时不修改 offset。
- 生产代码、测试代码均已提交 main 并回读确认。
- Go tests / Race / Fuzz / Vet 未执行；没有 coverage profile；100% 语句覆盖率未验收。


## 2026-12-18 — BOS 对象记录与引用范围审计增量 21

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-21.md`。
- 静态映射 BOS header、object record region、name/string data offsets、array references、object field validation 和 system-name index tests；未确认新的独立缺口。
- Go CI #1405 job completed failure，但 steps/logs 为空，artifact 列表为空；不能据此判断测试通过或失败。
- 本轮未修改生产代码或测试；Go tests / Race / Fuzz / Vet 无实际执行证据，100% coverage 未验收。

## 2026-12-18 — Parser slice-clone fallback coverage increment 22

- 归档计划：`docs/plans/2026-12-18-parser-coverage-increment-22.md`。
- 在现有 `parser/parser_test.go` 增加 `TestCloneTokenValueWithoutSliceRegionRegistry`，覆盖 nil slice-region registry 下 `[]any`、嵌套 `[]byte` 与直接 `[]byte` 的 fallback clone 路径，并验证数据隔离。
- 未新增测试文件，未修改生产解析逻辑。
- 当前仅有 GitHub 文件提交与回读证据；Go 测试、Race、Fuzz、Vet 和 coverprofile 均未执行/取得。Lexer / Parser 100% 仍未测量、未验收。

### 增量 22 验证结果补充

- Parser 测试文件和新增用例已从 `main` 回读确认，测试空行格式已规范化。
- Go CI Run #1407（`50250954343`）Job #`154985911892` failure，`steps=null`、`logs_url=null`；Runner Diagnostic #721（`50250954290`）Job #`154985911377` 同样没有执行步骤或日志。
- 两个 Job 均未进入 checkout / setup-go / Go 命令；这属于 Runner 启动/分配故障，不是源码测试失败，也不能作为测试通过证据。
- 本地 Go 1.23.2 可用，但执行环境无法解析 github.com，无法 clone 仓库；未运行 go test、Race、Fuzz、Vet，未生成 coverprofile。
- P22-04 继续未完成；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

- 对 Go CI #1407 与 Runner Diagnostic #721 执行失败 Job 重试后，两个 Job 再次在无 steps / 无 logs 的状态下失败；没有 Go 命令执行或 coverage artifact。

## 2026-12-18 — Parser slice-clone capacity-tail coverage increment 23

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-23.md`。
- 在 `parser/parser_test.go` 的既有 `TestCloneTokenValueWithoutSliceRegionRegistry` 中增加两个 capacity-tail 子测试，分别覆盖 `[]any`（含隐藏嵌套 byte slice）与 `[]byte` 的 len/cap 不同场景。
- 验证容量尾部元素保留、嵌套可变数据复制、原始 backing storage 不被修改。
- 未修改生产代码，未新增测试文件。Go 测试和 coverage 尚未执行；100% 目标未验收。

- 增量 23 的 Go CI #1408 与 Runner Diagnostic #729 均在无 steps / 无 logs 的状态下失败，未执行 Go 命令；不重复重试无执行步骤的 Job。

## 2026-12-18 — Parser nil / empty slice-clone fallback coverage increment 24

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-24.md`。
- 在原有 Parser 测试函数中增加 typed-nil sequence / slice 与非 nil 零容量 slice 的 fallback 用例。
- 验证动态类型、nilness，以及非 nil 空 slice 的状态保留。
- 未修改生产逻辑；Go 测试和 coverage 仍待执行，100% 未验收。

- 增量 24 的 Go CI #1409 / Runner Diagnostic #739 均无 job steps、无 logs；未执行 Go 命令，P24-05 继续待执行。

## 2026-12-18 — Parser binary-sequence fallback graph-clone coverage increment 25

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-25.md`。
- 扩展原有 fallback 测试，验证 BinaryObjectSequence 的 distinct clone、重复引用共享 clone、对象 slice capacity tail、嵌套 byte 数据隔离及递归回指。
- 未修改生产代码或新增测试文件。Go 测试与 coverprofile 仍待真实执行；100% 未验收。

- 增量 25 的 Go CI #1410 / Runner Diagnostic #749 均无 job steps、无 logs；未执行 Go 命令，P25-06 仍待执行。

## 2026-12-18 — Lexer token-span fuzz coverage increment 26

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-26.md`。
- 在既有 `lexer/lexer_test.go` 增加 `FuzzLexerTokenSpansAreMonotonicAndLossless`，检查扫描进度、source span 边界、Token.Text 原样映射、稳定 EOF 与有限步数终止。
- 未新增测试文件或修改生产代码。Go fuzz / tests / coverprofile 尚待实际执行；100% 未验收。

- 增量 26 的 Go CI #1411 / Runner Diagnostic #759 均无 job steps、无 logs；Go tests / fuzz / coverage 均无执行证据，L26-06 继续待执行。

## 2026-12-18 — Binary object sequence decoder fuzz increment 27

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-27.md`。
- 在既有 `lexer/lexer_test.go` 增加 `FuzzDecodeBinaryObjectSequenceRejectsMalformedPayloadsSafely`，直接覆盖 decoder 的 token type、top count、header size、payload 与 byte-order 输入组合。
- 成功结果检查元数据、非 nil 对象和数组引用边界。Go fuzz / tests / coverprofile 尚待实际执行；100% 未验收。

- 增量 27 的 Go CI #1412 / Runner Diagnostic #769 均无 job steps、无 logs；没有 Go tests / fuzz / coverage 执行证据，B27-06 仍待执行。

## 2026-12-18 — Parser AST composite-depth fuzz invariant increment 28

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-28.md`。
- 强化既有 `FuzzParserArbitraryTokenStreams` 的成功 AST 后置条件：校验数组、过程、字典及 BOS 物化数组的组合嵌套深度不超过 fuzz 配置的 maxDepth。
- 未增加测试文件。Go 执行与 coverprofile 待 Runner 可用后验证；100% 未验收。

- 增量 28 的 Go CI #1413 / Runner Diagnostic #779 均无 job steps、无 logs；未执行 Go tests / fuzz / coverage，P28-04 仍待执行。

## 2026-12-18 — PostScript name escape decoder fuzz increment 29

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-29.md`。
- 在既有 `lexer/lexer_test.go` 增加 `FuzzDecodeNameEscapesMatchesReference`，直接测试 `decodeName` 的任意字节输入，并用独立参考算法验证 `#xx` 转义结果及非法转义拒绝行为。
- 未新增测试文件或修改生产代码。Go 执行与 coverprofile 待验证；100% 未验收。

- 增量 29 的 Go CI #1414 / Runner Diagnostic #789 均无 job steps、无 logs；未执行 Go tests / fuzz / coverage，L29-05 仍待执行。

## 2026-12-18 — PostScript numeric grammar classification fuzz increment 30

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-30.md`。
- 在既有 `lexer/lexer_test.go` 增加 `FuzzPostScriptNumericGrammarClassification`，使用独立参考语法校验数字分类，并检查解析结果类型与有限实数约束。
- 未新增测试文件或修改生产代码。Go 执行与 coverprofile 待验证；100% 未验收。

- 增量 30 的 Go CI #1415 / Runner Diagnostic #799 均无 job steps、无 logs；未执行 Go tests / fuzz / coverage，L30-06 仍待执行。

## 2026-12-18 — ASCII85 arbitrary-payload round-trip fuzz increment 31

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-31.md`。
- 在既有 `lexer/lexer_test.go` 增加 `FuzzASCII85RoundTripWithPostScriptWhitespace`，对任意二进制负载编码后穿插 PostScript 空白，再验证 Lexer 解码结果、原始 Token 文本和 EOF 偏移。
- 未新增测试文件或修改生产代码。Go 执行与 coverprofile 待验证；100% 未验收。

- 增量 31 的 Go CI #1416 / Runner Diagnostic #809 均无 job steps、无 logs；未执行 Go tests / fuzz / coverage，L31-06 仍待执行。


## 2026-12-18 — ASCII85 PostScript whitespace correction increment 32

- 发现增量 31 的 ASCII85 fuzz target 将 VT（0x0B）错误地视为 PostScript whitespace；标准集合为 NUL、HT、LF、FF、CR、Space。
- 修正 `FuzzASCII85RoundTripWithPostScriptWhitespace` 的插入集合，并在现有 ASCII85 测试区域增加 VT 必须拒绝的回归断言。
- 生产 `isWhite` 已符合六字符集合，未修改生产代码。
- 测试仍集中于 `lexer/lexer_test.go`。Go 执行与 coverprofile 待 Runner 恢复后验证；100% coverage 未验收。


### 增量 32 Runner 结果

- Go CI #1418 与 Runner Diagnostic #825 均在无 Runner / 无 steps 状态下失败；没有 checkout、Go setup、测试、Fuzz 或 coverage 执行证据。
- L32-05 继续待执行；不把 Runner 分配失败记为源码测试失败或通过。


## 2026-12-18 — Parser homogeneous-array depth matrix increment 33

- 扩展 `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth`，用表驱动方式覆盖 Homogeneous Number Array 分别嵌套在 ASCII array、procedure、dictionary 中的深度预算。
- 三种父节点统一验证 maxDepth=1 拒绝、maxDepth=2 接受；覆盖 `parseComposite` 的数组/过程路径与 `parseDictionary` 路径。
- 仅修改 `parser/parser_test.go`，不改生产代码、不新增测试文件。Go 执行与 Parser coverprofile 待 Runner 可用后验证；100% 未验收。


### 增量 33 验证更新

- 已规范化字典结束符测试字面量格式，避免 gofmt 检查噪声。
- Runner Diagnostic #837 无 Runner / 无 steps；Go CI #1420 最近一次状态为 queued。P33-06 仍待实际执行 Parser tests 与 coverprofile。


## 2026-12-18 — Parser BOS metadata boundary matrix increment 34

- 在现有 parser/parser_test.go 新增 TestBinaryObjectNodeAcceptsMaximumRealScale，验证 Type 2 的 Length=31 边界元数据被接受并物化为 Real atom。
- 扩展 TestParseBinaryObjectSequenceRejectsInvalidObjectPayloads，分别覆盖保留/不支持对象类型 7 与 8。
- 仅修改 Parser 模块测试文件，无生产代码改动、无新增测试文件。Go tests 与 coverprofile 待 Runner 实际执行；100% 未验收。


### 增量 34 Runner 结果

- Go CI #1421（Run 50254562537）无 Runner / 无执行步骤（runner_id=0、steps=[]），P34-06 继续待执行；不能据此判断源码测试通过或失败。


## 2026-12-18 — Parser BOS empty-reference boundary increment 35

- 新增 TestBinaryObjectNodeAcceptsEmptyArrayReferenceAtSequenceEnd，验证 Offset=len(Objects)、Length=0 合法并生成空 ArrayNode。
- 扩展 FuzzParserArbitraryTokenStreams 种子，分别稳定触发 Type 9 普通子引用、自引用闭环、序列末尾空区间；三个种子均构造有效 top-level count。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / fuzz seeds / coverprofile 待 Runner 实际执行；100% 未验收。


### 增量 35 Runner 结果

- Go CI #1422（Run 50254909268）没有分配 Runner，Jobs API 为 runner_id=0、steps=[]；P35-07 继续待执行，当前无 Go 测试或 coverprofile 结果。


## 2026-12-18 — Parser atom-payload non-atomic kind matrix increment 36

- 新增 TestValidateAtomPayloadIgnoresNonAtomicTokenKinds，以表驱动方式覆盖 EOF、Illegal、数组/过程/字典分隔符、BOS、Homogeneous Number Array 和未知 Kind(255)。
- 对所有非原子 Token 注入 struct{} payload，验证 validateAtomPayload 的 fallback 不误判；parseObject 仍负责未知 Token 拒绝。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 待 Runner 实际执行；100% 未验收。


## 2026-12-18 — Parser malformed atomic payload cursor invariant increment 37

- 新增 TestParseObjectPreservesCursorOnInvalidAtomicPayloads，覆盖十类原子 Token 的错误 payload 类型。
- 每个用例都断言返回 *SyntaxError、错误位置保持 token.Start，且解析游标仍为 0，确保校验失败不会消费输入。
- 仅修改 parser/parser_test.go，无生产代码改动、无新增测试文件。Go tests / coverprofile 待 Runner 实际执行；100% 未验收。


- P37-06 验证结果：Go CI #1424（Run 50255425926）在 Runner 分配前失败，Jobs API 为 runner_id=0、steps=[]；未执行 checkout、Go tests 或 coverage。保持 Pending，不归因于源码。


- P38-06：待执行；新增 TestBinaryObjectNodeUsesByteLengthForUTF8PayloadMetadata，覆盖 BOS Name / ImmediatelyEvaluatedName / String 的多字节 UTF-8 字节长度边界。Go tests 与 coverprofile 尚未执行。


- P38-06 验证结果：Go CI #1425（Run 50255686736）在 Runner 分配前失败，Jobs API 为 runner_id=0、steps=[]；未执行 checkout、Go tests 或 coverage。保持 Pending，不归因于源码。


- P39-06：待执行；新增 TestParseBinaryObjectSequenceValidatesOnlyMaterializedRecords，验证 BOS 未引用尾记录忽略、引用到达的非法记录拒绝。Go tests 与 coverprofile 尚未执行。


- P39-06 验证结果：Go CI #1426（Run 50255934093）在 Runner 分配前失败，Jobs API 为 runner_id=0、steps=[]；未执行 checkout、Go tests 或 coverage。保持 Pending，不归因于源码。


- P40-06：待执行；新增 TestBinaryObjectNodeAcceptsEmptyNamePayloadBoundaries，覆盖 Type 3/6 空名称及系统名称哨兵元数据。Go tests 与 coverprofile 尚未执行。


- P40-06 验证结果：Go CI #1427（Run 50256220436）在 Runner 分配前失败，Jobs API 为 runner_id=0、steps=[]；没有执行 Go tests 或 coverage。P40-06 保持 Pending。
- 复核修正测试用例名称：将默认 Executable=false 的 Type 3 用例明确命名为“empty ordinary literal name”，仅修正描述，不改变测试行为。


- P41-06：待执行；Lexer radix base 前缀超出 host int 的边界测试已加入 lexer/lexer_test.go。Go tests 与 coverprofile 尚未执行。


- P41-06 验证结果：Go CI #1430（Run 50256546758）在 Runner 分配前失败，Jobs API 为 runner_id=0、steps=[]；未执行 checkout、go test、fuzz 或 coverprofile。P41-06 保持 Pending，属于 CI 基础设施问题。


- P42-01 至 P42-04、P42-06：已完成；新增 BOS 递归物化源位置与数组执行属性回归测试，测试集中于 parser/parser_test.go，计划已归档。
- P42-05：待执行；Parser tests / coverprofile 尚无实际执行结果。CI runner 资源异常继续单独记录，不阻塞后续测试设计与开发。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收；不得将源码已提交或 CI 无 Runner 误记为测试通过。


- P43-01 至 P43-06、P43-08：已完成；新增 BOS 物化失败游标不前进回归，覆盖后续顶层对象、嵌套引用对象和后续顶层数组引用三种错误路径。
- P43-07：待执行；Parser tests / coverprofile 尚无实际执行结果。
- 本轮仅增加测试与文档，没有生产代码变更或新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P44-01 至 P44-07、P44-09：已完成；扩展复合对象深度恢复测试，覆盖成功完整消费、直接错误回滚、嵌套数组错误回滚、嵌套字典错误回滚，并同时验证 depth 恢复。
- P44-08：待执行；Parser tests / coverprofile 尚无实际执行结果。
- 本轮仅修改 parser/parser_test.go 与开发文档，无生产代码变更、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P45-01 至 P45-05、P45-07：已完成；新增 EOF 后尾随 Token 拒绝测试，验证 nil Program、精确错误消息与 EOF 位置。
- P45-06：待执行；Parser tests / coverprofile 尚无实际执行结果。
- 本轮仅修改 parser/parser_test.go 与开发文档，无生产代码变更、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P46-01 至 P46-06、P46-08：已完成；EOF 后尾随 Token 的测试现已验证错误位置、游标边界、重复 Parse 的缓存错误身份及游标稳定性。
- P46-07：待执行；Parser tests / coverprofile 尚无实际执行结果。
- 本轮仅扩展 parser/parser_test.go 与开发文档，无生产代码变更、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P47-01 至 P47-05、P47-07：已完成；成功 Parse 并发缓存路径现已验证游标到达流末尾、顺序重复调用返回同一 Program 且游标稳定。
- P47-06：待执行；Parser tests / coverprofile 尚无实际执行结果。
- 本轮仅扩展 parser/parser_test.go 与开发文档，无生产代码变更、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P48-01 至 P48-05、P48-07：已完成；新增 Token slice / Token struct 快照隔离测试，验证调用方在 New 后修改 Token 字段和替换 EOF 不会改变解析结果。
- P48-06：待执行；Parser tests / coverprofile 尚无实际执行结果。
- 本轮仅扩展 parser/parser_test.go 与开发文档，无生产代码变更、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


- P49-01 至 P49-04、P49-06：已完成；Parser composite / dictionary 前置条件失败路径现在统一验证游标与嵌套深度均不发生变化。
- P49-05：待执行；尚无 Parser 测试和覆盖率实际执行结果。
- 本轮仅扩展 parser/parser_test.go 与开发文档，无生产代码变更、无新增测试文件。


- P50-01 至 P50-05、P50-07：已完成；新增 Parser current / endPosition 边界测试，覆盖 nil、负游标、正常游标、EOF、末尾、越界和空流。
- P50-06：待执行；Parser 测试和覆盖率尚无实际执行结果。
- 本轮仅扩展 parser/parser_test.go 与开发文档，无生产代码变更、无新增测试文件。


- L51-01 至 L51-05、L51-07：已完成；新增 Lexer trivia-only EOF 测试，覆盖空输入、纯空白和不同换行/注释结束方式。
- L51-06：待执行；Lexer 测试及覆盖率尚无实际执行结果。
- 本轮仅扩展 lexer/lexer_test.go 与开发文档，无生产代码变更、无新增测试文件。


## 2026-12-18 — Lexer opaque-CR continuation increment 52

- 新增归档：docs/plans/2026-12-18-lexer-coverage-increment-52.md。
- 在既有 lexer/lexer_test.go 增加 TestAdvanceAfterOpaqueCRDistinguishesFollowingBytes，分别覆盖 pendingCR 后由普通 advance 与 advanceOpaque 消费非 LF 字节的路径。
- 断言边界 CR 设置 pendingCR；后续非 LF 清除状态并正常推进列号；再后续 LF 单独推进到下一行。
- 未新增测试文件或修改生产代码。Go tests 与 coverprofile 尚未实际执行；100% 目标未验收。
- L52-06 保持 Pending，等待可执行的 Go Runner；Runner 基础设施失败不阻塞后续增量开发。


## 2026-12-18 — Parser payload graph discovery increment 53

- 新增归档：docs/plans/2026-12-18-parser-coverage-increment-53.md。
- 在现有 parser/parser_test.go 增加 TestPrepareTokenSliceClonesSkipsEmptyPayloadsAndTerminatesSequenceCycles。
- 覆盖 nil / 零容量 any 与 byte 切片、nil BinaryObjectSequence、Objects=nil、自引用 BinaryObjectSequence，以及空根输入；断言不产生错误的 slice clone region。
- 未新增测试文件或修改生产代码。Go tests 与 coverprofile 尚未实际执行；100% 目标未验收。
- P53-07 保持 Pending；Runner 基础设施失败不阻塞后续增量开发。


## 2026-12-18 — Parser empty BOS object-table increment 54

- 新增归档：docs/plans/2026-12-18-parser-coverage-increment-54.md。
- 在 parser/parser_test.go 新增 TestCloneTokenValuePreservesNonNilEmptyBinaryObjectTable，验证空但非 nil 的 BOS Objects 表经 cloneTokenValue 后仍保持非 nil、len=0、cap=0，且序列对象已分离。
- 未新增测试文件或修改生产代码。Go tests 与 coverprofile 尚未执行；100% 目标未验收。
- P54-04 保持 Pending；CI Runner 故障不阻塞后续开发。


## 2026-12-18 — Parser zero-length BOS capacity-tail increment 55

- 新增归档：docs/plans/2026-12-18-parser-coverage-increment-55.md。
- 在 parser/parser_test.go 新增 TestCloneTokenValueDetachesZeroLengthBinaryObjectCapacityTail：验证 Objects len=0/cap=1 时，容量尾部对象记录仍被克隆，记录底层存储与嵌套 []byte payload 均与原对象分离，修改克隆 payload 不影响原始数据。
- 未新增测试文件或修改生产代码。Go tests 与 coverprofile 尚未执行；100% 目标未验收。
- P55-06 保持 Pending；Runner 故障不阻塞后续开发。


## 2026-12-18 — Parser empty byte payload increment 56

- 新增归档：docs/plans/2026-12-18-parser-coverage-increment-56.md。
- 新增 TestCloneTokenValueDetachesEmptyBytePayloadInZeroLengthObjectTail：覆盖零长度 BOS 对象表容量尾部中的非 nil 空 []byte（len=0、cap>0），验证克隆保持 nilness/len/cap，且重切片后的 backing storage 分离、源与克隆双向修改隔离。
- 测试集中在 parser/parser_test.go；没有新增测试文件或修改生产代码。Go tests 与 coverprofile 尚未实际执行；100% 目标未验收。
- P56-07 保持 Pending；Runner 故障不阻塞后续开发。


## 2026-12-18 — Parser interior empty slice views increment 57

- 新增归档：docs/plans/2026-12-18-parser-coverage-increment-57.md。
- 新增 TestCloneTokenValuePreservesInteriorEmptyViews，分别覆盖 []any / []byte 的 interior zero-length view（len=0、cap=3）先于 wider view 被发现的场景，验证重切片后与 wider clone 对应位置共享存储，且原始 backing 不会污染克隆。
- 测试集中在 parser/parser_test.go；没有新增测试文件或修改生产代码。Go tests 与 coverprofile 尚未实际执行；100% 目标未验收。
- P57-07 保持 Pending；Runner 故障不阻塞后续开发。


## 2026-12-18 — Parser transitive overlapping slice views increment 58

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-58.md`。
- 在现有 `parser/parser_test.go` 强化既有三段传递重叠切片视图测试，分别覆盖 []any / []byte；修正此前第三段 cap=0 且第二段容量不足的测试构造，确保第三段确实再次扩展 region。
- P58-01 至 P58-03：已完成；P58-04（运行 Parser tests / coverprofile）与 P58-05（据真实报告更新覆盖率缺口）待执行。
- 无生产代码改动、无新增测试文件。Lexer / Parser 100% 语句覆盖率仍未测量、未验收；CI Runner 失败不作为停止开发的条件。


## 2026-12-18 — Parser []any cross-BOS identity increment 59

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-59.md`。
- 在 parser/parser_test.go 增加 TestCloneTokenValuePreservesAnySliceIdentityAcrossBinarySequence，补齐已有 []byte 跨 BOS 对象图共享测试缺少的 []any 对应场景。
- 验证顶层与嵌套 payload 的 len/cap、底层地址身份、双向修改可见性、容量尾部共享和源数据隔离。
- P59-01 至 P59-03 已完成；P59-04 / P59-05 待实际 Go 测试与 coverprofile。
- 无生产代码改动、无新增测试文件；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。


## 2026-12-18 — Parser cross-token []any/BOS identity increment 60

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-60.md`。
- 在 parser/parser_test.go 新增 TestNewPreservesSharedAnySliceIdentityAcrossBinarySequenceTokens，验证两个 Token 之间，顶层 []any 与 BOS 对象 payload 共享同一克隆 backing，且容量尾部和源隔离语义正确。
- P60-01 至 P60-03 已完成；P60-04 / P60-05 待实际 Go 测试与 coverprofile。
- 无生产代码改动、无新增测试文件；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Parser default max depth increment 61

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-61.md`。
- 新增测试覆盖 NewWithMaxDepth 的非正 maxDepth 回退分支（0、-1、-256）及 New 默认值 256。
- P61-01 至 P61-03 已完成；P61-04 / P61-05 待实际 Go 测试与 coverprofile。
- 无生产代码改动、无新增测试文件；Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Parser default-depth test consolidation increment 62

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-62.md`。
- 将 -256 加入既有 TestNewWithMaxDepthNonPositiveUsesDefaultLimit 行为边界矩阵，覆盖默认深度边界及超限拒绝；删除 Increment 61 中重复的两个构造器测试。
- P62-01 至 P62-03 已完成；P62-04 / P62-05 待真实 Go 测试与 coverprofile。
- 无生产代码改动、无新增测试文件；Lexer / Parser 100% 语句覆盖率未测量、未验收。
- Increment 62 复核补充：除深度边界行为矩阵外，也将 -256 加入 TestParseDefaultDepthForNonPositiveLimit；修正提交：`b4836d297c97851c6c12366b1449e3504d3805eb`。

## 2026-12-18 — Parser BOS length metadata increment 63

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-63.md`。
- 新增 TestParseBinaryObjectSequenceRejectsInvalidObjectLengthMetadata，覆盖 null/mark、integer、real scale、name、encoded-name sentinel、boolean、string 等对象长度元数据拒绝分支。
- P63-01 至 P63-03 已完成；P63-04 / P63-05 待真实 Go 测试与 coverprofile。
- 无生产代码改动、无新增测试文件；Lexer / Parser 100% 语句覆盖率未测量、未验收。

## 2026-12-18 — Parser test consolidation increment 64

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-64.md`。
- 删除 Increment 63 新增的重复测试；扩展既有 TestBinaryObjectNodeRejectsInvalidLengthMetadata，精确断言九种元数据错误消息。
- 测试修改已提交；真实 Go 测试与 coverprofile 待验证。Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — Parser branch audit increment 65

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-65.md`。
- 静态复核 Parser 主要分支组：token/EOF/atom/homogeneous-array、复合结构与深度回滚、BOS 对象和引用图、payload 图克隆、Parse 缓存及并发调用。已有集中测试与这些路径对应，本轮未添加重复用例。
- 当前 Go CI Runner 仍在 Job Steps 前失败，真实 go test 与 coverprofile 未取得。100% 语句覆盖率仍未测量、未验收。

## 2026-12-18 — CI trigger cleanup increment 66

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-66.md`。
- 从 Runner Diagnostic 的 push / pull_request paths 移除 `docs/**`，避免文档归档触发无 Go 验证价值的 hosted runner；保留 Go 源码、go.mod、go.sum、workflow 和 workflow_dispatch。
- Go CI 仍需由代码变更触发并取得实际 steps。当前 Runner allocation failure 未解决；Go tests / coverage 仍无结果，100% 未验收。


## 2026-12-18 — Parser/Lexer coverage evidence audit increment 67

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-67.md`。
- 复核 Parser / Lexer 实现与现有测试清单，确认测试继续分别集中在 `parser/parser_test.go` 和 `lexer/lexer_test.go`；没有新增测试文件。
- 避免在没有真实 coverprofile 的情况下重复添加测试或宣称覆盖率提升。下一步以真实未覆盖语句为驱动补测。
- Go tests、race、vet、fuzz 和两个包的 coverprofile 仍待可用 Runner 执行；100.0% 语句覆盖率未验收。


## 2026-12-18 — Runner failure isolation increment 68

- 新增归档：`docs/plans/2026-12-18-parser-coverage-increment-68.md`。
- 最新 Go CI 与 ubuntu-slim Runner Diagnostic 均失败，GitHub job summary 的 `steps` 为 null；失败发生在步骤执行前，无法获得 Go 测试或覆盖率结果。
- Lexer / Parser 测试仍分别集中在 `lexer/lexer_test.go`、`parser/parser_test.go`。不新增重复用例，不根据静态审计伪报覆盖率。
- 100% 语句覆盖率仍未测量、未验收；后续继续开发并等待可用 Runner。


## 2026-12-18 — CI retry increment 69

- 重新运行 Go CI `50265443279` 与 ubuntu-slim Runner Diagnostic `50265443372` 的失败任务（attempt 2）。两者仍在执行任何 job step 前失败，GitHub 返回 `steps: null`。
- 本轮没有 Go test / race / vet / fuzz 执行结果，也没有 Lexer / Parser coverprofile。100% 语句覆盖率目标仍未验收。
- 测试仍集中在 `lexer/lexer_test.go`、`parser/parser_test.go`；未添加猜测性用例或额外测试文件。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-69.md`。


## 2026-12-18 — ParseSource API increment 70

- 新增公开 API：`parser.ParseSource([]byte) (*Program, error)`，把 Lexer 与结构化 Parser 串联；词法错误原样返回，结构错误由 SyntaxError 表示。
- 在既有 `parser/parser_test.go` 增加端到端用例：嵌套有效源码、nil 输入、词法错误、语法错误。README 中英文说明该 API 只解析、不执行。
- CI：Go CI `50266600998` 与 ubuntu-slim 诊断 `50266601011` 均失败，job 无 steps；本地 clone 也因 DNS 无法解析 github.com。没有 Go 测试、race、vet、fuzz 或覆盖率结果。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-70.md`。100% Lexer / Parser 语句覆盖率仍未验收。


## 2026-12-18 — Resolver-aware ParseSource increment 71

- 新增 `parser.ParseSourceWithSystemNameResolver(source, resolver)`；原 `ParseSource` 委托该 API 并传 nil resolver，未解析的编码系统名称仍保留 EncodedSystemName。
- 将现有 BOS resolver 端到端测试切换为公开源码 API，验证 Type 3 executable 与 Type 6 immediately-evaluated 名称语义；README 中英文更新。
- Go CI `50266905188` 与 Runner Diagnostic `50266904926` 均失败且无执行 steps；未取得 gofmt、go test、race、vet、fuzz 或 coverprofile 结果。100% Lexer / Parser 语句覆盖率未验收。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-71.md`。


## 2026-12-18 — PostScript object model increment 72

- 新增独立 `object` 包：`Kind`、`Object`、`Program` 与 `Convert(*parser.Program)`，为 Parser AST 和未来 VM 建立结构转换边界。
- 转换保留标量种类、名称执行属性、编码名称、复合子节点、字典有序操作数和源码位置；校验 token payload / composite token，并限制递归深度。
- 新模块测试集中于 `object/object_test.go`，覆盖转换、错误输入、null/mark 和循环 AST 防护；README 中英文更新。
- Go CI `50267259545` 与 Runner Diagnostic `50267259472` 均失败且 job 无 steps。未执行 gofmt / go test / race / vet / fuzz / coverprofile；100% Lexer / Parser 语句覆盖率未验收。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-72.md`。


## 2026-12-18 — Runtime dictionary increment 73

- 新增 `object.Dictionary` / `object.Entry`：固定容量、有序插入、查找、覆盖、删除、长度/容量查询和独立条目快照。
- 标量键按类型校验 payload；复合键明确拒绝，待对象模型定义引用身份后再扩展。测试追加至既有 `object/object_test.go`，未增加测试文件。
- README 中英文说明容器 API 与当前语义边界。
- Go CI `50267673292` 和 Runner Diagnostic `50267673343` 均失败且 steps 为 null；没有 gofmt / go test / race / vet / fuzz / coverprofile 结果。Lexer / Parser 100% 语句覆盖率未验收。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-73.md`。


## 2026-12-18 — Runtime arrays and strings increment 74

- 新增 `object.Array`、`object.String` 与 `object.Access`，支持索引读写、区间视图、长度、快照及执行权限查询。
- Access 包括 ReadWrite / ReadOnly / ExecuteOnly / NoAccess，权限只可收紧；区间视图共享源存储并继承访问属性，Values / Bytes 返回独立副本。
- 测试追加至既有 `object/object_test.go`，README 与增量计划同步更新。
- Go CI `50268305120` 与 Runner Diagnostic `50268305187` 均失败且 steps 为 null，未执行测试、格式化或覆盖率采集。Lexer / Parser 100% 语句覆盖率未验收。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-74.md`。


## 2026-12-18 — VM stacks and execution context increment 75

- 新增独立 `vm` 包：有界 OperandStack、DictionaryStack 和 ExecutionContext。
- OperandStack 提供 Push / Pop / Peek / At / Clear；DictionaryStack 提供 Push / Pop / Current / Lookup，查找从栈顶向下并支持内层字典遮蔽。
- ExecutionContext 管理独立栈状态与执行预算；Tick 在预算耗尽后返回 ErrExecutionLimit。
- 测试集中在 `vm/vm_test.go`；README 中英文说明已更新。没有增加散落的模块测试文件。
- Go CI `50268679458`、Runner Diagnostic `50268679350` 已触发，归档时仍排队；Go 测试、gofmt、race、vet、fuzz 和 coverprofile 尚未验证。Lexer / Parser 100% 语句覆盖率未验收。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-75.md`。


## 2026-12-18 — Core operator registry increment 76

- 新增 `vm/operator.go`：可扩展 OperatorRegistry，标准运算符包括 dup / exch / pop / clear / add / sub / mul / div。
- 每次执行已注册运算符前扣减一次预算；未知运算符不消耗预算。栈与数值运算在校验失败时保持操作数栈不变。
- 整数加减乘采用精确大整数中间结果，结果在 int64 范围内保留整数类型，溢出时提升为 Real；除法返回 Real。
- 测试集中追加到 `vm/vm_test.go`，README 与增量计划同步更新。
- Go CI `50269113932`、Runner Diagnostic `50269113824` 均失败且 job `steps: null`；本地 clone 也因 github.com DNS 解析失败。未执行 gofmt / go test / race / vet / fuzz / coverprofile。Lexer / Parser 100% 语句覆盖率未验收。
- 归档：`docs/plans/2026-12-18-parser-coverage-increment-76.md`。


## 2026-12-18 — VM execution loop increment 77

- 新增 `vm/execution.go`：有界 ExecutionStack、Interpreter 执行入口；对象按源码顺序入栈执行，过程按源码顺序展开。
- 可执行名称优先分派现有运算符，否则通过 DictionaryStack 查找；字面名称直接压入操作数栈，未定义名称返回 ErrUndefinedName。
- 测试追加至既有 `vm/vm_test.go`，未新增 VM 测试文件；增量计划归档为 `docs/plans/2026-12-18-vm-execution-increment-77.md`。
- 当前环境未执行 gofmt / go test / race / vet / fuzz；不宣称测试通过。Lexer / Parser 100% 覆盖率仍待真实 coverprofile 验收。


## 2026-12-18 — VM dictionary operators increment 78

- 扩展 `vm/operator.go`：新增 `dict`、`def`、`begin`、`end`、`currentdict`、`load` 六个标准字典运算符。
- `def` 在当前字典写入字面名称键；`begin` / `end` 操作字典栈；`load` 执行字典栈查找；无效参数校验失败时保留操作数。
- 测试集中追加到既有 `vm/vm_test.go`，未增加测试文件；计划归档 `docs/plans/2026-12-18-vm-dictionary-increment-78.md`。
- 未执行本地 gofmt / go test / race / vet / fuzz / coverprofile；不宣称测试通过。Lexer / Parser 100% 语句覆盖率仍待真实 profile。


## 2026-12-18 — VM dictionary lookup increment 79

- `Interpreter.Execute` 改为先查字典栈，未命中才回退内置运算符；用户定义可以遮蔽同名内置操作符。
- `DictionaryStack.Find` 返回最近包含键的字典；新增 `store` 与 `where` 标准运算符。
- `store` 更新最近已有定义，未找到时写入当前字典；`where` 返回最近匹配字典和 true，未找到返回 false。
- 回归测试追加至 `vm/vm_test.go`，覆盖嵌套字典、缺失键和内置运算符遮蔽。
- 本轮未执行 Go 命令；gofmt、go test、race、vet、fuzz 和覆盖率仍待可执行环境验证。
- 计划归档：`docs/plans/2026-12-18-vm-dictionary-increment-79.md`。


## 2026-12-18 — VM standard dictionary bootstrap increment 80

- 新增 `object.OperatorKind`，用于表达系统字典中的内置可执行运算符对象。
- `OperatorRegistry.Names` 提供稳定排序的运算符名称；`ExecutionContext.InitializeDictionaries` 创建并填充 `systemdict`，同时创建 `userdict`，按 systemdict 在下、userdict 在上的顺序压栈。
- `NewInterpreter` 在字典栈为空且容量至少为 2 时自动初始化；调用方已有非空字典栈不被覆盖。系统字典运算符通过 OperatorRegistry 执行。
- 新增 `systemdict` / `userdict` 操作符及初始化、运算符条目、算术执行、访问和调用方栈保留测试；测试仍集中于 `vm/vm_test.go`。
- 计划归档：`docs/plans/2026-12-18-vm-standard-dictionaries-increment-80.md`。
- 本轮未执行 gofmt、go test、race、vet、fuzz 或 coverprofile；不能宣称测试通过。Lexer / Parser 100% 语句覆盖率仍未验收。


## 2026-12-18 — VM exec and bind semantics increment 81

- 修正过程语义：源代码中的 ProcedureKind 作为过程对象压入操作数栈，不再被解释器遇到即展开执行。
- 新增有界过程/可执行数组调度；`exec` 可执行过程、可执行数组及普通对象；可执行名称解析到过程时调度过程体。
- 新增递归 `bind`：仅绑定字典查找到 OperatorKind 的可执行名称，保留字面名称、未定义名称及非运算符值；绑定嵌套过程。
- 测试集中追加到 `vm/vm_test.go`，覆盖过程字面量、显式 exec、字典过程调用、可执行数组、绑定稳定性、嵌套绑定和容量/类型错误。
- 计划归档：`docs/plans/2026-12-18-vm-exec-bind-increment-81.md`。
- 尚未运行 gofmt、go test、race、vet、fuzz 或 coverprofile；不能宣称测试通过。Lexer / Parser 100% 语句覆盖率仍待实测验收。

- Increment 81 CI：Go CI `50271127223` / Runner Diagnostic `50271127206` 均在 job 启动前失败（`runner_id=0`、`steps=0`）。当前容器有 Go 1.23.2，但无法解析/连接 github.com，无法获取仓库进行本地 gofmt 和测试；不将其记作源码测试失败或通过。
- Increment 81 最新代码提交 `e9e4441` 对应 Go CI `50271310574` / Runner Diagnostic `50271310632` 仍为 `runner_id=0`、`steps=0`，确认是 Runner 启动前故障。


## 2026-12-18 — VM control flow increment 82

- 新增 `if` / `ifelse` 条件分支，验证布尔值和过程类型后再消费操作数。
- 新增 `repeat` / `loop`，使用私有执行标记在现有有界执行栈中调度过程；新增 `exit`，只退出最近的循环作用域。
- 新增 `stop` / `stopped`，stop 展开到最近 stopped 标记并返回 true，正常完成返回 false。
- 所有控制标记消耗执行预算，防止空 repeat / loop 无界运行；测试继续集中于 `vm/vm_test.go`。
- 计划归档：`docs/plans/2026-12-18-vm-control-flow-increment-82.md`。
- 尚未执行 gofmt、go test、race、vet、fuzz 或 coverprofile；不宣称测试通过。
- Increment 82 CI：Go CI `50271819426` 与 Runner Diagnostic `50271819453` 均在 Runner 启动前失败（`runner_id=0`、`steps=0`），不是源码测试失败证据；当前容器虽有 Go 1.23.2，但无法连接 GitHub 获取仓库，尚无 gofmt / go test / race / vet / fuzz 结果。


## 2026-12-18 — VM arrays and operand-stack increment 83

- 新增数组与栈运算符：array / length / get / put / aload / astore / copy / index / roll / mark / cleartomark / counttomark。
- 支持引用式 `object.Array` 与 parser 转换得到的 Children 数组；字符串 get/put 按字节访问。
- 修复 `object.NewArray`：新分配元素显式初始化为 `NullKind`；length 不要求数组具有读取权限。
- 测试集中在 `vm/vm_test.go`，覆盖数组/字符串操作、aload/astore 顺序、两种 copy、roll/index、mark 操作、访问权限、边界和失败时栈保留。
- 目前尚未实际执行 gofmt、go test、race、vet、fuzz；CI 与本地测试结果待核验。
- 计划归档：`docs/plans/2026-12-18-vm-arrays-stack-increment-83.md`。
- Increment 83 CI：Go CI `50272637624` 与 Runner Diagnostic `50272637485` 均在 Runner 启动前失败（`runner_id=0`、`steps=0`），不是源码测试失败证据；本地容器无法连接 GitHub 获取仓库，尚无 gofmt / go test / race / vet / fuzz 结果。
- Increment 83 最新 CI：Go CI `50272774113` 与 Runner Diagnostic `50272774106` 均 `runner_id=0`、`steps=0`，Runner 启动前失败；不能据此判断源码测试通过或失败。


## 2026-12-18 — VM strings and equality increment 84

- 新增 `string`、`getinterval`、`putinterval`，支持字符串和数组区间；数组/字符串切片共享底层存储，区间与边界通过对象 API 检查。
- 新增 `search` / `anchorsearch`，成功时返回 post、match、pre、true；失败时返回原字符串和 false；成功路径预检操作数栈容量。
- 新增 `eq` / `ne`，支持整数/实数比较、标量比较、字符串内容比较，以及数组/字典引用身份比较。
- 修正运行时字符串对象规范化：源代码字符串字面量及从数组/字典取出的字符串转换为引用式可变字符串，避免源码字符串无法用于运行时 put。
- 测试集中追加到 `vm/vm_test.go`，覆盖共享区间、搜索顺序、anchor 匹配、字符串修改、相等比较、边界、访问权限、栈容量和失败时操作数保留。
- 尚未运行 gofmt、go test、race、vet、fuzz 或 coverprofile；不能宣称测试通过。
- 计划归档：`docs/plans/2026-12-18-vm-strings-increment-84.md`。
- Increment 84 CI：Go CI `50273493390` 与 Runner Diagnostic `50273493583` 均在 Runner 启动前失败（`runner_id=0`、`steps=0`），不是源码测试结果；容器无法解析 github.com，未执行 gofmt / go test / race / vet / fuzz。
- Increment 84 最新 CI：Go CI `50273708523` 与 Runner Diagnostic `50273708536` 均 `runner_id=0`、`steps=0`，未启动 Runner；新增 string putinterval 和空 seek search 边界测试，仍未实际执行本地 Go 测试。


## 2026-12-18 — VM object types, access, and conversions increment 85

- 新增 `type`，为标量、名称、数组/过程、字典、运算符和 null 返回 PostScript 类型名。
- 新增 `readonly`、`executeonly`、`noaccess`，支持运行时数组、字符串和字典；字典访问权限现在由 Dictionary 自身维护，读写 API 执行权限检查。
- 新增 `Array.ExecutableValues`，确保 execute-only 数组仍可执行，但不能普通读取。
- 运行时字面量数组在进入操作数栈时物化为共享 `object.Array` 引用，避免 dup 后的别名丢失权限变化。
- 新增 `cvx` / `cvlit`，支持名称种类和复合对象执行属性转换；新增 `cvi` / `cvr` / `cvn`，支持数值转换、字符串解析和名称转换。
- 测试集中追加到 `vm/vm_test.go`，覆盖类型名、数组别名权限、字典权限、execute-only 执行、名称/数组转换、数值转换和错误时栈保留。
- `cvs` / `cvrs` 因字符串缓冲区及返回子串语义需独立确认，明确延期到后续增量，不用近似实现。
- 尚未执行 gofmt、go test、race、vet、fuzz 或 coverprofile；不宣称测试通过。
- 计划归档：`docs/plans/2026-12-18-vm-object-conversions-increment-85.md`。
- Increment 85 CI：Go CI `50274324296` 与 Runner Diagnostic `50274324400` 均在 Runner 启动前失败（`runner_id=0`、`steps=0`）；本地 Go 1.23.2 可用，但 `git ls-remote` 因无法解析 github.com 失败，未执行 Go 测试。
- Increment 85 补充修正：`cvlit` 作用于过程时转换为不可执行的数组对象；新增相应测试。最新 Go CI `50274615341` 与 Runner Diagnostic `50274615382` 仍在 Runner 启动前失败（`runner_id=0`、`steps=0`）。


## 2026-12-18 — VM string formatting and executable strings increment 86

- 新增 `String.ExecutableBytes`：允许执行权限读取源码快照，包括 execute-only；不改变普通 `Bytes` 的只读限制。
- 扩展 `exec`：字符串通过项目 `parser.ParseSource` 和 `object.Convert` 解析，按原始顺序压入执行栈；解析、转换或容量预检失败时不消费源字符串。
- 新增 `cvs`：支持 null、整数、实数、布尔、名称和字符串标量；写入可写缓冲区前检查容量，返回共享的已写前缀视图。
- 新增 `cvrs`：支持整数和 2..36 进制，覆盖负数及 int64 最小值；不支持的类型或进制明确报错。
- 测试集中追加到 `vm/vm_test.go`，覆盖 cvs/cvrs 格式、缓冲区边界、权限、失败原子性、可执行字符串和 execute-only 源字符串。
- 尚未执行 gofmt、go test、race、vet、fuzz 或 coverprofile；不宣称测试通过。
- 计划归档：`docs/plans/2026-12-18-vm-string-format-exec-increment-86.md`。
- Increment 86 CI：Go CI `50275065948` 与 Runner Diagnostic `50275066077` 均在 Runner 启动前失败（`runner_id=0`、`steps=0`）；容器无法解析 github.com，Go 测试及覆盖率未执行。


## 2026-12-18 — Increment 87（VM 比较与布尔/位运算）
- [x] 注册并实现 lt / le / gt / ge；整数与实数混合比较使用精确有理数表示。
- [x] 注册并实现 and / or / xor / not；支持 Boolean 逻辑与 Integer 按位运算。
- [x] 回归测试集中追加至 vm/vm_test.go，覆盖 int64 精度边界、非法/非有限数值、混合类型、栈效果及失败时操作数保留。
- [ ] gofmt 与 Go 测试执行并通过。
- [ ] race / vet / fuzz / coverprofile 验证。
- [ ] Lexer / Parser 100% 语句覆盖率仍未验收；需真实 coverprofile 证明。


## 2026-12-18 — VM bitshift increment 88

- 新增标准运算符 `bitshift`：正位移左移，负位移算术右移；越界位移按 64 位整数规则处理。
- 位移量使用安全绝对值计算，覆盖 MinInt64；非整数和错误 payload 拒绝且保留操作数。
- 回归测试集中追加至 `vm/vm_test.go`，未新增测试文件。
- 代码与测试已写入 main；尚未执行 gofmt / go test / race / vet / fuzz / coverprofile，不宣称通过。
- Lexer / Parser 100% 语句覆盖率仍未验收，必须由独立真实 coverprofile 证明。
- 计划归档：`docs/plans/2026-12-18-vm-bitshift-increment-88.md`。

- Increment 88 CI 诊断：Go CI `50275975296` 与 Runner Diagnostic `50275974181` 均失败于 Runner 启动前（`runner_id=0`、`steps=[]`）；未运行任何 Go 测试步骤，故不作为源码测试失败或通过证据。


## Increment 89 — VM unary numeric operators (2026-12-18)

- Branch: `main`。
- Implementation: `vm/operator.go` 已注册并实现 11 个一元数值操作符；整数 `neg` / `abs` 对 MinInt64 溢出返回错误，real 数值函数检查非有限输入/输出和数学定义域，三角函数使用角度制。
- Tests: 已追加至既有 `vm/vm_test.go`，未创建新测试文件；包含正常路径、舍入半值、边界、定义域错误、NaN、错误 payload 与失败时栈保留。
- Plan: `docs/plans/2026-12-18-vm-unary-numeric-increment-89.md`。
- Status: 实现和测试代码已写；gofmt、`go test ./...`、race、vet、fuzz 尚未实际执行，不能标记为通过。
- Parser / Lexer: 100% 语句覆盖率仍未验收，必须由独立真实 coverprofile 证明。
- CI: 本轮代码提交后的 Go CI / Runner Diagnostic 待检查；Runner 启动前失败不阻塞后续开发，也不作为测试通过证据。


- Increment 89 CI check: Go CI `50276387967` / Runner Diagnostic `50276388090` both failed before steps (`steps=null`); no Go test step ran. This is an infrastructure/runner failure, not a code-test result. Actual gofmt / go test / race / vet / fuzz and independent Lexer / Parser coverprofiles remain pending.


## Increment 90 — VM integer division and remainder (2026-12-18)

- Branch: `main`。
- Implementation: `vm/operator.go` 已注册并实现 `idiv` / `mod`；整数商向零截断，余数遵循被除数符号。除零、非整数、错误 payload 被拒绝；`idiv` 的 MinInt64 / -1 溢出明确报错。
- Tests: 已追加到既有 `vm/vm_test.go`，覆盖正负操作数、精确除法、MinInt64 余数、除零、溢出和失败时操作数保留。
- Plan: `docs/plans/2026-12-18-vm-integer-division-increment-90.md`。
- Status: 实现和测试代码已写；gofmt、Go 测试、race、vet、fuzz 与 CI 验证待执行，不标记通过。
- Lexer / Parser 100% 语句覆盖率仍未验收。


- Increment 90 CI check: Go CI `50276578171` / Runner Diagnostic `50276577993` failed before steps (`steps=null`); no source test ran. This is infrastructure evidence only. gofmt / go test / race / vet / fuzz and Lexer / Parser coverage validation remain pending.


## 2026-12-18 — Parser resolver 集成测试提交后 CI 复核

- 测试提交 `34bcbb4d47cbd4793aae213c81fe36f7358e73f5` 对应 Go CI Run `50276995768`（#1570），Job `155073338177` failure，Jobs API 返回 `steps=null`。
- Runner Diagnostic Run `50276995719` 的 Job `155073337142` 同样 failure 且无 steps。没有可核验的测试执行输出或 coverage artifact。
- 新增 resolver 集成测试继续标记为“已编写、未执行”；Lexer/Parser 覆盖率仍未测量，100% 目标未验收。开发不因 CI 启动故障停止。


## 2026-12-18 Parser 共享 BOS Token 的 AST 独立物化增量 92

- [x] 审查跨 Token 共享 BinaryObjectSequence 快照身份的既有测试。
- [x] 使用同一 Parser 分别解析两个引用同一序列的 Token。
- [x] 断言两个 AST 根节点均完整包含预期数组与 integer 7。
- [x] 修改第一棵 AST 叶节点，确认第二棵 AST 不受影响。
- [x] 测试集中扩展 parser/parser_test.go 既有函数，无新增测试文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：c6fcd3c9107275407f1223500ec4594963ed02b3；计划：docs/plans/2026-12-18-parser-coverage-increment-92.md。


### Increment 92 — CI 原始记录

- Go CI Run `50286892316`（#1606），Job `155106984111`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- Runner Diagnostic Run `50286892343`（#1220），Job `155106983440`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- 无 Go 测试输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 92 — CI 验证状态

- [x] 复核 Go CI #1606 / Runner Diagnostic #1220。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：c6fcd3c9107275407f1223500ec4594963ed02b3；计划：docs/plans/2026-12-18-parser-coverage-increment-92.md。


## 2026-12-18 Parser BOS 兄弟循环引用增量 93

- [x] 审查已有共享 DAG 与自循环数组测试。
- [x] 在既有测试函数增加同一自循环数组被两个兄弟位置引用的组合场景。
- [x] 断言两个分支都完整展开，并各自以有限的循环闭合数组结束。
- [x] 测试集中在 parser/parser_test.go 既有函数，无新增测试文件。
- [x] 增量计划已归档。
- [ ] gofmt、go test ./parser、go test ./...：待真实执行。
- [ ] Lexer / Parser 独立 coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：7aa66db4ae9ded01ad48aeee188eaabd9864397b；计划：docs/plans/2026-12-18-parser-coverage-increment-93.md。


### Increment 93 — CI 原始记录

- Go CI Run `50287185913`（#1607），Job `155107962973`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- Runner Diagnostic Run `50287185862`（#1221），Job `155107961978`：failure，`steps=null`、`logs_url=null`；单独查询 steps 为空。
- 无 Go 测试输出或 coverage artifact；测试执行和覆盖率验收仍待办。

### Increment 93 — CI 验证状态

- [x] 复核 Go CI #1607 / Runner Diagnostic #1221。
- [x] 确认两个 Job 均无 steps 和日志 URL。
- [ ] gofmt / go test ./parser / go test ./...：未取得真实执行结果。
- [ ] Parser / Lexer coverprofile 与 100.0%：未生成、未测量、未验收。
- [ ] Race / Fuzz / Vet：未执行。
- 测试提交：7aa66db4ae9ded01ad48aeee188eaabd9864397b；计划：docs/plans/2026-12-18-parser-coverage-increment-93.md。
