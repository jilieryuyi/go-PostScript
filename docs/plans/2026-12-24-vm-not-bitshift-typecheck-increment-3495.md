# Increment 3495 — not/bitshift 非法操作数 typecheck 分类

## 目标
为 PostScript 位运算操作符的非预期操作数类型提供一致的 `typecheck` 错误分类，并确保失败不消费操作数。

## 实施
- `not` 收到非 Boolean/Integer 类型时返回 `ErrTypeCheck`。
- `bitshift` 的值或移位量不是 IntegerKind 时返回 `ErrTypeCheck`。
- 保留诊断文本；malformed payload 的原有宿主错误行为不变。
- 回归用例集中追加至既有 `vm/vm_test.go`，不新增测试文件。

## 验收
- 覆盖 not 的非法类型、bitshift 的值类型与移位量类型。
- 验证 errors.Is、PostScriptErrorName、错误文本和 operand stack 原子性。
- 用户反馈最新 main 全量 Go 测试通过后标记 VERIFIED；CI 忽略。

## 状态
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。
