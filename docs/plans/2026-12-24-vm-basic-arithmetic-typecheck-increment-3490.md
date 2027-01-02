# Increment 3490 — 基础二元算术操作数 typecheck 分类

## 范围
对基础二元算术运算的操作数类型拒绝路径进行 PostScript 语言错误分类，不改变有效数值运算行为。

## 实施
- add / sub / mul 的通用非数值操作数拒绝路径包装 ErrTypeCheck。
- div 的右操作数非数值拒绝路径包装 ErrTypeCheck；左操作数由通用二元算术路径处理。
- idiv / mod 的非整数操作数拒绝路径包装 ErrTypeCheck。
- 保留所有现有错误诊断文本。

## 回归测试
在既有 vm/vm_test.go 增加左右操作数错型用例，覆盖 add/sub/mul/div/idiv/mod；断言错误文本、errors.Is(ErrTypeCheck)、PostScriptErrorName == typecheck 和 operand stack 原子性。不新增测试文件。

## 验证
- 静态复核实现和测试改动。
- 等待用户在最新 main 上运行 go test ./... -count=1 -v -timeout 300s 并反馈。
- 不运行或依赖 CI。

## 状态
IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING / 90%。

## 提交
- 实现：f8b2191
- 测试：c6adc21
