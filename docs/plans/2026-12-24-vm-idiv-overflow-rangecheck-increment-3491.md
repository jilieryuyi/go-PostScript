# Increment 3491 — idiv 整数商溢出 rangecheck 分类

## 范围
将 int64 最小值除以 -1 的不可表示商分类为 PostScript rangecheck。

## 实施
- 在 integerDivisionOperator 的 idiv overflow 分支包装 ErrRangeCheck。
- 保留既有诊断文本 `vm: idiv integer overflow`。
- 不改变零除、mod 或正常 idiv 计算路径。

## 回归测试
在既有 vm/vm_test.go 增加 TestIDivIntegerOverflowIsRangeCheck，验证错误文本、errors.Is、PostScriptErrorName、两个整数 operand 的保留和栈原子性。不新增测试文件。

## 验证
- 静态复核实现及测试已写入 main。
- 等待用户在最新 main 上运行 go test ./... -count=1 -v -timeout 300s 并反馈。
- 本轮不运行 Go 测试，不依赖 CI。

## 状态
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。

## 提交
- 实现：96e8834
- 测试：e22c0aa
