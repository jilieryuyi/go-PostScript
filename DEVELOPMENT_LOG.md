

## 2026-12-20 — Increment 1374 implementation
- 新增 `ascii85DecodedCapacity`，使用先除后乘的容量估算，并检查 MaxInt 上界，避免 32 位架构下的 int 乘加溢出。
- 新增 `validateASCII85DecodedCapacity`，对无法表示的输出容量返回带原始位置的 `LexError`；解码器仅在检查通过后分配目标缓冲区。
- 在既有 `lexer/lexer_test.go` 增加负长度/数量、普通容量、零缩写容量、MaxInt 最大可表示边界、溢出拒绝和 LexError 位置断言；未新增测试文件。
- 源码与测试提交：`a01c874`、`f1925aa`、`acaf4a5`、`a76429f`。前序中间 CI 因后续 main 推送触发 concurrency cancel-in-progress 而取消；最终测试提交的完整 CI 仍待确认。
- 增量计划：`docs/plans/2026-12-20-ascii85-capacity-overflow-guard-increment-1374.md`。


## 2026-12-20 — Increment 1375 CI status reconciliation
- 重新检查 CI #3529 的 Job 详情：已实际执行的 go test、gofmt、Lexer/Parser 100.0% 覆盖率门禁、Race、三个 Fuzz 任务和 Vet 步骤全部成功；但整个 workflow 的最终 conclusion 是 `cancelled`，因此只记录各步骤成功，不将整个运行标记为 success。
- 修复 #3528 中 W-rooted dual-cycle 断言的问题已通过 #3529 的已执行测试步骤验证。
- 当前源码增量 1374 的最终测试提交 `a76429f` 对应 CI #3539 仍排队且尚无 Runner/步骤，最终验收未完成。
- 后续 PLRM 逐项核验与真实 PS/EPS 混合编码样本仍为未完成工作。
