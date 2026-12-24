# Increment 3493 — 一元/二元数学操作数非有限实数 rangecheck 分类

## 目标
统一数学操作符对 NaN/Inf 实数操作数的 PostScript 错误分类，避免将运行时不可表示的实数输入作为未分类宿主错误返回。

## 实施
- `unaryNumericOperator` 对 NaN/Inf `RealKind` 操作数返回 `ErrRangeCheck` 包装错误。
- `binaryNumericMathOperator` 对 NaN/Inf `RealKind` 操作数返回 `ErrRangeCheck` 包装错误。
- 保留原有诊断文本；malformed numeric payload 不改变既有宿主错误语义。
- 测试集中追加至既有 `vm/vm_test.go`，不创建新测试文件。

## 验收
- 覆盖 sqrt、atan、exp 的 NaN/Inf 输入。
- 验证 `errors.Is(err, ErrRangeCheck)`、`PostScriptErrorName`、精确诊断文本及 operand stack 原子性。
- 用户反馈最新 main 全量 `go test ./... -count=1 -v -timeout 300s` 全部通过后标记 VERIFIED；CI 忽略。

## 状态
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。
