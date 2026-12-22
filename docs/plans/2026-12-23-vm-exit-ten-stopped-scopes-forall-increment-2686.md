# Increment 2686 — exit 穿越十层 stopped 作用域终止 forall

## 范围

扩展 VM exit 跨越嵌套 stopped 作用域的回归矩阵，覆盖 forall 目标与十层 stopped 嵌套路径。测试继续集中在 vm/vm_test.go。

## 实施

- 新增 TestExitCrossesTenNestedStoppedScopesToForall。
- 从九层 forall 用例增加一层 stopped 嵌套，验证 exit 穿越十层 stopped 后终止最外层 forall。
- 验证当前 forall 值与退出前副作用保留、后续 forall 元素跳过、退出后哨兵丢弃，以及 forall 后外层程序继续执行。
- 验证操作数顺序、执行栈清空、backing slots 清零及 context 执行栈引用恢复。
- 未修改生产代码，未新增测试文件或 fixture。

## 状态

- [x] 测试代码实现。
- [x] 静态核对十层嵌套链及断言。
- [ ] 用户定向/全量 Go 测试反馈。

完成度：约 85%（运行验证待反馈）。本地 Go 测试未执行；CI 结果忽略。

Test commit: fabb20eefc396360a6be17385427f8e23170b351。
