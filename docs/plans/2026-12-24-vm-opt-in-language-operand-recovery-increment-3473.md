# VM opt-in language execution 与对象级 operand recovery（Increment 3473）

日期：2026-12-24  
分支：main  
前置：Increment 3471 设计完成；Increment 3472 sentinel catalog 已由用户反馈全量 Go 测试通过。

## 目标

在不改变现有 `Interpreter.Execute(program) error` 默认宿主 API 行为的前提下，提供显式 opt-in 的语言错误 operand recovery。每个执行对象失败时，仅对可由稳定 sentinel 分类的 PostScript 语言错误恢复当前对象开始前的 operand stack 浅快照，并将失败对象压回 operand stack。

## 本增量范围

- 增加 `ExecuteOptions` 与 `Interpreter.ExecuteWithOptions`。
- `Execute` 继续走零值 options，保留既有错误传播和 operand stack 行为。
- 在每个执行对象开始前记录 operand stack slice 浅快照；对象失败时通过 `PostScriptErrorName` 判断是否为已知语言错误。
- 对可分类语言错误：恢复当前对象快照，再将失败对象压栈一次；RuntimeError 的 Object/span 与 errors.Is/errors.As 保持可用。
- 不对 ErrExecutionLimit、execution integrity、panic、未知 callback/host error 进行 operand recovery。
- 若恢复快照后 operand stack 已满，保留原始分类错误链并附带 ErrStackOverflow，不能静默丢弃失败对象。
- 复合对象只做 Object slice 浅拷贝，不深拷贝共享 payload。
- 测试集中放在现有 `vm/vm_test.go`。

## 验收

- [x] Execute 默认 API 通过零值 options 保持既有路径。
- [x] opt-in 入口只对 PostScriptErrorName 可识别的错误启用恢复。
- [x] 当前执行对象 operand stack 快照恢复后，失败对象恰好压入一次。
- [x] RuntimeError 仍保留失败 Object 与底层错误链。
- [x] 未分类 host error 不触发 operand recovery。
- [ ] 用户反馈本轮全量 Go 测试通过。

## 实施记录

- [x] 新增 `ExecuteOptions{RecoverLanguageOperands bool}`。
- [x] 新增 `ExecuteWithOptions`；原 `Execute` 委托给零值 options。
- [x] 执行循环逐对象记录浅快照；defer 仅在稳定语言错误分类成功时恢复快照并压入失败对象。
- [x] 新增 undefined executable name 恢复测试，验证先前 literal operand 保留、失败对象入栈及 RuntimeError。
- [x] 新增未知 host callback error 排除测试。
- [x] 新增 operator 返回 ErrTypeCheck 且中途修改 operand stack 的恢复测试，验证原 operands 与失败 operator 恢复。
- [x] 代码与错误路径静态审查；本轮未运行 Go 测试。
- [ ] 用户反馈全量 Go 测试通过。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING（约 90%）。**

## 后续

- Increment 3474：standard errordict 与 handler dispatch。
- Increment 3475：默认 handler stop 与 stopped scope 集成。
