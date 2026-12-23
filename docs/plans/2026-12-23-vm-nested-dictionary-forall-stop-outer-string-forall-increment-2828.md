# Increment 2828 — stop on a later nested dictionary Forall entry preserves outer string Forall

## 背景与覆盖缺口

已覆盖内层 Dictionary Forall 的 Stop 对外层 Array Forall、Dictionary Forall、Repeat、For、Loop continuation 的影响。String Forall 同样通过 Forall marker 迭代，但其每个元素是字符串字节整数；需要独立验证中断恢复后字符串快照和 continuation 不丢失。

## 测试

在现有 `vm/vm_test.go` 增加 `TestStopOnLaterNestedDictionaryForallEntryPreservesOuterStringForallContinuation`：

- 外层 String Forall 输入 `AB`。
- 内层 Dictionary Forall 首个 entry 正常完成，第二个 entry 触发 Stop。
- `stopped` 捕获后，外层 String Forall 继续处理下一字节。
- 精确断言字节值 `'A'`、`'B'`、两组字典 key/value、stopped true 及循环体后续值。
- 检查 OperandStack 深度和内容、ExecutionStack 为空、backing slots 已清零、context execution stack 已恢复。

## 范围与验收

- 只修改现有 `vm/vm_test.go` 和开发计划；不新增测试文件。
- 不修改生产代码，不调整 CI；忽略 CI 结果。
- 本轮不自行执行测试，等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`。
- 状态：测试实现与静态检查完成，运行验证待反馈（约 90%）。

## 提交

- `8a25e0d3f143c56b7c1e476e1d122147c8351b0d` — test(vm): cover stop preserving outer string forall continuation
- `b9dea0b3ac2d0c9ebd6e551424de129806c44bc8` — docs: complete nested forall loop coverage and plan string forall
- `1e32359f29db72a16fbab1b72d3c9f61fba57ad4` — docs: mark increment 2827 fully verified
