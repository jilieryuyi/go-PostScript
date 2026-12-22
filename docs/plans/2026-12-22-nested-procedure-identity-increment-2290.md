# Increment 2290 — 嵌套及空 Procedure Identity 隔离

## 目标
确认 Procedure 的 Identity 在空对象、嵌套对象及浅拷贝场景下保持独立和稳定，避免权限限制错误传播到父对象或兄弟对象。

## 实施
- 为两个独立空 Procedure 建立独立 Identity。
- 通过 Identity-backed Array view 收紧其中一个 Procedure 的权限。
- 验证父 Procedure 和兄弟 Procedure 的权限状态不受影响。
- 验证浅拷贝仍共享原嵌套 Procedure 的 Identity 和限制状态。
- 测试集中追加到 `object/object_test.go`，不新增测试文件。

## 状态
- [x] 测试已提交 main：`5cdc741deee634be54337b2a776a6732a52ad2a8`。
- [ ] 定向测试与全仓测试待本地执行；CI 结果忽略。
- 开发计划：`eaf49259ac9419642b926806f2ca114bfcb0a8f7`
- 状态记录：`5de41faa5152e590f99e984a1721c9a86c538ac0`
- 开发日志：`cc13ff2e75d33c6fd46be8af118667911581cbb6`
