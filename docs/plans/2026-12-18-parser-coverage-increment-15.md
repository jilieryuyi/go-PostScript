# Parser BOS 编码名称属性测试夹具修复增量计划 2026-12-18-15

> 目标分支：`main`
> 范围：`parser/binaryObjectNode` 的 BOS Name / ImmediatelyEvaluatedName 物化契约
> 测试组织：只更新现有 `parser/parser_test.go`，不新增测试文件。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P15-01 | 核对 main HEAD 与 Parser AST/BOS 物化实现 | 已完成（静态） | 核对 `binaryObjectNode` 类型、元数据、执行属性与引用路径分支 |
| P15-02 | 对照所有 BOS 对象类型与负向元数据测试 | 已完成（静态） | Type 0/1/2/3/4/5/6/9/10 与保留类型错误分支有集中测试 |
| P15-03 | 检查 EncodedSystemName 长度 sentinel 测试夹具 | 已完成 | 发现三个夹具遗漏 `Length: ^uint16(0)` |
| P15-04 | 修复编码名称属性矩阵的三个夹具 | 已完成（已提交） | Type 3 literal/executable 与 Type 6 夹具均带 sentinel |
| P15-05 | 复核引用图、循环、共享引用、深度与错误清理测试 | 已完成（静态） | 已有路径清理、循环闭合、maxDepth、共享引用和失败后重试测试 |
| P15-06 | 执行 Parser / 全量测试与 Race | 未完成（Runner 未启动步骤） | CI Job steps=null、logs_url=null；未得到测试结果 |
| P15-07 | 生成 Parser 独立 coverprofile 并按缺口补测 | 未完成 | 未生成真实 profile，覆盖率不可验收 |
| P15-08 | 更新滚动计划、状态、日志并归档 | 已完成 | 本计划和三份滚动文档同步 |

## 修复详情

`TestBinaryObjectNodeExecutableAttributeMatrix` 原有三条使用 `lexer.EncodedSystemName` 的输入夹具未设置系统名称表 sentinel。生产校验对 Type 3 / Type 6 的编码名称明确要求：

```go
obj.Length == ^uint16(0)
```

修复仅给以下三条测试夹具补齐 `Length: ^uint16(0)`：
- encoded ordinary name literal
- encoded ordinary name executable
- encoded immediately evaluated name ignores encoded bit

生产代码没有变更。此次修复消除测试数据与合法 BOS 输入契约之间的矛盾，不代表测试已通过。

## Parser AST / BOS 静态审查结果

- BOS 对象类型 dispatch：Null、Integer、Real、Name、Boolean、String、ImmediatelyEvaluatedName、ArrayReference、Mark 与 unsupported type。
- 对象 payload 类型和 Length metadata：已有正反用例。
- Type 3/6 的 literal/executable 属性、resolver 已解析名称和未解析名称：已有矩阵测试。
- ArrayReference 的负值、溢出、越界、精确尾端空引用、共享引用、重叠区间和循环引用：已有测试。
- 引用路径 defer 清理、失败后重试、循环深度边界：已有测试。
- 未发现第二个能够仅凭当前源码与测试确定的独立缺口，不做猜测性生产代码修改。

## CI / 执行证据

修复提交：`560abbd34403ab7d82c97a41e0047205027ed288`

关联运行：
- Go CI Run #1401：`50249257370`，Job `154980350237`，failure。
- Runner Diagnostic Run #682：`50249257333`，Job `154980349284`，failure。
- 两个 Job 的 `steps=null`、`logs_url=null`，没有 Go 命令执行证据。
- 未运行项目测试、Race、Fuzz、Vet，未生成 Parser / Lexer coverprofile。

## 验收状态与后续

- 本轮测试夹具静态修复已提交；执行状态未知，不能宣称通过。
- Lexer / Parser 语句覆盖率仍未测量，100% 未验收。
- 下一步继续检查 Parser AST 节点属性和 malformed token stream 的真实缺口；一旦获得可执行 checkout，优先执行 `go test ./...`、`go test -race ./...`，然后分别生成 Lexer / Parser coverage profile，按 profile 修补现有集中测试文件。
