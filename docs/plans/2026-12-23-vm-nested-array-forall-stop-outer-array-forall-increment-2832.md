# Increment 2832 — stop inside nested array Forall preserves outer array Forall

## 覆盖目标

在 Array/String 交叉嵌套覆盖后，补充同类型 Array Forall 的嵌套恢复场景，确认内层 Stop 不会丢失外层 Array Forall continuation。

## 回归测试

在现有 `vm/vm_test.go` 新增 `TestStopInsideNestedArrayForallPreservesOuterArrayForallContinuation`：

- 外层 Array Forall 遍历整数 `11`、`22`。
- 每轮执行内层 Array Forall，遍历 `1`、`2`。
- 内层第二个元素 `2` 触发 Stop。
- `stopped` 捕获后执行后续语句，外层 Array Forall 继续处理第二个外层元素。
- 精确断言两轮外层元素、内层元素、stopped true 和后续操作数。
- 验证 OperandStack 内容、ExecutionStack 为空、backing slots 清零及 context execution stack 恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 与开发计划；不新增测试文件。
- 不修改生产代码；忽略 CI。
- 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`，不自行重复执行。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `30141b64f96b1ca1fded6b0911c1140d43dca287` — test(vm): cover nested array forall stop preserving outer array forall
- `6a355cccdab19203a041aa1b61d7f2e03c161617` — docs: complete increment 2831 and plan nested array forall stop
