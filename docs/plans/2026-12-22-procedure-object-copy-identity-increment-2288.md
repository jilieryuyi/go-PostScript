# Increment 2288 — Procedure Object 浅拷贝后的 Identity 连续性

## 背景
Increment 2286–2287 已覆盖 Identity 状态初始化、别名间权限传播及后创建视图继承。Object 文档明确浅拷贝应保留 Identity token；本轮补齐对象复制前后通过不同 Object 引用创建 runtime view 的状态连续性。

## 变更
- 在既有 `object/object_test.go` 增加 `TestProcedureObjectCopiesPreserveIdentityAccessState`。
- 对 Procedure Object 做值拷贝，验证拷贝保留同一个 Identity 指针。
- 通过原对象创建 Array view 并收紧 ReadOnly，验证拷贝对象观察相同状态。
- 通过拷贝对象创建 view，验证继承 ReadOnly；再通过该 view 收紧为 ExecuteOnly，验证原对象观察到变化。
- 验证重新赋值拷贝对象的 Identity 字段不会替换原对象持有的 token。
- 未修改生产代码；测试集中在既有 object/object_test.go。

## 验收状态
- [x] 浅拷贝 Identity 指针连续性测试已提交 main。
- [x] ReadOnly 可读、ExecuteOnly 状态传播及 token 字段独立替换均有断言。
- [ ] 定向测试、object 包全量测试：待 Go 环境执行。
- [ ] 全仓 `go test ./... -count=1 -v -timeout 10s)：待执行；忽略 CI 结果。

## 提交
- 测试初次提交：`7972c6fdf34b18ba0bdb2547ea0b36933d1b6319`
- 修正断言：`0081ce811fcc149e91b41145781526f26a380c2b`
- 开发计划：`6b4220c91f3da2f53bb6a738a4d3b6d7498d6ef0`
- 状态记录：`243dba37c18bed26cad7f57de0aa062e35a0ffd0`
- 开发日志：`3df4c985cc21f3a4ed7596cf3b0fce3c8693ba7e`
