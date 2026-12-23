# Increment 3271 — 六层嵌套 Array forall 第 330 个元素 Stop

## 目标
扩展六层嵌套 Array forall 的 stop 位置回归矩阵，覆盖第 330 个内层元素，同时确保 stop 不破坏外围 21 次迭代及执行资源清理。

## 实施
- 在既有 `vm/vm_forall_stop_regression_test.go` 中追加第 330 个元素（3630）触发 stop 的测试。
- 保留既有源值序列并追加目标元素，使用六层嵌套结构。
- 校验 21 次外层迭代的完整操作数序列。
- 校验执行栈归零、backing slots 清零及 context 执行栈引用恢复。
- 不新增测试文件，不修改生产代码。

## 状态
- [x] 回归用例已提交到 main：`c2f2cf8444e34afd3452b3859fa9b9d5f57fff72`。
- [x] 开发计划总表已更新。
- [x] 用户反馈全量 `go test ./... -count=1 -v -timeout 300s` 已全部通过；未重复执行。
- CI 结果一律忽略。
- 完成度：100%（用户确认全量测试通过）。
