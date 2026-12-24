# VM exp domain/range error classification (Increment 3486)

日期：2026-12-24  
分支：main

## 背景

在完成一元数学运算定义域错误分类后，继续审计二元数学运算 `exp`。此前 `exp` 对无定义结果和溢出统一返回普通 Go error，无法区分 PostScript `undefinedresult` 与 `rangecheck`。

## 实施记录

- [x] 将负底数的非整数幂（NaN 结果）归类为 `ErrUndefinedResult`。
- [x] 将零底数的负指数显式归类为 `ErrUndefinedResult`，避免浮点 Inf 将其误判为范围溢出。
- [x] 将有限输入产生的正负无穷结果归类为 `ErrRangeCheck`。
- [x] 保留可诊断的上下文错误文本，区分 domain error 与 range error。
- [x] 在既有 `vm/vm_test.go` 增加表驱动测试，覆盖负底数小数指数、零底数负指数和指数溢出；验证 `errors.Is`、`PostScriptErrorName` 和 operand stack 原子性。
- [x] 静态复核 `binaryNumericMathOperator` 的 exp 分支和结果校验，确认输入在错误返回前不被消费。
- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；本轮不自行执行测试，忽略 CI。

## 验收标准

1. 数学上无定义的 exp 输入返回 `ErrUndefinedResult`。
2. 有限输入导致的结果溢出返回 `ErrRangeCheck`。
3. `PostScriptErrorName` 分别映射为 `undefinedresult` 和 `rangecheck`。
4. 错误时两个输入 operand 保持不变。
5. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。**
