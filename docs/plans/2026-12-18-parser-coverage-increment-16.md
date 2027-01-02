# Parser AST 与 Token Stream 边界复核增量计划 2026-12-18-16

> 目标分支：`main`
> 范围：Parser AST 分类、执行属性、Token Stream 终止条件、游标与深度回滚
> 测试组织：继续复用 `parser/parser_test.go`，本轮未发现可证明的新缺口，不增加重复测试。

## 工作项与状态

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P16-01 | 核对最新 main HEAD 与 Parser AST 节点构造 | 已完成（静态） | 核对 Atom / Array / Procedure / Dictionary 四类节点 |
| P16-02 | 对照所有 Lexer Kind 与 Parser dispatch | 已完成（静态） | 已有 atom、composite、BOS、homogeneous array、非法和未知 Token 分支测试 |
| P16-03 | 审查普通 Token Stream 的 EOF / trailing token / 缺失 EOF 行为 | 已完成（静态） | 已有边界、错误位置、缺失 EOF、EOF 后尾随 Token 测试 |
| P16-04 | 审查复合节点游标回滚和深度恢复 | 已完成（静态） | 已有嵌套失败回滚、成功提交、深度边界与恢复测试 |
| P16-05 | 审查 BOS / homogeneous array 节点执行属性与 payload | 已完成（静态） | 已有根节点、子数组、字符串、名称属性矩阵与 payload 校验 |
| P16-06 | 重试 Go CI 与 Runner Diagnostic | 已完成（重试） | CI 重试仍在步骤前失败；Diagnostic 重试曾进入 queued，尚无结果 |
| P16-07 | 执行 Go 测试、Race、生成 Parser/Lexer coverage profile | 未完成 | 无 runner steps/logs 或本地 checkout，不能声称测试通过或 coverage 达标 |
| P16-08 | 更新滚动计划、状态、日志并归档 | 已完成 | 本计划及滚动文档同步 |

## 静态复核结论

- AST 分类：AtomNode、ArrayNode、ProcedureNode、DictionaryNode 均有直接或集成测试。
- 执行属性：普通 Name / LiteralName / ImmediatelyEvaluatedName、EncodedName、ASCII 数组/过程、BOS 根数组、BOS 子数组/字符串/名称均有测试矩阵。
- Token Stream：缺失 EOF、EOF 后有 Token、意外 EOF、未知 Kind、Illegal、错误位置等均有测试。
- 状态恢复：复合节点失败回滚、嵌套回滚、成功提交、depth defer 恢复、BOS 引用 path 清理均有测试。
- BOS 与 homogeneous number array 的 payload 结构、子元素类型、深度边界和执行属性已有测试。
- 本轮未发现可以从当前源码与现有测试明确证明的新缺口；不添加猜测性测试或生产代码变更。

## CI 重试记录

针对上一轮代码提交 `560abbd34403ab7d82c97a41e0047205027ed288` 对应的运行重试：
- Go CI Run #1401（`50249257370`）：重试后 Job `154981072227` 仍 failure，`steps=null`、`logs_url=null`。
- Runner Diagnostic Run #682（`50249257333`）：重试后 Job `154981155254` 曾处于 queued；本轮归档时尚未观察到实际执行步骤。
- 上述失败不能归类为 Go 测试失败，因为没有测试命令执行证据。

## 后续验收

Lexer / Parser coverage 仍未生成、未测量，100% 目标未验收。后续优先取得真实 checkout / 可执行 Runner；运行 `go test ./...`、`go test -race ./...`，并分别生成 Lexer 与 Parser coverage profile，再按 profile 中真实未覆盖语句补齐集中测试。
