# VM numeric division-by-zero undefinedresult classification (Increment 3484)

日期：2026-12-24  
分支：main

## 背景

已有 `ErrUndefinedResult` 分类和 `errordict /undefinedresult` 集成，但 `div`、`idiv`、`mod` 的零除错误仍返回普通 Go error，导致合法 PostScript 运行时错误无法进入统一分类与错误处理器流程。

## 实施记录

- [x] 将 `div` 实际入口的零除出口包装为 `ErrUndefinedResult`，保留原诊断文本。
- [x] 将 `idiv` 与 `mod` 零除出口包装为 `ErrUndefinedResult`，保留各自原诊断文本。
- [x] 同步修正 `binaryNumeric` 的 div 零除出口，避免内部实现保留未分类路径。
- [x] 在既有 `vm/vm_test.go` 增加表驱动实际操作符测试，覆盖三种操作符的 `errors.Is`、`PostScriptErrorName`、诊断文本和 operand stack 原子性。
- [x] 静态复核 `operatorDiv` 与 `binaryNumeric` 两个 div 零除分支，以及 `integerDivisionOperator` 的 idiv/mod 分支均已分类；检查提交 diff 确认测试覆盖三条实际操作符路径。
- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；本轮不自行执行测试，忽略 CI。

## 验收标准

1. `div`、`idiv`、`mod` 零除均可通过 `errors.Is(err, ErrUndefinedResult)` 识别。
2. `PostScriptErrorName` 对三种错误均返回 `undefinedresult`。
3. 原错误诊断文本保持不变，两个 operand 均保持原样。
4. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。**
