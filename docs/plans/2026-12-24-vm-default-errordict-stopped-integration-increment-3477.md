# VM 默认 errordict handler 与 stopped/stop 集成（Increment 3477）

日期：2026-12-24  
分支：main  
前置：Increment 3476 已由用户反馈全量 Go 测试通过。

## 目标

为 opt-in 的 PostScript language error dispatch 提供标准默认 handler，并明确其与 `stop` / `stopped` 的非局部控制流语义。保留宿主 Go API 的既有默认契约：普通 `Execute` 不自动吞掉或分派语言错误。

## 已确认的执行状态机约束

- `ExecuteWithOptions{DispatchErrorHandlers:true}` 对已分类语言错误恢复当前对象的 operand boundary，再把匹配 handler procedure 放入同一 execution stack。
- handler 由 `markerErrorHandler` 界定；正常走到 marker 时清除 `handlingError` 与原始错误引用。
- `stopped` 由 `markerStopped` 界定，正常完成时压入 false；stop 的非局部展开需要检查是否一并移除了 handler marker。
- 若 stop 越过 `markerErrorHandler` 而没有同步清理 handler 状态，后续错误可能被错误地视为 handler 内错误并阻止再次 dispatch。
- 所有 handler 必须沿正常调度器执行，沿用同一执行 guard、预算、执行栈上限及清理规则。

## 实施步骤

1. 审查 stop 操作符的 marker unwind 路径，确认 stop 在最近 stopped scope 中移除的 marker 范围。
2. 为 marker unwind 增加统一的 handler-state cleanup，确保 marker 正常完成、被 stop 移除、执行失败三种路径均释放原始错误引用。
3. 为八个标准 errordict 名称安装默认 stop handler；仍允许用户通过普通 Dictionary.Put 覆盖。
4. 验证 opt-in dispatch 下：stopped 捕获默认 handler 的 stop 并返回 true；无 stopped 时返回符合既有 invalidexit/语言错误约定的错误；嵌套 stopped 只影响最近作用域。
5. 验证 handler 错误不会递归分派，原始错误链保留，执行栈和 marker backing slots 清空。
6. 所有回归测试追加到 `vm/vm_test.go`，不新增测试文件。

## 验收

- [x] Increment 3476 全量 Go 测试由用户反馈通过。
- [x] 已定位 markerErrorHandler 正常完成路径与 stop 非局部展开之间的状态清理风险。
- [x] 默认 handler 实现完成且可由用户通过普通字典写入覆盖。
- [x] stop/stopped 与 handler 的嵌套、错误和清理回归通过。
- [x] 用户反馈全量 `go test ./... -count=1 -v -timeout 300s` 全部通过。

**状态：VERIFIED / 100%。**


## 最新进展
- [x] 用户确认 stop/errordict 状态同步及再分派回归的全量测试通过。
- [x] 八个标准 errordict handler 已从空过程改为执行标准 `stop` 的过程。
- [x] 初始化测试验证每个 handler 的 executable stop 内容；新增默认 handler + 外层 stopped 的集成回归测试，仍集中于 `vm/vm_test.go`。
- [ ] 等待默认 handler 新增代码的全量测试反馈。
- **当前状态：DEFAULT HANDLERS IMPLEMENTED / VALIDATION PENDING。**


## 默认 handler 控制流边界补充
- [x] 用户确认上一轮默认 handler 集成测试全量通过。
- [x] 增加无 stopped 作用域时的默认 handler 失败测试，验证原始语言错误仍在错误链中且执行栈清空。
- [x] 增加嵌套 stopped 测试，验证 stop 仅展开最近 stopped marker，外层 procedure 能继续并正常完成。
- [x] 测试继续集中于 `vm/vm_test.go`。
- [ ] 等待本轮全量 Go 测试反馈。
- **当前状态：DEFAULT STOP BOUNDARIES IMPLEMENTED / VALIDATION PENDING。**


## 静态审查与失败清理补强
- [x] 复核错误分派门槛、operand recovery、handler marker 生命周期及 `stop` 最近 stopped marker 展开行为。
- [x] 复核 `removeNearestMarker` 会在截断 execution stack 前清空被移除的 backing slots。
- [x] 扩展既有 handler failure regression，明确断言失败后 execution stack 无残留条目。
- [ ] 本轮新增断言及此前无 stopped / nested stopped 边界测试仍待用户全量 Go 测试反馈。
- **当前状态：STATIC AUDIT COMPLETE / VALIDATION PENDING。**


## 最终验收
- [x] 用户确认最新 main 上全量 `go test ./... -count=1 -v -timeout 300s` 全部通过，覆盖默认 handler 的 stopped 内外、嵌套 stopped 及 handler 失败清理回归。
- [x] Increment 3477 的实现、静态审查与用户测试验收完成。
- **状态：VERIFIED / 100%。**
