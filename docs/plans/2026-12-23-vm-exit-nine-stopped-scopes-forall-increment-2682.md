# Increment 2682 — exit 穿越九层 stopped 作用域终止 forall

## 范围

在 VM 现有 vm/vm_test.go 中扩展 exit 跨越嵌套 stopped 作用域的回归矩阵，覆盖最外层目标为 forall、中间恰有九层 stopped 的路径。保持同模块测试集中，不新增测试文件。

## 实施

- 新增 TestExitCrossesNineNestedStoppedScopesToForall。
- 从八层 forall 用例扩展一层 stopped，验证 exit 穿越九层 stopped 后终止最外层 forall。
- 验证当前 forall 元素与 exit 前副作用保留，后续 forall 元素跳过；各层 stopped 与 forall 过程体中 exit 后的哨兵均被丢弃。
- 验证 forall 后的外层程序继续执行、操作数顺序正确、执行栈清空、backing slots 清零及 context 执行栈引用恢复。
- 未修改生产代码，未新增测试文件或 fixture。

## 状态

- [x] 测试代码实现。
- [x] 静态核对九层嵌套链及断言。
- [ ] 用户定向/全量 Go 测试反馈。

完成度：约 85%（运行验证待反馈）。本地 Go 测试未执行；CI 结果忽略。

Test commit: 8ec00e5d1112f8c6b38d5b218218fcbb7f472bd0。
