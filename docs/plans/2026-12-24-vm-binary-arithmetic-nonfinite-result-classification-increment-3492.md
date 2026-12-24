# Increment 3492 — 二元算术实数溢出 rangecheck 分类

## 目标
使 add/sub/mul/div 共用的 `binaryNumeric` 对有限实数运算溢出提供稳定的 PostScript `rangecheck` 分类，同时保持 operand stack 的失败原子性。

## 实施范围
- 实数算术产生的正负无穷结果使用 `ErrRangeCheck`，PostScript 错误名为 `rangecheck`。
- 保留原有成功路径、整数精确运算与有限实数计算行为。
- 回归测试集中追加至既有 `vm/vm_test.go`，不创建新测试文件。

## 验收
- add/sub/mul/div 的有限实数输入产生正无穷时，错误通过 `errors.Is(err, ErrRangeCheck)` 与 `PostScriptErrorName` 分类。
- 失败均保留原始两个 operands。
- 用户反馈最新 main 的 `go test ./... -count=1 -v -timeout 300s` 全部通过后标记 VERIFIED；CI 结果忽略。

## 状态
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。
