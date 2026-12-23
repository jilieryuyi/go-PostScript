# Increment 2834 — stop inside nested Dictionary Forall preserves outer Array Forall

## 覆盖目标

Increment 2833 验证内层 Array Forall Stop 后外层 Dictionary Forall continuation 得以保留。本项覆盖反向组合，确认内层 Dictionary Forall Stop 不会丢失外层 Array Forall continuation。

## 回归测试

在现有 `vm/vm_test.go` 新增 `TestStopInsideNestedDictionaryForallPreservesOuterArrayForallContinuation`：

- 外层 Array Forall 遍历整数 `11`、`22`。
- 每轮执行内层 Dictionary Forall，遍历两个 key/value entry。
- 第二个 entry 的 value `82` 触发 Stop。
- `stopped` 捕获后执行后续语句，外层 Array Forall 必须继续处理第二个元素。
- 精确断言外层元素、内层 key/value、stopped true 和后续操作数。
- 验证 OperandStack 内容、ExecutionStack 为空、backing slots 清零及 context execution stack 恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 与开发计划；不新增测试文件。
- 不修改生产代码；忽略 CI。
- 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`，不自行重复执行。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `6be972d7f95ec083259a4a52a1b67f89b2763a86` — test(vm): cover dictionary forall stop preserving outer array forall
- `f6d8b5d74116c764174814ff7504012c2c0ef64e` — docs: complete increment 2833 and plan reverse forall nesting
