# BOS 对象记录与引用范围审计增量计划 2026-12-18-21

> 目标分支：`main`
> 范围：`decodeBinaryObjectSequence`、`scanBinaryObjectSequence` 的整数边界、对象记录区、字符数据偏移及数组引用范围。
> 测试组织：复用 `lexer/lexer_test.go` 现有 BOS 测试分组；本轮未新增测试文件。

## 工作项

| 编号 | 工作项 | 状态 | 验收标准 |
| --- | --- | --- | --- |
| P21-01 | 审查 header 长度、extended uint32 转换与输入剩余长度 | 已完成（静态） | normal/extended header、超长、截断与 32-bit helper 有对应测试 |
| P21-02 | 审查对象记录区对齐、部分记录及 subsidiary records | 已完成（静态） | partial / unaligned / entire-record-region 均有测试 |
| P21-03 | 审查 name/string offset、共享数据与记录区重叠 | 已完成（静态） | 自身记录重叠、跨记录区、共享数据、越界和不同长度有测试 |
| P21-04 | 审查 array reference 对齐、payload 范围和 record-region 范围 | 已完成（静态） | unaligned、payload OOB、record-region OOB、string-area reference 有测试 |
| P21-05 | 审查 top-level count、object type/field、system-name uint32 范围 | 已完成（静态） | count、所有非法 type、保留字段、完整 uint32 索引已有测试 |
| P21-06 | 确认新漏测分支并执行必要修复 | 已完成（未发现独立缺口） | 仅提交可证实的问题；本轮未发现新增缺口 |
| P21-07 | 获取 Go CI / coverage 证据 | 未完成 | 最新 CI job 无 steps/logs，且无 artifacts |
| P21-08 | 更新计划、状态、日志 | 已完成 | 本计划及滚动文档同步 |

## 审查结论

本轮逐项映射现有测试：
- Header：normal/extended、截断、总长度小于 header、extended length 超出输入、65536 bytes、最大 normal length、32-bit 长度比较。
- Record region：对象记录完整解析、partial record、unaligned boundary、subsidiary tag、record/data overlap。
- Character data：name/string offset 越界、共享名称/字符串、共享数据不同长度、最早数据偏移、record overlap。
- Array refs：8-byte alignment、payload bounds、record-region bounds、string-area reference、empty array offset ignore。
- Object fields：null/integer/real/name/boolean/string/array/mark 的保留字段、无效 type、fixed-point scale。
- System names：undefined resolver entry、signed-int32 边界、full uint32 index、resolver success/failure。

静态检查未发现可证实的新独立漏测分支，也未发现需要立即修改的范围计算缺陷。本轮不制造重复用例或无依据的生产代码改动。

## 验证边界

- 最近 Go CI #1405 Job `154983823658`：completed failure，但 `steps=null`、`logs_url=null`。
- Run artifacts：空。
- 该结果不能说明 Go 测试失败或通过；没有 coverprofile。
- Lexer / Parser 100% 语句覆盖率仍未测量、未验收。
