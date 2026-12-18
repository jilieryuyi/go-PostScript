# Parser / Lexer 覆盖率增量计划 2026-12-18-02

> 基线分支：`main`
> 基线 HEAD（本轮读取时）：`24e04bce1d44340bd6d82c222ead9b6e2795a2a9`
> 本增量状态：静态审计与计划归档已完成；运行时覆盖率验收未完成。

## 目标

继续推进 Lexer / Parser 语言解析覆盖率 100%，以真实 Go 覆盖率报告作为补测依据；不因 CI Runner 无法启动而停止源码审查，也不把静态审查等同于测试执行。

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P2-01 | 核对 main HEAD、目录结构及上一轮计划归档 | 已完成 | 确认当前分支、提交和测试文件位置 |
| P2-02 | 复核 Parser 全部主要实现函数与集中测试声明 | 已完成（静态） | 覆盖 New/NewWithMaxDepth、切片/字节存储克隆、BOS 物化、原子 payload 校验；确认没有可证实的遗漏用例 |
| P2-03 | 复核 Lexer/Parser 测试组织 | 已完成 | Lexer 测试集中于 lexer/lexer_test.go，Parser 测试集中于 parser/parser_test.go |
| P2-04 | 核对最新 Go CI 失败的实际执行状态 | 已完成 | 区分 Runner/steps 不可用与源码测试失败 |
| P2-05 | 更新滚动计划、状态和开发日志 | 已完成 | 本文件及主计划、状态、日志同步记录 |
| P2-06 | 执行 gofmt 与 go test ./... | 未完成（执行环境不可用） | 有真实命令输出 |
| P2-07 | 分别生成 Lexer / Parser coverprofile 并输出逐函数报告 | 未完成（执行环境不可用） | 取得 lexer.cover、parser.cover 及 go tool cover -func 输出 |
| P2-08 | 按真实未覆盖语句定向补测 | 待 P2-07 | 补测落在现有模块测试文件；每个用例对应报告中的未覆盖语句 |
| P2-09 | 两模块分别达到 100.0% 语句覆盖率 | 未完成 | 两份真实覆盖率报告均为 100.0% |
| P2-10 | 执行 Race、Fuzz、Vet 与完整回归 | 未完成 | 保存命令、结果及任何环境限制 |

## 本轮审查结果

- 当前 main HEAD 为 `24e04bce1d44340bd6d82c222ead9b6e2795a2a9`。
- Parser 当前实现的主要函数包括构造与深度配置、Token payload 图克隆、共享切片区域发现、BOS 对象物化和原子 payload 校验。现有 parser/parser_test.go 已包含相应的 nil、零容量、共享/重叠/循环图、对象表容量尾部、引用边界、错误回滚和深度边界测试。
- Lexer 与 Parser 测试文件保持模块集中，没有新增分散测试文件。
- 最近可见 Go CI Run #1358（`50245115475`）为 failure，但 Job API 没有 steps/logs_url，不能证明 go test 已启动。该运行的 head SHA 与本轮读取到的 main HEAD 不一致，记录时保留这一事实，不将其冒充当前 HEAD 的测试结果。
- 本轮仅完成源码/测试静态交叉审查；没有运行 gofmt、go test、Race、Fuzz、Vet，也没有生成 coverprofile。Lexer / Parser 覆盖率均为**未测量**，100% 目标未验收。
- 未发现能从当前静态证据确认的独立缺失语句分支，因此本轮不添加重复测试，也不修改生产解析逻辑。

## 下一轮执行顺序

1. 先确认 main 最新 HEAD 与 CI head SHA 的对应关系，读取最新 workflow job/steps。
2. 不等待 CI 修复；若本地 Go 执行通道可用，立即执行 gofmt、go test ./... 及两个独立 coverprofile。
3. 以 go tool cover -func 的逐函数结果为唯一补测依据，将用例继续放在两个既有测试文件中。
4. 若当前连接仍无法运行 Go 命令，则继续做有明确规范依据的源码审查，并明确记录未执行状态；不得猜测性声称覆盖率提升。
5. 每轮增量均更新本计划、开发状态和开发日志；CI 无 steps 的失败不反复无效重试，也不阻塞其他开发工作。
