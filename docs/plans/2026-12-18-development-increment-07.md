# 开发增量计划 2026-12-18-07

> 分支：`main`
> 基线：`6d6a3f4405bba87f1e90e9dba76e5a417688d87d`
> 代码提交：`949ce65a74be128cf121b5bc44768bfdc3fdf605`
> 目标：补齐条件执行操作符 `ifelse` 在执行栈容量不足时的操作数栈原子性验证。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P7-01 | 审查 operatorIf/operatorIfElse 的容量预检和弹栈顺序 | 已完成 | 调度容量预检必须先于操作数弹出 |
| P7-02 | 扩展条件调度溢出测试覆盖 ifelse | 已编写，待执行 | true 分支非空且 execution stack 容量为 0 时返回 ErrStackOverflow |
| P7-03 | 验证 ifelse 三个操作数溢出后全部保留且顺序不变 | 已编写，待执行 | falseProc、trueProc、condition 均可按原栈序读取 |
| P7-04 | Go CI Run #1577 检查 | 已检查，失败且无 steps | Run `50278518368` Job `155078529073` failure，steps=null |
| P7-05 | Runner Diagnostic #1191 | 检查中 | Run `50278518376` Job `155078528811` 初查 queued |
| P7-06 | gofmt、go test ./...、Lexer/Parser coverprofile | 未完成 | 必须取得真实执行输出 |
| P7-07 | 按 coverprofile 补齐 Lexer/Parser 并分别达到 100% | 未完成 | go tool cover -func 实测两包 total 100.0% |
| P7-08 | Race/Fuzz/Vet | 未开始 | 实际执行并归档 |

## 本轮实现

- 审查 `operatorIf` 与 `operatorIfElse`：两者均在移除操作数前检查执行栈容量；`ifelse` 仅需为被选中的 procedure 预留容量。
- 在既有 `vm/vm_test.go` 的 `TestConditionalSchedulingOverflowPreservesOperands` 中增加 ifelse 分支：构造容量为 0 的 execution stack，压入 true condition、true procedure、false procedure，执行 ifelse。
- 断言返回 `ErrStackOverflow`，三个操作数均保留，且从栈顶到栈底的顺序仍为 false procedure、true procedure、condition。
- 未新增测试文件，未修改生产代码。提交：`949ce65a74be128cf121b5bc44768bfdc3fdf605`。

## CI 事实

- Go CI Run `50278518368`（#1577）Job `155078529073` completed/failure，`steps=null`，无 go test 输出。
- Runner Diagnostic Run `50278518376`（#1191）Job `155078528811` 初查 queued。
- 上一轮 Runner Diagnostic Run `50278319365` 已 completed/failure，Job `155077849705` 的 `steps=null`。
- 当前测试状态为“已编写、待执行”；Lexer/Parser 覆盖率仍未测量，100% 目标未验收。

## 后续

1. 复核本轮 Runner Diagnostic。
2. 继续覆盖 VM 其他控制操作符在调度容量不足时的原子性，避免重复已有 if/exec 测试。
3. 争取获取可运行 Go 测试的环境；CI 无 steps 不阻塞代码推进。
4. 尽快生成 Lexer/Parser coverprofile，按真实缺口推进 100%。
