# Increment 2293 — Procedure 子对象替换与批量写入原子性

## 目标
验证替换 Procedure 子对象时 Identity token 的生命周期边界，并验证批量写入失败不会产生部分修改。

## 实施
- 创建带 NoAccess Identity 的旧子 Procedure，并保留其 Identity-backed view。
- 通过父 Procedure view 替换子对象槽位。
- 验证旧对象及旧 view 仍保持原权限，新对象保留自己的 Identity 和独立访问状态。
- 对父 Procedure 执行越界 PutRange，比较操作前后的所有 backing slots，确认失败原子性。
- 测试追加到既有 `object/object_test.go`，不新增测试文件。

## 状态
- [x] 测试已提交 main：`da83e7ba18aa82c342c3ceb9e340af7ecf197fc3`。
- [ ] 定向及全仓 Go 测试待本地执行；CI 结果忽略。
- 开发计划：`d8ccd6ca1798f2ee6de2c8f8c58745b307c34048`
- 状态记录：`ff180fc7e1acdfa41e22d45824fc6e5229cf0aa3`
- 开发日志：`4e0124a4c701d15c1b96078b60aac27221460ee9`
