# Increment 2292 — 深层 Array/Procedure/Array 嵌套隔离与失败原子性

## 目标
覆盖多层 Array 与 Procedure 交错嵌套，验证权限只在同一 Procedure Identity 及其派生 view 内传播，失败访问不破坏 backing storage。

## 实施
- 构造 Procedure → Array → Procedure → Array 多层对象关系。
- 对内层 Procedure 的 Identity-backed view 设置 NoAccess。
- 检查内层别名/派生 Slice 同步受限，外层 Procedure、Array 和叶级 Array 保持独立。
- 验证 NoAccess 下 Get、Put 失败且不能放宽权限。
- 通过共享叶级 backing storage 的独立 view 验证失败操作不修改数据。
- 测试追加到既有 `object/object_test.go`，不新增测试文件。

## 状态
- [x] 测试已提交 main：`3bafe022088b7df1d473f276e07564c61eaf40f1`。
- [ ] 定向及全仓 Go 测试待本地执行；忽略 CI 结果。
- 开发计划：`e79fd29c94fb2fa02b81e97c614b6d3fb671a545`
- 状态记录：`988aefdda2f78b02e91022e2c138762219ef1b9f`
- 开发日志：`7caa8e678364e4a3ff5c1777ec0dc837cebd19eb`
