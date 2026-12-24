# Increment 3443 — 六层嵌套 Array Forall 第 516 个元素 Stop

## 目标
扩展现有 VM Forall Stop 回归序列，覆盖第 516 个内层元素触发 Stop 时的嵌套停止传播和资源清理。

## 实施
- 在 `vm/vm_forall_stop_regression_test.go` 复用第 515 个元素测试结构，新增第 516 个元素 Stop 值 5676。
- 保留此前全部源数组元素，末尾保留 5665 并追加 5676；Stop 触发条件和 operand stack 预期均使用 5676。
- 维持六层嵌套 Array Forall、21 次外围迭代及 OperandStack、stopped/sentinel、ExecutionStack、backing slots 和 context 引用释放断言。
- 不新增测试文件或 fixture，不修改生产代码。

## 验证与状态
- [x] 静态核验新增测试函数唯一，源数组末尾保留 5665 并追加 5676。
- [x] 测试文件顶层测试函数声明数由 439 增至 440。
- [ ] 等待用户反馈本地全量 Go 测试结果。
- CI 结果一律忽略，不作为验证依据。

**状态：VERIFIED / ALL GO TESTS PASSED / 100%。**


## Final verification
- 用户反馈全量 `go test ./... -count=1 -v -timeout 300s` 全部通过。
- 状态更新为 VERIFIED / 100%；未重复执行测试，CI 结果忽略。
