# VM PostScript 错误恢复契约审计（Increment 3469）

日期：2026-12-24  
分支：main  
规范依据：Adobe PostScript Language Reference, Third Edition, §§3.4、3.5、3.11。

## 目标

审计 Lexer/Parser/Object 到 VM 的运行期错误边界，重点区分：
- Go API 返回错误与 PostScript 语言级错误处理；
- operator 自身的原子性与 PLRM 对“当前执行对象”的错误恢复；
- stopped/stop 控制标记与 errordict 默认错误处理；
- 已保留的 Object 源码 span 与 VM 运行期诊断。

## 已核对实现

- `object/object.go` 的 Object 保留 Lexer Position 的 Start/End；Convert 将 Parser 节点的 Token.Start/End 复制到 Object。
- `vm/execution.go` 的 Execute 按执行栈逐对象派发；未定义 executable Name 返回 ErrUndefinedName；operator callback 错误直接返回包装后的 Go error。
- Execute defer 会清空本次内部 ExecutionStack 并恢复若干上下文状态；普通语言/operator 错误不统一回滚 operand stack。已有实现有意保留先前已完成的 literal operands，且 operator 实现通常在失败前校验并保留输入 operands。
- markerStopped 在其过程正常完成时压入 false；stop 路径通过移除最近 marker 并压入 true 实现控制流跳转。
- 现有测试明确验证 undefined-name/operator error 传播、已完成 literal operand 保留、operator 输入在失败时保持，以及 Execute 失败后可复用；例如 TestStoppedExecutionErrorClearsScopeAndRestoresPreviousExecutionStack 断言过程内 undefined name 作为 ErrUndefinedName 传播，而不是被当前 stopped marker 自动转换为 true。
- Object 源码 span 当前未在 Execute 的普通运行期错误包装中统一附加到错误对象。

## PLRM 对照与发现

### 1. §3.11 错误初始化语义尚未实现为完整语言级协议

PLRM §3.11.1 规定：发生语言错误时，解释器先把 operand stack 恢复到当前执行对象开始执行时的状态，再将该对象压入 operand stack，随后查找 errordict 中对应错误名并执行 handler。interrupt/timeout 属特殊情况。

当前 VM 的 Execute 主要将 ErrUndefinedName、operator error、budget error 等作为 Go error 返回；没有在统一的当前对象边界建立上述 operand-stack snapshot/restore + failing-object push + errordict dispatch 协议。当前测试所验证的“保留此前已完成 literal operands”和“operator 输入原子保留”属于现有 API 行为，并不等同于 PLRM 的完整错误初始化语义。

### 2. stopped/stop 只覆盖显式控制标记，不等同于默认错误处理

PLRM §§3.5、3.11 说明 stop/stopped 与 errordict handler 配合；标准错误 handler 通常通过 stop 终止当前 stopped context。当前 markerStopped 的正常完成与 stop 跳转已存在，但普通 Go error 直接退出 Execute，当前测试也明确要求此类错误传播。不能将“存在 stopped marker”误报为“所有语言错误均已被 stopped 捕获”。

### 3. 运行期错误缺少统一源码位置关联

Object 已保存 Start/End，但 Execute 在名称解析、operator dispatch、执行预算和执行对象调度失败时没有统一把当前 Object 的源 span 附加到结构化运行期错误。对由 parser.ParseSource 产生的对象，这会丢失跨层定位能力；手工构造 Object 的零值位置也需要安全处理。

## 结论与范围控制

- 这是一个已证实的 VM 语言语义/诊断能力缺口，不是 Lexer 或 Parser 语法缺陷。
- 本增量只完成规范对照和现状审计；不在没有明确错误对象模型/兼容策略前改写 Execute 的 operand-stack 行为，避免破坏当前已测试的 Go API 错误语义及 operator 原子性。
- 不新增测试文件；后续若实施，测试应集中在现有 `vm/vm_test.go`，跨层源码 span 测试必要时沿用现有 Parser/Object/VM 测试文件。
- 真实外部 BOS 样例仍为 0；与本增量无关，继续独立跟踪。
- Increment 3468 的 Object/VM 新增测试仍等待用户全量 Go 测试反馈；本轮不将早于这些变更的测试通过记录用于验收。

## 后续拆分

**Increment 3470 — VM 当前执行对象错误上下文与源码 span**
- 设计不破坏现有 errors.Is/errors.As 的结构化 VM runtime error。
- 为 executable Name、operator、调度失败和 execution budget exhaustion 绑定当前 Object 的 Start/End。
- 零值/无效 span 与手工构造 Object 要有确定行为。
- 在现有 `vm/vm_test.go` 添加端到端测试：ParseSource → Convert → Execute → 错误定位。
- 明确哪些错误属于 Go API 错误、哪些未来可映射为 PostScript language error。

**Increment 3471 — PLRM §3.11 operand recovery / errordict 设计**
- 设计“当前执行对象”边界快照和错误 handler 协议。
- 决定与当前保留 operand 行为的兼容层/显式执行模式，不直接改变默认语义。
- 覆盖 undefined、typecheck、stackunderflow、执行预算及嵌套 procedure 场景。
- 先补测试契约，再实现 errordict/stop/stopped 的语言级集成。

## 验收状态

- [x] 审计 Object 源码 span 传递。
- [x] 审计 Execute 的名称解析、operator dispatch、执行 marker 和错误清理路径。
- [x] 对照 PLRM §§3.4、3.5、3.11。
- [x] 核对既有错误传播/operand 保留测试，避免误报。
- [x] 明确当前语言级错误恢复和源码定位缺口。
- [x] 将后续实现拆分为可独立验收的增量。
- [ ] Increment 3468 新增测试的用户全量测试反馈。
- [ ] 本增量不含生产代码改动，无需新增测试；整体路线图验证仍以用户本地反馈为准。

**状态：STATIC AUDIT COMPLETE / 100%（本次审计范围）；IMPLEMENTATION NOT STARTED。**
