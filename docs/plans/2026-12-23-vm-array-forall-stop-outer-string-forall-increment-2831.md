# Increment 2831 — stop inside nested array Forall preserves outer string Forall

## 覆盖目标

Increment 2830 验证内层 String Forall Stop 后外层 Array Forall continuation 得以保留。本项覆盖反向嵌套，验证内层 Array Forall Stop 不破坏外层 String Forall continuation。

## 回归测试

在现有 `vm/vm_test.go` 新增 `TestStopInsideNestedArrayForallPreservesOuterStringForallContinuation`：

- 外层 String Forall 遍历字符串 `XY`。
- 每轮执行内层 Array Forall，数组为整数 `11`、`22`。
- 第二个数组元素 `22` 触发 Stop。
- `stopped` 捕获后执行后续语句，外层 String Forall 必须继续处理字节 `Y`。
- 精确断言两轮外层字节、内层数组元素、stopped true 和后续操作数。
- 验证 OperandStack 内容、ExecutionStack 为空、backing slots 清零及 context execution stack 恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 与开发计划；不新增测试文件。
- 不修改生产代码；忽略 CI。
- 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`，不自行重复执行。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `35eca04123bfdfa21de0307b877e3bcdaa170837` — test(vm): cover array forall stop preserving outer string forall
- `c19dacaf95d6783f8aac117ad894473f243562a3` — docs: complete increment 2830 and plan reverse array string forall nesting
