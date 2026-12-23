# Increment 2830 — stop inside nested string Forall preserves outer array Forall

## 覆盖目标

Increment 2829 验证内层 String Forall Stop 后外层 Dictionary Forall continuation 得以保留。本项扩展到外层 Array Forall，覆盖数组迭代 continuation 与字符串字节迭代 continuation 的组合。

## 回归测试

在现有 `vm/vm_test.go` 新增 `TestStopInsideNestedStringForallPreservesOuterArrayForallContinuation`：

- 外层 Array Forall 遍历整数 `11`、`22`。
- 每轮执行内层 String Forall，字符串为 `AB`。
- 字节 A 正常完成，字节 B 触发 Stop。
- `stopped` 捕获后执行后续语句，外层 Array Forall 继续处理第二个数组元素。
- 精确断言两轮数组元素、A/B 字节、stopped true 及后续操作数。
- 验证 OperandStack 内容、ExecutionStack 为空、backing slots 清零及 context execution stack 恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 与开发计划；不新增测试文件。
- 不修改生产代码；忽略 CI。
- 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`，不自行重复执行。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `37f0ef92267ee753de223c6f8753ab50c78ef8e8` — test(vm): cover string forall stop preserving outer array forall
- `fec6077d7d72cff4312e325005c34a604c5d36dc` — docs: complete increment 2829 and plan array string forall nesting
