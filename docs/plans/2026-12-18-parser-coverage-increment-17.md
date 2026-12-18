# Parser 分支实现与错误恢复复核增量计划 2026-12-18-17

> 目标分支：`main`
> 范围：Parser 主解析循环、Atom dispatch、复合节点回滚、BOS 对象物化
> 测试组织：继续使用 `parser/parser_test.go`；本轮未发现可证明的新缺口。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P17-01 | 核对最新 main HEAD 与 Parser 函数/测试清单 | 已完成 | 对照 parser.go 全部函数及 parser_test.go 现有用例 |
| P17-02 | 检查 parse 主循环 EOF、尾随 Token、无效位置 | 已完成（静态） | 缺失 EOF、尾随 Token、空流与终止行为已有测试 |
| P17-03 | 检查 parseObject 所有 Token Kind dispatch | 已完成（静态） | Atom、Composite、BOS、Homogeneous、非法/未知 Kind 均有测试 |
| P17-04 | 检查 parseComposite / parseDictionary 的入口前置条件和 defer 回滚 | 已完成（静态） | nil、wrong opener/closer、depth、EOF、mismatch、失败回滚及成功提交均有测试 |
| P17-05 | 检查 binaryObjectNode payload / metadata / 引用图 | 已完成（静态） | 所有支持类型、负载错误、数组边界、共享/循环引用、depth/path cleanup 有测试 |
| P17-06 | 检查 validateAtomPayload 的 Kind/value 一致性 | 已完成（静态） | 所有原子类型正反矩阵已有测试 |
| P17-07 | 取得实际 Go 执行与 coverage profile | 未完成 | 当前环境无法 checkout；CI Jobs 无执行步骤/日志，未生成 profile |
| P17-08 | 更新滚动计划、状态、日志并归档 | 已完成 | 本计划和三份滚动文档已同步 |

## 审查结论

本轮从函数实现逐项映射到现有集中测试：
- `Parse` / `parse`：nil receiver、缓存成功/失败、EOF、尾随 Token、missing EOF。
- `parseObject`：所有 atom kind、非法/未知 kind、array/procedure/dictionary、BOS sequence、homogeneous number array。
- `parseComposite` / `parseDictionary`：nil、入口 token 不匹配、非法 kind/closing、深度边界、缺失 closing、mismatched closer、失败游标恢复和成功提交。
- `binaryObjectNode`：nil sequence、index、supported type、metadata、payload、array reference range、shared/cyclic graph、depth boundary、reference path cleanup。
- `validateAtomPayload`：整数、实数、字符串类、布尔、编码名称、Null/Mark 的 payload 类型。

现有 `parser/parser_test.go` 已有上述边界矩阵；本轮未发现能够证明的独立漏测分支。没有为覆盖率目标虚构用例，没有改动生产代码。

## 执行限制

- 本轮未运行 `go test`、`go test -race`、Fuzz 或 Vet。
- 未取得 Parser / Lexer coverprofile；语句覆盖率仍未测量，100% 未验收。
- CI 先前重试的 Job 在步骤启动前失败，`steps=null`、`logs_url=null`；这不是 Go 测试失败结果。
- 容器可用 Go 版本为 1.23.2，但 GitHub DNS 故障导致仓库无法 clone。

## 后续

下一步应优先解决可执行 checkout / Runner 可用性，取得真实覆盖率报告后再按未覆盖语句补测；静态审查不能代替 coverage profile。
