# Increment 2378 — 共享 Flush 排空阶段非法 Reader count 的恢复

## 背景

已有 `TestFileFlushRejectsInvalidReaderCountsAndRecovers` 覆盖只读文件 Flush 遇到非法 Reader count 后的恢复；共享 ReadWrite Flush 也覆盖了 no-progress 与部分发布失败重试。但共享 Flush 已发布输出后，在输入排空阶段遇到非法 Reader count 并携带底层 cause 时，pushback 保留与重试恢复尚无直接覆盖。

## 实施内容

- 在 `object/object_test.go` 添加 `sharedFlushInvalidCountStream`，嵌入既有 `sharedFlushAppendStream`，仅在指定读取调用返回非法 count 与 cause。
- 新增 `TestReadWriteFileSharedFlushInvalidReaderCountPreservesPublishedBytesAndPushback`。
- 初次读取 `a` 并 UnreadByte，随后 Flush 发布 staged 的 `b`。
- 输入排空阶段返回超出缓冲区长度的非法 count，并携带可通过 `errors.Is` 识别的底层 cause。
- 验证错误含 invalid-count 诊断，已发布的 `b` 不重复发布，pushback `a` 保留，文件仍开放且未错误标记 EOF。
- 重试 Flush，验证 `b` 恰好排空一次、pushback 清除、Flush EOF 状态建立，后续 Read 稳定返回 EOF。

## 变更范围

- 仅修改 `object/object_test.go`。
- 复用既有共享 Flush fixture；新增一个轻量包装 fixture。
- 不修改生产代码，不新增测试文件。

## 验证

- 已静态核对 fixture 调用顺序和测试状态断言。
- 本地 Go 测试尚未执行；不使用 CI 结果验收。

## 提交

- 测试提交：`a7fa717597fb6a27cc7b9cfc6ce22fba6cdca6ac`
- 开发计划提交：`7c7167350805e3e0cdb42c52394551acbb83cca5`
