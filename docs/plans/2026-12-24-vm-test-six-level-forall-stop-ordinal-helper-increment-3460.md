# Increment 3460 — vm_test.go 六层嵌套 Forall/Stop 序数 helper 合并

## 范围
- `TestStopOnThirtyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnThirtyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnThirtySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnThirtySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnThirtyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnThirtyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`

## 依据
13 个测试在参数归一化后具有完全相同的执行/断言主体。每个用例只有 Stop 目标整数及错误消息中的序数文本不同；目标整数在 Stop 比较、源数组元素、最终 operand 断言三个位置保持一致。

## 实施
- 提取 runSixLevelNestedArrayForallTwentyOneStopRegression(t, target, ordinal)。
- 保留全部 13 个原始测试函数名与独立测试入口。
- 不修改 21 次外围迭代、程序/数组构造、OperandStack 断言、ExecutionStack/backing slot 清理和 context 引用断言。

## 验收
- 13 个原测试主体参数化后逐字节一致。
- 测试函数总数保持 1182.
- vm/vm_test.go 从 3,883,799 bytes 缩减至 3,811,433 bytes（1.86%）。
- 未新增文件；本轮未运行 Go 测试，等待运行时反馈。

**状态：IMPLEMENTED / STATIC STRUCTURE CHECK PASSED / VALIDATION PENDING / 90%.**
