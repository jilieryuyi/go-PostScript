# Lexer / Parser 源码位置与字节推进交叉边界增量计划 2026-12-18-11

> 分支：`main`
> 基线 HEAD：`c5262acf84ffcd5a32084fc3951e0d16bd597881`
> 目标：交叉审查 Lexer 普通推进与 opaque 推进、Token 源区间、CRLF pending 状态，以及 Parser 对 Token span 的保留；不重复已完成的单独 helper 边界审查。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P11-01 | 核对 main HEAD / Actions | 已完成 | 记录最新 SHA / Run |
| P11-02 | 审计 advance / advanceN / advanceOpaque 状态转换 | 已完成（静态） | CR、LF、CRLF、pendingCR |
| P11-03 | 审计 Token Text / Start / End 的字节区间一致性 | 已完成（静态） | 多字节、二进制、EOF |
| P11-04 | 审计 Lexer token span 到 Parser AST 的传递 | 已完成（静态） | atom / composite / BOS |
| P11-05 | 对照现有交叉边界测试，避免重复 | 已完成 | 集中测试文件 |
| P11-06 | 重试 Go CI / Runner Diagnostic | 已完成（Go CI 仍启动前失败；诊断 Runner 排队） | 检查 Job steps |
| P11-07 | 真实 Go 测试和 coverage profile | 未完成 | 实际执行与 profile |
| P11-08 | 按真实 profile 补测并验收 100% | 未完成 | Lexer / Parser 分包 100.0% |
| P11-09 | 归档计划、状态、日志 | 待提交 | 文档回读验证 |

## 审查结果

- `advance`、`advanceN` 与 `advanceOpaque` 的 CR / LF / CRLF 和 pendingCR 行列推进路径均有专项测试。
- `advanceN` 的负数、零、精确长度、超长和 MaxInt 边界已有测试；`advanceOpaque` 的无效 offset / count、越界截断和跨分段 CRLF 已有测试。
- 普通 Token 的 `Text` 使用原始 source byte 区间，`Start` / `End` 使用字节 offset 与行列位置；已有字符串续行、Hex、ASCII85、binary payload 和 EOF 边界测试。
- Parser 对 atom / composite / BOS 的 Token span 保留已有专项测试，包括 CRLF 跨行、精确 source span、嵌套混合结构和 binary object source position。
- 已有测试覆盖本轮交叉审查矩阵，未发现可确认的独立语句缺口；未作猜测性生产代码修改或重复测试堆叠。测试仍集中在 `lexer/lexer_test.go` 与 `parser/parser_test.go`。

## CI 重试

- Go CI Run #`50248054593`：failed，Job steps=null，仍未启动执行步骤。
- Runner Diagnostic Run #`50248054530`：查询时仍 queued，尚无执行步骤或结果。
- 没有 Go 测试输出、coverage profile 或 artifact。Runner 启动问题不能归类为源码测试失败。

## 后续

1. 继续争取真实 Go 执行环境，先运行全量测试和分包覆盖率。
2. 根据 coverprofile 的未覆盖语句做定点补测；不以静态审查替代覆盖率测量。
3. Lexer / Parser 分别达到 100.0% 才能验收。
