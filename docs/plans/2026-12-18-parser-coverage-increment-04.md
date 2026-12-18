# Parser / Lexer 覆盖率增量计划 2026-12-18-04

> 分支：`main`
> 本轮开始 HEAD：`af3bd18f18ffbb53ed554925ee8c2810c22dea1c`
> 目标：继续审计 Parser 的结构解析、BOS AST 物化与原子 payload 验证；不以重复测试代替覆盖率证据。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P4-01 | 复核 Parser 顶层 token stream 与 EOF 分支 | 已完成（静态） | 对照 parse/current 及现有测试 |
| P4-02 | 复核数组、过程、字典解析的入口校验、深度、回滚和结束符分支 | 已完成（静态） | 对照 parseComposite / parseDictionary 及集中测试 |
| P4-03 | 复核 BOS AST 物化的对象类型、元数据、数组引用、循环与深度分支 | 已完成（静态） | 对照 binaryObjectNode 及专项测试 |
| P4-04 | 复核 atom payload 类型校验 | 已完成（静态） | 对照 validateAtomPayload 及正反例测试 |
| P4-05 | 检查当前 CI / 本地 Go 执行可用性 | 已完成（不可用） | CI 仍为 Runner 未启动；本地 DNS 无法解析 github.com |
| P4-06 | 根据 coverprofile 发现新缺口并定向补测 | 未完成 | 需真实 coverprofile |
| P4-07 | 执行 gofmt、go test ./...、Race、Fuzz、Vet | 未完成 | 需 Go 工具链可执行环境 |
| P4-08 | Lexer / Parser 各自达到 100.0% 语句覆盖率 | 未完成 | 实测报告验收 |
| P4-09 | 归档本轮计划并同步滚动文档 | 待提交 | 三份文档更新并提交 |

## 审计结论

- 顶层 parser 对 nil/越界 cursor、EOF 缺失、EOF 后残留 token、非法 token、未知 token kind 均有对应分支和集中测试。
- 复合结构解析对入口 token 不匹配、无效 NodeKind / closing token、深度超限、未终止、错误闭合、递归失败回滚和成功提交 cursor 均有专项测试。
- BOS AST 物化对 nil sequence、越界索引、各对象类型 payload/length、数组引用负值/越界、共享引用、互递归、循环终止及深度上限已有测试覆盖。
- 原子 token 的整数、实数、字符串类、布尔、编码系统名称、Null、Mark 类型校验已有有效与无效 payload 测试。
- 以上仅为源码与测试结构的静态对应关系，不能推导语句覆盖率为 100%。本轮不新增无证据重复用例。
- CI Runner 仍未启动，且本地环境无法解析 github.com；未运行任何 Go 测试命令，未取得 coverprofile。

## 下一步

优先恢复真实 Go 执行路径并获取 lexer/parser 独立 coverprofile；以报告逐项补测。Runner 不可用时继续静态审计，但不得把静态审计标记为覆盖率验收。
