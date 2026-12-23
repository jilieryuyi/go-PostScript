# Increment 2829 — stop inside nested string Forall preserves outer dictionary Forall

## 覆盖目标

Increment 2828 已覆盖“内层 Dictionary Forall Stop -> 外层 String Forall continuation”。本项补充反向组合，验证 String Forall 的停止和恢复不会破坏外层 Dictionary Forall 的下一 entry continuation。

## 回归测试

在现有 `vm/vm_test.go` 新增 `TestStopInsideNestedStringForallPreservesOuterDictionaryForallContinuation`：

- 外层 Dictionary Forall 遍历两个 key/value。
- 每轮执行内层 String Forall，字符串为 `AB`。
- 字节 A 正常完成，字节 B 触发 Stop。
- `stopped` 捕获后执行后续语句，并继续外层 Dictionary Forall 的下一 entry。
- 精确验证每轮外层 key/value、内层 A/B 字节、stopped true 和后续操作数。
- 验证 OperandStack 内容、ExecutionStack 为空、backing slots 清零及 context execution stack 恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 与开发计划；不新增测试文件。
- 不修改生产代码；忽略 CI。
- 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`，不自行重复执行。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `f9415cd21c1f2297507188d3b7e931164342f4a3` — test(vm): cover string forall stop preserving outer dictionary forall
- `9015a9a389fa71e7a2fcd046963f74a96fd57340` — docs: complete increment 2828 and plan reverse forall nesting
