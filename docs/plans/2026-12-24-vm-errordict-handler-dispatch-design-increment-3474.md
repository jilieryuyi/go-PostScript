# PostScript 标准 errordict 与 handler dispatch 设计（Increment 3474）

日期：2026-12-24  
分支：main  
前置：Increment 3473 已由用户反馈全量 Go 测试通过；其 opt-in operand recovery 保持独立。

## 目标

为 VM 建立符合 PostScript 语言模型的标准 `errordict` 与 opt-in handler dispatch 设计，避免将语言级错误处理混入现有宿主 Go error 默认路径。

## 当前实现审计

- `ExecutionContext.InitializeDictionaries` 创建 systemdict/userdict，并注册标准操作符及 true/false/null 常量；当前尚未创建 `errordict`。
- `PostScriptErrorName` 已基于稳定 sentinel 分类 undefined、stackunderflow、stackoverflow、typecheck、rangecheck、invalidaccess、invalidexit、dictfull；不会按错误文本猜测。
- `ExecuteWithOptions` 当前可按当前对象恢复 operand stack，并压入失败对象；错误随后仍返回调用方。
- 执行主循环遇到对象错误会退出并清理 execution stack；当前尚无在同一执行事务中调度 handler procedure 的机制。
- systemdict/userdict 的初始化与 dictionary stack 完整性检查属于受保护状态；errordict 应作为 systemdict 中可通过正常 PostScript 名称查找访问的字典对象，而不是绕开字典模型的私有 Go map。

## 设计决策

1. `errordict` 是 systemdict 的标准键，值为可读写的 Dictionary 对象；其错误名键使用 LiteralName，值使用 Procedure 对象。
2. 初始错误名集合严格对应 `PostScriptErrorName` 已支持的稳定 sentinel，不对未知 host error、execution budget、panic 或 execution-integrity error 分派。
3. 增加显式 opt-in 的 handler dispatch 选项；默认 `Execute` 和仅启用 operand recovery 的行为不变。
4. 错误发生时先完成当前对象 operand boundary recovery，再从当前 dictionary stack 查找 systemdict 的 errordict handler，保持用户对 errordict 的合法覆盖/修改可见。
5. handler 必须在同一个 Execute admission/guard 与预算事务内执行，不能递归调用公开 `Execute`，否则会触发 execution-already-in-progress，也不能释放 guard 暴露共享状态。
6. handler 执行期间设置独立的 dispatch-depth/handling 标记；handler 自身错误不得再次递归进入同一 errordict，必须保留原始语言错误与 handler 错误的可追踪关系。
7. handler procedure 应进入同一 execution stack 的正常调度路径，沿用预算、执行深度、source object、stopped marker 和 cleanup 规则；不能直接调用 procedure payload 或绕过调度器。
8. 本增量不预设默认 handler 的 stop 行为；默认错误处理器与 stopped scope 集成留给后续增量。

## 后续拆分

- Increment 3475（已完成）：在 systemdict 初始化普通 errordict 字典及八种已分类错误名；每个键映射到可覆盖的空 Procedure 占位。实际 handler dispatch 与默认 handleerror/stop 语义留给后续增量。
- Increment 3476：在执行主循环中加入 opt-in handler dispatch 状态机；验证同一 guard/budget、operand recovery 顺序、用户自定义 handler、未知错误排除及 handler-error 防递归。
- Increment 3477：将标准默认 handler 与 `stop` / `stopped` scope 集成，验证 handler stop 不泄漏 marker/dictionary scope，并保留原始错误语义。
- 所有 VM 测试继续集中在 `vm/vm_test.go`；不为单个测试新增文件。

## 验收

- [x] 完成执行入口、错误分类、systemdict 初始化和对象调度路径审计。
- [x] 明确 errordict 的对象模型与错误名集合。
- [x] 明确 handler dispatch 必须在同一执行事务内，禁止公开 Execute 递归重入。
- [x] 明确 handler 错误防递归及预算/执行栈/source object 继承约束。
- [x] 拆分后续实现与 stopped 集成任务。
- [x] 用户已反馈 Increment 3473 对应全量 Go 测试通过；无需重复执行。
- [x] Increment 3475 已实现并由用户反馈全量 Go 测试通过；systemdict/errordict 可见性、八个键、Procedure 类型、覆盖及失败初始化重试已集中回归。
- [ ] Increment 3476–3477 的 handler dispatch 与默认错误处理行为尚未实现。

**状态：DESIGN COMPLETE / 100%；Increment 3475 data model IMPLEMENTED / VERIFIED；handler dispatch 待 Increment 3476–3477。**
