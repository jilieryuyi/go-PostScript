# VM binary math operand typecheck classification (Increment 3487)

日期：2026-12-24  
分支：main

## 背景

`atan` 与 `exp` 共用 `binaryNumericMathOperator`。当任一操作数不是整数或实数时，原实现返回普通 Go error，无法进入 PostScript `typecheck` 错误分派。

## 实施记录

- [x] 将二元数学运算的非数值操作数错误包装为 `ErrTypeCheck`。
- [x] 保留原有诊断文本。
- [x] 在既有 `vm/vm_test.go` 增加四个场景：atan 左侧字符串、atan 右侧布尔值、exp 左侧名称、exp 右侧数组。
- [x] 验证 `errors.Is`、`PostScriptErrorName` 和错误时两个 operand 均保持不变。
- [x] 静态复核生产改动仅覆盖操作数类型拒绝分支；数值定义域/范围分类保持原样。
- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；本轮不自行执行测试，忽略 CI。

## 验收标准

1. atan/exp 遇到非数值操作数返回 `ErrTypeCheck`。
2. `PostScriptErrorName` 映射为 `typecheck`。
3. 诊断文本保持兼容，失败时不消费任何操作数。
4. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。**
