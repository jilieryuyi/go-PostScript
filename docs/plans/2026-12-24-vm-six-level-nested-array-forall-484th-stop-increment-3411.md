# Increment 3411 — 六层嵌套 Array Forall 第 484 个元素 Stop

## 目标
继续验证深层嵌套 Array forall 中 stop 的传播，覆盖第 484 个内层元素，同时确保 21 次外围迭代和执行资源清理正确。

## 实施
- 从第 483 个元素 Stop 用例扩展，追加第 484 个元素值 5324，保留此前全部 483 个源元素（包括 5313）。
- 保持六层嵌套结构、21 次外围迭代和既有 OperandStack、stopped/sentinel、ExecutionStack、backing slots、context 引用清理断言。
- 复用 vm/vm_forall_stop_regression_test.go，不新增测试文件、fixture 或生产代码修改。

## 验收与状态
- [x] 新测试函数声明唯一。
- [x] Stop 目标与预期值均为 5324。
- [x] 源数组尾部保留 5313 并追加 5324。
- [x] 测试文件共 408 个顶层测试函数声明。
- [ ] 等待用户全量 Go 测试反馈。
- **状态：IMPLEMENTED / STATIC CHECK PASSED / VALIDATION PENDING / 90%。**

CI 结果忽略；以用户提供的本地测试反馈为验收依据。
