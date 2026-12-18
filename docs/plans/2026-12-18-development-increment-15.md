# 开发增量计划 2026-12-18-15

> 分支：`main`
> 基线：`a447086daba754eca40f9a0d0614241b8dba274a`
> 主题：`exit` / `stop` 在没有匹配控制作用域时的失败原子性。
> 测试布局：仅扩展既有 `vm/vm_test.go`。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P15-01 | 审查 exit / stop 的 marker 搜索和错误返回路径 | 已完成（静态审查） | 未找到 marker 时不修改 execution stack |
| P15-02 | 构造活动但不含 loop/repeat/stopped marker 的执行栈 | 已完成（用例设计） | active ExecutionStack 非 nil 且长度为 0 |
| P15-03 | 增加 exit/stop 无匹配作用域回归测试 | 计划中 | 两者返回错误，execution stack 仍为空 |
| P15-04 | 验证 stop 不消费既有 operand | 计划中 | 预置 operand 的深度、顺序、值保持不变 |
| P15-05 | gofmt、go test ./... | 待执行 | 取得真实 Go Runner 命令输出 |
| P15-06 | Lexer / Parser 各自语句覆盖率达到 100% | 未完成 | 分别生成 coverprofile 并由 go tool cover 验收 |
| P15-07 | Race / Fuzz / Vet | 待执行 | 取得真实命令结果 |
| P15-08 | 更新状态、日志并归档计划 | 待完成 | 完成与待执行项均如实记录 |

## 实施原则

- 本轮只补充无匹配作用域的负向回归，不改生产代码，除非测试揭示缺陷。
- 控制流测试集中在 `vm/vm_test.go`，不新增零散文件。
- CI 无执行步骤或日志时不得宣称测试通过，但不阻塞后续开发。
- Lexer/Parser 100% 覆盖率必须以真实 coverprofile 验收。
