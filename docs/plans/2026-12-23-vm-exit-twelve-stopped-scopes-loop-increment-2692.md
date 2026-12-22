# Increment 2692 — exit 穿越十二层 stopped 作用域终止 loop

## 范围

继续扩展 VM exit 跨越嵌套 stopped 作用域的回归矩阵，覆盖 loop 目标与十二层 stopped 嵌套路径。测试继续集中在 vm/vm_test.go。

## 实施

- 新增 TestExitCrossesTwelveNestedStoppedScopesToLoop。
- 从十一层 loop 用例增加一层 stopped 嵌套，验证 exit 穿越十二层 stopped 后命中最外层 loop。
- 验证十二层 stopped 均不正常完成、退出前副作用保留、退出后哨兵丢弃，以及 loop 后外层程序继续执行。
- 验证操作数顺序、执行栈清空、backing slots 清零及 context 执行栈引用恢复。
- 未修改生产代码，未新增测试文件或 fixture。

## 状态

- [x] 测试代码实现。
- [x] 静态核对十二层嵌套链及断言。
- [ ] 用户定向/全量 Go 测试反馈。

完成度：约 85%（运行验证待反馈）。本地 Go 测试未执行；CI 结果忽略。

Test commit: d06a44e9cc19524b8079c741a5568185943ce5ae。
