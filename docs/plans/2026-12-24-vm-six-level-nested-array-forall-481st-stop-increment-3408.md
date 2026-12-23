# Increment 3408 — 六层嵌套 Array Forall 第 481 个元素 Stop

## 目标
继续扩展 VM 对深层嵌套 Array forall 中 stop 传播的边界回归覆盖，确认第 481 个内层元素触发停止时，外围 21 次迭代及执行资源清理保持正确。

## 实施
- 从既有第 480 个元素用例复制完整场景，追加第 481 个元素值 5291。
- 保留既有源数组全部 480 个元素（末尾为 5280），新增目标值 5291。
- 保留 OperandStack 完整顺序与长度、stopped/sentinel 状态、ExecutionStack 清理、backing slots 清零和 context 引用释放断言。
- 所有测试留在 vm/vm_forall_stop_regression_test.go，不创建新的测试文件或 fixture；不改生产代码。

## 验收与状态
- [x] 新测试函数声明唯一。
- [x] 静态核验 Stop 目标和预期值均为 5291。
- [x] 静态核验源数组末尾保留 5280 并追加 5291。
- [x] 测试文件共 405 个顶层测试函数声明。
- [ ] 等待用户提供全量 Go 测试反馈。
- **状态：IMPLEMENTED / STATIC CHECK PASSED / VALIDATION PENDING / 90%。**

## 工作约束
- 直接提交到 main。
- 同模块测试集中维护于既有测试文件。
- 忽略所有 CI 运行结果；不把 CI 状态计入验收。
