# Increment 3459 — 主 VM Forall/Stop 回归测试 fixture 合并

## 目标
减少 vm/vm_forall_stop_regression_test.go 中重复的六层嵌套 Forall/Stop 测试代码体量，同时保留每个 Stop 位置的独立测试入口与原始输入。

## 审计结论
- 文件中共有 442 个测试函数。
- 其中 284 个测试使用同一执行与断言结构，区别主要是 Stop 目标、源数组长度和少量历史数据点。
- 另 158 个不属于该重复结构的测试保持原样。

## 实施
- 将最长 510 项源数组提取为共享 fixture。
- 每个用例使用 sourceCount 截取前缀，并通过稀疏索引覆盖表恢复其原始源数组。
- 共 299 个覆盖项；每个测试最多 10 个覆盖项。
- 提取公共 helper；保留全部 284 个原有测试函数名称和独立执行入口。

## 验收
- 对 284 组原始数组逐项重建，全部与改动前一致。
- 保留每个目标值、21 次外围迭代和全部原有栈/执行资源断言。
- 文件从 3,923,019 bytes 缩减至 2,000,111 bytes（49.02%）。
- 未新增测试文件或修改生产代码。
- 本轮未运行 Go 测试，等待用户运行时反馈。

## 状态
**IMPLEMENTED / STATIC FIXTURE RECONSTRUCTION PASSED / VALIDATION PENDING / 90%.**
