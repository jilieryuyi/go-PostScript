# Increment 2291 — Array/Procedure 混合嵌套权限隔离

## 目标
验证混合嵌套对象中 Array 自身访问状态与 Procedure Identity 访问状态互不污染，并确保受限写入失败时不破坏 backing storage。

## 实施
- 在 Procedure Children 中放置 Array 与嵌套 Procedure。
- 将嵌套 Procedure 收紧至 NoAccess，检查父 Procedure 与同级 Array 状态保持不变。
- 将同级 Array 收紧至 ReadOnly，检查父/子 Procedure Identity 不受影响。
- 通过共享 backing storage 的 sibling view 检查失败 Put 不改变原始值。
- 测试追加到既有 `object/object_test.go`，不新增测试文件。

## 状态
- [x] 测试已提交 main：`eda7ce2a8662a6392d7eff0aa9a075436208ee63`。
- [ ] 定向与全仓 Go 测试待本地执行；CI 结果忽略。
- 开发计划：`9b54570760a4ae21a8ced38471adbd4c179bbddd`
- 状态记录：`7c72637b59ebcf694d79467743948da1024483bf`
- 开发日志：`7728e220a8c00fb7eb8184f5c28fef212ebc06b0`
