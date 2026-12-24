# Increment 3461 — vm_test.go 第 47–60 个六层嵌套 Forall/Stop 测试合并

## 涉及测试
- `TestStopOnFortySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFortyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftyFirstElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftySecondElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftyThirdElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftyFourthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftyFifthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftySixthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftySeventhElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftyEighthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnFiftyNinthElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`
- `TestStopOnSixtiethElementInsideSixLevelNestedArrayForallPreservesTwentyOneOuterIterations`

## 实施与保持项
- 提取 runSixLevelNestedArrayForallTwentyOneStopRegression(t, target, sourceCount, sourceTail, ordinal)。
- 默认内层数组按 11, 22, ..., sourceCount*11 构建；第 50–54 个用例的末尾历史顺序差异通过 sourceTail 精确覆盖。
- 14 组旧数组逐项核验重建一致，14 个归一化主体逐字节一致。
- 保留全部原测试入口、21 次外围迭代、operand stack 期望值、execution stack 清理及 context 引用断言。

## 验收
- 测试函数总数保持 1182。
- vm/vm_test.go 从 3,811,433 bytes 缩减至 3,718,172 bytes（2.45%）。
- 未新增文件；本轮未运行 Go 测试，等待运行时反馈。

**状态：IMPLEMENTED / STATIC SOURCE ARRAY RECONSTRUCTION PASSED / VALIDATION PENDING / 90%.**
