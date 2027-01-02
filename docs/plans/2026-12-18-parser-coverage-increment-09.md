# Lexer 错误恢复与输入边界增量计划 2026-12-18-09

> 分支：`main`
> 基线 HEAD：`01c6957f539a5efe94206a33bd7fe1619bea682c`
> 目标：从错误恢复、扫描终止、字节推进和二进制输入边界交叉审查 Lexer，避免重复既有测试。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P9-01 | 核对 main HEAD / Actions 最新状态 | 已完成 | 记录 SHA / Run / attempt |
| P9-02 | 审计 Next / All 错误返回与部分结果 | 已完成（静态） | error、tokens、EOF 行为 |
| P9-03 | 审计 scanWord / scanName 与 binary introducer 边界 | 已完成（静态） | 分隔、名称解码、回退 |
| P9-04 | 审计字符串转义、CR/LF/CRLF 与 EOF | 已完成（静态） | 嵌套、续行、错误位置 |
| P9-05 | 审计 Hex / ASCII85 的终止符与非法输入 | 已完成（静态） | malformed、trailing data、位置 |
| P9-06 | 审计 scanBinary 逐类型读取与截断处理 | 已完成（静态） | 所有 token 类型与 payload 边界 |
| P9-07 | 审计 BOS 头部长度、对象记录、字符串区间边界 | 已完成（静态） | 长度、对齐、引用、溢出 |
| P9-08 | 对照 lexer/lexer_test.go 并避免重复用例 | 已完成 | 保持模块测试集中 |
| P9-09 | 重新运行 CI 验证 Runner 可用性 | 已完成（Runner 仍失败） | 记录 rerun 与 steps |
| P9-10 | 真实 Go 测试和 coverprofile | 未完成 | 实际命令输出与 profile |
| P9-11 | 根据真实 profile 补测并验收 100% | 未完成 | Lexer / Parser 分别 100.0% |
| P9-12 | 归档计划、状态、日志 | 待提交 | 文档回读一致 |

## 审查结果

- `Next()` 对 binary introducer、所有 delimiter、意外右括号/右尖括号及 EOF 的分派已有专项测试。
- `All()` 遇到词法错误时丢弃部分 Token 的行为已有测试；增量 Next 与稳定 EOF 也已有测试。
- `scanWord` / `scanName` 对分隔符、高字节、binary introducer、数字语法回退和名称转义已有边界用例。
- 字符串嵌套、转义、八进制转义上限、未知转义、续行和 CR/LF/CRLF 位置已有专项测试。
- Hex / ASCII85 的非法字节、截断、尾随数据、元组边界和 whitespace 集合已有测试。
- 二进制 Token 每种类型的 header / payload 截断、非法 representation、字节序、opaque payload 的 CRLF 位置已有测试。
- BOS 的 normal / extended header、记录区域完整性、字符串数据 offset、对齐、数组引用、未定义类型和大小边界已有大量专项测试。
- 测试保持集中于 `lexer/lexer_test.go`；本轮静态审查未发现可确认的独立缺口，未做猜测性生产代码修改或重复测试堆叠。

## CI 重试结果

- Go CI Run #`50247640987`，rerun attempt 2：Job failure，steps=null。
- Runner Diagnostic Run #`50247640932`，rerun attempt 2：Job failure，steps=null。
- 两者均未执行 checkout / shell / Go 命令，没有测试输出或 coverage artifact。归类为 Runner 启动 / 分配失败，而非源码测试失败。

## 后续

1. 继续从真实 coverage profile 的未覆盖语句驱动补测；避免仅靠静态审查宣称完成。
2. 持续检查 GitHub-hosted Runner；恢复后立即执行完整测试、Lexer / Parser 分包覆盖率、race 和 vet。
