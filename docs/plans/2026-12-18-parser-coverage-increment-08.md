# Parser SyntaxError 诊断传播增量计划 2026-12-18-08

> 分支：`main`
> 基线 HEAD：`544147a2e281a2e41abb10bb88f19e35963e802d`
> 目标：逐项核对 Parser 所有 SyntaxError 构造点与错误传播、源位置及回滚测试。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P8-01 | 核对 main HEAD 和最新 Actions Job | 已完成 | 记录 SHA / Run / steps |
| P8-02 | 枚举 parser.go 全部 SyntaxError 构造点 | 已完成 | 每个构造路径纳入审查 |
| P8-03 | 核对顶层 EOF / 尾随 Token / nil parser 错误 | 已完成（静态） | 消息、位置、错误类型 |
| P8-04 | 核对 Atom payload / 非法 Token / unknown Kind | 已完成（静态） | 位置与错误消息 |
| P8-05 | 核对 composite / dictionary 结构错误 | 已完成（静态） | 起始、EOF、mismatched closer 位置 |
| P8-06 | 核对 BOS 递归物化错误位置传播 | 已完成（静态） | 深度、引用、payload 错误均保留根 Token 位置 |
| P8-07 | 核对嵌套错误传播与 cursor rollback | 已完成（静态） | 子错误不被覆盖，外层回滚 |
| P8-08 | 对照既有测试并避免重复测试 | 已完成 | 无可确认独立缺口才不新增用例 |
| P8-09 | 真实 Go 测试与 coverprofile | 未完成（Runner 未启动） | 获取实际测试输出和 profile |
| P8-10 | 根据 profile 补测并验收 100% | 未完成 | Lexer / Parser 分别实测 100.0% |
| P8-11 | 归档计划、状态和日志 | 待提交 | 文档一致 |

## 审查结果

- 已枚举 `parser.go` 中全部 `&SyntaxError{}` 构造点，包含 public Parse、内部 parse / parseObject、composite / dictionary、BOS 递归物化路径。
- 顶层 EOF 缺失、EOF 后多余 Token、nil parser、非法 Token、未知 Kind 和 Atom payload 错误均有既有测试。
- composite / dictionary 的错误路径包含未闭合 EOF、错误闭合符、错误 opener / 参数、最大深度及错误回滚测试。
- BOS 递归物化通过统一错误构造闭包保留源 Token 起始位置；引用边界、非法 payload、深度边界等已有专项测试。
- 子解析器返回的错误在 composite / dictionary 中原样向上传播，defer 回滚 cursor 和恢复 depth；已有嵌套失败回滚测试。
- 现有测试已覆盖本轮审查矩阵，没有发现可确认的独立缺口；未修改生产代码，未新增重复测试。
- 最新主 CI 和备用 Runner 均失败且没有执行步骤；未运行 Go 测试，未生成 coverage profile。覆盖率未测量，100% 未验收。

## 后续

1. 继续审查 Lexer 与 Parser 的语句覆盖候选路径，避免重复静态审计。
2. 尽可能恢复实际 Go 执行环境；Runner 恢复后优先运行完整测试、分包 coverprofile 和 race/vet。
3. 以真实 coverprofile 的未覆盖语句驱动下一批测试。
