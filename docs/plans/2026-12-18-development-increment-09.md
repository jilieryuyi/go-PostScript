# 开发增量计划 2026-12-18-09

> 分支：`main`
> 基线：`bb430c801b3ef466bfe9267c5a9afb01a5e7668b`
> 代码提交：`420d92ebd4339f4de7b684c3003bac2c6f48695e`
> 目标：验证 `stopped` 过程体出现未定义名称等执行错误时，解释器执行栈清理、上下文引用恢复和实例可复用性。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P9-01 | 审查 Interpreter.Execute 的 defer 清理和 context.ExecutionStack 恢复 | 已完成 | 正常返回与错误返回均执行清理/恢复 |
| P9-02 | 增加 stopped 过程体错误退出测试 | 已编写，待执行 | 错误可识别为 ErrUndefinedName |
| P9-03 | 验证执行栈 marker/待执行对象全部清理 | 已编写，待执行 | Execute 返回后 interpreter execution stack 长度为 0 |
| P9-04 | 验证 context 恢复调用前的 execution stack 指针 | 已编写，待执行 | context.ExecutionStack 与原引用相同 |
| P9-05 | 验证错误后同一 Interpreter 可再次执行 | 已编写，待执行 | 第二次执行成功且结果正确 |
| P9-06 | Go CI Run #1581 检查 | 已触发，初查 queued | 获取 job steps；无 steps 时如实标注 |
| P9-07 | Runner Diagnostic #1195 | 已触发，初查 queued | 记录 runner 状态 |
| P9-08 | gofmt、go test ./...、Lexer/Parser coverprofile | 未完成 | 取得真实执行输出 |
| P9-09 | Lexer、Parser 各自 100% 覆盖率 | 未完成 | go tool cover -func 实测 100.0% |
| P9-10 | Race/Fuzz/Vet | 未开始 | 实际执行并归档 |

## 本轮实现

- 在既有 `vm/vm_test.go` 新增 `TestStoppedExecutionErrorClearsScopeAndRestoresPreviousExecutionStack`。
- stopped 过程体先产生一个 operand side effect，再执行未定义名称；断言错误为 `ErrUndefinedName`。
- 断言错误返回后 interpreter execution stack 已清空、context 恢复调用前的 execution stack 指针、此前 operand side effect 保留。
- 随后复用同一 Interpreter 执行第二个程序，验证实例可以继续工作。
- 未新增测试文件，未改生产代码。提交：`420d92ebd4339f4de7b684c3003bac2c6f48695e`。

## CI 事实

- Go CI Run `50278908683` Job `155079861638` 初查 queued，steps=null。
- Runner Diagnostic Run `50278908678` Job `155079860597` 初查 queued，steps=null。
- 测试状态为已编写、待执行；Lexer/Parser 覆盖率未测量，100% 目标未验收。

## 后续

1. 复查本轮 CI job；CI runner 启动失败不阻塞开发。
2. 继续检查解释器错误退出后的可复用性、嵌套 stopped/loop marker 清理边界。
3. 尽快获得真实 Go 测试执行输出及 Lexer/Parser coverprofile；按真实缺口推进 100%。
