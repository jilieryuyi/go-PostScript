# VM read-string 操作符错误分类回归补强（Increment 3479）

日期：2026-12-24  
分支：main  
前置：Increment 3478 已完成显式 rangecheck / invalidaccess 错误出口的生产代码分类包装；其全量测试反馈仍待确认。

## 目标

验证 readhexstring、readstring、readline 三个读取操作符在实际操作符调用路径中，明确产生的 PostScript invalidaccess / rangecheck 错误都能被 PostScriptErrorName 稳定识别，而不是只测试分类包装 helper。

## 实施范围

- [x] 在既有 vm/vm_test.go 集中扩展读取操作符错误分类测试，不新增测试文件。
- [x] 覆盖 readhexstring / readstring / readline 对只读目标字符串的 invalidaccess 分类。
- [x] 覆盖 readstring 零长度目标的 rangecheck 分类。
- [x] 覆盖 readline 目标缓冲区在遇到行终止符前填满时的 rangecheck 分类。
- [x] 保持操作符原有错误诊断文本及文件/字符串行为不变；本增量不修改生产代码。
- [ ] 等待用户反馈全量 go test ./... -count=1 -v -timeout 300s；忽略 CI 运行结果，不以 CI 代替用户本地测试反馈。

## 文件约束

- 仅修改现有 vm/vm_test.go。
- 测试与 VM 同模块已有测试集中维护，不新增测试文件。

**状态：TESTS IMPLEMENTED / STATIC REVIEW PENDING / VALIDATION PENDING（约 85%）。**

## 验收标准

1. 五个实际操作符场景均由 PostScriptErrorName 返回预期错误名。
2. 全量 Go 测试由用户反馈通过后标记 VERIFIED / 100%。
3. 不执行或引用 CI 运行结果。
