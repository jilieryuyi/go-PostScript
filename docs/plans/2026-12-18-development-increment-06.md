# 开发增量计划 2026-12-18-06

> 分支：`main`
> 基线：`0df0448b219a92d274888d1852e7e4fec703f3a6`
> 代码提交：`3a5d7bf46833c4a197c4290687483f190482ef0d`
> 目标：验证引用型可执行数组经 PostScript `exec` 操作符调度时的权限处理及操作数原子性。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P6-01 | 审查 operatorExec 与 scheduleObject 的引用型数组调度 | 已完成 | 确认先 scheduleObject，成功后才弹出操作数 |
| P6-02 | ExecuteOnly 引用型数组通过 exec 执行 | 已编写，待执行 | 6 7 add 经 exec 得到 13 |
| P6-03 | NoAccess 引用型数组经 exec 拒绝且保留原操作数 | 已编写，待执行 | 返回访问错误，原数组仍在操作数栈顶 |
| P6-04 | 确认错误后执行栈清理 | 已编写，待执行 | Execute 返回后 execution stack 长度为 0 |
| P6-05 | Go CI Run #1575 检查 | 已检查，失败且无 steps | Run `50278319289` Job `155077850213` failure，steps=null |
| P6-06 | Runner Diagnostic #1189 | 检查中 | Run `50278319365` Job `155077849705` 初查 queued |
| P6-07 | gofmt、go test ./...、Lexer/Parser coverprofile | 未完成 | 取得真实执行输出 |
| P6-08 | 按覆盖率缺口补齐 Lexer/Parser 并达到各自 100% | 未完成 | coverprofile 实测 100.0% |
| P6-09 | Race/Fuzz/Vet | 未开始 | 实际执行并归档 |

## 本轮实现

- 审查 `vm/operator.go` 的 `operatorExec`：对数组对象先调用 `scheduleObject`，仅在调度成功后才从操作数栈弹出该对象。
- 将上一轮引用型数组权限测试改为通过实际 PostScript `exec` 操作符调用，而非直接将数组作为程序顶层对象。
- ExecuteOnly 数组包含整数 6、7 和可执行名称 add，期望运算结果 13。
- NoAccess 数组经 exec 调度应返回权限错误；同时断言原数组仍留在操作数栈顶，验证失败时操作数不丢失；并断言执行栈已清理。
- 测试仍集中在 `vm/vm_test.go`，无生产代码改动、无新测试文件。
- 代码提交：`3a5d7bf46833c4a197c4290687483f190482ef0d`。

## CI 检查

- Go CI Run `50278319289`（#1575）Job `155077850213` completed/failure，`steps=null`，没有实际测试步骤输出。
- Runner Diagnostic Run `50278319365`（#1189）Job `155077849705` 初查仍 queued，后续结果待复核。
- 当前新增测试已编写但未取得执行结果；不能标记通过。
- Lexer/Parser 覆盖率仍未测量，100% 目标未验收。

## 下一步

1. 复核 Runner Diagnostic #1189 结果。
2. 继续审查 VM 运算符在执行栈容量不足、对象访问失败时是否保持操作数栈原子性。
3. 继续争取实际 Go 执行结果；CI 无 steps 时不阻塞开发。
4. 优先取得 Lexer/Parser coverprofile，按实测缺口补测。
