# Parser Token 契约与混合嵌套边界增量计划 2026-12-18-10

> 分支：`main`
> 基线 HEAD：`fcad6a533003497ddfea266085d5fae0a8743519`
> 目标：审计 Lexer Token → Parser AST 的输入契约、混合复合嵌套和错误回滚，避免重复已审查的 BOS 克隆与 SyntaxError 构造点。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P10-01 | 核对 main HEAD / Actions | 已完成 | 记录 SHA 与最新 runs |
| P10-02 | 审计 Token Kind 与 payload 类型契约 | 已完成（静态） | 所有可消费 Kind 与错误分支 |
| P10-03 | 审计普通复合对象和 BOS / Homogeneous Array 混合嵌套 | 已完成（静态） | 深度、顺序、节点属性 |
| P10-04 | 审计错误传播时 cursor / depth 恢复 | 已完成（静态） | 内外层失败与成功提交 |
| P10-05 | 审计 EOF / trailing token / 缺失 EOF 的交叉场景 | 已完成（静态） | 位置和终止行为 |
| P10-06 | 对照 parser/parser_test.go，避免重复测试 | 已完成 | 测试仍集中 |
| P10-07 | 重试 Go CI 与备用 Runner | 已完成（等待重试结果） | Job steps / 结论 |
| P10-08 | 真实 Go 测试与 coverage profile | 未完成 | 真实执行输出 |
| P10-09 | 按 profile 补齐 Lexer / Parser 语句覆盖率 | 未完成 | 分包 100.0% |
| P10-10 | 归档计划、状态、日志 | 待提交 | 文档回读验证 |

## 审查结果

- Parser dispatch 对 Array / Procedure / Dictionary、BOS、Homogeneous Number Array、原子 Kind、EOF、非法与未知 Kind 的分支已有专项测试。
- 原子 payload 类型约束覆盖 Integer / Real / String-backed names / Boolean / EncodedName / Null / Mark；空字符串和非法类型已有矩阵测试。
- BOS object materialization 对对象类型、payload 元数据、数组引用范围、执行属性、系统名称、共享与递归引用、深度边界已有专项测试。
- 普通 composite / dictionary 对错误 opener、closer、深度上限、EOF、嵌套失败、cursor rollback、depth 恢复已有专项测试。
- 混合普通复合对象与二进制数组的深度、节点顺序、来源位置及执行属性已有端到端和边界测试。
- 顶层缺失 EOF、EOF 后尾随 Token、直接 parseObject EOF、嵌套 EOF 和错误位置已有测试。
- 本轮对照现有测试未发现可确认的独立语句缺口；未做猜测性生产代码修改或重复测试堆叠。测试仍集中于 `parser/parser_test.go`。

## CI 重试

对基线 SHA `fcad6a533003497ddfea266085d5fae0a8743519` 的 Go CI Run #`50247879581` 与 Runner Diagnostic Run #`50247879611` 发起 failed-job 重试。最终状态以 Job steps 和实际输出为准；仅重试成功响应不代表测试执行成功。

## 后续

1. 获取可执行 Go 测试环境；GitHub Runner 若恢复，先执行 `go test ./...` 和分包 coverage。
2. 以 coverprofile 的未覆盖语句为唯一补测依据，避免重复静态审查代替测量。
3. Lexer / Parser 各自达到 100.0% 后才标记验收完成。
