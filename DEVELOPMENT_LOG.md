

## 2026-12-20 — Increment 1374 plan: ASCII85 capacity overflow guard
- 在 Increment 1373 修复 `z` 缩写容量不足后，继续检查容量表达式，发现 `len(src)*4/5 + zeroTuples*4 + 8` 仍使用未经检查的 int 乘法和加法；在 32 位架构的大输入下可能溢出并导致分配 panic。
- 新增增量计划，采用先除后乘的普通元组估算、MaxInt 上界检查及不分配大缓冲区的合成边界测试。
- 后续实现和完整 CI 验证仍待完成；不把静态检查记作运行测试结果。
- 计划文件：`docs/plans/2026-12-20-ascii85-capacity-overflow-guard-increment-1374.md`。
