# Lexer 主扫描路径与词法边界复核增量计划 2026-12-18-19

> 目标分支：`main`
> 范围：`lexer/lexer.go` 主扫描器、普通 token、字符串/名称/十六进制/ASCII85 与数字语法
> 测试组织：保持在 `lexer/lexer_test.go`，本轮未新增测试文件。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P19-01 | 核对 Lexer 全部函数与集中测试清单 | 已完成 | 逐项读取 lexer.go / lexer_test.go |
| P19-02 | 核对 Next / All / scanWord / scanName | 已完成（静态） | nil、EOF、delimiter、binary introducer、数字与 name fallback 已有用例 |
| P19-03 | 核对字符串扫描与转义 | 已完成（静态） | nested string、全部 escape、octal 最大三位、CR/LF/CRLF continuation 与位置已有用例 |
| P19-04 | 核对 Hex / ASCII85 解码 | 已完成（静态） | 奇数 nibble、全部 whitespace、invalid byte、tuple overflow、trailing data、token boundary 已有用例 |
| P19-05 | 核对数字语法与范围转换 | 已完成（静态） | PLRM radix/decimal/real grammar、numeric lookalikes、int64/float64 边界已有用例 |
| P19-06 | 检查最新 CI 执行状态与重试 | 进行中 | Job 已重新排队，需等待实际 steps / logs / artifact |
| P19-07 | 归档计划并更新滚动文档 | 已完成 | 本计划和三份滚动文档同步 |

## 审查结论

逐函数映射了 `lexer/lexer.go` 的主扫描入口与文本词法路径：
- `Next` / `All`：nil receiver、EOF 稳定性、部分 Token 丢弃、各 delimiter dispatch、binary introducer dispatch。
- `scanWord` / `scanName`：数字与 Name 区分、numeric overflow、escaped names、empty literal/immediately-evaluated names、delimiter/binary boundary。
- `scanString`：nested parentheses、全部标准 escape、octal escape、unknown escape、line continuation、CRLF 与源码位置。
- `scanHexString`：奇数 nibble、PostScript whitespace、错误字节位置、CRLF 错误位置、未终止输入。
- `scanASCII85`：空白归一化、z / partial tuple、非法数字、溢出、trailing data、相邻 token。
- 数字辅助函数：radix base/digit、signed decimal、real grammar、PLRM numeric lookalikes、整数与浮点范围。

现有集中测试文件包含这些主要正反边界。此次静态映射没有确认新的独立漏测分支；没有添加重复用例或猜测性生产代码修改。

## CI 状态与验证边界

- 新 workflow commit 的 Go CI Run #1402 起初没有 steps、logs 或 artifact；日志下载返回 BlobNotFound。
- 已重试该 Job；最新 attempt Job ID `154983071183` 状态为 queued，尚未执行。
- 本轮没有实际 Go 测试、Race、Fuzz、Vet 执行证据，也没有 coverage profile。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 后续

继续轮询本次重试的 Job；一旦有步骤，检查 coverage artifacts 与真实测试结果。若 Runner 仍无法启动，优先恢复执行环境，避免把静态审查误报为覆盖率达标。
