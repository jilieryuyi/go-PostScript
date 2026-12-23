# Increment 2833 — stop inside nested array Forall preserves outer dictionary Forall

## 覆盖目标

Increment 2832 验证内层 Array Forall Stop 后外层 Array Forall continuation 得以保留。本项扩展到 Dictionary/Array 嵌套，确认内层数组 Stop 不会丢失外层 Dictionary Forall continuation。

## 回归测试

在现有 `vm/vm_test.go` 新增 `TestStopInsideNestedArrayForallPreservesOuterDictionaryForallContinuation`：

- 外层 Dictionary Forall 遍历两个 entry。
- 每轮执行内层 Array Forall，遍历整数 `1`、`2`。
- 内层第二个元素 `2` 触发 Stop。
- `stopped` 捕获后执行后续语句，外层 Dictionary Forall 必须继续处理第二个 entry。
- 精确断言两轮外层 key/value、内层元素、stopped true 和后续操作数。
- 验证 OperandStack 内容、ExecutionStack 为空、backing slots 清零及 context execution stack 恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 与开发计划；不新增测试文件。
- 不修改生产代码；忽略 CI。
- 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`，不自行重复执行。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `26d65fc987a9d4b901c3f8257e791d6787be5722` — test(vm): cover array forall stop preserving outer dictionary forall
- `53a0313d648881693b11d6d0ef82c35d141216c0` — docs: complete increment 2832 and plan dictionary array forall nesting
