# Increment 2382 — 共享 Flush 连续非法 Reader count 失败后的 Pushback 恢复

## 背景

Increment 2378/2379 已覆盖共享 ReadWrite Flush 在输入排空阶段遇到非法 Reader count 后的恢复，但原 fixture 只在首次 drain 失败，下一次 Flush 就成功。连续多次失败时，pushback 与 coalescing 授权是否一直保留、已发布数据是否保持单次消费，仍缺少直接回归。

## 实施

- 扩展既有 `sharedFlushInvalidCountStream`，通过可选 `repeatInvalidCount` 在第二、第三次底层 Read 调用连续返回非法 count；默认行为不变。
- 在既有 `object/object_test.go` 共享 Flush 测试组新增重复失败重试用例。
- 连续两次 Flush 均验证 invalid-count 错误及 cause、输出仅发布一次、pushback/coalescing 状态保留。
- 第三次 Flush 验证成功排空追加字节，底层读取历史为初始 `a` 加新增 `b`，即 `ab`，并清理 wrapper 状态、建立稳定 EOF。
- 未修改生产代码，未新增测试文件。

## 验证状态

- [x] 远程源码静态核对。
- [ ] 本地定向测试及全仓 Go 测试待执行。
- CI 结果不作为验收依据。

## 提交

- 测试：`2babb8ec35c3b2bcd6e1b75dfd2cead10c791486`
- 计划提交：f72000783a85d463439ec44eb85e080723d21c17
