

## 2026-12-20 — Increment 1374 implementation
- 新增 `ascii85DecodedCapacity`，使用先除后乘的容量估算，并检查 MaxInt 上界，避免 32 位架构下的 int 乘加溢出。
- 新增 `validateASCII85DecodedCapacity`，对无法表示的输出容量返回带原始位置的 `LexError`；解码器仅在检查通过后分配目标缓冲区。
- 在既有 `lexer/lexer_test.go` 增加负长度/数量、普通容量、零缩写容量、MaxInt 最大可表示边界、溢出拒绝和 LexError 位置断言；未新增测试文件。
- 源码与测试提交：`a01c874`、`f1925aa`、`acaf4a5`、`a76429f`。前序中间 CI 因后续 main 推送触发 concurrency cancel-in-progress 而取消；最终测试提交的完整 CI 仍待确认。
- 增量计划：`docs/plans/2026-12-20-ascii85-capacity-overflow-guard-increment-1374.md`。
