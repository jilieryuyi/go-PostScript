# Increment 3419 — 六层嵌套 Array Forall 第 492 个元素 Stop

## 目标
验证六层嵌套 Array Forall 在第 492 个内层元素（5412）触发 Stop 时，外围 21 次迭代的状态与资源清理正确。

## 实施
- 复用 `vm/vm_forall_stop_regression_test.go` 中第 491 个元素用例的结构。
- 保留此前 491 个源元素并追加 5412；Stop 比较值和最终栈预期值均为 5412。
- 保留六层嵌套、21 次外围迭代及 OperandStack 顺序/长度、stopped/sentinel、ExecutionStack 清理、backing slots 清零和 context 引用释放断言。
- 不新增测试文件、fixture；不修改生产代码。

## 验收与状态
- [x] 复用既有 VM 回归测试文件。
- [x] 新增唯一的第 492 个元素测试声明。
- [ ] 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s` 结果。
- **状态：IMPLEMENTED / VALIDATION PENDING / 90%。**
- CI 结果忽略。
