# 开发状态

## 当前阶段

**优先阶段：PostScript 词法与语法解析覆盖率。**

- 主开发分支：main
- Go module：github.com/jilieryuyi/go-PostScript
- Go 版本基线：1.22
- 测试组织：按模块集中，同一模块原则上维护一个主要测试文件。

## 已有实现

- Lexer：数字、可执行名称、literal name（含空名称）、immediately evaluated name（`//name`）、名称转义、注释、括号字符串、十六进制字符串、ASCII85 字符串、定界符和源位置。
- Parser：顶层对象序列、整数/实数/名称/literal name/immediately evaluated name/字符串原子对象、数组/过程/字典递归结构、闭合符校验、字典键值对数量校验、复合结构最大深度；字典只保留操作数序列，不在解析阶段校验键值数量。
- Parser 对非法词法 token 明确报错。

## 本轮测试扩展

- 文件：parser/parser_test.go
- 覆盖范围：非法 token、缺失 EOF、EOF 后残留 token、截断复合结构、错误闭合符、空复合对象、字典键值对、嵌套深度边界。
- 100% 覆盖率：目标，尚未测量达成。
- 名称语法回归：修正 `/` 空 literal name 的旧错误断言；`//name` 和 `//` 的 Token 分类、值及原文由集中测试覆盖。
- 测试执行：尚未验证。当前没有可用的 Go 执行结果，不得将测试视为通过。

## 验收命令

```sh
gofmt -w lexer parser
go test ./...
go test -coverprofile=coverage.out ./lexer ./parser
go tool cover -func=coverage.out
go vet ./...
```

## 下一步

1. 实际运行全量测试并修复失败。
2. 以覆盖率报告为依据补齐 Parser 每条未覆盖语句和分支。
3. 对照 PostScript Language Reference 逐项核对词法与语法边界。
4. 达成并验证解析覆盖率目标后，再扩大解释器与运行时实现。

## 2026-12-17 — 数值语法辅助分支补测

- 在现有 `lexer/lexer_test.go` 增加 `numericSyntax`、`decimalDigits`、`signedDecimalDigits`、`radixDigits`、`realSyntax` 的正反例与边界用例。
- 覆盖十进制符号、指数实数、基数边界、非法数字字符、空输入及不完整指数等分支。
- 修正文档对 Parser 的描述：Parser 不校验字典操作数数量或键类型，只保留 `<< ... >>` 对象序列，运行时负责语义检查。
- 本次仍未获得 GitHub Actions 的实际执行结果，不能标记测试通过或宣称覆盖率达标。