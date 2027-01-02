# Increment 2262 — shared pushback 与 readline 关闭错误

日期：2026-12-22  
目标分支：`main`

## 背景

本轮用户反馈 51 个失败用例，最近三个包含：
- `TestReadLineOperatorRecoversAfterEOFCloseError`：重试 readline 返回 not-readable，而期望 closed-file。
- `TestReaderLookaheadDefersEOFCloseErrorUntilNextRead`：同类错误映射问题。
- `TestSharedReadWriteEndpointInterleavesUnreadAndEOFRecovery`：pushback 与共享端点后续数据被合并，违反单字节 unread 语义。

## 实施

1. `object/file.go`
   - Write 与共享 writer Flush 两个入口仅在 `observedDataEOF` 为真时设置 `coalescePending`。
   - 保留 data-bearing deferred EOF 恢复时 pushback 与新发布数据合并的行为。
   - 普通共享读写交错不再因一般 EOF 标记误触发合并。

2. `vm/operator.go`
   - readline 在 `CanRead()` 失败时再次检查 `IsClosed()`。
   - 如果文件已终态关闭，返回 closed-file 错误；否则保留 not-readable 错误。

3. 测试组织
   - 复用现有 `object/object_test.go` 与 `vm/vm_test.go` 覆盖，不新增测试文件。

## 状态

- [x] 两处源码修改已提交到 main。
- [x] 开发计划、状态和日志已更新。
- [x] 本增量计划已归档。
- [ ] 本地定向测试：待执行。
- [ ] 本地全量 `go test ./...`：待执行。
- CI 结果按项目要求忽略；未将用户提供的测试日志视为本地验证结果。

## 提交

- `2b7e8e90f597c27258fc718f57348c8eb7e6d9ac` — object pushback 合并门槛
- `d4fa324aead172e36f05307c1f26c5daa68be5b2` — readline 关闭错误
- 后续文档提交见 `DEVELOPMENT_STATUS.md` 与 `DEVELOPMENT_LOG.md`。
