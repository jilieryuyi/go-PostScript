# PostScript 语言级错误分派与 operand recovery 设计（Increment 3471）

日期：2026-12-24  
分支：main  
前置：Increment 3469 错误恢复审计；Increment 3470 RuntimeError/source span 已由用户反馈全量 Go 测试通过。

## 目标与边界

基于 Adobe PostScript Language Reference, Third Edition §3.11，设计 VM 的语言级错误初始化与 `errordict` 分派协议。此增量只冻结实现契约、兼容策略和验收矩阵，不直接改写 Execute 的既有 operand-stack 行为。

当前 `Interpreter.Execute(*object.Program) error` 是 Go API：普通运行期错误返回 Go error，普通错误不回滚已完成的 literal operands，operator callback 失败时遵循 operator 自身的原子性约定。该行为已有测试覆盖，必须保留。

## 当前实现基线（代码审计）

- `vm.RuntimeError` 已将失败的 `object.Object` 与底层 Go error 关联，并保留 `errors.Is/errors.As`；有效 lexer position 会显示行列与 byte offset。
- `Execute` 对执行栈逐对象派发；普通错误直接返回。defer 清理执行栈、恢复受保护的 context/dictionary 状态，但不对普通语言/operator error 统一恢复 operand stack。
- `stop`、`stopped` 已注册；执行 marker 实现显式 stop 跳转和 stopped scope 正常结束/异常 stop 结果。
- `object.Dictionary` 提供受访问权限与容量约束的 Get/Put；system/user dictionary 初始化由 ExecutionContext 管理。
- 当前没有内建 `errordict` 标准字典、标准错误名映射或统一的“错误初始化 → handler → 恢复执行”路径。

## 设计决策

### 1. 分离宿主错误 API 与 PostScript 语言错误

保持 `Execute(program) error` 作为稳定宿主 API，不在本轮改变其默认错误传播、operand stack 或 operator 原子性语义。

新增语言级执行入口/选项（最终命名在实现增量中确定，例如 `ExecuteWithOptions` / `ExecutePostScript`），明确启用语言错误处理。禁止通过悄悄改变现有 Execute 默认行为来引入 errordict。

两种模式共用同一执行核心、operator registry、执行预算与 RuntimeError；差异仅在对象执行失败后的错误处理策略。Go API 模式返回 RuntimeError；语言模式尝试将可映射的 PostScript 错误分派给 errordict。

### 2. 当前执行对象边界与 operand snapshot

每个实际派发的 PostScript 执行对象开始前，捕获 operand stack 的浅拷贝快照。对象执行成功则丢弃快照；对象执行失败则：
1. 保留失败对象的 RuntimeError（包含原始 Object/span 和底层 Go error）。
2. 将 operand stack 恢复到该对象开始前的快照。
3. 将失败的 PostScript Object 压回 operand stack，保持 PLRM 要求的诊断上下文。
4. 由错误分类器确定标准错误名；若可分类，查找 `errordict` 对应 handler 并在当前 VM 上下文执行。
5. handler 正常完成后，继续执行尚未处理的后续执行对象；handler 若执行 stop，则交由活动的 stopped scope 消费；handler 自身失败则按嵌套错误规则处理，防止无限递归。

快照边界必须是单个执行对象，而不是整个 Execute 调用或整个 procedure。procedure 的子对象逐个拥有边界；procedure 调度/访问失败则以导致调度失败的 procedure/array 对象为边界。

snapshot 仅复制 operand stack 的 Object slice，不深拷贝复合对象 payload；这与现有浅拷贝对象模型一致。必须明确 handler 对共享复合对象的副作用不属于 operand stack 快照回滚范围。

### 3. 错误名分类与可恢复性

第一批映射只允许有明确、可测试的 sentinel/错误来源：
- `ErrUndefinedName` → `undefined`
- `ErrStackUnderflow` → `stackunderflow`
- `ErrStackOverflow` → `stackoverflow`
- 明确的类型/范围/访问错误 sentinel（若现有 operator 尚未使用稳定 sentinel，先补统一 sentinel，不根据错误字符串猜测）。

不允许通过匹配 Go error 文本分类。未知 operator callback error 默认仍作为宿主错误返回，不猜测成 `typecheck`。

执行预算耗尽、执行栈/上下文损坏、operator panic、宿主 I/O 与取消等资源/宿主错误默认不进入 errordict，避免 handler 在资源耗尽状态下递归运行或绕过安全预算。未来是否将部分资源错误映射为 `limitcheck`，需单独规范审查与配额策略决策。

### 4. errordict 与错误 handler

- errordict 是可由 PostScript 程序读取/修改的普通 dictionary 对象，使用现有 Dictionary 权限、容量和 key 语义。
- 初始化标准 errordict 时，每个已支持错误名对应一个可执行 handler；不支持的错误名不得伪造默认处理行为。
- handler 查找必须通过运行时当前可见的 errordict，而不是绕过用户修改去读取隐藏 Go map；允许用户替换 handler。
- 缺失 handler、不可读 errordict、不可执行 handler 等情况须有确定的回退：语言错误转成可检查的 RuntimeError/handler-dispatch error，不可无限重试。
- 默认 handler 的 stop 行为必须由 stopped marker 处理；没有活动 stopped 时，默认 handler 的最终行为按 PLRM 标准 error handler 语义终止当前语言执行并返回可检查错误。
- 任何 handler 执行都消耗同一个 ExecutionContext 的预算，不创建可绕过预算的子 interpreter。

### 5. stop/stopped 集成

- 显式 PostScript `stop` 仍只跳出最近的活动 stopped scope；无活动 stopped 时产生 invalidexit 类语言错误（具体映射待 sentinel 审计）。
- 由 errordict 默认 handler 发出的 stop 与用户显式 stop 走同一控制流机制，不能用 Go panic 或隐式吞错模拟。
- `stopped` 正常完成压入 false；handler stop 结束其保护范围时压入 true。
- 用户自定义 handler 若不 stop 且正常返回，则语言执行继续；不能无条件将每个已处理错误都当成 stopped=true。
- 嵌套 stopped 只消费最近 marker，不能跨越外层 scope。

### 6. RuntimeError 与可观测性

语言 handler 消费错误后，ExecutePostScript 可返回 nil（若程序按语言语义成功恢复），但保留可选的诊断 hook/执行结果记录的设计空间；不在公共 API 中泄漏可变内部 stack slice。

宿主模式始终返回 RuntimeError，errors.Is/errors.As 不变。语言模式中 handler 自身失败时，错误链必须同时保留原始错误与 handler 错误（可用多错误 unwrap 或显式 cause 字段），并保留最内层失败对象 span。

## 关键不变量

- [ ] 现有 `Execute(program) error` 的默认语义与既有测试保持不变。
- [ ] 每个失败对象仅执行一次错误初始化；handler failure 不对同一错误无限递归。
- [ ] operand stack 恢复是浅快照，仅覆盖当前执行对象边界。
- [ ] 失败对象在恢复后恰好压入一次。
- [ ] errordict 查找遵循实际 PostScript dictionary/access 语义。
- [ ] handler 执行消耗原 execution budget。
- [ ] stopped marker 只捕获对应 stop，不吞掉无关宿主错误。
- [ ] RuntimeError 的 Object/span 与 errors.Is/errors.As 能力保留。
- [ ] 所有错误路径仍保证 Execute defer 对执行栈、字典栈、context identity 的清理不变量。

## 分阶段实施

**Increment 3472 — 稳定语言错误 sentinel 与分类器**
- 审计现有 operator 错误来源，增加少量稳定 sentinel（typecheck/rangecheck/invalidaccess/invalidexit 等，仅在真实使用处）。
- 用表驱动测试验证 sentinel → PostScript error name；禁止字符串匹配。
- 暂不改 Execute 行为；测试追加至现有 `vm/vm_test.go` 和必要的 operator 现有测试文件。

**Increment 3473 — opt-in language execution 与当前对象 operand recovery**
- 引入明确的语言执行选项/入口，默认 Execute 保持原行为。
- 实现每个执行对象的 operand snapshot/restore + failing object push。
- 测试 literal、executable name、operator、procedure child、嵌套 procedure 和 operator 原子性隔离。

**Increment 3474 — errordict 标准字典与 handler dispatch**
- 在 standard context 安装 errordict；支持用户替换 handler。
- 实现错误名查找、handler 执行、handler failure guard 与错误链。
- 覆盖缺失 handler、访问权限、字典容量和递归保护。

**Increment 3475 — stop/stopped 与默认 handler 集成**
- 默认 handler stop、无 stopped 的终止行为、自定义 handler continue。
- 覆盖 nested stopped、显式 stop、handler stop、handler failure 和后续执行对象。
- 对照 PLRM §3.5 / §3.11 完成语义验收。

## 验收矩阵（后续实现逐项落地）

| 场景 | 宿主 Execute | 语言执行模式 |
|---|---|---|
| undefined name | 返回 RuntimeError；不恢复 operand stack | 恢复当前对象快照，压入失败对象，分派 undefined handler |
| stackunderflow/typecheck | 返回原始可匹配错误链 | 映射标准错误名并分派 handler |
| handler 正常返回 | 不适用 | 继续执行剩余对象 |
| 默认 handler stop | 不适用 | stopped 返回 true；无 stopped 时终止 |
| 自定义 handler 不 stop | 不适用 | 正常返回后继续 |
| execution budget exhausted | 返回 ErrExecutionLimit/RuntimeError | 保持宿主资源错误，不分派 handler |
| operator panic/context corruption | 保持现有 panic/integrity 策略 | 不交由可覆盖的 errordict 绕过安全边界 |
| nested procedure failure | 最内层 RuntimeError/span | 最内层对象恢复与 handler dispatch |

## 本增量完成状态

- [x] 审计 RuntimeError 与当前 Execute 错误边界。
- [x] 审计 stop/stopped marker 与标准 dictionary 能力。
- [x] 明确兼容策略：保留现有 Execute 默认行为，语言错误处理通过 opt-in 入口引入。
- [x] 明确当前对象 snapshot、失败对象压栈、errordict dispatch 的顺序。
- [x] 明确错误分类必须使用稳定 sentinel，不使用错误字符串猜测。
- [x] 拆分后续 sentinel、operand recovery、errordict、stop/stopped 四个实现增量。
- [ ] 后续实现增量验证。

**状态：DESIGN COMPLETE / 100%（设计范围）；实现未开始。**
