# VM invalidexit 控制转移错误分类（Increment 3482）

日期：2026-12-24  
分支：main

## 背景

`PostScriptErrorName` 与 systemdict `/errordict` 已支持 `invalidexit`，但 `exit` 不在循环内、`stop` 不在 `stopped` 内的控制转移失败仍返回普通 Go error，无法触发该分类。

## 实施记录

- [x] 将 `operatorExit` 的 loop-scope 缺失错误包装为 `ErrInvalidExit`，保持原诊断文本。
- [x] 将 `operatorStop` 的 stopped-scope 缺失错误包装为 `ErrInvalidExit`，包括预检查与 marker 移除失败出口。
- [x] 在既有 `vm/vm_test.go` 扩展 stop 越界测试，验证 `errors.Is` 与 `PostScriptErrorName`。
- [x] 增加 exit 不在 loop 内的操作符回归测试，检查诊断文本、分类和栈不变性。
- [x] 静态复核确认 exit/stop 两个语言错误出口均包装 ErrInvalidExit，测试验证 errors.Is、PostScriptErrorName、诊断文本和栈不变性。\n- [ ] 等待用户在最新 main 上反馈全量 `go test ./... -count=1 -v -timeout 300s`；本轮未执行测试，忽略 CI。

## 验收标准

1. `exit` 在 loop 外及 `stop` 在 stopped 外均通过 `errors.Is(err, ErrInvalidExit)` 识别。
2. `PostScriptErrorName` 返回 `invalidexit`。
3. 原错误诊断文本保持不变，失败控制转移不改变 operand/execution stack。
4. 用户反馈全量 Go 测试通过后标记 VERIFIED / 100%。

**状态：IMPLEMENTED / STATIC REVIEW PASSED / VALIDATION PENDING。**
