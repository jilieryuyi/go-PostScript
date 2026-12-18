# Lexer 二进制扫描与对象序列解码边界增量计划 2026-12-18-13

> 目标分支：`main`
> 静态审查基线：Lexer 源码 `lexer/binary.go`、`lexer/lexer.go`；集中测试 `lexer/lexer_test.go`
> 目标：交叉审查 Level 2/3 二进制 Token、Binary Object Sequence（BOS）、系统名称解析、记录区/字符串区和数组引用边界；避免重复测试。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P13-01 | 核对 main 分支及 Lexer 源码/测试文件 | 已完成 | 源码与测试文件 SHA 已读取 |
| P13-02 | 审查 scanBinary 各 token 类型及非法/截断路径 | 已完成（静态） | 各类型分支与集中测试对应 |
| P13-03 | 审查 fixed-point、real、boolean、string、name、homogeneous array | 已完成（静态） | 表示码、端序、长度及非法值有对应测试 |
| P13-04 | 审查 BOS normal/extended header、长度与记录边界 | 已完成（静态） | header、payload、record、string/name 区域边界有对应测试 |
| P13-05 | 审查 array reference、共享数据区、系统名称 resolver | 已完成（静态） | 越界、对齐、未定义索引及完整 uint32 索引有对应测试 |
| P13-06 | 对照 advanceOpaque / pendingCR 跨 segment 行列定位 | 已完成（静态） | CR/LF/CRLF 边界测试存在 |
| P13-07 | 取得可执行源码 checkout 并运行 Lexer 测试 | 未完成（环境受限） | 当前容器 Go 1.23.2 可用，但无法解析 github.com，无法 checkout 源码 |
| P13-08 | 生成 Lexer coverprofile 并按未覆盖语句补测 | 未完成 | 必须取得真实 profile；不得以静态映射代替 |
| P13-09 | 更新滚动计划、状态、日志并归档 | 已完成 | 本计划和三份滚动文档同步 |

## 审查结果

- Lexer 的主要实现分布在 `lexer/lexer.go`、`lexer/binary.go`、`lexer/system_names.go`；测试仍集中于单一 `lexer/lexer_test.go`，没有创建碎片测试文件。
- 已核对 standalone binary token 的 signed integer、fixed-point、IEEE real、boolean、string、encoded system name、homogeneous number array 和 reserved/unassigned token 分支。
- 已核对 BOS 的 normal/extended header、大小端、长度限制、记录完整性、保留字段、对象类型、字符串/名称偏移、数组引用范围、系统名称索引及错误路径。
- 已核对 CRLF 在 opaque binary payload 分段边界上的 pendingCR 处理，以及 advanceN 的超大 count 防溢出路径。
- 集中测试中已有表示码边界、所有保留类型码、截断 payload、BOS header/record/string 区域、数组引用、系统名称 resolver、行列定位等专项测试。本轮静态审查未发现可确认的独立缺口，不添加重复测试，不猜测性修改生产逻辑。
- 本地容器存在 Go 1.23.2，但 checkout `https://github.com/jilieryuyi/go-PostScript.git` 因 DNS 无法解析 github.com 失败；因此未运行任何项目测试或生成 coverage profile。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。

## 下一步

1. 在具备仓库 checkout 的 Go 环境中运行 `gofmt -w`（仅对有变更文件）、`go test ./...`、`go test -race ./...`。
2. 分别生成 Lexer、Parser coverprofile，使用 `go tool cover -func` 列出未覆盖函数和语句。
3. 只针对 profile 中可达但未覆盖的语句补充 `lexer/lexer_test.go` / `parser/parser_test.go`。
4. 对不可达防御分支先判断是否应删除、收敛或通过合理输入暴露，不为数字好看制造无意义测试。
5. Lexer 和 Parser 分别达到 100.0% 后才标记覆盖率验收完成。
