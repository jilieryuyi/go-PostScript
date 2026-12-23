# Increment 2835 — stop inside nested Dictionary Forall preserves outer String Forall

## 覆盖目标

Increment 2834 验证内层 Dictionary Forall Stop 后外层 Array Forall continuation 得以保留。本项覆盖 String/Dictionary 组合，确认内层字典 Stop 不会丢失外层 String Forall continuation。

## 回归测试

在现有 `vm/vm_test.go` 新增 `TestStopInsideNestedDictionaryForallPreservesOuterStringForallContinuation`：

- 外层 String Forall 遍历字节 `X`、`Y`。
- 每轮执行内层 Dictionary Forall，遍历两个 key/value entry。
- 第二个 entry 的 value `82` 触发 Stop。
- `stopped` 捕获后执行后续语句，外层 String Forall 必须继续处理字节 `Y`。
- 精确断言外层字节、内层 key/value、stopped true 和后续操作数。
- 验证 OperandStack 内容、ExecutionStack 为空、backing slots 清零及 context execution stack 恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 与开发计划；不新增测试文件。
- 不修改生产代码；忽略 CI。
- 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`，不自行重复执行。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `6870d609be2bcd93fc59811deef9b643fb81d2db` — test(vm): cover dictionary forall stop preserving outer string forall
- `a36fe1291e60d44b4e432d6bed0317c242b9f08f` — docs: complete increment 2834 and plan string dictionary forall nesting
