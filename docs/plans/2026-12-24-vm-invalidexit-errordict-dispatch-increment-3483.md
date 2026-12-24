# VM invalidexit errordict dispatch regression (Increment 3483)

日期：2026-12-24  
分支：main

## 背景

Increment 3482 已将 loop 外 `exit` 与 stopped 外 `stop` 分类为 `invalidexit`，但尚缺少通过 `ExecuteWithOptions(DispatchErrorHandlers: true)` 验证该分类实际进入 `systemdict /errordict` handler 的端到端回归。

## 实施记录

- [x] 审查既有 errordict handler dispatch 测试模式，沿用 `vm/vm_test.go`，不新增测试文件。
- [x] 增加表驱动用例，分别执行 loop 外 `exit` 与 stopped 外 `stop`。
- [x] 为 `invalidexit` 安装可观测 handler，验证失败操作符被恢复到 operand stack、handler 结果入栈。
- [x] 验证两种错误均完成 handler dispatch，且 ExecutionStack 无残留执行帧。
- [x] 静态复核提交 diff：两个子用例均配置 invalidexit handler，并检查恢复对象、handler 结果和 ExecutionStack 清理。
- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；不自行重复执行测试，忽略 CI。

## 验收标准

1. loop 外 `exit` 与 stopped 外 `stop` 均通过 `invalidexit` handler dispatch。
2. handler 执行结果与对应失败操作符均保留在 operand stack，顺序正确。
3. handler 完成后 ExecutionStack 为空。
4. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。**
