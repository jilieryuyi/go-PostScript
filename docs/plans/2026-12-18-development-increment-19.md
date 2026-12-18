# 开发增量计划 2026-12-18-19

> 分支：`main`
> 基线：`b263b47dabebff72bbb5f9087beea303b205b928`
> 主题：控制作用域调度容量边界与 stopped 结果压栈失败原子性。
> 测试布局：仅扩展 `vm/vm_test.go`。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P19-01 | 审查 repeat/loop/stopped 的容量预检与 stopped marker 完成路径 | 已完成（静态审查） | 确认 scope 需要 procedure children + marker 的容量 |
| P19-02 | 覆盖 loop scope 容量恰好满足与差一格 | 计划中 | 恰好容量成功；不足时返回 ErrStackOverflow 且 procedure 操作数不被消费 |
| P19-03 | 覆盖 repeat 与 stopped scope 容量恰好满足 | 计划中 | 两种控制结构在精确容量下完成且结果正确 |
| P19-04 | 覆盖 stopped 正常结束时 OperandStack 已满 | 计划中 | 返回 ErrStackOverflow，不残留 marker，已完成副作用保留 |
| P19-05 | 覆盖 stop 在 OperandStack 已满时失败原子性 | 计划中 | stopped marker 和待执行对象不被移除 |
| P19-06 | gofmt、go test ./... | 待执行 | 取得真实 Go Runner 命令输出 |
| P19-07 | Lexer / Parser 独立 coverprofile 与各自 100% | 未完成 | 分别生成 coverprofile 并由 go tool cover 验收 |
| P19-08 | Race / Fuzz / Vet | 待执行 | 取得真实命令结果 |
| P19-09 | 更新状态、日志并归档计划 | 待完成 | 完成与待执行项如实记录 |

## 实施原则

- 所有新增测试集中在既有 `vm/vm_test.go`，不新增测试文件。
- 重点检查容量边界与失败原子性，不调整生产代码，除非测试暴露确定缺陷。
- CI 无实际执行步骤/日志时，照实记录，继续推进开发。
