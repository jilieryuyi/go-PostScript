# Increment 3492 — 二元算术非有限结果错误分类

## 目标
使 add/sub/mul/div 共用的 `binaryNumeric` 对非有限计算结果提供稳定的 PostScript 语言错误分类，同时保持 operand stack 的失败原子性。

## 实施范围
- NaN 结果使用 `ErrUndefinedResult`，PostScript 错误名为 `undefinedresult`。
- 正负无穷结果使用 `ErrRangeCheck`，PostScript 错误名为 `rangecheck`。
- 保留原有成功路径、整数精确运算与有限实数计算行为。
- 回归测试集中追加至既有 `vm/vm_test.go`，不创建新测试文件。

## 验收
- 乘法有限输入产生正无穷时，错误通过 `errors.Is(err, ErrRangeCheck)` 与 `PostScriptErrorName` 分类。
- NaN 运算结果通过 `errors.Is(err, ErrUndefinedResult)` 与 `PostScriptErrorName` 分类。
- 两类失败均保留原始两个 operands。
- 用户反馈最新 main 的 `go test ./... -count=1 -v -timeout 300s` 全部通过后标记 VERIFIED；CI 结果忽略。

## 状态
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。
