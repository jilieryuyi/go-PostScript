# VM PostScript language error sentinel catalog（Increment 3472）

日期：2026-12-24  
分支：main  
前置：Increment 3470 RuntimeError 已验证；Increment 3471 语言错误分派设计已完成。

## 目标
建立可供未来 opt-in language execution 使用的稳定 Go sentinel 与 PostScript 标准错误名映射。禁止通过错误文本匹配猜测语言错误。

## 本增量范围
- 定义第一批标准语言错误 sentinel：typecheck、rangecheck、invalidaccess、invalidexit、dictfull。
- 建立 errors.Is 兼容的 sentinel → PostScript error name 分类器。
- 将已存在且语义明确的 VM sentinel 映射：ErrUndefinedName → undefined；ErrStackUnderflow → stackunderflow；ErrStackOverflow → stackoverflow。
- ErrExecutionLimit、context integrity、operator panic、未知 callback error 不分类为语言错误。
- 不在本增量批量改写 operator 的既有错误返回；仅在可无歧义替换的局部后续增量中逐步迁移，避免把任意 Go error 误分类。
- 测试追加到现有 vm/vm_test.go。

## 验收
- [ ] 新 sentinel 可通过 errors.Is 匹配。
- [ ] 分类器映射准确且不依赖错误文本。
- [ ] RuntimeError 包装后的 sentinel 仍能分类。
- [ ] ErrExecutionLimit 与任意未知错误明确不分类。
- [ ] 用户反馈全量 Go 测试通过。

**状态：PLANNED / 0%。**
