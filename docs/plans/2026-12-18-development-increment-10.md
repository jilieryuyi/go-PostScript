# 开发增量计划 2026-12-18-10

> 分支：`main`
> 基线：`4a8a23a9bea0749b40a38f8360b24aa4aaca25ab`
> 代码提交：`fb7c4a514494969bb794237732d730b2a6e1bcbc`
> 目标：验证嵌套 `stopped` scope 中 `stop` 只中断最近的 stopped scope，且外层 scope 继续正常结束。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P10-01 | 审查 removeThroughMarker 的逆序查找与清理范围 | 已完成 | 从栈顶向下查找最近的指定 marker，只移除该 marker 及其上方待执行项 |
| P10-02 | 新增嵌套 stopped 回归测试 | 已编写，待执行 | 内层 stop 被内层 stopped 捕获 |
| P10-03 | 验证内层 stop 丢弃其后续过程体对象 | 已编写，待执行 | 内层 stop 后的整数 2 不入 operand stack |
| P10-04 | 验证外层 stopped 不被内层 stop 误捕获 | 已编写，待执行 | 内层返回 true，外层正常结束返回 false |
| P10-05 | 验证执行栈无残留 marker | 已编写，待执行 | 程序正常结束后 execution stack 长度为 0 |
| P10-06 | Go CI Run #1585 | 已触发，初查 queued | 复查 job steps 与结论 |
| P10-07 | Runner Diagnostic #1199 | 已触发，初查 queued | 记录 runner 状态 |
| P10-08 | gofmt、go test ./...、Lexer/Parser coverprofile | 未完成 | 获取真实命令执行输出 |
| P10-09 | Lexer、Parser 各自 100% 覆盖率 | 未完成 | go tool cover -func 实测 100.0% |
| P10-10 | Race/Fuzz/Vet | 未开始 | 实际执行并归档 |

## 本轮实现

- 在既有 `vm/vm_test.go` 新增 `TestNestedStoppedScopesCatchStopAtInnermostBoundary`。
- 外层 stopped 过程调用内层 stopped；内层过程先压入整数 1，再执行 stop，后续整数 2 应被丢弃。
- 断言内层 stopped 返回 true，外层 stopped 正常完成并返回 false；operand stack 精确为整数 1、true、false。
- 断言 execution stack 无残留 marker。
- 未新增测试文件，未改生产代码。提交：`fb7c4a514494969bb794237732d730b2a6e1bcbc`。

## CI 事实

- Go CI Run `50279123433` 初查 queued。
- Runner Diagnostic Run `50279123402` 初查 queued。
- 前一轮 Go CI Run `50278908683` 与 Runner Diagnostic Run `50278908678` completed/failure，jobs 的 `steps=null`，无 go test 执行证据。
- 本轮测试标记为已编写、待执行；Lexer/Parser 覆盖率未测量，100% 目标未验收。

## 后续

1. 复查本轮 CI job 与 Runner Diagnostic；runner 启动故障不阻塞增量开发。
2. 继续覆盖 stopped 与 loop 混合嵌套时 marker 的边界行为。
3. 优先获取真实 Go 测试环境及 Lexer/Parser coverprofile，按报告推进 100%。
