# 开发状态

## 当前阶段

**优先阶段：PostScript 词法与语法解析覆盖率。**

- 主开发分支：main
- Go module：github.com/jilieryuyi/go-PostScript
- Go 版本基线：1.22
- 测试组织：按模块集中，同一模块原则上维护一个主要测试文件。

## 已有实现

- Lexer：数字、名称与名称转义、注释、括号字符串、十六进制字符串、ASCII85 字符串、定界符和源位置。
- Parser：顶层对象序列、数组、过程、字典递归结构、闭合符校验、字典键值对数量校验、复合结构最大深度。
- Parser 对非法词法 token 明确报错。

## 本轮测试扩展

- 文件：parser/parser_test.go
- 覆盖范围：非法 token、缺失 EOF、EOF 后残留 token、截断复合结构、错误闭合符、空复合对象、字典键值对、嵌套深度边界。
- 100% 覆盖率：目标，尚未测量达成。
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
