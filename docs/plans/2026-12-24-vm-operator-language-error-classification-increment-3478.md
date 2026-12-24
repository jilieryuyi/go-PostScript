# VM 操作符显式 PostScript 错误分类一致性（Increment 3478）

日期：2026-12-24  
分支：main  
前置：Increment 3477 已由用户反馈全量 Go 测试通过。

## 背景

`PostScriptErrorName` 只根据稳定 sentinel 分类，不根据错误文本猜测。静态审查发现 `vm/operator.go` 中有 13 个错误出口已在文本中明确写出 `rangecheck` 或 `invalidaccess`，但没有包装相应 sentinel。这导致 opt-in errordict 无法按这些明确的语言错误类别分派。

## 范围

- 为内部语言错误包装提供稳定 sentinel，同时保持既有诊断文本不变。
- 使用多错误 unwrap 保留分类 sentinel；对于原本包装底层错误的 invalidaccess 路径，同时保留原始 cause。
- 迁移 copy/index/roll 的 rangecheck，以及 readhexstring/readstring/readline 的 invalidaccess/rangecheck。
- 不根据普通错误文本推断分类；不扩大到尚未明确标记或语义不确定的错误出口。
- 测试集中追加到既有 `vm/vm_test.go`。

## 实施记录

- [x] 新增 `classifiedLanguageError`，Error() 返回原诊断文本，Unwrap() []error 暴露分类 sentinel 和可选原始 cause。
- [x] 新增 `postScriptLanguageError` 与 `postScriptLanguageErrorWithCause` 构造函数。
- [x] 迁移 13 个显式 rangecheck / invalidaccess 错误出口。
- [x] 增加诊断文本稳定性及 PostScriptErrorName 分类回归测试。
- [x] 静态复核确认 13 个显式错误出口均已迁移，诊断文本保持原样。
- [x] 项目 go.mod 声明 Go 1.22，多错误 unwrap 与当前工具链兼容。
- [x] copy/index/roll 实际操作符回归测试验证 rangecheck sentinel 分类。
- [x] 修正 roll 回归测试参数顺序：`roll` 栈参数为 `n j`，原 `0 -1` 是合法输入；改为 `-1 0`，确保覆盖负数 n 的 rangecheck。生产代码无需修改。
- [x] 将 roll 用例改为显式 n/j 字段，构造 n=1 且无可滚动数据项的输入，并在执行前断言 Peek(1)=n、Peek(0)=j，避免参数顺序歧义。
- [x] 用户反馈最新 main 的全量 `go test ./... -count=1 -v -timeout 300s` 全部通过；无需重复执行，忽略 CI。

**状态：VERIFIED / 100%。**
