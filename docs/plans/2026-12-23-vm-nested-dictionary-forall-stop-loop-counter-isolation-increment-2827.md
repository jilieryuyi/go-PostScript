# Increment 2827 — 隔离后续字典 Forall Stop 外层 Loop 回归用例的计数状态

## 背景

用户反馈 `TestStopOnLaterNestedDictionaryForallEntryPreservesOuterLoopContinuation` 仍然失败，操作数栈深度为 2，预期为 1。Increment 2826 在循环体末尾追加 `pop` 的尝试已被证明无效。

## 重构

- 将外层 Loop 的迭代计数从 OperandStack 迁移到独立 Dictionary。
- 每轮先清理被 Stop 中断的字典 Forall 留下的两组 key/value 以及 `stopped` 的布尔结果。
- 使用 `get`/`add`/`put` 更新 Dictionary 计数；计数达到 2 后执行 `exit`。
- 删除旧方案中作为 Loop 计数器的初始整数操作数。
- Loop 结束后读取 Dictionary 计数，并继续断言 OperandStack 恰好只包含整数 2。这样既验证 Loop 继续执行两轮，也避免控制计数值干扰 Stop/Forall 的栈效应检查。

## 范围与验收

- 仅修改现有 `vm/vm_test.go` 中的目标测试；不新增测试文件。
- 不修改生产代码，不调整 CI。
- 本轮未执行测试；等待用户提供定向及全量 `go test ./... -count=1 -v -timeout 300s` 结果。
- 当前状态：测试重构及静态栈效应审查完成，运行验证待反馈（约 90%）。

## 提交

- `3b24d926bce97b28a66888399d1274cf9b855ee5` — test(vm): isolate nested forall loop counter from operand stack
- `9e7c9217d194fe4e9b3b1b9d671b11b9b316b4dc` — test(vm): remove obsolete loop operand from regression
- `40dd5bfa9c81b95abace37c74c0be5be0557a2d9` — test(vm): clarify nested forall loop cleanup
- `b26b5c739a7b6700fd47143da332692f1be38e06` — docs: track isolated nested forall loop regression
- `56c1d64e4ec4df8984cfca713f8386e659ab30dd` — docs: mark failed loop stack fix superseded
