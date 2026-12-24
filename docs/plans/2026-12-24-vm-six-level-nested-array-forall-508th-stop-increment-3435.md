# Increment 3435 — 六层嵌套 Array Forall 第 508 个元素 Stop

## 目标
扩展现有 VM Forall Stop 回归序列，覆盖第 508 个内层元素触发 Stop 时的嵌套停止传播及资源清理。

## 实施
- 在 `vm/vm_forall_stop_regression_test.go` 复用第 507 个元素测试结构，新增第 508 个元素 Stop 值 5588。
- 保留此前 507 个源元素，末尾继续保留 5577 并追加 5588；Stop 触发条件和 operand stack 预期均使用 5588。
- 维持六层嵌套 Array Forall、21 次外围迭代及 OperandStack、stopped/sentinel、ExecutionStack、backing slots 和 context 引用释放断言。
- 不新增测试文件或 fixture，不修改生产代码。

## 验证与状态
- [x] 静态核验新增测试函数唯一，源数组末尾保留 5577 并追加 5588。
- [x] 测试文件顶层测试函数声明数由 431 增至 432。
- [ ] 等待用户反馈本地全量 Go 测试结果。
- 忽略 CI 结果，不作为验证依据。

**状态：IMPLEMENTED / STATIC CHECK PASSED / VALIDATION PENDING / 90%。**
