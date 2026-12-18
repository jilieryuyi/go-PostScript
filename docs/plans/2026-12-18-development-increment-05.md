# 开发增量计划 2026-12-18-05

> 分支：`main`
> 基线：`4f61edfd76117359b7931388c2f2fb386666e1c5`
> 代码提交：`de6a4b0256ee67b5a564f1582875cd676fde5e78`、`a01f6f9d43711e224254e31863c90c5913030d06`
> 目标：补齐 VM 对引用型（reference-backed）可执行数组的执行权限边界测试。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P5-01 | 审查 scheduleObject 的 Array.Value 分支与 object.Array 权限模型 | 已完成 | 确认执行时走 ExecutableValues，允许 ExecuteOnly，拒绝 NoAccess |
| P5-02 | 在既有 vm/vm_test.go 增加引用型 ExecuteOnly 数组执行测试 | 已编写，待执行 | 数组中的 6、7、add 正确执行并得到 13 |
| P5-03 | 增加 NoAccess 引用型可执行数组拒绝测试 | 已编写，待执行 | Execute 返回权限错误，错误退出后执行栈清空 |
| P5-04 | 检查 Go CI Run #1573 | 已检查，失败且无 steps | Run `50278090746` Job `155077080357` failure，steps=null |
| P5-05 | 检查 Runner Diagnostic #1187 | 已检查，失败且无 steps | Run `50278090737` Job `155077080041` failure，steps=null |
| P5-06 | gofmt、go test ./...、Lexer/Parser coverprofile | 未完成 | 必须有真实执行输出 |
| P5-07 | 按 coverprofile 补齐 Lexer/Parser 未覆盖语句 | 未开始 | 测试仍集中在 lexer/lexer_test.go、parser/parser_test.go |
| P5-08 | Lexer 与 Parser 各自达到 100% 语句覆盖率 | 未完成 | go tool cover -func 报告均为 100.0% |
| P5-09 | Race、Fuzz、Vet | 未开始 | 实际命令结果归档 |

## 本轮实现

- `vm/execution.go` 的 `scheduleObject` 对 ArrayKind 且无 Children 的引用型数组调用 `object.Array.ExecutableValues()`。
- `object/composite.go` 的权限语义允许 ExecuteOnly 数组执行，但 NoAccess 数组拒绝执行。
- 既有测试覆盖 Children 直接承载内容的 executable array；此前未直接验证 Value 指向 `*object.Array` 的分支及 ExecuteOnly/NoAccess 边界。
- 在既有 `vm/vm_test.go` 新增 `TestInterpreterExecutesReferenceBackedExecuteOnlyArray`：执行引用型 ExecuteOnly 数组中的 6、7、add，期望结果 13；再验证 NoAccess 数组返回错误且执行栈被清理。
- 未改生产代码、未新增测试文件。提交：`de6a4b0256ee67b5a564f1582875cd676fde5e78`；测试初始化的小幅整理提交：`a01f6f9d43711e224254e31863c90c5913030d06`。

## CI 事实

- Go CI Run `50278090746`（#1573）Job `155077080357` completed/failure，`steps=null`。
- Runner Diagnostic Run `50278090737`（#1187）Job `155077080041` completed/failure，`steps=null`。
- 未取得 checkout、Go setup、gofmt 或 go test 的实际步骤输出；本轮测试状态为“已编写、待执行”，不能判定通过或失败于代码。
- Lexer/Parser 覆盖率仍未测量，100% 目标未验收。

## 下一步

1. 继续检查 VM 数组执行权限与字典/执行栈交互的边界，保持测试集中。
2. 寻找可用的实际 Go 测试执行环境；CI steps=null 时不能用 CI 状态代替测试结果。
3. 优先获取 lexer、parser 的 coverprofile，再按真实缺口推进 100% 覆盖。
