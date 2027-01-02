# Increment 3424 — 六层嵌套 Array Forall 第 497 个元素 Stop

## 目标

在六层嵌套 Array Forall 场景中，将 Stop 触发点扩展到第 497 个内层元素（5467），继续验证 Stop 在多层执行栈中传播时的外围迭代结果与资源清理。

## 实施范围

- 仅扩展既有 `vm/vm_forall_stop_regression_test.go`，不新增测试文件。
- 从第 496 个元素 Stop 回归用例复制完整场景，保留 496 个既有源元素（包括 5456），追加 5467。
- 保持六层嵌套、21 次外围迭代和既有栈状态/清理断言。
- 不修改生产代码，不新增 fixture。

## 验收标准

- 新增测试函数声明唯一，Stop 比较目标与预期值均为 5467。
- 源数组末尾依次包含 5456、5467。
- OperandStack 顺序和长度、stopped/sentinel、ExecutionStack 清理、backing slots 清零及 context 引用释放均有断言。
- 由用户反馈全量 Go 测试结果后更新为 VERIFIED；不重复执行已反馈通过的测试，忽略 CI。

## 状态

**IMPLEMENTED / STATIC CHECK PASSED / VALIDATION PENDING / 90%。**
