# VM unary math operand typecheck classification (Increment 3488)

日期：2026-12-24  
分支：main

## 背景

一元数值运算共用 `unaryNumericOperator`。当操作数不是整数或实数时，原实现返回普通 Go error，无法进入 PostScript `typecheck` 错误分派。

## 实施记录

- [x] 将一元数值运算的非数值操作数错误包装为 `ErrTypeCheck`。
- [x] 保留原有诊断文本。
- [x] 在既有 `vm/vm_test.go` 增加五个场景：abs 字符串、sqrt 布尔值、ln 名称、sin 数组、cos 字典。
- [x] 验证 `errors.Is`、`PostScriptErrorName` 和失败时原 operand 保持不变。
- [x] 静态复核生产改动仅覆盖非数值类型拒绝分支，数学定义域和整数边界逻辑未改变。
- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；本轮不自行执行测试，忽略 CI。

## 验收标准

1. 一元数值运算遇到非数值操作数返回 `ErrTypeCheck`。
2. `PostScriptErrorName` 映射为 `typecheck`。
3. 诊断文本保持兼容，失败时原 operand 不被消费。
4. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。**
