# Increment 2380 — 修正共享 Flush 重试测试的累计读取历史断言

## 问题

`TestReadWriteFileSharedFlushInvalidReaderCountPreservesPublishedBytesAndPushback` 在 Flush 重试后观察到 `readBytes="ab"`，原断言却要求整个累计历史等于 `"b"`。

`sharedFlushAppendStream.readBytes` 记录的是底层 Reader 的累计读取历史。测试前置的初始 Read 已经消费并记录 `"a"`，Flush 重试再消费 `"b"`，因此正确累计值是 `"ab"`。

## 修复

- 在初始 Read 后记录 `initialReadBytes`。
- 断言累计读取历史为 `"ab"`。
- 单独断言 `readBytes[initialReadBytes:]` 为 `"b"`，确保 Flush 重试只排空新增字节一次。
- 保留 Flush 次数、底层缓冲区清空、pushback 清理和稳定 EOF 断言。
- 仅修改既有 `object/object_test.go`，不修改生产代码、不新增测试文件。

## 验证

- 已静态核对断言边界与 fixture 的累计记录语义。
- 本地 Go 测试尚未执行。

## 提交

- 测试修复：`f37f2b5250cc551e3620e80954abd582496bbb1c`
- 开发计划：`10ec6e77e3666463f5bd6eaab303c0fc8b8d82fe`
