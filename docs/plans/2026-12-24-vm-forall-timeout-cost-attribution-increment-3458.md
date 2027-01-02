# Increment 3458 — Forall 超时成本归因静态核查

## 本轮核查
检查 main 分支三个 VM 测试文件中 ExecutionStack backing-capacity 清理断言及执行上下文参数，并追踪相关构造函数定义。

## 已确认事实
- `vm/vm_forall_stop_regression_test.go` 的 442 个测试函数，每个都创建 `NewExecutionContext(256, 4, 4194304)`、`NewInterpreter(..., 1024)`，并扫描 `ExecutionStack.values[:cap(ExecutionStack.values)]` 验证整个 backing capacity 清理。
- `vm/vm_forall_stop_regression_continuation_test.go` 的 7 个测试采用相同参数和完整 backing-capacity 扫描。
- `vm/vm_test.go` 有 1,182 个测试函数，其中 357 处 capacity 扫描；共调用 `NewExecutionContext` 1,325 次，参数多样。
- `NewExecutionContext(operandLimit, dictionaryLimit, budget)` 的第三个参数明确是执行预算，不是内存分配大小或执行栈容量。该构造只创建 operand/dictionary stacks，并设置预算。
- `NewInterpreter(..., executionLimit)` 的第二个相关参数 1024 才是 ExecutionStack 的固定容量；`NewExecutionStack(limit)` 使用 `make([]object.Object, 0, limit)`。
- 因而这 449 个回归测试每次扫描的是 1024 个 backing slots，而不是 4,194,304 个 slots。累计约 459,776 个槽位检查，不能仅凭这一点认定它是超时主因。
- `ExecutionStack.Clear` 和这些测试的完整 backing-slot 断言涉及清理语义；当前没有证据支持缩短扫描或删除断言。

## 结论
当前证据不支持通过调整预算参数、缩小 executionLimit 或删减 backing-slot 断言来解决外部 150 秒超时。日志只显示可见 Lexer 测试通过，未提供具体失败测试或 Go timeout stack trace。外部执行器中断不等同于 Go 测试失败。

## 下一步
需要在可控终端分别测量：
- `go test ./... -count=1`（排除 verbose 输出成本）
- `go test ./vm -count=1 -json`（定位 VM 包中单个慢测试）
- 必要时对 VM 测试按名称/子集二分计时。

在没有运行时测量前，不做可能改变测试语义的性能改动。

## 状态
**STATIC COST ATTRIBUTION PASSED / RUNTIME PROFILING REQUIRED / VALIDATION PENDING / 90%。**
