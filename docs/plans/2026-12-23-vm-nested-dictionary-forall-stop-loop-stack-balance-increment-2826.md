# Increment 2826 — 修正后续字典 Forall Stop 外层 Loop 回归用例的栈平衡

## 背景

用户反馈全量 Go 测试中 `TestStopOnLaterNestedDictionaryForallEntryPreservesOuterLoopContinuation` 失败：最终操作数栈深度为 2，预期为 1。

## 分析

Stop 中断最近的 stopped 执行作用域并返回 true，不会自动回滚操作数栈。该测试显式清理字典 Forall 已产生的两个 key/value 和 stopped 结果；但外层 Loop 继续执行时，上一轮条件判断之后追加的哨兵整数仍在操作数栈上。下一轮固定次数的清理不能移除该哨兵，导致它与循环计数器发生后续运算，最终多留一个操作数。

## 修正

在该测试循环体末尾追加一个 `pop`，使非退出路径上刚压入的哨兵值立即被消费。若条件成立，`exit` 会在执行该 `pop` 前移除 Loop 标记及循环体剩余对象，保持正常退出行为。

## 范围与验收

- 仅修改既有 `vm/vm_test.go`；不新增测试文件。
- 不修改生产代码，不调整 CI。
- 等待用户提供定向及全量 Go 测试结果；CI 结果忽略。
- 当前状态：代码修正完成，运行验证待反馈（约 90%）。

## 提交

- `ec2398fd9fb49e221a0a0229a3603b2351a3ddda` — test(vm): balance outer loop stop regression stack
- `6acc36ceda912c45de14635ee050f11d0994ff47` — docs: track nested dictionary forall stop stack fix
