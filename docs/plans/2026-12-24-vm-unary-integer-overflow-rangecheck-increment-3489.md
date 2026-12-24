# VM unary integer overflow rangecheck classification (Increment 3489)

日期：2026-12-24  
分支：main

## 背景

`unaryNumericOperator` 已将非数值 operand 分类为 `typecheck`，但 `neg` / `abs` 对 `math.MinInt64` 的整数溢出仍返回普通 Go error，无法进入 PostScript `rangecheck` 分派。

## 实施记录

- [x] 将 `neg` 最小 int64 溢出包装为 `ErrRangeCheck`。
- [x] 将 `abs` 最小 int64 溢出包装为 `ErrRangeCheck`。
- [x] 保留原始错误诊断文本。
- [x] 在既有 `vm/vm_test.go` 增加两个边界场景，覆盖错误分类、PostScript 名称和 operand stack 原子性。
- [x] 静态复核仅改变错误包装，不改变成功路径或数学行为。
- [ ] 等待用户反馈最新 main 的全量 Go 测试；本轮不执行测试，忽略 CI。

## 验收标准

1. `neg math.MinInt64` 和 `abs math.MinInt64` 均可通过 `errors.Is(err, ErrRangeCheck)` 识别。
2. `PostScriptErrorName` 返回 `rangecheck`。
3. 原诊断文本保持兼容，失败 operand 不被消费。
4. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。**
