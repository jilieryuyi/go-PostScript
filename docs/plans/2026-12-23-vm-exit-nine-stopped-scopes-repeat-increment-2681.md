# Increment 2681 — exit 穿越九层 stopped 作用域终止 repeat

## 范围

在 VM 现有 vm/vm_test.go 中扩展 exit 跨越嵌套 stopped 作用域的回归矩阵，覆盖最外层目标为 repeat、中间恰有九层 stopped 的路径。保持同模块测试集中，不新增测试文件。

## 实施

- 新增 TestExitCrossesNineNestedStoppedScopesToRepeat。
- 从八层 stopped 用例扩展一层 stopped，保持退出前操作数副作用可见，并验证 repeat 的后续迭代不执行。
- 验证九层 stopped 均未正常结束，stopped/repeat 过程体中 exit 后对象均被丢弃，repeat 后的外层程序继续执行。
- 验证操作数顺序、执行栈长度、执行栈 backing slots 清零及 context 执行栈引用恢复。
- 未修改生产代码，未新增测试文件或 fixture。

## 状态

- [x] 测试代码实现。
- [x] 静态核对嵌套链与断言。
- [ ] 用户定向/全量 Go 测试反馈。

完成度：约 85%（运行验证待反馈）。本地 Go 测试未执行；CI 结果忽略。

Test commit: b362e422891fb27e5d0f9ec2faf2eaddb5951e54。
