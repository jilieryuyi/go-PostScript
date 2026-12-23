# Increment 3274 — 六层嵌套 Array forall 第 333 个元素 Stop

## 目标
继续扩展六层嵌套 Array forall 的 stop 位置回归矩阵，覆盖第 333 个内层元素，并确认 stop 不破坏外围 21 次迭代及执行资源清理。

## 实施
- 在既有 `vm/vm_forall_stop_regression_test.go` 中追加第 333 个元素（3663）触发 stop 的测试。
- 完整保留前 332 个源元素，在末尾追加目标值 3663。
- 校验 21 次外层迭代的完整操作数序列。
- 校验执行栈归零、backing slots 清零及 context 执行栈引用恢复。
- 不新增测试文件，不修改生产代码。

## 状态
- [x] 回归用例已提交到 main：`d864d925c6090392b7019f2b31dc6bafaead8dd0`。
- [x] 复用现有 VM forall stop 回归测试文件。
- [ ] 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`；不重复执行，不参考 CI。
- 完成度：约 80%（实现和静态结构检查完成，运行验证待反馈）。
