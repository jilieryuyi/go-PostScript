# 开发增量计划 2026-12-18-11

> 分支：`main`
> 基线：`ce376eb1729f31c1fa9c9465699656a21f193577`
> 代码提交：`7eabd87a5c46cff1d36536f121dd2a3bb75ac2dc`
> 目标：验证 stopped 内层执行 stop 时，外层 repeat marker 得以保留，循环可继续执行。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P11-01 | 审查 operatorStop 与 operatorRepeat marker 清理顺序 | 已完成 | stop 仅删除最近 stopped marker 及其上方执行项 |
| P11-02 | 新增 stop 嵌套 repeat 回归测试 | 已编写，待执行 | repeat 两轮均运行 stopped body |
| P11-03 | 验证每轮 stop 均返回 true | 已编写，待执行 | operand stack 中保留两个 true |
| P11-04 | 验证 repeat marker 未被 stop 误删 | 已编写，待执行 | repeat 结束时累计值为 2 |
| P11-05 | 验证执行栈最终清空 | 已编写，待执行 | execution stack 长度为 0 |
| P11-06 | Go CI / Runner Diagnostic | 已触发，待复查 | 查看 runner 是否真正执行 steps |
| P11-07 | gofmt、go test ./...、coverprofile | 未完成 | 需要真实命令输出 |
| P11-08 | Lexer、Parser 各自 100% 覆盖率 | 未完成 | 实测 coverprofile 达到 100.0% |
| P11-09 | Race/Fuzz/Vet | 未开始 | 实际执行并记录 |

## 本轮实现

- 在既有 `vm/vm_test.go` 新增 `TestStopInsideStoppedPreservesEnclosingRepeatScope`。
- 测试构造两轮 repeat；每轮执行内层 stopped，立即 stop，然后继续执行累加。
- 预期 operand stack 为 `true, true, 2`，从而同时验证 stopped 返回值与 repeat marker 保留。
- 断言 execution stack 最终清空。
- 未修改生产代码，未新增测试文件。代码提交：`7eabd87a5c46cff1d36536f121dd2a3bb75ac2dc`。

## CI 与覆盖率

- 本轮 CI run 由代码提交自动触发，执行结果需复查。
- 上轮 Go CI Run `50279123433` 与 Runner Diagnostic Run `50279123402` 均为 failure，Job steps=null，无测试执行证据。
- 本轮测试当前只标记为已编写、待执行；Lexer/Parser coverprofile 未取得，100% 目标未验收。

## 后续

1. 复查本轮 CI Job 的 steps。
2. 继续检查 stop 与 loop/repeat 交错嵌套的边界。
3. 设法取得真实 Go 测试与覆盖率运行环境，优先解析器 100% 目标。
