# Increment 2826 — 后续字典 Forall Stop 外层 Loop 回归用例栈平衡（已被取代）

## 背景

用户反馈 `TestStopOnLaterNestedDictionaryForallEntryPreservesOuterLoopContinuation` 最终操作数栈深度为 2，预期为 1。

## 首次尝试与结果

首次分析认为循环体末尾压入的哨兵值未被消费，并在测试尾部追加 `pop`（提交 `ec2398fd9fb49e221a0a0229a3603b2351a3ddda`）。用户随后反馈相同测试仍然失败，证明该改动无效。

## 处置

- 不将首次尝试计为完成。
- 保留本记录作为失败修正的审计轨迹。
- 由 Increment 2827 重构回归测试：将 Loop 计数器移入独立 Dictionary，避免计数状态与 Stop 后保留的 Forall 操作数共用 OperandStack。
- 当前状态：已被 Increment 2827 取代；最终验收等待用户测试反馈。
