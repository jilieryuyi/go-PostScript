# VM unmatchedmark 错误分类与 errordict 集成（Increment 3481）

日期：2026-12-24  
分支：main  
前置：Increment 3480 的全量测试反馈仍待确认；本增量独立推进，不将其视为已验收。

## 背景与目标

`cleartomark` 与 `counttomark` 在 operand stack 中找不到 `mark` 时会返回普通 Go error。该失败对应 PostScript 标准 `unmatchedmark`，但此前无法由 `PostScriptErrorName` 分类，也没有标准 `errordict` 项。

## 实施记录

- [x] 新增 `ErrUnmatchedMark` 稳定 sentinel。
- [x] 扩展 `PostScriptErrorName`，通过 `errors.Is` 分类为 `unmatchedmark`。
- [x] 将 `cleartomark` 和 `counttomark` 缺少 mark 的错误出口包装为 `ErrUnmatchedMark`，保留原诊断文本。
- [x] 将 `unmatchedmark` 安装到 systemdict 的普通 `errordict`，默认 handler 沿用标准 executable `stop` procedure。
- [x] 更新 errordict 初始化测试，覆盖 10 项容量、长度和精确键集合。
- [x] 在既有 `vm/vm_test.go` 增加两个实际操作符错误分类测试及 errordict 可见性测试；没有新增测试文件。
- [x] 回归测试同时检查两个操作符原有诊断文本不变，且失败时 operand stack 保持原样。
- [x] 静态复核 sentinel、分类映射、两个操作符错误出口、errordict 十项键集与初始化断言一致。
- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；本轮未执行测试，忽略 CI。

## 验收标准

1. 两个操作符缺少 mark 时均通过 `errors.Is(err, ErrUnmatchedMark)` 识别。
2. `PostScriptErrorName` 返回 `unmatchedmark`。
3. 既有诊断文本保持不变，失败操作不修改 operand stack。
4. systemdict `/errordict` 包含 Procedure 类型的 `/unmatchedmark` handler。
5. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING。**
