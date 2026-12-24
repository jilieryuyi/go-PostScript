# Increment 3440 — 六层嵌套 Array Forall 第 513 个元素 Stop

## 目标
扩展现有 VM Forall Stop 回归序列，覆盖第 513 个内层元素触发 Stop 时的嵌套停止传播和资源清理。

## 实施
- 在 `vm/vm_forall_stop_regression_test.go` 复用第 512 个元素测试结构，新增第 513 个元素 Stop 值 5643。
- 保留此前全部源数组元素，末尾保留 5632 并追加 5643；Stop 触发条件和 operand stack 预期均使用 5643。
- 维持六层嵌套 Array Forall、21 次外围迭代及 OperandStack、stopped/sentinel、ExecutionStack、backing slots 和 context 引用释放断言。
- 不新增测试文件或 fixture，不修改生产代码。

## 验证与状态
- [x] 静态核验新增测试函数唯一，源数组末尾保留 5632 并追加 5643。
- [x] 测试文件顶层测试函数声明数由 436 增至 437。
- [ ] 等待用户反馈本地全量 Go 测试结果。
- CI 结果一律忽略，不作为验证依据。

**状态：IMPLEMENTED / STATIC CHECK PASSED / VALIDATION PENDING / 90%。**
