# PostScript 词法与语法覆盖矩阵

> 状态：初始测试范围；逐项规范核对和实现状态将在开发过程中更新。  
> 解析覆盖与执行语义分开统计。

## 状态定义

沿用开发计划：not-started、specified、implemented、tested、conformant、unsupported。

## 词法范围

| 特性 | 说明 | 状态 |
| --- | --- | --- |
| Whitespace | 空格、制表、换行及规范定义的空白 | implemented |
| Comments | `%` 至行尾注释 | implemented |
| Integer | 十进制整数及符号 | implemented |
| Real | 小数、指数形式 | implemented |
| Radix number | `base#digits` 形式及基数范围检查 | implemented |
| Executable name | 普通名称 token | implemented |
| Literal name | `/name` 形式 | implemented |
| Parenthesized string | 嵌套括号字符串、转义和八进制转义 | implemented |
| Hexadecimal string | `<...>` 字符串及空白/奇数 nibble 处理 | implemented |
| ASCII85 string | `<~...~>` 形式 | implemented |
| Array delimiters | `[`、`]` | implemented |
| Procedure delimiters | `{`、`}` | implemented |
| Dictionary delimiters | `<<`、`>>` | implemented |
| Delimiter errors | 非法或不匹配定界符 | not-started |
| Source positions | byte offset、line、column | implemented |

## 语法范围

| 特性 | 说明 | 状态 |
| --- | --- | --- |
| Flat program | 顶层对象序列 | implemented |
| Procedure | 嵌套过程体 | implemented |
| Array construction | 数组语法结构 | implemented |
| Dictionary construction | 字典语法结构 | implemented |
| Literal/executable distinction | 保留对象执行属性 | implemented |
| Nested composites | 任意合法嵌套结构及深度限制 | implemented |
| Empty composites | 空数组、空字典、空过程 | implemented |
| Malformed input | 未闭合字符串/复合结构、孤立结束符 | implemented |
| Diagnostics | 稳定错误类别和源位置 | implemented |

## 当前实现记录\n\n- Lexer 首版已提交：支持空白/注释、整数/实数/基数数值、名称及 #xx 名称转义、括号字符串、十六进制字符串、ASCII85 字符串、数组/过程/字典定界符和源位置。\n- Parser 首版已提交：支持顶层对象序列、数组、过程、字典嵌套及结构错误检测。\n- 上述功能目前标记为 implemented；测试已编写，但尚未在本轮执行环境中运行，不能标记为 tested/conformant。\n\n## Lexer 首轮实现边界

首轮实现覆盖空白与注释、十进制整数/实数、literal/executable name、括号字符串、数组/过程/字典定界符及源位置。十六进制/ASCII85 字符串和更完整的数值语法随后按规范补齐；矩阵必须如实标注，不得把首轮范围视为完整 PostScript 词法覆盖。
