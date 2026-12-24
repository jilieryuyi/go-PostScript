# Increment 3494 — index/roll 非整数操作数 typecheck 分类

## 目标
使 PostScript 栈操作符 `index` 和 `roll` 的非整数参数稳定映射为 `typecheck`，并保持失败时 operand stack 不变。

## 实施
- `index` 的索引参数不是 IntegerKind 时返回 ErrTypeCheck。
- `roll` 的 j 或 n 参数不是 IntegerKind 时返回 ErrTypeCheck。
- 保留原有错误诊断文本，不修改共享 `integerOperand`，避免影响其他操作符及 malformed payload 的宿主错误语义。
- 回归测试追加至既有 `vm/vm_test.go`。

## 验收
- 覆盖 index 索引、roll 旋转量、roll 元素数三种类型错误。
- 检查 errors.Is、PostScriptErrorName、精确错误文本与 operand stack 原子性。
- 用户反馈最新 main 全量 Go 测试通过后标记 VERIFIED；CI 忽略。

## 状态
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。
