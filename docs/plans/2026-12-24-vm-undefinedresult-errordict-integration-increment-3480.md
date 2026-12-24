# VM undefinedresult 错误分类与 errordict 集成（Increment 3480）

日期：2026-12-24  
分支：main

## 背景与目标

审计发现 `atan` 对零/零输入已有明确的 undefined result 错误出口，但此前只返回普通 `fmt.Errorf`，无法被 `PostScriptErrorName` 分类，也没有对应的标准 errordict handler。该增量补齐此错误类型的端到端语言错误路径。

## 实施范围

- [x] 新增 `ErrUndefinedResult` 稳定 sentinel。
- [x] 将 `PostScriptErrorName` 扩展为识别 `undefinedresult`。
- [x] 使 `atan` 零/零错误保留原诊断文本并 wrap `ErrUndefinedResult`。
- [x] 将 `undefinedresult` 加入标准 systemdict `/errordict`，默认 handler 继续使用标准 `stop` procedure。
- [x] 更新既有 errordict 初始化测试，验证容量、键集合和 handler 类型。
- [x] 在既有 `vm/vm_test.go` 增加实际 atan 调用回归，验证错误分类、operand 原子性及 errordict 可见性；不新增测试文件。
- [x] 静态复核确认 atan 诊断文本与原实现完全一致；分类通过 sentinel unwrap 暴露，失败 operands 不被消费。
- [x] 静态复核确认 errordict 容量、初始化键集合与初始化回归测试均同步扩展为 9 项。
- [ ] 等待用户反馈全量 `go test ./... -count=1 -v -timeout 300s`；忽略 CI 结果，不重复执行用户已反馈通过的测试。

## 文件范围

- `vm/vm.go`
- `vm/execution.go`
- `vm/operator.go`
- `vm/vm_test.go`
- `DEVELOPMENT_PLAN.md`

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING（约 95%）。**

## 验收标准

1. `atan` 零/零错误通过 `errors.Is(err, ErrUndefinedResult)` 和 `PostScriptErrorName` 识别为 `undefinedresult`。
2. 失败时保留两个原始 operand。
3. 标准 errordict 包含可覆盖的 `/undefinedresult` Procedure handler。
4. 全量 Go 测试由用户反馈通过后标记 VERIFIED / 100%。
