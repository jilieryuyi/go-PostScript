# Lexer 数字语法与名称回退增量计划 2026-12-18-06

> 分支：`main`
> 本轮基线 HEAD：`f8dabc6a4df67f0109745e719d6ef7b0fb0725ef`
> 目标：复核 PostScript 数字词法、名称回退和词法入口边界；继续保持测试按模块集中。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P6-01 | 核对 main HEAD 与 CI 最新运行 | 已完成 | 明确当前提交及 Job 是否进入步骤 |
| P6-02 | 审计 parseNumber / numericSyntax / realSyntax | 已完成（静态） | 覆盖十进制、基数、实数、溢出和非法 Go 扩展形式 |
| P6-03 | 审计数字样式回退为 Name 的规则 | 已完成（静态） | 核对 PLRM lookalikes、radix malformed、名称转义 |
| P6-04 | 审计 Next / scanWord / scanName 词法分派边界 | 已完成（静态） | 核对 delimiter、binary introducer、空名称和错误路径 |
| P6-05 | 交叉核对 Lexer / Parser 集中测试布局 | 已完成 | Lexer 测试集中于 lexer/lexer_test.go；Parser 集中于 parser/parser_test.go |
| P6-06 | 取得真实 Go 测试和 coverprofile | 未完成（Runner 未启动） | 获取完整命令输出和两个包的 profile |
| P6-07 | 根据真实未覆盖语句补测 | 等待 P6-06 | 不添加重复用例 |
| P6-08 | Lexer / Parser 分别达到 100.0% | 未完成、未验收 | 以 go tool cover 实测报告为准 |
| P6-09 | 归档并同步滚动计划/状态/日志 | 待提交 | 三份文档和本计划一致 |

## 审计结论

- `parseNumber` / `numericSyntax` / `radixDigits` / `decimalDigits` / `signedDecimalDigits` / `realSyntax` 已与现有数字语法测试交叉核对。
- 现有 `lexer/lexer_test.go` 已包含严格 PostScript 数字形式、十进制和基数边界、超出 int64 的转换、float64 边界、非法/Go 专有数字写法、PLRM 数字 lookalike 名称、名称转义和 delimiter 边界等专项测试。
- `Next` / `scanWord` / `scanName` 的分派和 binary introducer 终止边界也有集中测试。
- Parser 测试仍集中在 `parser/parser_test.go`；本轮不创建额外测试文件。
- 静态交叉核对没有发现可确认的独立新缺口，因此不堆叠重复测试，也不做猜测性生产代码修改。
- 静态核对不代表语句覆盖率。当前 GitHub-hosted Runner 两条路径都未启动步骤，本地环境也无法解析 github.com；未运行 Go 测试，未生成 coverprofile。100% 目标仍未验收。

## 下一步

1. 继续尝试获得真实 Go 执行结果；Runner 故障不阻塞源码审查。
2. 下一轮检查 Parser 的词法 Token → AST 原子节点边界与结构恢复用例，避免重复已经完成的 BOS 图克隆/物化审计。
3. 获得 profile 后优先补真实未覆盖语句，再验收 Lexer / Parser 100%。


## 本轮执行验证补充

- P6-09 已完成：计划、滚动开发计划、状态和日志均已归档。
- 最新归档提交触发主 Go CI Run #`50247189262` 与备用 Runner Diagnostic Run #`50247189264`。
- 两个 Job 均以 failure 结束且 steps=[]；没有进入任何 shell、checkout 或 Go 命令阶段，也没有覆盖率 artifact。
- 本轮仍无 go test / coverprofile 实测结果。该状态按 Runner 启动故障记录，不判定为源码失败或通过。
