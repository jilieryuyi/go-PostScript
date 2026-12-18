# 开发增量计划 2026-12-18-08

> 分支：`main`
> 基线：`c735b3a2c9ba42334c9b930b4d8b608d28058111`
> 代码提交：`478acfc15f2c6a21a72e5d5cc61da341ae1acdca`
> 目标：覆盖 `stopped` / `stop` 在执行栈或操作数栈容量不足时的状态原子性。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P8-01 | 审查 operatorStopped 的 procedure scope 容量预检 | 已完成 | 容量检查先于弹出 procedure |
| P8-02 | 审查 operatorStop 的结果容量预检与 marker 清理顺序 | 已完成 | operand 满时必须先返回，不移除 stopped marker |
| P8-03 | 增加 stopped 调度溢出回归测试 | 已编写，待执行 | 返回 ErrStackOverflow，procedure 保留，execution stack 不变 |
| P8-04 | 增加 stop 结果压栈溢出回归测试 | 已编写，待执行 | 返回 ErrStackOverflow，marker 和既有 operand 保留 |
| P8-05 | Go CI Run #1579 检查 | 已触发，待结果 | 必须检查 job steps；无 steps 不得宣称测试通过 |
| P8-06 | Runner Diagnostic #1193 | 已触发，待结果 | 记录 runner 诊断状态 |
| P8-07 | gofmt、go test ./...、Lexer/Parser coverprofile | 未完成 | 取得实际执行输出 |
| P8-08 | Lexer、Parser 各自 100% 覆盖率 | 未完成 | go tool cover -func 实测 100.0% |
| P8-09 | Race/Fuzz/Vet | 未开始 | 实际执行并归档 |

## 本轮实现

- 在既有 `vm/vm_test.go` 新增 `TestStoppedSchedulingAndStopOverflowPreserveState`。
- stopped 场景：execution stack 容量为 0，procedure 有一个 child；断言 ErrStackOverflow、procedure 仍在 operand stack、execution stack 未改变。
- stop 场景：operand stack 已满且 execution stack 中存在 stopped marker；断言 ErrStackOverflow、marker 未被移除、既有 operand 未改变。
- 未新增测试文件，未改生产代码。提交：`478acfc15f2c6a21a72e5d5cc61da341ae1acdca`。

## CI 事实

- Go CI 与 Runner Diagnostic 已针对代码提交触发，初查均 queued。
- 前一轮 Go CI Run `50278518368` 与 Runner Diagnostic Run `50278518376` 均 completed/failure；job steps=null，无法获得 go test 执行证据。
- 本轮测试仍标记为已编写、待执行；Lexer/Parser 覆盖率未测量，100% 目标未验收。

## 后续

1. 复查本轮 CI job 与 Runner Diagnostic；CI 启动失败不阻塞增量开发。
2. 继续审查 stopped scope 正常完成、stop 中断、异常退出时 operand/execution stack 的恢复语义。
3. 优先获取真实 Go 测试执行环境并生成 Lexer/Parser coverprofile，按实际缺口推进 100%。
