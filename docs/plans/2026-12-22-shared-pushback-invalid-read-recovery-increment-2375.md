# Increment 2375 — 共享 Pushback 合并读取在非法 Reader 返回数量后恢复

## 背景

既有 `TestFileReadRestoresPushbackAfterInvalidReaderCount` 覆盖普通只读文件：底层 Reader 返回非法读取数量时，File.Read 应恢复已经弹出的 wrapper pushback，以便后续读取重试。

共享 ReadWrite 端点还存在额外交互：成功写入会重新打开共享输入 epoch，并允许 pushback 与新追加字节合并读取。该路径此前没有直接覆盖非法 Reader count 的失败与恢复。

## 实施内容

- 在 `object/object_test.go` 现有 File.Read 测试区域新增 `TestReadWriteFileSharedPushbackCoalescingRestoresAfterInvalidReaderCount`。
- 扩展既有 `sequenceThenInvalidReader` fixture，使其可以接收写入并在后续读取时交付追加字节。
- 保留原只读测试的行为：未发生追加写入时，原有调用序列仍返回预期的 `ab`。
- 验证共享写入后 pushback 与 coalescing 状态已启用。
- 验证底层 Reader 返回非法数量时，Read 返回 invalid-count 错误，pushback 字节和 coalescing 权限均恢复，文件保持开放。
- 验证后续重试严格按 `ab` 顺序交付，成功消费后清除 pushback/coalescing 状态，并最终返回稳定 EOF。

## 变更范围

- 仅修改 `object/object_test.go`。
- 不修改生产代码。
- 不新增测试文件。

## 验证

- 静态检查确认 fixture 扩展保留原只读测试的调用行为，并覆盖共享读写的失败重试路径。
- 本地 Go 测试尚未执行；不使用 CI 结果验收。

## 提交

- 测试提交：`45f3af69922d4a0bc61cb9b79b37ad6e286df8c0`
- 开发计划提交：`dfa49fd7f451cde3377d2b85ab65a397d1c104e7`
