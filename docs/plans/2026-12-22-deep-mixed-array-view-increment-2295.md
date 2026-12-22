# Increment 2295 — 深层混合 Array view 权限域隔离

## 目标
深入验证 Identity-backed 与 standalone Array view 在三层嵌套、共享 backing storage 时，权限传播范围仍然互相隔离。

## 实施
- 构造 Identity-backed root、child、grandchild。
- 在相同 backing storage 上构造 standalone root、child、grandchild。
- 从 standalone 中间层收紧权限，验证其状态仅属于该 view。
- 通过 standalone 后代写入，验证 Identity-backed alias 仍能观察共享存储变化。
- 从 Identity 深层 view 收紧至 NoAccess，验证所有 Identity aliases 同步收紧，而 standalone 各层状态不变。
- 验证被拒绝的写操作不改变 backing storage。
- 测试集中追加到 `object/object_test.go`。

## 状态
- [x] 测试已提交 main：`98a95552552bf4acfee2d2e4c7fb1b4ba2359d57`。
- [ ] 定向及全仓 Go 测试待本地执行；CI 结果忽略。
- 开发计划：`bb39072d8b278e883783bc1f812f88a034af9f1d`
- 状态记录：`214f3c4dde4a9cd4ea361ac63c9979e96a5d6fee`
- 开发日志：`19de74f61b47207dfd66cb9c71c4cfa23a84500d`
